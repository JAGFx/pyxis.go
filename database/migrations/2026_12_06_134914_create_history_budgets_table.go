package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHistoryBudgetsTable(ctx context.Context) error {
	return schema.Create(ctx, "history_budgets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("budget_id").Nullable().Constrained()
		table.Date("date")
		table.Double("relative_progress")
		table.Integer("amount")
		table.Integer("spent").Nullable()
	})
}
