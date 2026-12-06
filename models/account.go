package models

import "time"

// Account is a savings account; it holds the entries and the assignments.
type Account struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Entries        []Entry      `json:"entries,omitzero" model:"has_many"`
	Assignments    []Assignment `json:"assignments,omitzero" model:"has_many"`
	HasEntries     *bool        `json:"has_entries,omitzero" model:"exists=entries"`
	HasAssignments *bool        `json:"has_assignments,omitzero" model:"exists=assignments"`
}

// CanDisable reports whether the account may be disabled: active, without entry nor assignment.
// An account read without WithExists("entries", "assignments") may not.
func (a Account) CanDisable() bool {
	return a.Enabled &&
		a.HasEntries != nil && !*a.HasEntries &&
		a.HasAssignments != nil && !*a.HasAssignments
}

// CanEnable reports whether the account may be enabled: disabled.
func (a Account) CanEnable() bool {
	return !a.Enabled
}

// AmountBalance splits the money of an account, in cents (pyxis's AmountBalance): Spent, its entries without budget,
// less what its assignments set aside; Forecast, its entries with a budget (the provisions); Assignments, the balances
// of its assignments.
type AmountBalance struct {
	Spent       int64
	Forecast    int64
	Assignments int64
}

// Total is the sum of every entry of the account.
func (b AmountBalance) Total() int64 {
	return b.Spent + b.Forecast + b.Assignments
}
