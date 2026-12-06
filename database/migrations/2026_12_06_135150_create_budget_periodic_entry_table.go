package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBudgetPeriodicEntryTable(ctx context.Context) error {
	return schema.Create(ctx, "budget_periodic_entry", func(table *schema.Blueprint) {
		table.ForeignID("periodic_entry_id").Constrained().CascadeOnDelete()
		table.ForeignID("budget_id").Constrained().CascadeOnDelete()
		table.Primary("periodic_entry_id", "budget_id")
	})
}
