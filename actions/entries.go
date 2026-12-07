package actions

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cqs"
	"app/models"
	"app/resources"
	"app/rules"
)

// ErrFlaggedEntry refuses to change or remove an entry the application made (pyxis's EntryVoter).
var ErrFlaggedEntry = web.Errorf(http.StatusForbidden, "Une entrée étiquetée ne peut être ni modifiée ni supprimée.")

// WithoutFlag, among FindEntries's Flags, stands for the entries without any flag (pyxis's WITHOUT_FLAG_VALUE).
const WithoutFlag models.EntryFlag = "none"

// FindEntries reads a page of entries, newest first, each with its account and budget: those carrying any of Flags,
// or every entry when Flags is empty; and, when given, only those whose name contains Name, whatever its case, of the
// Type, on the account AccountID and on the budget BudgetID.
type FindEntries struct {
	cqs.Returns[*pagination.Paginator[models.Entry]]

	Name      string
	Type      models.EntryType
	Flags     []models.EntryFlag
	AccountID int64
	BudgetID  int64
	Page      pagination.Page
}

func findEntries(ctx context.Context, query FindEntries) (*pagination.Paginator[models.Entry], error) {
	entries := model.Query[models.Entry]().With("account").With("budget").Latest("created_at").Latest("id")
	if query.Name != "" {
		entries = entries.WhereLike("name", contains(query.Name), false)
	}
	switch query.Type {
	case models.TypeForecast:
		entries = entries.WhereNotNull("budget_id")
	case models.TypeSpent:
		entries = entries.WhereNull("budget_id")
	}
	if query.AccountID != 0 {
		entries = entries.WhereEq("account_id", query.AccountID)
	}
	if query.BudgetID != 0 {
		entries = entries.WhereEq("budget_id", query.BudgetID)
	}
	if len(query.Flags) > 0 {
		entries = entries.WhereGroup(func(flagged *model.Builder[models.Entry]) *model.Builder[models.Entry] {
			for _, flag := range query.Flags {
				flagged = flagged.OrWhereGroup(func(entry *model.Builder[models.Entry]) *model.Builder[models.Entry] {
					if flag == WithoutFlag {
						return entry.WhereJSONLength("flags", "=", 0)
					}

					return entry.WhereJSONContains("flags", flag)
				})
			}

			return flagged
		})
	}

	return entries.Paginate(ctx, query.Page)
}

// GetEntry reads one entry.
type GetEntry struct {
	cqs.Returns[models.Entry]

	ID int64
}

func getEntry(ctx context.Context, query GetEntry) (models.Entry, error) {
	return model.Find[models.Entry](ctx, query.ID)
}

// CreateOrUpdateEntry creates an entry when ID is 0, changes the entry ID otherwise. Amount is in euros, as typed;
// BudgetID is nil for a spending. AssignmentID, the assignment the entry draws on, is read when entering only: a changed
// entry keeps its own. ID comes from the route, never from the form; so do Flags, which the application's operations
// set on the entries they make (a transfer), stored when entering only.
type CreateOrUpdateEntry struct {
	ID           int64             `json:"-"`
	AccountID    int64             `json:"account"`
	Name         string            `json:"name"`
	Amount       numeric.Decimal   `json:"amount"`
	BudgetID     *int64            `json:"budget"`
	AssignmentID *int64            `json:"assignment"`
	Flags        models.EntryFlags `json:"-"`
}

func (c *CreateOrUpdateEntry) Rules() validation.Rules {
	return validation.For(c,
		// The entries the application makes take the account and the budget their operation gives, a disabled one
		// included (balancing a disabled budget, applying a disabled account's periodic entry): only those the user types
		// want active ones, pyxis's form offering no other. A blank account reads as 0, which ActiveAccount answers.
		rule.Field(&c.AccountID, rule.Bail, rule.When(c.typed(), rules.ActiveAccount), rule.Func(c.keepsItsAssignment)),
		rule.Field(&c.Name, rules.Required, rules.MaxLength(255)),
		rule.Field(&c.Amount, rule.Bail, rules.Money, rules.NonZeroAmount, rule.Func(c.fitsTheAssignment)),
		rule.Field(&c.BudgetID, rule.Bail, rule.When(c.typed(), rules.ActiveBudget), rule.Func(c.leavesTheAssignmentWithout)),
		rule.Field(&c.AssignmentID, rule.Bail, rule.Func(c.isOfTheAccount), rule.Func(c.goesWithoutBudget)),
	)
}

// typed reports whether the user typed the entry, rather than an operation of the application making it.
func (c *CreateOrUpdateEntry) typed() bool {
	return len(c.Flags) == 0
}

const assignmentWithBudget = "Une affectation ne peut être utilisée que pour une entrée sans budget."

