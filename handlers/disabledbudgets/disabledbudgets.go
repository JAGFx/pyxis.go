// Package disabledbudgets disables a budget (Store) and enables it again (Destroy).
package disabledbudgets

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.DisableBudget{ID: id}); err != nil {
		return web.Fail(err)
	}

	return changed(r, id)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.EnableBudget{ID: id}); err != nil {
		return web.Fail(err)
	}

	return changed(r, id)
}

// changed answers htmx with the budget's item, swapped in the list, and a plain request with the list.
func changed(r *web.Request, id int64) *web.Response {
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("budgets.index")
	}

	budget, err := cqs.Ask(r, actions.GetBudget{ID: id})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("budgets.index", budget).Fragment("item")
}
