package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/cqs"
	"app/models"
	"app/rules"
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

type GetAccount struct {
	cqs.Returns[models.Account]

	ID int64
}

func getAccount(ctx context.Context, query GetAccount) (models.Account, error) {
	return model.Find[models.Account](ctx, query.ID)
}

// CreateOrUpdateAccount creates an account when ID is 0, renames the account ID otherwise. ID comes from the route, never from the form.
type CreateOrUpdateAccount struct {
	ID   int64  `json:"-"`
	Name string `json:"name"`
}

func (c *CreateOrUpdateAccount) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rules.Required, rules.MaxLength(255)),
	)
}

func createOrUpdateAccount(ctx context.Context, command CreateOrUpdateAccount) error {
	if command.ID == 0 {
		return model.Create(ctx, &models.Account{Name: command.Name, Enabled: true})
	}

	account, err := model.Find[models.Account](ctx, command.ID)
	if err != nil {
		return err
	}
	account.Name = command.Name

	return model.Save(ctx, &account)
}