// isOfTheAccount offers, when entering, the assignments of the entry's account only (pyxis's choice list).
func (c *CreateOrUpdateEntry) isOfTheAccount(ctx context.Context, field validation.Field) error {
	if c.ID != 0 || c.AssignmentID == nil {
		return nil
	}
	assignment, err := cqs.Ask(ctx, GetAssignment{ID: *c.AssignmentID})
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return field.Fail("Le choix sélectionné est invalide.")
	}
	if err != nil {
		return err
	}
	if assignment.AccountID != c.AccountID {
		return field.Fail("Le choix sélectionné est invalide.")
	}

	return nil
}

// goesWithoutBudget refuses, when entering, an assignment for a provision: an assignment sets spending money aside.
func (c *CreateOrUpdateEntry) goesWithoutBudget(_ context.Context, field validation.Field) error {
	if c.ID == 0 && c.AssignmentID != nil && c.BudgetID != nil {
		return field.Fail(assignmentWithBudget)
	}

	return nil
}

// leavesTheAssignmentWithout refuses a budget on a changed entry linked to an assignment.
func (c *CreateOrUpdateEntry) leavesTheAssignmentWithout(ctx context.Context, field validation.Field) error {
	if c.BudgetID == nil {
		return nil
	}
	current, found, err := c.current(ctx)
	if err != nil || !found {
		return err
	}
	if current.AssignmentID != nil {
		return field.Fail(assignmentWithBudget)
	}

	return nil
}

// keepsItsAssignment refuses to move a changed entry linked to an assignment to another account: the assignment would
// count an entry of another account.
func (c *CreateOrUpdateEntry) keepsItsAssignment(ctx context.Context, field validation.Field) error {
	current, found, err := c.current(ctx)
	if err != nil || !found {
		return err
	}
	if current.AssignmentID != nil && current.AccountID != c.AccountID {
		return field.Fail("L'affectation doit appartenir au compte sélectionné.")
	}

	return nil
}

// fitsTheAssignment refuses an amount that would take the entry's assignment below zero; a changed entry's stored
// amount leaves the balance first (pyxis's HasEnoughAmountAssignment).
func (c *CreateOrUpdateEntry) fitsTheAssignment(ctx context.Context, field validation.Field) error {
	current, found, err := c.current(ctx)
	if err != nil {
		return err
	}
	assignmentID := c.AssignmentID
	if c.ID != 0 {
		assignmentID = current.AssignmentID
	}
	if assignmentID == nil {
		return nil
	}
	assignment, err := cqs.Ask(ctx, GetAssignment{ID: *assignmentID})
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		// The assignment's own rules answer.
		return nil
	}
	if err != nil {
		return err
	}
	if c.ID == 0 && assignment.AccountID != c.AccountID {
		// isOfTheAccount answers.
		return nil
	}
	balance := assignment.Balance()
	if found {
		balance -= current.Amount
	}
	amount, err := cents(c.Amount)
	if err != nil {
		return err
	}
	if balance+amount < 0 {
		return field.Fail(fmt.Sprintf("Le montant de l'affectation doit être inférieur ou égal au montant restant de l'affectation : %s.", resources.Currency(balance, false)))
	}

	return nil
}

// current reads the entry the command changes; found is false for a new one, or an unknown one, which its handler
// answers.
func (c *CreateOrUpdateEntry) current(ctx context.Context) (entry models.Entry, found bool, err error) {
	if c.ID == 0 {
		return models.Entry{}, false, nil
	}
	entry, err = cqs.Ask(ctx, GetEntry{ID: c.ID})
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return models.Entry{}, false, nil
	}

	return entry, err == nil, err
}

func createOrUpdateEntry(ctx context.Context, command CreateOrUpdateEntry) error {
	amount, err := cents(command.Amount)
	if err != nil {
		return err
	}
	if command.ID == 0 {
		return model.Create(ctx, &models.Entry{
			AccountID: command.AccountID, Name: command.Name, Amount: amount, BudgetID: command.BudgetID, AssignmentID: command.AssignmentID,
			Flags: db.JSON[models.EntryFlags]{V: command.Flags},
		})
	}

	entry, err := model.Find[models.Entry](ctx, command.ID)
	if err != nil {
		return err
	}
	if !entry.CanManage() {
		return ErrFlaggedEntry
	}
	entry.AccountID, entry.Name, entry.Amount, entry.BudgetID = command.AccountID, command.Name, amount, command.BudgetID

	return model.Save(ctx, &entry)
}

// RemoveEntry removes the entry ID, unless the application made it; a linked entry's amount goes back to its
// assignment, whose balance counts its entries.
type RemoveEntry struct {
	ID int64
}

func removeEntry(ctx context.Context, command RemoveEntry) error {
	entry, err := model.Find[models.Entry](ctx, command.ID)
	if err != nil {
		return err
	}
	if !entry.CanManage() {
		return ErrFlaggedEntry
	}

	return model.Delete(ctx, &entry)
}
