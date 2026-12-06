package cqs_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/laraveltest"

	"app/cqs"
	"app/database/migrations"
)

// newApp builds an application on the test database whose bus holds only the given handlers.
func newApp(t testing.TB, handlers ...cqs.Handler) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, options(handlers...), laraveltest.RefreshDatabase)
}

func options(handlers ...cqs.Handler) laravel.Options {
	return laravel.Options{
		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Packages:   []laravel.Package{cqs.New(handlers...)},
	}
}
