package models

import "time"

// Assignment sets part of an account's spending money aside for a project, with an optional target, in cents.
type Assignment struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"account_id"`
	Name      string    `json:"name"`
	Amount    int64     `json:"amount"`
	Target    *int64    `json:"target"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Account *Account `json:"account,omitzero" model:"belongs_to"`
	Entries []Entry  `json:"entries,omitzero" model:"has_many"`
}
