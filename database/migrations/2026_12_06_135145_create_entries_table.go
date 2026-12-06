package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained()
		table.ForeignID("budget_id").Nullable().Constrained()
		table.ForeignID("assignment_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.Integer("amount")
		table.JSON("flags")
		table.Timestamps()
	})
}
