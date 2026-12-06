package feature_test

import (
	"errors"
	"net/http"
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/tests"
)

// failingRoutes adds routes that fail as a handler of the app would.
type failingRoutes struct{}

func (failingRoutes) Install(_ testing.TB, options *laravel.Options) {
	appRoutes := options.Routes.Web
	options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
		route.Get("/test/forbidden", func(*web.Request) *web.Response {
			return web.Fail(web.Errorf(http.StatusForbidden, "Ce budget est en lecture seule."))
		})
		route.Get("/test/failure", func(*web.Request) *web.Response {
			return web.Fail(errors.New("the database is gone"))
		})
		route.Post("/test/form", func(*web.Request) *web.Response {
			return web.Redirect("/")
		})
		appRoutes(route, cfg)
	}
}

func TestAnUnknownPageAnswersTheFrenchNotFoundPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/nowhere").AssertNotFound().AssertViewIs("errors.404").
		AssertSee("<title>Page introuvable · Pyxis</title>").
		AssertSee("Cette page n'existe pas.").
		AssertSee(`<small>Statistiques</small>`)
}

func TestARefusalShowsItsMessage(t *testing.T) {
	client := tests.New(t, failingRoutes{})

	client.Get("/test/forbidden").AssertForbidden().AssertViewIs("errors.403").
		AssertSee("<title>Accès refusé · Pyxis</title>").
		AssertSee("Ce budget est en lecture seule.")
}

func TestAnExpiredFormAnswersTheFrenchExpiredPage(t *testing.T) {
	client := tests.New(t, failingRoutes{})

	client.WithHeader("Sec-Fetch-Site", "cross-site").Post("/test/form", url.Values{}).AssertStatus(419).AssertViewIs("errors.419").
		AssertSee("<title>Session expirée · Pyxis</title>")
}

func TestAServerFailureHidesItsCauseBehindTheFrenchPage(t *testing.T) {
	client := tests.New(t, failingRoutes{}, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))

	client.Get("/test/failure").AssertStatus(http.StatusInternalServerError).AssertViewIs("errors.5xx").
		AssertSee("<title>Erreur serveur · Pyxis</title>").
		AssertDontSee("the database is gone")
}

func TestAnotherClientErrorAnswersTheFallbackPage(t *testing.T) {
	client := tests.New(t)

	client.Post("/", url.Values{}).AssertViewIs("errors.4xx").AssertSee("<title>Requête refusée · Pyxis</title>")
}
