package models

import "time"

// PeriodicEntry is applied each month on its execution day: a spending of its amount, or a split over its budgets.
// It may feed an assignment, and stop once the assignment's target is reached.
type PeriodicEntry struct {
	ID                       int64      `json:"id"`
	AccountID                int64      `json:"account_id"`
	AssignmentID             *int64     `json:"assignment_id"`
	Name                     string     `json:"name"`
	Amount                   *int64     `json:"amount"`
	ExecutionDate            time.Time  `json:"execution_date"`
	LastExecutionDate        *time.Time `json:"last_execution_date"`
	Enabled                  bool       `json:"enabled"`
	DisableWhenTargetReached bool       `json:"disable_when_target_reached"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`

	Account    *Account    `json:"account,omitzero" model:"belongs_to"`
	Assignment *Assignment `json:"assignment,omitzero" model:"belongs_to"`
	Budgets    []Budget    `json:"budgets,omitzero" model:"belongs_to_many"`
}

// monthSplit is the number of shares a budget's yearly amount is split into, one a month.
const monthSplit = 12

// IsForecast reports whether the periodic entry is a provision, split over its budgets, rather than a « Balance » of
// its amount: one with budgets or without amount (pyxis's getType). Its budgets must be loaded.
func (p PeriodicEntry) IsForecast() bool {
	return len(p.Budgets) > 0 || p.Amount == nil
}

// ActiveBudgets are the budgets the periodic entry provisions: a disabled one gets nothing.
func (p PeriodicEntry) ActiveBudgets() []Budget {
	var active []Budget
	for _, budget := range p.Budgets {
		if budget.Enabled {
			active = append(active, budget)
		}
	}

	return active
}

// TotalAmount is what the periodic entry brings each month: its amount, or the base monthly share of each of its active
// budgets, the remainder's cents left out (pyxis's getTotalAmount).
func (p PeriodicEntry) TotalAmount() int64 {
	if !p.IsForecast() {
		return *p.Amount
	}
	var total int64
	for _, budget := range p.ActiveBudgets() {
		if share := budget.Amount / monthSplit; share > 0 {
			total += share
		}
	}

	return total
}

// ExecutionDay is the day of the month the periodic entry applies on.
func (p PeriodicEntry) ExecutionDay() int {
	return p.ExecutionDate.UTC().Day()
}

// AppliesOn reports whether the periodic entry applies on the day: on its execution day, or on the month's last day when
// the month has no such day (the 31st on 30 November).
func (p PeriodicEntry) AppliesOn(day time.Time) bool {
	day = day.UTC()
	lastDay := time.Date(day.Year(), day.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

	return day.Day() == min(p.ExecutionDay(), lastDay)
}

// AppliedIn reports whether the periodic entry was already applied in the day's month.
func (p PeriodicEntry) AppliedIn(day time.Time) bool {
	if p.LastExecutionDate == nil {
		return false
	}
	last, day := p.LastExecutionDate.UTC(), day.UTC()

	return last.Year() == day.Year() && last.Month() == day.Month()
}

// ShareOf is what the periodic entry provisions on the budget in the month: its yearly amount divided by 12, the
// remainder's cents going one each to the first months, so the twelve add up to the yearly amount; nothing for a
// disabled budget (pyxis's getAmountFor).
func (p PeriodicEntry) ShareOf(budget Budget, month time.Month) int64 {
	if !budget.Enabled {
		return 0
	}
	share := budget.Amount / monthSplit
	if int64(month) <= budget.Amount%monthSplit {
		share++
	}

	return share
}
