package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// Entry is a signed movement on an account, in cents: a provision with a budget, a spending without.
// Its created_at is its business date.
type Entry struct {
	ID           int64               `json:"id"`
	AccountID    int64               `json:"account_id"`
	BudgetID     *int64              `json:"budget_id"`
	AssignmentID *int64              `json:"assignment_id"`
	Name         string              `json:"name"`
	Amount       int64               `json:"amount"`
	Flags        db.JSON[EntryFlags] `json:"flags"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`

	Account    *Account    `json:"account,omitzero" model:"belongs_to"`
	Budget     *Budget     `json:"budget,omitzero" model:"belongs_to"`
	Assignment *Assignment `json:"assignment,omitzero" model:"belongs_to"`
}

// IsForecast reports whether the entry is a provision: one with a budget.
func (e Entry) IsForecast() bool {
	return e.BudgetID != nil
}

// CanManage reports whether the user may change or remove the entry: not when the application made it, which a flag
// marks (pyxis's EntryVoter, every flag being non-editable).
func (e Entry) CanManage() bool {
	return len(e.Flags.V) == 0
}

// EntryFlag marks an entry made by the application.
type EntryFlag string

const (
	FlagBalance       EntryFlag = "balance"
	FlagTransfer      EntryFlag = "transfert"
	FlagPeriodicEntry EntryFlag = "periodic_entry"
	FlagHidden        EntryFlag = "hidden"
)

// Label names the flag on the entry's badge and in the search.
func (f EntryFlag) Label() string {
	return entryFlagLabels[f]
}

var entryFlagLabels = map[EntryFlag]string{
	FlagBalance:       "Équilibrage",
	FlagTransfer:      "Transfert",
	FlagPeriodicEntry: "Entrée périodique",
	FlagHidden:        "Caché",
}

// Flags are the flags the application sets, in pyxis's order.
var Flags = []EntryFlag{FlagBalance, FlagTransfer, FlagPeriodicEntry, FlagHidden}

// EntryType tells a provision, an entry with a budget, from a spending, one without (pyxis's EntryTypeEnum).
type EntryType string

const (
	TypeForecast EntryType = "forecast"
	TypeSpent    EntryType = "spent"
)

// EntryFlags are an entry's flags, stored as a JSON array.
type EntryFlags []EntryFlag

// MarshalJSON writes no flag as [], not null: pyxis finds the entries without flag with JSON_LENGTH(flags) = 0,
// and MySQL counts a JSON null as one value.
func (f EntryFlags) MarshalJSON() ([]byte, error) {
	if f == nil {
		return []byte("[]"), nil
	}

	return json.Marshal([]EntryFlag(f))
}
