package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPeriodicEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "periodic_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained()
		table.ForeignID("assignment_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.Integer("amount").Nullable()
		table.Timestamp("execution_date")
		table.Timestamp("last_execution_date").Nullable()
		table.Boolean("enabled").Default(true)
		table.Boolean("disable_when_target_reached").Default(false)
		table.Timestamps()
	})
}
