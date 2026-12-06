package actions

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cqs"
	"app/models"
	"app/rules"
)

// FindAccounts lists the accounts by name: the active ones when Enabled is true, the disabled ones when false, all when nil;
// only those whose name contains Name, whatever its case, when given.
type FindAccounts struct {
	cqs.Returns[[]models.Account]

	Enabled *bool
	Name    string
}

func findAccounts(ctx context.Context, query FindAccounts) ([]models.Account, error) {
	accounts := accountsWithUse().OrderBy("name")
	if query.Enabled != nil {
		accounts = accounts.WhereEq("enabled", *query.Enabled)
	}
	if query.Name != "" {
		accounts = accounts.WhereLike("name", contains(query.Name), false)
	}

	return accounts.Get(ctx)
}

// contains is the like pattern of a text containing value as typed: its % and _ are not wildcards.
func contains(value string) string {
	return "%" + likeEscaper.Replace(value) + "%"
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

type GetAccount struct {
	cqs.Returns[models.Account]

	ID int64
}

func getAccount(ctx context.Context, query GetAccount) (models.Account, error) {
	return accountsWithUse().Find(ctx, query.ID)
}

// GetAmountBalance splits the money of the account AccountID, or of every account when nil, between its spending, its
// provisions and its assignments (« Voir la répartition », the balance at the top of every page).
type GetAmountBalance struct {
	cqs.Returns[models.AmountBalance]

	AccountID *int64
}

func getAmountBalance(ctx context.Context, query GetAmountBalance) (models.AmountBalance, error) {
	type sums struct {
		Spent    int64
		Forecast int64
	}
	entries := db.Table("entries").
		SelectRaw("coalesce(sum(case when budget_id is null then amount end), 0) as spent").
		SelectRaw("coalesce(sum(case when budget_id is not null then amount end), 0) as forecast")
	var accountID int64
	if query.AccountID != nil {
		accountID = *query.AccountID
		if _, err := model.Find[models.Account](ctx, accountID); err != nil {
			return models.AmountBalance{}, err
		}
		entries = entries.WhereEq("account_id", accountID)
	}
	sum, err := entries.First[sums](ctx)
	if err != nil {
		return models.AmountBalance{}, err
	}
	assignments, err := findAssignments(ctx, FindAssignments{AccountID: accountID})
	if err != nil {
		return models.AmountBalance{}, err
	}
	var assigned int64
	for _, assignment := range assignments {
		assigned += assignment.Balance()
	}

	return models.AmountBalance{Spent: sum.Spent - assigned, Forecast: sum.Forecast, Assignments: assigned}, nil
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
