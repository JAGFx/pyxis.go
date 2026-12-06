// Package budgetcashflows shows what the past years left on a budget, account by account (« Voir la répartition »).
package budgetcashflows

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
)

// Index answers htmx with the split, put under the budget in the list, and a plain request with the list.
func Index(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	cashFlows, err := cqs.Ask(r, actions.GetBudgetCashFlowsByAccount{BudgetID: id})
	if err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("budgets.index").WithHeader("Vary", "HX-Request")
	}

	return web.View("budgets.index", cashFlows).Fragment("cash-flows").WithHeader("Vary", "HX-Request")
}
