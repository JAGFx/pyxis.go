package actions

import (
	"context"

	"go.laravel.com/model"

	"app/cqs"
	"app/models"
)

// FindAccounts lists the accounts by name: the active ones when Enabled is true, the disabled ones when false, all when nil.
type FindAccounts struct {
	cqs.Returns[[]models.Account]

	Enabled *bool
}

func findAccounts(ctx context.Context, query FindAccounts) ([]models.Account, error) {
	accounts := model.Query[models.Account]().OrderBy("name")
	if query.Enabled != nil {
		accounts = accounts.WhereEq("enabled", *query.Enabled)
	}

	return accounts.Get(ctx)
}
