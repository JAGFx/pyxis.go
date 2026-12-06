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
}

// CanManage reports whether the budget may be changed, disabled or enabled: not read-only.
func (b Budget) CanManage() bool {
	return !b.ReadOnly
}

// CanDisable reports whether the budget may be disabled: active, not read-only.
func (b Budget) CanDisable() bool {
	return b.CanManage() && b.Enabled
}

// CanEnable reports whether the budget may be enabled: disabled, not read-only.
func (b Budget) CanEnable() bool {
	return b.CanManage() && !b.Enabled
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
