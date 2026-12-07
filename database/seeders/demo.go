package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// demo writes pyxis's dev fixtures (fixtures/dev), their random values fixed so each load gives the same data: two
// accounts, budgets in each state with last year's histories, the hidden initial entries, this year's spending and
// provisions, two periodic entries due on the day of the load.
func demo(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	lastYear := now.Year() - 1
	// pyxis spread these between a year and a half and a year ago, which may fall two years back: last year's middle.
	inLastYear := time.Date(lastYear, time.June, 15, 10, 0, 0, 0, time.UTC)

	livretA, err := account(ctx, "Livret A")
	if err != nil {
		return err
	}
	ldds, err := account(ctx, "LDDS")
	if err != nil {
		return err
	}
	if err := model.Create(ctx, &models.Assignment{AccountID: ldds.ID, Name: "Epargne de précaution", Amount: 160000}); err != nil {
		return err
	}

	disabled, err := budget(ctx, "Budget disabled", 45000, func(budget *models.Budget) { budget.Enabled = false })
	if err != nil {
		return err
	}
	over, err := budget(ctx, "Budget Over", 20000)
	if err != nil {
		return err
	}
	full, err := budget(ctx, "Budget full", 20000)
	if err != nil {
		return err
	}
	empty, err := budget(ctx, "Budget empty", 75000)
	if err != nil {
		return err
	}
	currentYear, err := budget(ctx, "Budget current year", 100000)
	if err != nil {
		return err
	}
	initial, err := budget(ctx, "Budget initial value", 0, func(budget *models.Budget) { budget.ReadOnly = true })
	if err != nil {
		return err
	}

	overSpent, fullSpent := int64(50000), int64(20000)
	for _, history := range []models.HistoryBudget{
		{BudgetID: &over.ID, Date: firstDayOf(lastYear), RelativeProgress: 250, Amount: 20000, Spent: &overSpent},
		{BudgetID: &full.ID, Date: firstDayOf(lastYear), RelativeProgress: 100, Amount: 20000, Spent: &fullSpent},
		{BudgetID: &empty.ID, Date: firstDayOf(lastYear), RelativeProgress: 0, Amount: 20000},
		{BudgetID: &currentYear.ID, Date: firstDayOf(lastYear - 1), RelativeProgress: 0, Amount: 20000},
	} {
		if err := model.Create(ctx, &history); err != nil {
			return err
		}
	}

	hidden := models.EntryFlags{models.FlagHidden}
	entries := []models.Entry{
		{AccountID: livretA.ID, Name: "Initial entry spent", Amount: 500000, Flags: db.JSON[models.EntryFlags]{V: hidden}, CreatedAt: now.Add(-time.Hour)},
		{AccountID: livretA.ID, BudgetID: &initial.ID, Name: "Initial entry budget", Amount: 200000, Flags: db.JSON[models.EntryFlags]{V: hidden}, CreatedAt: now.Add(-time.Hour)},
		{AccountID: ldds.ID, Name: "Initial entry LDDS", Amount: 260000, Flags: db.JSON[models.EntryFlags]{V: hidden}, CreatedAt: now.Add(-time.Hour)},
		{AccountID: livretA.ID, BudgetID: &over.ID, Name: "Entry budget over", Amount: -50000, CreatedAt: inLastYear},
		{AccountID: livretA.ID, BudgetID: &full.ID, Name: "Entry budget full", Amount: -20000, CreatedAt: inLastYear},
		{AccountID: livretA.ID, BudgetID: &full.ID, Name: "Entry budget full forecast", Amount: 20000, CreatedAt: inLastYear},
	}
	// pyxis's seven spending entries and seven provisions of the last hour, of -150.00 € to 150.00 € each.
	spent := []int64{-4210, 8750, -12000, 2500, -650, 13400, -9990}
	forecast := []int64{-3500, 6000, -1450, 11000, -7800, 2250, -500}
	for i := range spent {
		at := now.Add(-time.Duration(50-i*5) * time.Minute)
		entries = append(entries,
			models.Entry{AccountID: livretA.ID, Name: fmt.Sprintf("Entry current year %d", i+1), Amount: spent[i], CreatedAt: at},
			models.Entry{AccountID: livretA.ID, BudgetID: &currentYear.ID, Name: fmt.Sprintf("Entry current year forecast %d", i+1), Amount: forecast[i], CreatedAt: at},
		)
	}
	for _, entry := range entries {
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}

	amount := int64(125356)
	if err := model.Create(ctx, &models.PeriodicEntry{AccountID: livretA.ID, Name: "Periodic dépence", Amount: &amount, ExecutionDate: now, Enabled: true}); err != nil {
		return err
	}
	provision := models.PeriodicEntry{AccountID: livretA.ID, Name: "Periodic provision", ExecutionDate: now, Enabled: true}
	if err := model.Create(ctx, &provision); err != nil {
		return err
	}

	return model.Attach(ctx, &provision, "budgets", disabled.ID, full.ID)
}

func account(ctx context.Context, name string) (models.Account, error) {
	account := models.Account{Name: name, Enabled: true}
	err := model.Create(ctx, &account)

	return account, err
}

func budget(ctx context.Context, name string, cents int64, change ...func(*models.Budget)) (models.Budget, error) {
	budget := models.Budget{Name: name, Amount: cents, Enabled: true}
	for _, adjust := range change {
		adjust(&budget)
	}
	err := model.Create(ctx, &budget)

	return budget, err
}

func firstDayOf(year int) date.Date {
	return date.Date{Year: year, Month: time.January, Day: 1}
}
