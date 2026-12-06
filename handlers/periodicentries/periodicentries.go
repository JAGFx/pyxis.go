package periodicentries

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	PeriodicEntries []models.PeriodicEntry
}

// Index lists the active periodic entries by name, as pyxis.
func Index(r *web.Request) *web.Response {
	enabled := true
	periodicEntries, err := cqs.Ask(r, actions.FindPeriodicEntries{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("periodic-entries.index", index{PeriodicEntries: periodicEntries})
}
