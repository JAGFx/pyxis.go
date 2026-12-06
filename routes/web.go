package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/budgets"
	"app/handlers/disabledaccounts"
	"app/handlers/home"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	route.Resource("accounts", routing.Resource{
		Index:  accounts.Index,
		Create: accounts.Create,
		Store:  accounts.Store,
		Edit:   accounts.Edit,
		Update: accounts.Update,
	})
	route.Post("/accounts/{account}/disabled", disabledaccounts.Store).Name("accounts.disabled.store")
	route.Delete("/accounts/{account}/disabled", disabledaccounts.Destroy).Name("accounts.disabled.destroy")

	route.Resource("budgets", routing.Resource{
		Index:  budgets.Index,
		Create: budgets.Create,
		Store:  budgets.Store,
		Edit:   budgets.Edit,
		Update: budgets.Update,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
