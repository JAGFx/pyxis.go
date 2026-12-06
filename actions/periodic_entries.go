package actions

import (
	"context"

	"go.laravel.com/model"

	"app/cqs"
	"app/models"
)

// FindPeriodicEntries lists the periodic entries by name, each with its account, its assignment and its budgets: the
// enabled or the disabled ones when Enabled is given, all of them otherwise.
type FindPeriodicEntries struct {
	cqs.Returns[[]models.PeriodicEntry]

	Enabled *bool
}

func findPeriodicEntries(ctx context.Context, query FindPeriodicEntries) ([]models.PeriodicEntry, error) {
	periodicEntries := model.Query[models.PeriodicEntry]().With("account").With("assignment").With("budgets").OrderBy("name")
	if query.Enabled != nil {
		periodicEntries = periodicEntries.WhereEq("enabled", *query.Enabled)
	}

	return periodicEntries.Get(ctx)
}
