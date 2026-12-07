package models_test

import (
	"testing"

	"app/models"
)

func TestTheRelativeProgressIsTheSpendingInPercentOfTheAmount(t *testing.T) {
	for name, c := range map[string]struct {
		progress models.BudgetProgress
		want     float64
	}{
		"Nothing spent":  {models.BudgetProgress{Amount: 50000}, 0},
		"Spent at 40 %":  {models.BudgetProgress{Amount: 50000, Progress: 20000}, 40},
		"Fully spent":    {models.BudgetProgress{Amount: 40000, Progress: 40000}, 100},
		"Overspent":      {models.BudgetProgress{Amount: 20000, Progress: 25000}, 125},
		"A third":        {models.BudgetProgress{Amount: 30000, Progress: 10000}, 100.0 / 3},
		"Without amount": {models.BudgetProgress{Progress: 5000}, 0},
	} {
		if got := c.progress.RelativeProgress(); got != c.want {
			t.Errorf("%s: RelativeProgress() = %v, want %v", name, got, c.want)
		}
	}
}
