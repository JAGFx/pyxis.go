package actions

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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
	accounts := accountsWithUse().OrderBy("name")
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
	return accountsWithUse().Find(ctx, query.ID)
}

// accountsWithUse reads whether each account has entries and assignments, which the rules of Account need.
func accountsWithUse() *model.Builder[models.Account] {
	return model.Query[models.Account]().WithExists("entries", "assignments")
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

type DisableAccount struct {
	ID int64
}

func disableAccount(ctx context.Context, command DisableAccount) error {
	account, err := accountsWithUse().Find(ctx, command.ID)
	if err != nil {
		return err
	}
	if !account.CanDisable() {
		return web.Errorf(http.StatusForbidden, "Seul un compte actif sans entrée ni affectation peut être désactivé.")
	}

	return model.Update(ctx, &account, db.Values{"enabled": false})
}

type EnableAccount struct {
	ID int64
}

func enableAccount(ctx context.Context, command EnableAccount) error {
	account, err := model.Find[models.Account](ctx, command.ID)
	if err != nil {
		return err
	}
	if !account.CanEnable() {
		return web.Errorf(http.StatusForbidden, "Ce compte est déjà actif.")
	}

	return model.Update(ctx, &account, db.Values{"enabled": true})
}
