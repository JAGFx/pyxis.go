package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/cqs"
	"app/models"
	"app/resources"
	"app/rules"
)

// FindAssignments lists the assignments by name, each with its balance and its account: all of them, or those of the
// account AccountID when given, and only those whose name contains Name, whatever its case, when given.
type FindAssignments struct {
	cqs.Returns[[]models.Assignment]

	AccountID int64
	Name      string
}

func findAssignments(ctx context.Context, query FindAssignments) ([]models.Assignment, error) {
	assignments := model.Query[models.Assignment]().With("account").WithSum("entries", "amount").OrderBy("name")
	if query.AccountID != 0 {
		assignments = assignments.WhereEq("account_id", query.AccountID)
	}
	if query.Name != "" {
		assignments = assignments.WhereLike("name", contains(query.Name), false)
	}

	return assignments.Get(ctx)
}

// GetAssignment reads one assignment with its balance and whether entries are linked to it.
type GetAssignment struct {
	cqs.Returns[models.Assignment]

	ID int64
}

func getAssignment(ctx context.Context, query GetAssignment) (models.Assignment, error) {
	return model.Query[models.Assignment]().WithSum("entries", "amount").WithExists("entries").Find(ctx, query.ID)
}

// CreateOrUpdateAssignment creates an assignment when ID is 0, changes the assignment ID otherwise. Amount, its starting
// amount, and Target are in euros, as typed; Target is nil without a target. ID comes from the route, never from the form.
type CreateOrUpdateAssignment struct {
	ID        int64            `json:"-"`
	AccountID int64            `json:"account"`
	Name      string           `json:"name"`
	Amount    numeric.Decimal  `json:"amount"`
	Target    *numeric.Decimal `json:"target"`
}

func (c *CreateOrUpdateAssignment) Rules() validation.Rules {
	return validation.For(c,
		// A blank account reads as 0, which Required lets through: ActiveAccount answers it.
		rule.Field(&c.AccountID, rule.Bail, rules.ActiveAccount, rule.Func(c.keepsItsAccount)),
		rule.Field(&c.Name, rules.Required, rules.MaxLength(255)),
		rule.Field(&c.Amount, rule.Bail, rules.Money, rules.PositiveOrZeroAmount, rule.Func(c.fitsTheAccount)),
		rule.Field(&c.Target, rules.Money, rules.PositiveAmount),
	)
}

// keepsItsAccount refuses to move an assignment whose entries stay on its account (pyxis's AmountLessOrEqualTotalValueAccount).
func (c *CreateOrUpdateAssignment) keepsItsAccount(ctx context.Context, field validation.Field) error {
	current, found, err := c.current(ctx)
	if err != nil || !found {
		return err
	}
	if current.AccountID != c.AccountID && *current.HasEntries {
		return field.Fail("Le compte ne peut pas changer : des entrées sont liées à cette affectation.")
	}

	return nil
}

// fitsTheAccount refuses a starting amount that would set aside more than the account has left, beside its other
// assignments (pyxis's AmountLessOrEqualTotalValueAccount).
func (c *CreateOrUpdateAssignment) fitsTheAccount(ctx context.Context, field validation.Field) error {
	balance, err := cqs.Ask(ctx, GetAmountBalance{AccountID: &c.AccountID})
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		// The account's own rules answer.
		return nil
	}
	if err != nil {
		return err
	}
	current, found, err := c.current(ctx)
	if err != nil {
		return err
	}
	others, linked := balance.Assignments, int64(0)
	if found && current.AccountID != c.AccountID && *current.HasEntries {
		// keepsItsAccount answers.
		return nil
	}
	if found && current.AccountID == c.AccountID {
		others -= current.Balance()
		linked = current.Balance() - current.Amount
	}
	amount, err := cents(c.Amount)
	if err != nil {
		return err
	}
	available := balance.Total() - others
	if amount+linked > available {
		return field.Fail(fmt.Sprintf("Ce montant doit être inférieur ou égal au montant encore disponible sur le compte (%s)", resources.Currency(available-linked, false)))
	}

	return nil
}

// current reads the assignment the command changes; found is false for a new one, or an unknown one, which its handler
// answers.
func (c *CreateOrUpdateAssignment) current(ctx context.Context) (assignment models.Assignment, found bool, err error) {
	if c.ID == 0 {
		return models.Assignment{}, false, nil
	}
	assignment, err = cqs.Ask(ctx, GetAssignment{ID: c.ID})
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return models.Assignment{}, false, nil
	}

	return assignment, err == nil, err
}

func createOrUpdateAssignment(ctx context.Context, command CreateOrUpdateAssignment) error {
	amount, err := cents(command.Amount)
	if err != nil {
		return err
	}
	var target *int64
	if command.Target != nil {
		cents, err := cents(*command.Target)
		if err != nil {
			return err
		}
		target = &cents
	}
	if command.ID == 0 {
		return model.Create(ctx, &models.Assignment{AccountID: command.AccountID, Name: command.Name, Amount: amount, Target: target})
	}

	assignment, err := model.Find[models.Assignment](ctx, command.ID)
	if err != nil {
		return err
	}
	assignment.AccountID, assignment.Name, assignment.Amount, assignment.Target = command.AccountID, command.Name, amount, target

	return model.Save(ctx, &assignment)
}

// RemoveAssignment removes the assignment ID; the database unlinks its entries and periodic entries.
type RemoveAssignment struct {
	ID int64
}

func removeAssignment(ctx context.Context, command RemoveAssignment) error {
	assignment, err := model.Find[models.Assignment](ctx, command.ID)
	if err != nil {
		return err
	}

	return model.Delete(ctx, &assignment)
}
