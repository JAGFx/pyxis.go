package budgets

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Budgets []models.Budget
}

func Index(r *web.Request) *web.Response {
	enabled := true
	budgets, err := cqs.Ask(r, actions.FindBudgets{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("budgets.index", index{Budgets: budgets})
}
