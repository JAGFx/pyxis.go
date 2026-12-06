package accounts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Accounts []models.Account
}

func Index(r *web.Request) *web.Response {
	enabled := true
	accounts, err := cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("accounts.index", index{Accounts: accounts})
}
