package models_test

import (
	"testing"
	"time"

	"app/models"
)

func TestAPeriodicEntryWithBudgetsOrWithoutAmountIsAProvision(t *testing.T) {
	amount := int64(4200)
	for name, c := range map[string]struct {
		periodic models.PeriodicEntry
		want     bool
	}{
		"An amount, no budget":   {models.PeriodicEntry{Amount: &amount}, false},
		"Budgets, no amount":     {models.PeriodicEntry{Budgets: []models.Budget{{Enabled: true}}}, true},
		"Neither":                {models.PeriodicEntry{}, true},
		"An amount and budgets":  {models.PeriodicEntry{Amount: &amount, Budgets: []models.Budget{{Enabled: true}}}, true},
		"Disabled budgets count": {models.PeriodicEntry{Budgets: []models.Budget{{Enabled: false}}}, true},
	} {
		if got := c.periodic.IsForecast(); got != c.want {
			t.Errorf("%s: IsForecast() = %v, want %v", name, got, c.want)
		}
	}
}

func TestThePeriodicEntryTotalIsItsAmountOrItsActiveBudgetsMonthlyShares(t *testing.T) {
	amount := int64(250000)
	budgets := func(disabled bool) []models.Budget {
		return []models.Budget{
			{Amount: 10000, Enabled: true},
			{Amount: 20000, Enabled: true},
			{Amount: 30000, Enabled: !disabled},
		}
	}
	for name, c := range map[string]struct {
		periodic models.PeriodicEntry
		want     int64
		active   int
	}{
		"A « Balance », its amount": {models.PeriodicEntry{Amount: &amount}, 250000, 0},
		// 833 + 1666 + 2500: the base monthly shares, the remainders left out.
		"Active budgets":                {models.PeriodicEntry{Budgets: budgets(false)}, 4999, 3},
		"A disabled budget left out":    {models.PeriodicEntry{Budgets: budgets(true)}, 2499, 2},
		"A budget below a cent a month": {models.PeriodicEntry{Budgets: []models.Budget{{Amount: 11, Enabled: true}, {Amount: -1200, Enabled: true}}}, 0, 2},
	} {
		if got := c.periodic.TotalAmount(); got != c.want {
			t.Errorf("%s: TotalAmount() = %d, want %d", name, got, c.want)
		}
		if got := len(c.periodic.ActiveBudgets()); got != c.active {
			t.Errorf("%s: %d active budgets, want %d", name, got, c.active)
		}
	}
}

func TestThePeriodicEntryAppliesOnTheDayOfItsDate(t *testing.T) {
	periodic := models.PeriodicEntry{ExecutionDate: time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)}

	if got := periodic.ExecutionDay(); got != 15 {
		t.Errorf("ExecutionDay() = %d, want 15", got)
	}
}
