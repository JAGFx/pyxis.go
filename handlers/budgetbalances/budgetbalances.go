// Package budgetbalances balances a budget on an account (« Équilibrer »): what the past years left on it goes back
// to the account's spending.
package budgetbalances

import (
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type form struct {
	Budget    models.Budget
	CashFlows []models.BudgetCashFlow
}

// option is a choice of a select field.
type option struct {
	Value string
	Label string
}

// AccountOptions are the active accounts the past years left something on for the budget, by id as pyxis.
func (f form) AccountOptions() []option {
	options := make([]option, len(f.CashFlows))
	for i, cashFlow := range f.CashFlows {
		options[i] = option{Value: strconv.FormatInt(cashFlow.AccountID, 10), Label: cashFlow.Account.Name}
	}

	return options
}

// AccountID is the value of the Compte field: the first account.
func (f form) AccountID() string {
	if len(f.CashFlows) == 0 {
		return ""
	}

	return strconv.FormatInt(f.CashFlows[0].AccountID, 10)
}

// Create shows the form choosing the account to balance the budget on, unless the budget cannot be balanced.
func Create(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	budget, err := cqs.Ask(r, actions.GetBudget{ID: id})
	if err != nil {
		return web.Fail(err)
	}
	if !budget.CanBalance() {
		return web.Fail(actions.ErrCannotBalance)
	}
	cashFlows, err := cqs.Ask(r, actions.GetBudgetCashFlowsByAccount{BudgetID: id})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("budgets.balances.create", form{Budget: budget, CashFlows: cashFlows})
}

// Store balances the budget on the account chosen, then shows the budgets, as pyxis.
func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("budget")
	if err != nil {
		return web.Fail(err)
	}
	command, err := r.Bind[actions.ApplyBudgetAccountBalance]()
	if err != nil {
		return web.Fail(err)
	}
	command.BudgetID = id
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("budgets.index")
}
