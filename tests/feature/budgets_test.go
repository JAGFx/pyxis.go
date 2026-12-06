package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheBudgetsListShowsTheActiveBudgetsByNameWithTheirAmount(t *testing.T) {
	client := tests.New(t)
	for name, amount := range map[string]int64{"Vacances": 120000, "Assurance auto": 45050, "Noël": 30000} {
		client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Amount = name, amount })
	}
	client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Name, budget.Enabled = "Ancien budget", false
	})

	client.Get("/budgets").AssertOK().AssertViewIs("budgets.index").
		AssertSee("<title>Budgets · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Budgets</h1>`).
		AssertSee(`<i class="fa-solid fa-piggy-bank"></i>`).
		AssertSeeInOrder(
			"Assurance auto", `<span class="text-success">450.50 €</span>`,
			"Noël", `<span class="text-success">300.00 €</span>`,
			"Vacances", `<span class="text-success">1 200.00 €</span>`,
		).
		AssertDontSee("Ancien budget").
		AssertDontSee("Aucune donnée")
}

func TestTheBudgetsListSaysWhenThereIsNoBudget(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Budget, func(budget *models.Budget) { budget.Enabled = false })

	client.Get("/budgets").AssertOK().AssertSee("Aucune donnée")
}

func TestTheBudgetsListLinksToTheNewBudgetFormAndToEachBudgetActions(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	readOnly := client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Name, budget.ReadOnly = "Budget initial", true
	})

	client.Get("/budgets").AssertOK().
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action href="http://example.com/budgets/create">`).
		AssertSee(fmt.Sprintf(`data-overlay-trigger-long-press-target-value="budget-%d-actions"`, budget.ID)).
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="budget-%d-actions" data-controller="overlay"`, budget.ID),
			`<h3 class="text-xl text-center p-2">Vacances</h3>`,
			fmt.Sprintf(`href="http://example.com/budgets/%d/edit"`, budget.ID),
			"<small>Editer</small>",
		).
		AssertSee("Budget initial").
		AssertDontSee(fmt.Sprintf("budget-%d-actions", readOnly.ID))
}

