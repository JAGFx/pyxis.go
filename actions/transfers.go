package actions

import (
	"context"

	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/cqs"
	"app/models"
	"app/rules"
)

// Transfer moves Amount, in euros, on the account AccountID from the budget SourceBudgetID to TargetBudgetID, nil
// standing for the spending (« Dépense »): two entries flagged « Transfert », the source's negative and the target's
// positive, which leave the account's total as it is.
type Transfer struct {
	AccountID      int64           `json:"account"`
	SourceBudgetID *int64          `json:"budget_source"`
	TargetBudgetID *int64          `json:"budget_target"`
	Amount         numeric.Decimal `json:"amount"`
}

const sameBudget = "Le budget cible doit être différent du budget source."

func (c *Transfer) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.AccountID, rules.ActiveAccount),
		rule.Field(&c.SourceBudgetID, rules.ActiveBudget),
		rule.Field(&c.TargetBudgetID,
			rule.Bail,
			// From the spending, the target has to be a budget: rules skip a blank field, Required does not.
			rule.When(c.SourceBudgetID == nil, rule.Required.Message(sameBudget)),
			rules.ActiveBudget,
			rule.Func(c.differsFromTheSource),
		),
		rule.Field(&c.Amount, rule.Bail, rules.Money, rules.PositiveAmount),
	)
}

func (c *Transfer) differsFromTheSource(_ context.Context, field validation.Field) error {
	if c.SourceBudgetID != nil && *c.SourceBudgetID == *c.TargetBudgetID {
		return field.Fail(sameBudget)
	}

	return nil
}

func transfer(ctx context.Context, command Transfer) error {
	sides := []struct {
		budgetID *int64
		amount   numeric.Decimal
	}{
		{command.SourceBudgetID, command.Amount.Neg()},
		{command.TargetBudgetID, command.Amount},
	}
	for _, side := range sides {
		name := "Dépense"
		if side.budgetID != nil {
			budget, err := cqs.Ask(ctx, GetBudget{ID: *side.budgetID})
			if err != nil {
				return err
			}
			name = budget.Name
		}
		if err := cqs.Dispatch(ctx, CreateOrUpdateEntry{
			AccountID: command.AccountID, Name: name, Amount: side.amount, BudgetID: side.budgetID,
			Flags: models.EntryFlags{models.FlagTransfer},
		}); err != nil {
			return err
		}
	}

	return nil
}
