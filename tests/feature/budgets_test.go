package feature_test

import (
	"testing"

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
