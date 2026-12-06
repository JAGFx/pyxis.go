package models_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestOnlyAnEntryWithoutFlagCanBeManaged(t *testing.T) {
	for name, test := range map[string]struct {
		flags models.EntryFlags
		want  bool
	}{
		"no flag":              {nil, true},
		"an empty list":        {models.EntryFlags{}, true},
		"balance":              {models.EntryFlags{models.FlagBalance}, false},
		"transfer":             {models.EntryFlags{models.FlagTransfer}, false},
		"periodic entry":       {models.EntryFlags{models.FlagPeriodicEntry}, false},
		"hidden":               {models.EntryFlags{models.FlagHidden}, false},
		"balance and transfer": {models.EntryFlags{models.FlagBalance, models.FlagTransfer}, false},
		"every flag":           {models.EntryFlags{models.FlagBalance, models.FlagTransfer, models.FlagPeriodicEntry, models.FlagHidden}, false},
	} {
		entry := models.Entry{Flags: db.NewJSON(test.flags)}
		if got := entry.CanManage(); got != test.want {
			t.Errorf("%s: CanManage() = %v, want %v", name, got, test.want)
		}
	}
}