func TestABudgetIsCreatedWithANameAndAnAmountInEuros(t *testing.T) {
	client := tests.New(t)

	client.Get("/budgets/create").AssertOK().AssertViewIs("budgets.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Ajouter</p>`).
		AssertSee(`action="http://example.com/budgets"`).
		AssertSee(`<input type="radio" id="enabled_1" name="enabled" value="1" checked`).
		AssertSee(`<input type="radio" id="enabled_0" name="enabled" value="0"` + "\n").
		AssertSee(`<input type="text" id="name" name="name" value="" required`).
		AssertSee(`<input type="number" step="0.01" id="amount" name="amount" value="" required`).
		AssertSee(`text-white/70 text-sm pointer-events-none">€</div>`).
		AssertDontSee(`name="_method"`)

	client.From("/budgets/create").Post("/budgets", url.Values{"enabled": {"1"}, "name": {"Vacances"}, "amount": {"1200.5"}}).
		AssertRedirectToRoute("budgets.index")
	client.From("/budgets/create").Post("/budgets", url.Values{"enabled": {"0"}, "name": {"Noël"}, "amount": {"300"}}).
		AssertRedirectToRoute("budgets.index")

	client.AssertDatabaseHas("budgets", db.Values{"name": "Vacances", "amount": 120050, "enabled": true, "read_only": false})
	client.AssertDatabaseHas("budgets", db.Values{"name": "Noël", "amount": 30000, "enabled": false, "read_only": false})
}

func TestABudgetNeedsANameAndAPositiveAmountOfTwoDecimalsAtMost(t *testing.T) {
	client := tests.New(t)
	for _, tc := range []struct {
		name, amount, field, message string
	}{
		{"", "100", "name", "Cette valeur ne doit pas être vide."},
		{"Vacances", "", "amount", "Cette valeur doit être strictement positive."},
		{"Vacances", "0", "amount", "Cette valeur doit être strictement positive."},
		{"Vacances", "-25.50", "amount", "Cette valeur doit être strictement positive."},
		{"Vacances", "12.345", "amount", "Veuillez saisir un montant valide."},
		{"Vacances", "0.001", "amount", "Veuillez saisir un montant valide."},
	} {
		client.From("/budgets/create").Post("/budgets", url.Values{"enabled": {"1"}, "name": {tc.name}, "amount": {tc.amount}}).
			AssertRedirectBackWithErrors(tc.field).
			AssertSee(tc.message).
			AssertSee(`id="amount" name="amount" value="` + tc.amount + `" required`)
	}

	client.From("/budgets/create").Post("/budgets", url.Values{"enabled": {"1"}, "name": {"Vacances"}, "amount": {"abc"}}).
		AssertRedirectBackWithErrors("amount")

	client.AssertDatabaseCount("budgets", 0)
}

func TestABudgetIsChanged(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Name, budget.Amount = "Vacances", 120000
	})
	edit := fmt.Sprintf("/budgets/%d/edit", budget.ID)

	client.Get(edit).AssertOK().AssertViewIs("budgets.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Vacances</p>`).
		AssertSee(fmt.Sprintf(`action="http://example.com/budgets/%d"`, budget.ID)).
		AssertSee(`<input type="hidden" name="_method" value="PUT">`).
		AssertSee(`<input type="radio" id="enabled_1" name="enabled" value="1" checked`).
		AssertSee(`<input type="text" id="name" name="name" value="Vacances" required`).
		AssertSee(`<input type="number" step="0.01" id="amount" name="amount" value="1200.00" required`)

	update := fmt.Sprintf("/budgets/%d", budget.ID)
	client.From(edit).Post(update, url.Values{"_method": {"PUT"}, "enabled": {"0"}, "name": {"Vacances d'été"}, "amount": {"1500.75"}}).
		AssertRedirectToRoute("budgets.index")
	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID, "name": "Vacances d'été", "amount": 150075, "enabled": false})

	client.Get(edit).AssertOK().
		AssertSee(`<input type="radio" id="enabled_0" name="enabled" value="0" checked`).
		AssertSee(`value="1500.75" required`)
}

func TestAReadOnlyBudgetIsNotChanged(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Name, budget.Amount, budget.ReadOnly = "Budget initial", 0, true
	})

	client.Get(fmt.Sprintf("/budgets/%d/edit", budget.ID)).AssertOK()
	client.Post(fmt.Sprintf("/budgets/%d", budget.ID), url.Values{"_method": {"PUT"}, "enabled": {"1"}, "name": {"Autre"}, "amount": {"10"}}).
		AssertForbidden().
		AssertSee("Un budget en lecture seule ne peut pas être modifié.")

	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID, "name": "Budget initial", "amount": 0})
}

func TestAnUnknownBudgetIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/budgets/999/edit").AssertNotFound().AssertSee("Page introuvable")
	client.Get("/budgets/abc/edit").AssertNotFound()
	client.Post("/budgets/999", url.Values{"_method": {"PUT"}, "enabled": {"1"}, "name": {"Vacances"}, "amount": {"10"}}).AssertNotFound()
	client.AssertDatabaseCount("budgets", 0)
}

func TestAnIDSentWithANewBudgetDoesNotChangeAnother(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })

	client.Post("/budgets", url.Values{"id": {fmt.Sprint(budget.ID)}, "enabled": {"1"}, "name": {"Noël"}, "amount": {"10"}}).
		AssertRedirectToRoute("budgets.index")

	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID, "name": "Vacances"})
	client.AssertDatabaseHas("budgets", db.Values{"name": "Noël", "amount": 1000})
}

