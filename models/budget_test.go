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

func TestABudgetsYearIsOverOnceItsSpendingPassesItsAmount(t *testing.T) {
	for name, c := range map[string]struct {
		progress models.BudgetBalanceProgress
		balance  int64
		over     bool
		fill     float64
	}{
		"In progress":                    {models.BudgetBalanceProgress{Amount: 80000, Spent: 35000, RelativeProgress: 43.75}, 45000, false, 43.75},
		"Fully spent":                    {models.BudgetBalanceProgress{Amount: 40000, Spent: 40000, RelativeProgress: 100}, 0, false, 100},
		"Overspent":                      {models.BudgetBalanceProgress{Amount: 20000, Spent: 25000, RelativeProgress: 125}, -5000, true, 100},
		"A budget of 0 spent on":         {models.BudgetBalanceProgress{Spent: 5000}, -5000, true, 100},
		"A budget of 0 without spending": {models.BudgetBalanceProgress{}, 0, false, 0},
	} {
		if got := c.progress.Balance(); got != c.balance {
			t.Errorf("%s: Balance() = %d, want %d", name, got, c.balance)
		}
		if got := c.progress.Over(); got != c.over {
			t.Errorf("%s: Over() = %v, want %v", name, got, c.over)
		}
		if got := c.progress.Fill(); got != c.fill {
			t.Errorf("%s: Fill() = %v, want %v", name, got, c.fill)
		}
	}
}
