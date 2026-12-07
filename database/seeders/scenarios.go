package seeders

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// scenarios writes pyxis's scenarios to check by hand (fixtures/dev/Scenario.yaml), on the demo's accounts: budgets to
// balance on two accounts, carrying nothing overall, or with entries of the same second; an assignment spent on; an
// envelope a periodic entry fills up to its target; a periodic entry its negative assignment makes fail.
func scenarios(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "demo"); err != nil {
		return err
	}
	now := date.Now(ctx).UTC()
	livretA, err := model.Query[models.Account]().WhereEq("name", "Livret A").First(ctx)
	if err != nil {
		return err
	}
	ldds, err := model.Query[models.Account]().WhereEq("name", "LDDS").First(ctx)
	if err != nil {
		return err
	}
	precaution, err := model.Query[models.Assignment]().WhereEq("name", "Epargne de précaution").First(ctx)
	if err != nil {
		return err
	}

	// Carried on both accounts: each account is balanced on its own.
	multiAccount, err := budget(ctx, "Scénario - Cash-flow multi-comptes", 60000)
	if err != nil {
		return err
	}
	// Opposite carry-overs: nothing overall, though each account still has to be balanced.
	opposite, err := budget(ctx, "Scénario - Cash-flows opposés", 60000)
	if err != nil {
		return err
	}
	// Entries of the same second: 300.00 € carried, not 100.00 €.
	sameSecond, err := budget(ctx, "Scénario - Entrées à la même seconde", 60000)
	if err != nil {
		return err
	}
	negative := models.Assignment{AccountID: ldds.ID, Name: "Scénario - Assignment négatif", Amount: -100000}
	if err := model.Create(ctx, &negative); err != nil {
		return err
	}
	// Filled over time towards its target: 300.00 € of 2 000.00 € (15 %).
	target := int64(200000)
	envelope := models.Assignment{AccountID: livretA.ID, Name: "Scénario - Enveloppe vacances", Target: &target}
	if err := model.Create(ctx, &envelope); err != nil {
		return err
	}

	aYearAgo := now.AddDate(-1, 0, 0)
	entries := []models.Entry{
		{AccountID: livretA.ID, BudgetID: &multiAccount.ID, Name: "Scénario - multi-comptes Livret A", Amount: 30000, CreatedAt: aYearAgo},
		{AccountID: ldds.ID, BudgetID: &multiAccount.ID, Name: "Scénario - multi-comptes LDDS", Amount: -10000, CreatedAt: aYearAgo},
		{AccountID: livretA.ID, BudgetID: &opposite.ID, Name: "Scénario - opposés Livret A", Amount: 5000, CreatedAt: aYearAgo},
		{AccountID: ldds.ID, BudgetID: &opposite.ID, Name: "Scénario - opposés LDDS", Amount: -5000, CreatedAt: aYearAgo},
		// The balance of « Epargne de précaution »: 1 600.00 € - 100.00 € = 1 500.00 €, back when this entry is removed.
		{AccountID: ldds.ID, AssignmentID: &precaution.ID, Name: "Scénario - Dépense sur épargne de précaution", Amount: -10000, CreatedAt: now.AddDate(0, 0, -2)},
		{AccountID: livretA.ID, AssignmentID: &envelope.ID, Name: "Scénario - Versement enveloppe vacances", Amount: 30000, CreatedAt: now.AddDate(0, 0, -1)},
	}
	for i := range 3 {
		entries = append(entries, models.Entry{
			AccountID: livretA.ID, BudgetID: &sameSecond.ID, Name: fmt.Sprintf("Scénario - même seconde %d", i+1), Amount: 10000,
			CreatedAt: time.Date(now.Year()-1, time.January, 1, 14, 0, 0, 0, time.UTC),
		})
	}
	for _, entry := range entries {
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}

	// Fails on periodic-entries:apply, its assignment refusing the entry, without stopping the other periodic entries.
	failing := int64(10000)
	if err := model.Create(ctx, &models.PeriodicEntry{
		AccountID: ldds.ID, AssignmentID: &negative.ID, Name: "Scénario - Écriture périodique en échec", Amount: &failing,
		ExecutionDate: now, Enabled: true,
	}); err != nil {
		return err
	}
	// Takes the envelope from 300.00 € to its 2 000.00 € target, then periodic-entries:apply disables it.
	monthly := int64(170000)

	return model.Create(ctx, &models.PeriodicEntry{
		AccountID: livretA.ID, AssignmentID: &envelope.ID, Name: "Scénario - Épargne mensuelle vacances", Amount: &monthly,
		ExecutionDate: now, Enabled: true, DisableWhenTargetReached: true,
	})
}
