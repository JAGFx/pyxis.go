package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAssignmentsListShowsTheBalanceAndTheTarget(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	target := int64(200000)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Vacances", 0, &target
	})
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Amount, entry.AssignmentID = 30000, &assignment.ID
	})

	client.Get("/assignments").AssertOK().AssertViewIs("assignments.index").
		AssertSee("<title>Affectations · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Affectations</h1>`).
		AssertSee(`<i class="fa-solid fa-circle-dollar-to-slot"></i>`).
		AssertSeeInOrder(
			fmt.Sprintf(`<li id="assignment-%d">`, assignment.ID),
			"<span>Vacances</span>",
			`<span class="text-success">300.00 €</span>`,
			`<small class="text-muted font-light">/ 2 000.00 €</small>`,
			`<div class="inline-flex" data-controller="tooltip" data-tooltip-placement-value="top">`,
			`<small class="space-x-1 inline-flex items-center text-muted">`,
			`<i class="fa-solid fa-bank"></i>`,
			`<span class="leading-3.5">Livret A</span>`,
			fmt.Sprintf(`<div id="assignment-%d-account-tooltip" data-tooltip-target="tip" role="tooltip"`, assignment.ID),
			"<small>Compte</small>",
			`<i class="fa-solid fa-bullseye"></i>`,
			`<span class="leading-3.5">15%</span>`,
			fmt.Sprintf(`<div id="assignment-%d-progress-tooltip"`, assignment.ID),
			"<small>Progression vers l&#39;objectif</small>",
		).
		AssertDontSee("Aucune donnée")
}

func TestTheAssignmentsListShowsCompletedOnceTheTargetIsReached(t *testing.T) {
	client := tests.New(t)
	target := int64(200000)
	reached := client.Create(factories.Assignment, func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Atteinte", 200000, &target
	})
	exceeded := client.Create(factories.Assignment, func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Dépassée", 250000, &target
	})

	client.Get("/assignments").AssertOK().
		AssertSeeInOrder(
			fmt.Sprintf(`<li id="assignment-%d">`, reached.ID), `<span class="leading-3.5">Complet</span>`,
			fmt.Sprintf(`<li id="assignment-%d">`, exceeded.ID), `<span class="leading-3.5">Complet</span>`,
		).
		AssertDontSee("%")
}

func TestTheAssignmentsListShowsNoProgressWithoutTarget(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Assignment, func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Sans objectif", 160000, nil
	})

	client.Get("/assignments").AssertOK().
		AssertSee(`<span class="text-success">1 600.00 €</span>`).
		AssertDontSee("%").
		AssertDontSee(" / ").
		AssertDontSee("progress-tooltip")
}

func TestTheAssignmentsAreListedByNameEachWithItsOwnEntries(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := func(name string, amount int64, linked ...int64) {
		created := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
			assignment.Name, assignment.Amount, assignment.Target = name, amount, nil
		})
		for _, amount := range linked {
			client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
				entry.Amount, entry.AssignmentID = amount, &created.ID
			})
		}
	}
	assignment("Voiture", 50000, -20000, -5000)
	assignment("Travaux", 10000, -15000)
	assignment("Épargne de précaution", 160000)
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Amount = 99900 })

	client.Get("/assignments").AssertOK().
		AssertSeeInOrder(
			"Épargne de précaution", `<span class="text-success">1 600.00 €</span>`,
			"Travaux", `<span class="text-secondary">-50.00 €</span>`,
			"Voiture", `<span class="text-success">250.00 €</span>`,
		)
}

func TestTheAssignmentsListSaysWhenThereIsNoAssignment(t *testing.T) {
	client := tests.New(t)

	client.Get("/assignments").AssertOK().AssertSee("Aucune donnée")
}
