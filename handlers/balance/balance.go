// Package balance shows, at the top of every page, the money of all the accounts and of the first ones (pyxis's entry
// balance and its accounts' cash flows), loaded by htmx once the page is shown.
package balance

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

// shownAccounts is how many accounts the balance shows, by name (pyxis's MAX_ACCOUNTS_CASH_FLOW).
const shownAccounts = 3

type show struct {
	Balance  models.AmountBalance
	Accounts []account
	HasMore  bool
}

type account struct {
	Name    string
	Balance models.AmountBalance
}

func Show(r *web.Request) *web.Response {
	total, err := cqs.Ask(r, actions.GetAmountBalance{})
	if err != nil {
		return web.Fail(err)
	}
	accounts, err := cqs.Ask(r, actions.FindAccounts{})
	if err != nil {
		return web.Fail(err)
	}
	view := show{Balance: total, HasMore: len(accounts) > shownAccounts}
	for _, shown := range accounts[:min(len(accounts), shownAccounts)] {
		balance, err := cqs.Ask(r, actions.GetAmountBalance{AccountID: &shown.ID})
		if err != nil {
			return web.Fail(err)
		}
		view.Accounts = append(view.Accounts, account{Name: shown.Name, Balance: balance})
	}

	return web.View("balance.show", view)
}
