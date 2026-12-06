package actions

import (
	"context"

	"go.laravel.com/model"

	"app/cqs"
	"app/models"
)

// FindBudgets lists the budgets by name: the active ones when Enabled is true, the disabled ones when false, all when nil.
type FindBudgets struct {
	cqs.Returns[[]models.Budget]

	Enabled *bool
}

func findBudgets(ctx context.Context, query FindBudgets) ([]models.Budget, error) {
	budgets := model.Query[models.Budget]().OrderBy("name")
	if query.Enabled != nil {
		budgets = budgets.WhereEq("enabled", *query.Enabled)
	}

	return budgets.Get(ctx)
}
