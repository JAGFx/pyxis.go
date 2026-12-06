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

	Account       *Account `json:"account,omitzero" model:"belongs_to"`
	Entries       []Entry  `json:"entries,omitzero" model:"has_many"`
	EntriesAmount *int64   `json:"entries_amount,omitzero" model:"sum=entries.amount"`
	HasEntries    *bool    `json:"has_entries,omitzero" model:"exists=entries"`
}

// Balance is the money of the assignment: its starting amount plus its linked entries, read with
// WithSum("entries", "amount"); without it, the starting amount alone.
func (a Assignment) Balance() int64 {
	if a.EntriesAmount == nil {
		return a.Amount
	}

	return a.Amount + *a.EntriesAmount
}

// TargetProgress is how far the balance has gone towards the target, in percent: nil without a target, or with one of
// 0 or less, as pyxis.
func (a Assignment) TargetProgress() *float64 {
	if a.Target == nil || *a.Target <= 0 {
		return nil
	}
	progress := float64(a.Balance()) * 100 / float64(*a.Target)

	return &progress
}

// TargetCompleted reports whether the balance has reached the target: pyxis's threshold, the one at which a periodic
// entry stops feeding the assignment.
func (a Assignment) TargetCompleted() bool {
	progress := a.TargetProgress()

	return progress != nil && *progress >= 100
}
