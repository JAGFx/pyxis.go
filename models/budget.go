package models

import (
	"time"

	"go.laravel.com/date"
)

// Budget is a yearly provision envelope (vacations, insurance...) with its target amount, in cents.
type Budget struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Amount    int64     `json:"amount"`
	Enabled   bool      `json:"enabled"`
	ReadOnly  bool      `json:"read_only"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Entries         []Entry         `json:"entries,omitzero" model:"has_many"`
	PeriodicEntries []PeriodicEntry `json:"periodic_entries,omitzero" model:"belongs_to_many"`

	// CashFlows are the accounts the past years left something on, filled by FindBudgets and GetBudget.
	CashFlows []BudgetCashFlow `json:"cash_flows,omitzero" db:"-"`
}

// BudgetCashFlow is what the past years left on a budget for one account (pyxis's cash flow): the budget's entries on the
// account made before 1 January of this year, and its balancing entries.
type BudgetCashFlow struct {
	AccountID int64    `json:"account_id"`
	CashFlow  int64    `json:"cash_flow"`
	Account   *Account `json:"account,omitzero"`
}

// CanManage reports whether the budget may be changed, disabled or enabled: not read-only.
func (b Budget) CanManage() bool {
	return !b.ReadOnly
}

// CashFlow is what the past years left on the budget, all accounts together.
func (b Budget) CashFlow() int64 {
	var total int64
	for _, cashFlow := range b.CashFlows {
		total += cashFlow.CashFlow
	}

	return total
}

// HasPositiveCashFlow reports whether the past years left a surplus on the budget.
func (b Budget) HasPositiveCashFlow() bool {
	return b.CashFlow() > 0
}

// HasNegativeCashFlow reports whether the past years left an overrun on the budget.
func (b Budget) HasNegativeCashFlow() bool {
	return b.CashFlow() < 0
}

// HasCashFlowToBalance reports whether an account carries something for the budget, even when the accounts cancel out.
func (b Budget) HasCashFlowToBalance() bool {
	return len(b.CashFlows) > 0
}

// CashFlowOn is what the past years left on the budget for the account.
func (b Budget) CashFlowOn(accountID int64) int64 {
	for _, cashFlow := range b.CashFlows {
		if cashFlow.AccountID == accountID {
			return cashFlow.CashFlow
		}
	}

	return 0
}

// CanBalance reports whether the budget may be balanced on an account: not read-only, with something carried on an
// account (pyxis's BudgetVoter::BALANCE).
func (b Budget) CanBalance() bool {
	return b.CanManage() && b.HasCashFlowToBalance()
}

// CanDisable reports whether the budget may be disabled: active, not read-only.
func (b Budget) CanDisable() bool {
	return b.CanManage() && b.Enabled
}

// CanEnable reports whether the budget may be enabled: disabled, not read-only.
func (b Budget) CanEnable() bool {
	return b.CanManage() && !b.Enabled
}

// BudgetProgress is what a budget's spending of a year amounts to, in positive cents, against its amount (pyxis's
// BudgetValueObject).
type BudgetProgress struct {
	BudgetID int64
	Name     string
	Amount   int64
	Enabled  bool
	Progress int64
}

// RelativeProgress is the progress in percent of the budget's amount, 0 for an amount of 0 (pyxis's
// BudgetProgressTrait).
func (p BudgetProgress) RelativeProgress() float64 {
	if p.Amount == 0 {
		return 0
	}

	return float64(p.Progress) * 100 / float64(p.Amount)
}

// BudgetBalanceProgress is a budget's year as the home page shows it, in cents: this year's spending, or the record of a
// past year (pyxis's BudgetBalanceProgressValueObject).
type BudgetBalanceProgress struct {
	Name             string
	Amount           int64
	Spent            int64
	RelativeProgress float64
}

// Balance is what the amount has left, negative once over.
func (p BudgetBalanceProgress) Balance() int64 {
	return p.Amount - p.Spent
}

// Over reports whether the spending went beyond the amount: for a budget of 0, from its first spending, though its
// progress stays at 0.
func (p BudgetBalanceProgress) Over() bool {
	return p.Spent > p.Amount
}

// Fill is how much of the progress ring is filled, in percent: the progress up to 100, all of it once over.
func (p BudgetBalanceProgress) Fill() float64 {
	if p.Over() {
		return 100
	}

	return min(p.RelativeProgress, 100)
}

// HistoryBudget is a budget's yearly snapshot, taken on 1 January for the year before.
type HistoryBudget struct {
	ID               int64     `json:"id"`
	BudgetID         *int64    `json:"budget_id"`
	Date             date.Date `json:"date"`
	RelativeProgress float64   `json:"relative_progress"`
	Amount           int64     `json:"amount"`
	Spent            *int64    `json:"spent"`

	Budget *Budget `json:"budget,omitzero" model:"belongs_to"`
}
