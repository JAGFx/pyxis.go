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
