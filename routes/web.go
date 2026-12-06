package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/home"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	route.Resource("accounts", routing.Resource{
		Index: accounts.Index,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
