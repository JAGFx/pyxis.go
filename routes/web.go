package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accountbalances"
	"app/handlers/accounts"
	"app/handlers/assignments"
	"app/handlers/balance"
	"app/handlers/budgetbalances"
	"app/handlers/budgetcashflows"
	"app/handlers/budgets"
	"app/handlers/disabledaccounts"
	"app/handlers/disabledbudgets"
	"app/handlers/entries"
	"app/handlers/home"
	"app/handlers/periodicentries"
	"app/handlers/transfers"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Get("/balance", balance.Show).Name("balance.show")

	route.Resource("accounts", routing.Resource{
		Index:  accounts.Index,
		Create: accounts.Create,
		Store:  accounts.Store,
		Edit:   accounts.Edit,
		Update: accounts.Update,
	})
	route.Post("/accounts/{account}/disabled", disabledaccounts.Store).Name("accounts.disabled.store")
	route.Delete("/accounts/{account}/disabled", disabledaccounts.Destroy).Name("accounts.disabled.destroy")
	route.Get("/accounts/{account}/balance", accountbalances.Show).Name("accounts.balance.show")

	route.Resource("budgets", routing.Resource{
		Index:  budgets.Index,
		Create: budgets.Create,
		Store:  budgets.Store,
		Edit:   budgets.Edit,
		Update: budgets.Update,
	})
	route.Post("/budgets/{budget}/disabled", disabledbudgets.Store).Name("budgets.disabled.store")
	route.Delete("/budgets/{budget}/disabled", disabledbudgets.Destroy).Name("budgets.disabled.destroy")
	route.Get("/budgets/{budget}/cash-flows", budgetcashflows.Index).Name("budgets.cash-flows.index")
	route.Prefix("/budgets/{budget}").Name("budgets.").Resource("balances", routing.Resource{
		Create: budgetbalances.Create,
		Store:  budgetbalances.Store,
	})

	route.Resource("assignments", routing.Resource{
		Index:   assignments.Index,
		Create:  assignments.Create,
		Store:   assignments.Store,
		Edit:    assignments.Edit,
		Update:  assignments.Update,
		Destroy: assignments.Destroy,
	})

	route.Resource("entries", routing.Resource{
		Index:   entries.Index,
		Create:  entries.Create,
		Store:   entries.Store,
		Edit:    entries.Edit,
		Update:  entries.Update,
		Destroy: entries.Destroy,
	})

	route.Resource("periodic-entries", routing.Resource{
		Index:   periodicentries.Index,
		Create:  periodicentries.Create,
		Store:   periodicentries.Store,
		Edit:    periodicentries.Edit,
		Update:  periodicentries.Update,
		Destroy: periodicentries.Destroy,
	})

	route.Resource("transfers", routing.Resource{
		Create: transfers.Create,
		Store:  transfers.Store,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
