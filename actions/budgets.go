package actions

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cqs"
	"app/models"
	"app/rules"
)

// FindBudgets lists the budgets by name: the active ones when Enabled is true, the disabled ones when false, all when nil;
// only those whose name contains Name, whatever its case, when given.
type FindBudgets struct {
	cqs.Returns[[]models.Budget]

	Enabled *bool
	Name    string
}

func findBudgets(ctx context.Context, query FindBudgets) ([]models.Budget, error) {
	budgets := model.Query[models.Budget]().OrderBy("name")
	if query.Enabled != nil {
		budgets = budgets.WhereEq("enabled", *query.Enabled)
	}
	if query.Name != "" {
		budgets = budgets.WhereLike("name", contains(query.Name), false)
	}

	return budgets.Get(ctx)
}

type GetBudget struct {
	cqs.Returns[models.Budget]

	ID int64
}

func getBudget(ctx context.Context, query GetBudget) (models.Budget, error) {
	return model.Find[models.Budget](ctx, query.ID)
}

// CreateOrUpdateBudget creates a budget when ID is 0, changes the budget ID otherwise. Amount is in euros, as typed.
// ID comes from the route, never from the form.
type CreateOrUpdateBudget struct {
	ID      int64           `json:"-"`
	Name    string          `json:"name"`
	Amount  numeric.Decimal `json:"amount"`
	Enabled bool            `json:"enabled"`
}

func (c *CreateOrUpdateBudget) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rules.Required, rules.MaxLength(255)),
		// A blank amount reads as 0: the positive rule answers it.
		rule.Field(&c.Amount, rules.Money, rules.PositiveAmount),
	)
}

func createOrUpdateBudget(ctx context.Context, command CreateOrUpdateBudget) error {
	amount, err := cents(command.Amount)
	if err != nil {
		return err
	}
	if command.ID == 0 {
		return model.Create(ctx, &models.Budget{Name: command.Name, Amount: amount, Enabled: command.Enabled})
	}

	budget, err := model.Find[models.Budget](ctx, command.ID)
	if err != nil {
		return err
	}
	if !budget.CanManage() {
		return web.Errorf(http.StatusForbidden, "Un budget en lecture seule ne peut pas être modifié.")
	}
	budget.Name, budget.Amount, budget.Enabled = command.Name, amount, command.Enabled

	return model.Save(ctx, &budget)
}

type DisableBudget struct {
	ID int64
}

func disableBudget(ctx context.Context, command DisableBudget) error {
	budget, err := model.Find[models.Budget](ctx, command.ID)
	if err != nil {
		return err
	}
	if !budget.CanDisable() {
		return web.Errorf(http.StatusForbidden, "Seul un budget actif, hors lecture seule, peut être désactivé.")
	}

	return model.Update(ctx, &budget, db.Values{"enabled": false})
}

type EnableBudget struct {
	ID int64
}

func enableBudget(ctx context.Context, command EnableBudget) error {
	budget, err := model.Find[models.Budget](ctx, command.ID)
	if err != nil {
		return err
	}
	if !budget.CanEnable() {
		return web.Errorf(http.StatusForbidden, "Seul un budget désactivé, hors lecture seule, peut être activé.")
	}

	return model.Update(ctx, &budget, db.Values{"enabled": true})
}

// cents converts an amount in euros, of two decimals at most, into cents.
func cents(euros numeric.Decimal) (int64, error) {
	return strconv.ParseInt(euros.Mul(numeric.FromInt(100)).Round(0).String(), 10, 64)
}
