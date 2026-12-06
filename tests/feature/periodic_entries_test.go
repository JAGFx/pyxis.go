package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePeriodicEntriesListShowsTheActiveOnesByNameWithTheirTotalTypeAccountAndDay(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	vacances := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Name = "Vacances" })
	budget := func(name string, cents int64, enabled bool) models.Budget {
		return client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Amount, budget.Enabled = name, cents, enabled })
	}
	courses, impots, ancien := budget("Courses", 120000, true), budget("Impôts", 60100, true), budget("Ancien", 30000, false)
	saving := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		amount := int64(7500)
		periodic.Name, periodic.Amount, periodic.AssignmentID = "Épargne vacances", &amount, &vacances.ID
		periodic.ExecutionDate = time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC)
	})
	split := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		periodic.Name, periodic.Amount = "Charges", nil
		periodic.ExecutionDate = time.Date(2026, time.March, 28, 0, 0, 0, 0, time.UTC)
	})
	for _, budget := range []models.Budget{courses, impots, ancien} {
		if err := model.Attach(client.Context(), &split, "budgets", budget.ID); err != nil {
			t.Fatal(err)
		}
	}
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name, periodic.Enabled = "Ancienne", false })

	client.Get("/periodic-entries").AssertOK().AssertViewIs("periodic-entries.index").
		AssertSee("<title>Entrées périodiques · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Entrées périodiques</h1>`).
		AssertSee(`<i class="fa-solid fa-file-invoice fa-regular fa-clock"></i>`).
		AssertSeeInOrder(
			fmt.Sprintf(`<li id="periodic-entry-%d">`, split.ID),
			"<span>Charges</span>",
			// 100.00 + 50.08: the active budgets' base monthly shares.
			`<span class="text-success">150.08 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-secondary">`, `<i class="fa-solid fa-shield-halved"></i>`, `<span class="leading-3.5">Provision</span>`, "<small>Type</small>",
			`<i class="fa-solid fa-bank"></i>`, `<span class="leading-3.5">Livret A</span>`, "<small>Compte</small>",
			`<i class="fa-solid fa-calendar-day"></i>`, `<span class="leading-3.5">Jour 28</span>`, "<small>Date d&#39;exécution</small>",
			`<i class="fa-solid fa-coins"></i>`, `<span class="leading-3.5">2</span>`, "<small>Nombre de budget(s) actif</small>",
			fmt.Sprintf(`<li id="periodic-entry-%d">`, saving.ID),
			"<span>Épargne vacances</span>",
			`<span class="text-success">75.00 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-primary">`, `<i class="fa-solid fa-leaf"></i>`, `<span class="leading-3.5">Balance</span>`, "<small>Type</small>",
			`<span class="leading-3.5">Livret A</span>`,
			`<span class="leading-3.5">Jour 5</span>`,
			`<i class="fa-solid fa-circle-dollar-to-slot"></i>`, `<span class="leading-3.5">Vacances</span>`, "<small>Affectation</small>",
		).
		AssertDontSee("Ancienne").
		AssertDontSee("Aucune donnée")
}

func TestThePeriodicEntriesListShowsNoAssignmentNorBudgetCountForASavingWithout(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name = "Épargne" })

	client.Get("/periodic-entries").AssertOK().
		AssertSee("<span>Épargne</span>").
		AssertDontSee("<small>Affectation</small>").
		AssertDontSee("<small>Nombre de budget(s) actif</small>")
}

func TestThePeriodicEntriesListSaysWhenThereIsNone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Enabled = false })

	client.Get("/periodic-entries").AssertOK().AssertSee("Aucune donnée")
}
