package transfers

import (
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type form struct {
	Accounts []models.Account
	Budgets  []models.Budget
}

// option is a choice of a select field.
type option struct {
	Value string
	Label string
}

// AccountOptions are the active accounts to transfer on, by name.
func (f form) AccountOptions() []option {
	options := make([]option, len(f.Accounts))
	for i, account := range f.Accounts {
		options[i] = option{Value: strconv.FormatInt(account.ID, 10), Label: account.Name}
	}

	return options
}

// AccountID is the value of the Compte field: the first account.
func (f form) AccountID() string {
	if len(f.Accounts) == 0 {
		return ""
	}

	return strconv.FormatInt(f.Accounts[0].ID, 10)
}

// BudgetOptions are the sides of a transfer: the spending first, then the active budgets by name.
func (f form) BudgetOptions() []option {
	options := []option{{Value: "", Label: "Dépense"}}
	for _, budget := range f.Budgets {
		options = append(options, option{Value: strconv.FormatInt(budget.ID, 10), Label: budget.Name})
	}

	return options
}

// Create shows the transfer form, with the active accounts and budgets.
func Create(r *web.Request) *web.Response {
	enabled := true
	accounts, err := cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}
	budgets, err := cqs.Ask(r, actions.FindBudgets{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("transfers.create", form{Accounts: accounts, Budgets: budgets})
}

// Store transfers, then shows the home page, as pyxis.
func Store(r *web.Request) *web.Response {
	command, err := r.Bind[actions.Transfer]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
