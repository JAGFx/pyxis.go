package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("amount")
		table.Integer("target").Nullable()
		table.Timestamps()
	})
}
