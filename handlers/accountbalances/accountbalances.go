// Package accountbalances shows how an account's money splits between spending, provisions and assignments
// (« Voir la répartition »).
package accountbalances

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
)

// Show answers htmx with the split, put under the account in the list, and a plain request with the list.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil {
		return web.Fail(err)
	}
	balance, err := cqs.Ask(r, actions.GetAmountBalance{AccountID: &id})
	if err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("accounts.index").WithHeader("Vary", "HX-Request")
	}

	return web.View("accounts.index", balance).Fragment("amount-balance").WithHeader("Vary", "HX-Request")
}
