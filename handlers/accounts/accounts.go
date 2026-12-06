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

type form struct {
	Account models.Account
}

func Index(r *web.Request) *web.Response {
	enabled := true
	accounts, err := cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("accounts.index", index{Accounts: accounts})
}

func Create(r *web.Request) *web.Response {
	return web.View("accounts.form", form{})
}

func Store(r *web.Request) *web.Response {
	command, err := r.Bind[actions.CreateOrUpdateAccount]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("accounts.index")
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil {
		return web.Fail(err)
	}
	account, err := cqs.Ask(r, actions.GetAccount{ID: id})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("accounts.form", form{Account: account})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil {
		return web.Fail(err)
	}
	command, err := r.Bind[actions.CreateOrUpdateAccount]()
	if err != nil {
		return web.Fail(err)
	}
	command.ID = id
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("accounts.index")
}
