package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Boolean("enabled").Default(true)
		table.Timestamps()
	})
}
