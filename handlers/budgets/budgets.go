package budgets

import (
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Budgets []models.Budget
}

type form struct {
	Budget models.Budget
}

// Enabled is the value of the form's Actif choice: 1 for Oui, 0 for Non.
func (f form) Enabled() string {
	if f.Budget.Enabled {
		return "1"
	}

	return "0"
}

// Amount is the budget's amount in euros, blank for a new budget.
func (f form) Amount() string {
	if f.Budget.ID == 0 {
		return ""
	}

	return numeric.New(f.Budget.Amount, 2).String()
}

func Index(r *web.Request) *web.Response {
	enabled := true
	budgets, err := cqs.Ask(r, actions.FindBudgets{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("budgets.index", index{Budgets: budgets})
}

func Create(r *web.Request) *web.Response {
	return web.View("budgets.form", form{Budget: models.Budget{Enabled: true}})
}

func Store(r *web.Request) *web.Response {
	command, err := r.Bind[actions.CreateOrUpdateBudget]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("budgets.index")
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	budget, err := cqs.Ask(r, actions.GetBudget{ID: id})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("budgets.form", form{Budget: budget})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	command, err := r.Bind[actions.CreateOrUpdateBudget]()
	if err != nil {
		return web.Fail(err)
	}
	command.ID = id
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("budgets.index")
}