func TestABudgetIsDisabledThenEnabledAgain(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Amount = "Vacances", 120000 })
	disabled := fmt.Sprintf("/budgets/%d/disabled", budget.ID)
	htmx := client.WithHeader("HX-Request", "true")

	client.Get("/budgets").AssertOK().
		AssertSee(fmt.Sprintf(`hx-post="http://example.com%s" hx-swap="outerHTML" hx-target="#budget-%d" type="button"`, disabled, budget.ID)).
		AssertSee("<small>Désactiver</small>").
		AssertDontSee("<small>Activer</small>")

	htmx.Post(disabled, nil).AssertOK().
		AssertSee(fmt.Sprintf(`<li id="budget-%d">`, budget.ID)).
		AssertSee(`<span class="line-through text-muted">Vacances</span>`).
		AssertSee(`<span class="text-muted">1 200.00 €</span>`).
		AssertSee(fmt.Sprintf(`hx-delete="http://example.com%s"`, disabled)).
		AssertSee("<small>Activer</small>").
		AssertDontSee("<small>Désactiver</small>").
		AssertDontSee("<html")
	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID, "enabled": false})

	htmx.Delete(disabled).AssertOK().
		AssertSee(`<span>Vacances</span>`).
		AssertSee(`<span class="text-success">1 200.00 €</span>`).
		AssertSee("<small>Désactiver</small>").
		AssertDontSee("<small>Activer</small>").
		AssertDontSee("<html")
	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID, "enabled": true})
}

func TestAReadOnlyBudgetIsNeitherDisabledNorEnabled(t *testing.T) {
	client := tests.New(t)
	active := client.Create(factories.Budget, func(budget *models.Budget) { budget.ReadOnly = true })
	closed := client.Create(factories.Budget, func(budget *models.Budget) { budget.ReadOnly, budget.Enabled = true, false })

	client.Post(fmt.Sprintf("/budgets/%d/disabled", active.ID), nil).
		AssertForbidden().AssertSee("Seul un budget actif, hors lecture seule, peut être désactivé.")
	client.Delete(fmt.Sprintf("/budgets/%d/disabled", closed.ID)).
		AssertForbidden().AssertSee("Seul un budget désactivé, hors lecture seule, peut être activé.")

	client.AssertDatabaseHas("budgets", db.Values{"id": active.ID, "enabled": true})
	client.AssertDatabaseHas("budgets", db.Values{"id": closed.ID, "enabled": false})
}

func TestADisabledBudgetCannotBeDisabledNorAnActiveOneEnabled(t *testing.T) {
	client := tests.New(t)
	active := client.Create(factories.Budget)
	closed := client.Create(factories.Budget, func(budget *models.Budget) { budget.Enabled = false })

	client.Delete(fmt.Sprintf("/budgets/%d/disabled", active.ID)).
		AssertForbidden().AssertSee("Seul un budget désactivé, hors lecture seule, peut être activé.")
	client.Post(fmt.Sprintf("/budgets/%d/disabled", closed.ID), nil).
		AssertForbidden().AssertSee("Seul un budget actif, hors lecture seule, peut être désactivé.")

	client.AssertDatabaseHas("budgets", db.Values{"id": active.ID, "enabled": true})
	client.AssertDatabaseHas("budgets", db.Values{"id": closed.ID, "enabled": false})
}

func TestABudgetDisabledWithoutHtmxGoesBackToTheList(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget)

	client.Post(fmt.Sprintf("/budgets/%d/disabled", budget.ID), nil).
		AssertRedirectToRoute("budgets.index").
		AssertViewIs("budgets.index")
	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID, "enabled": false})
}

func TestAnUnknownBudgetIsNeitherDisabledNorEnabled(t *testing.T) {
	client := tests.New(t)

	client.Post("/budgets/999/disabled", nil).AssertNotFound()
	client.Delete("/budgets/999/disabled").AssertNotFound()
	client.Post("/budgets/abc/disabled", nil).AssertNotFound()
}
