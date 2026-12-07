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

func TestTheMonthsSharesAddUpToTheBudgetsYearlyAmount(t *testing.T) {
	var periodic models.PeriodicEntry
	for name, c := range map[string]struct {
		budget models.Budget
		want   [12]int64
	}{
		"Without remainder":           {models.Budget{Amount: 120000, Enabled: true}, [12]int64{10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000}},
		"The remainder, first months": {models.Budget{Amount: 1205, Enabled: true}, [12]int64{101, 101, 101, 101, 101, 100, 100, 100, 100, 100, 100, 100}},
		"Below a cent a month":        {models.Budget{Amount: 11, Enabled: true}, [12]int64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0}},
		"A disabled budget":           {models.Budget{Amount: 120000, Enabled: false}, [12]int64{}},
	} {
		var got [12]int64
		var total int64
		for month := time.January; month <= time.December; month++ {
			got[month-1] = periodic.ShareOf(c.budget, month)
			total += got[month-1]
		}
		if got != c.want {
			t.Errorf("%s: shares = %v, want %v", name, got, c.want)
		}
		if c.budget.Enabled && total != c.budget.Amount {
			t.Errorf("%s: the shares add up to %d, want %d", name, total, c.budget.Amount)
		}
	}
}

func TestThePeriodicEntryAppliesOnItsDayOrOnTheMonthsLastDay(t *testing.T) {
	day := func(year int, month time.Month, d int) time.Time {
		return time.Date(year, month, d, 14, 0, 0, 0, time.UTC)
	}
	on := func(d int) models.PeriodicEntry {
		return models.PeriodicEntry{ExecutionDate: time.Date(2025, time.January, d, 0, 0, 0, 0, time.UTC)}
	}
	for name, c := range map[string]struct {
		periodic models.PeriodicEntry
		day      time.Time
		want     bool
	}{
		"Its day":                         {on(15), day(2025, time.October, 15), true},
		"Another day":                     {on(15), day(2025, time.October, 14), false},
		"The 31st on the 31st":            {on(31), day(2025, time.October, 31), true},
		"The 31st on 30 November":         {on(31), day(2025, time.November, 30), true},
		"The 31st not on 29 November":     {on(31), day(2025, time.November, 29), false},
		"The 31st not on 30 December":     {on(31), day(2025, time.December, 30), false},
		"The 31st on 28 February":         {on(31), day(2025, time.February, 28), true},
		"The 29th on 29 February":         {on(29), day(2024, time.February, 29), true},
		"The 29th not on 28 February '24": {on(29), day(2024, time.February, 28), false},
		"The 30th on 28 February '25":     {on(30), day(2025, time.February, 28), true},
	} {
		if got := c.periodic.AppliesOn(c.day); got != c.want {
			t.Errorf("%s: AppliesOn(%s) = %v, want %v", name, c.day.Format(time.DateOnly), got, c.want)
		}
	}
}

func TestThePeriodicEntryIsAppliedOnceAMonth(t *testing.T) {
	last := time.Date(2025, time.October, 5, 14, 0, 0, 0, time.UTC)
	applied := models.PeriodicEntry{LastExecutionDate: &last}
	for name, c := range map[string]struct {
		periodic models.PeriodicEntry
		day      time.Time
		want     bool
	}{
		"Never applied":            {models.PeriodicEntry{}, last, false},
		"Applied that month":       {applied, time.Date(2025, time.October, 31, 0, 0, 0, 0, time.UTC), true},
		"Applied the month before": {applied, time.Date(2025, time.November, 5, 0, 0, 0, 0, time.UTC), false},
		"Applied a year before":    {applied, time.Date(2026, time.October, 5, 0, 0, 0, 0, time.UTC), false},
	} {
		if got := c.periodic.AppliedIn(c.day); got != c.want {
			t.Errorf("%s: AppliedIn(%s) = %v, want %v", name, c.day.Format(time.DateOnly), got, c.want)
		}
	}
}
