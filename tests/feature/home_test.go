package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageShowsTheStatistics(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertViewIs("home").
		AssertSee(`<html lang="fr">`).
		AssertSee("<title>Statistiques · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Statistiques</h1>`).
		AssertSee(`<i class="fa-solid fa-chart-line"></i>`)
}

func TestEveryPageHasPyxisMenuAndNavigation(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().
		AssertSee(`href="/img/favicon/favicon.ico"`).
		AssertSee(`<meta name="csrf-token" content="`).
		AssertSee(`data-overlay-trigger-click-target-param="overlay"`).
		AssertSee(`<div id="overlay" data-controller="overlay"`).
		AssertSee("- Fluidifiez l'inerte, dynamisez l'acquis -").
		AssertSeeInOrder(`<small>Statistiques</small>`, `/entries"`, `<small>Entrées</small>`, `/budgets"`, `<small>Budgets</small>`, `/accounts"`, `<small>Comptes</small>`, `/periodic-entries"`, `<small>Entrées périodiques</small>`, `/assignments"`, `<small>Affectations</small>`)
}
