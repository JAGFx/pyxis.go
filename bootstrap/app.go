package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/head"

	"app/actions"
	"app/commands"
	"app/cqs"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// In production, Traefik serves HTTPS and describes the visitor's request in X-Forwarded-* headers.
			m.Proxies = config.ReadEnv(cfg.App.BasePath).List("TRUSTED_PROXIES")
		},
		Views: resources.Views,
		Head: head.Config{
			Errors: func(status int) head.Head { return head.Head{Title: resources.ErrorTitle(status)} },
		},
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{"icon": resources.Icon, "currency": resources.Currency, "percent": resources.Percent, "dateTime": resources.DateTime, "errorTitle": resources.ErrorTitle}
		},

		Configure: configure,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
		Packages: []laravel.Package{cqs.New(actions.Handlers...)},
	}
}

func configure(cfg *config.Config, env *config.Env) {
	// The pyxis database whose data pyxis:import copies.
	cfg.Database.Connections = map[string]config.Connection{
		"pyxis": {URL: env.String("PYXIS_DATABASE_URL", "")},
	}
}
