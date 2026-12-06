package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBudgetsTable(ctx context.Context) error {
	return schema.Create(ctx, "budgets", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("amount")
		table.Boolean("enabled").Default(true)
		table.Boolean("read_only").Default(false)
		table.Timestamps()
	})
}
