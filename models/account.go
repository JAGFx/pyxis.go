package models

import "time"

// Account is a savings account; it holds the entries and the assignments.
type Account struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Entries     []Entry      `json:"entries,omitzero" model:"has_many"`
	Assignments []Assignment `json:"assignments,omitzero" model:"has_many"`
}
