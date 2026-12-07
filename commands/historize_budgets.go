package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/actions"
	"app/cqs"
)

// HistorizeBudgets records last year of each budget spent on (pyxis's bugr:create_annually_history_budget); rerun by
// hand, it adds only the budgets still missing.
type HistorizeBudgets struct{}

func (*HistorizeBudgets) Name() string { return "budgets:historize" }
func (*HistorizeBudgets) Description() string {
	return "Record last year's spending of each budget against its amount"
}

func (*HistorizeBudgets) Run(ctx context.Context, c *console.Console) error {
	year := date.Now(ctx).UTC().Year() - 1
	c.Infof("Historizing the budgets of %d.", year)
	if err := cqs.Dispatch(ctx, actions.GenerateHistoryBudgetsForYear{Year: year}); err != nil {
		return err
	}
	c.Success("The job has been executed successfully.")

	return nil
}
