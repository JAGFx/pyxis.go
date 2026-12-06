// Package disabledaccounts disables an account (Store) and enables it again (Destroy).
package disabledaccounts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.DisableAccount{ID: id}); err != nil {
		return web.Fail(err)
	}

	return changed(r, id)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.EnableAccount{ID: id}); err != nil {
		return web.Fail(err)
	}

	return changed(r, id)
}

// changed answers htmx with the account's item, swapped in the list, and a plain request with the list.
func changed(r *web.Request, id int64) *web.Response {
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("accounts.index")
	}

	account, err := cqs.Ask(r, actions.GetAccount{ID: id})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("accounts.index", account).Fragment("item")
}
