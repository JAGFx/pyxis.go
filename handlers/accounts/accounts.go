package accounts

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Accounts []models.Account
	Search   search
}

// search is the list's search form, from the query string: Enabled is all, yes or no.
type search struct {
	Enabled string `json:"enabled"`
	Name    string `json:"name"`
}

func (s *search) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Enabled, rule.In("all", "yes", "no")),
	)
}

type form struct {
	Account models.Account
}

func Index(r *web.Request) *web.Response {
	search := search{Enabled: "yes"}
	if err := r.QueryInto(&search); err != nil {
		return web.Fail(err)
	}
	query := actions.FindAccounts{Name: search.Name}
	if search.Enabled != "all" {
		enabled := search.Enabled == "yes"
		query.Enabled = &enabled
	}
	accounts, err := cqs.Ask(r, query)
	if err != nil {
		return web.Fail(err)
	}

	res := web.View("accounts.index", index{Accounts: accounts, Search: search}).WithHeader("Vary", "HX-Request")
	if r.Header.Get("HX-Request") != "" {
		res = res.Fragment("list")
	}

	return res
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
