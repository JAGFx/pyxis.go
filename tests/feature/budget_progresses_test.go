package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// in2026 is a day of 2026, the year the home page's tests are in.
var in2026 = time.Date(2026, time.March, 1, 9, 0, 0, 0, time.UTC)

// inJune2026 puts the clock in 2026, so this year is 2026.
func inJune2026(client *laraveltest.Client) {
	client.TravelTo(time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC))
}

// recorded makes the budget's history of the year.
func recorded(client *laraveltest.Client, budget models.Budget, year int, amount, spent int64, progress float64) {
	client.Create(factories.HistoryBudget.For("budget", budget), func(history *models.HistoryBudget) {
		history.Date, history.Amount, history.Spent, history.RelativeProgress = date.Date{Year: year, Month: time.January, Day: 1}, amount, &spent, progress
	})
}

// progressOf is what the page shows of a budget's year, in order: its name, amount, spending and balance, its ring's
// fill, color and label. html/template writes the balance's forced « + » as &#43;.
func progressOf(name, amount, spent, balance string, over bool, fill, label string) []string {
	balance = strings.Replace(balance, "+", "&#43;", 1)
	color, ring := "success", "primary"
	if over {
		color, ring = "secondary", "secondary"
	}

	return []string{
		"<div>" + name + "</div>",
		`<small class="text-muted">Montant</small>`, "<small>" + amount + "</small>",
		`<small class="text-muted">Dépenses</small>`, "<small>" + spent + "</small>",
		`<small class="text-muted">Balance</small>`, `<span class="text-` + color + `">`, "<small>" + balance + "</small>",
		`aria-valuenow="` + fill + `"`, "--c: var(--color-" + ring + ");", `<small class="relative text-white">` + label + "</small>",
	}
}

func concat(parts ...[]string) []string {
	var all []string
	for _, part := range parts {
		all = append(all, part...)
	}

	return all
}

func TestTheHomePageShowsNoDataWithoutSpendingNorHistory(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	budgetOf(client, "Sans dépense", 50000)

	client.Get("/").AssertOK().
		AssertSee(`<option value="2026" class="text-gray-900 bg-white" selected>2026</option>`).
		AssertDontSee(`<option value="2025"`).
		AssertSee(`<ul id="budget-balance-progresses"`).
		AssertSee("<div>Aucune donnée</div>").
		AssertDontSee("Sans dépense")
}

func TestThisYearShowsEachBudgetSpentOnWithItsProgress(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	account := client.Create(factories.Account)
	// Created first, listed first: by budget id, not by name.
	current := budgetOf(client, "Courant", 80000)
	spendingOn(client, current, account, -20000, in2026)
	spendingOn(client, current, account, -15000, in2026)
	spendingOn(client, current, account, -5000, in2025)
	overspent := budgetOf(client, "Dépassé", 20000, func(budget *models.Budget) { budget.Enabled = false })
	spendingOn(client, overspent, account, -25000, in2026)
	half := budgetOf(client, "Arrondi", 20000)
	spendingOn(client, half, account, -11300, in2026)

	client.Get("/").AssertOK().AssertSeeInOrder(concat(
		progressOf("Courant", "800.00 €", "350.00 €", "+450.00 €", false, "43.75", "44%"),
		progressOf("Dépassé", "200.00 €", "250.00 €", "-50.00 €", true, "100", "125%"),
		// 56.5 rounded half away from zero, as PHP.
		progressOf("Arrondi", "200.00 €", "113.00 €", "+87.00 €", false, "56.5", "57%"),
	)...)
}

func TestAPastYearShowsItsHistoriesAsRecorded(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	account := client.Create(factories.Account)
	complete := budgetOf(client, "Complet", 120000)
	spendingOn(client, complete, account, -30000, in2026)
	spendingOn(client, complete, account, -25000, in2026)
	recorded(client, complete, 2025, 100000, 80000, 80)
	recorded(client, complete, 2024, 90000, 75000, 83.33)

	client.Get("/").AssertOK().
		AssertSeeInOrder(progressOf("Complet", "1 200.00 €", "550.00 €", "+650.00 €", false, "45.833333333333336", "46%")...)
	client.Get("/?year=2025").AssertOK().
		AssertSee(`<option value="2025" class="text-gray-900 bg-white" selected>2025</option>`).
		AssertSeeInOrder(progressOf("Complet", "1 000.00 €", "800.00 €", "+200.00 €", false, "80", "80%")...)
	// The progress recorded, not computed again from the amounts (83.333…).
	client.Get("/?year=2024").AssertOK().
		AssertSeeInOrder(progressOf("Complet", "900.00 €", "750.00 €", "+150.00 €", false, "83.33", "83%")...)
}

func TestEachYearShowsItsOwnBudgets(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	account := client.Create(factories.Account)
	currentOnly := budgetOf(client, "Cette année seulement", 40000)
	spendingOn(client, currentOnly, account, -20000, in2026)
	historyOnly := budgetOf(client, "Historique seulement", 30000)
	recorded(client, historyOnly, 2025, 30000, 25000, 83.33)
	mixed := budgetOf(client, "Les deux", 50000)
	spendingOn(client, mixed, account, -15000, in2026)
	recorded(client, mixed, 2025, 50000, 40000, 80)

	client.Get("/").AssertOK().
		AssertSeeInOrder(concat(
			progressOf("Cette année seulement", "400.00 €", "200.00 €", "+200.00 €", false, "50", "50%"),
			progressOf("Les deux", "500.00 €", "150.00 €", "+350.00 €", false, "30", "30%"),
		)...).
		AssertDontSee("Historique seulement")
	client.Get("/?year=2025").AssertOK().
		AssertSeeInOrder(concat(
			progressOf("Historique seulement", "300.00 €", "250.00 €", "+50.00 €", false, "83.33", "83%"),
			progressOf("Les deux", "500.00 €", "400.00 €", "+100.00 €", false, "80", "80%"),
		)...).
		AssertDontSee("Cette année seulement")
}

func TestABudgetOf0SpentOnIsOverWithoutPercentage(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	account := client.Create(factories.Account)
	zero := budgetOf(client, "Budget initial", 0, func(budget *models.Budget) { budget.ReadOnly = true })
	spendingOn(client, zero, account, -5000, in2026)
	recorded(client, zero, 2025, 0, 3000, 0)

	client.Get("/").AssertOK().
		AssertSeeInOrder(progressOf("Budget initial", "0.00 €", "50.00 €", "-50.00 €", true, "100", "–")...)
	client.Get("/?year=2025").AssertOK().
		AssertSeeInOrder(progressOf("Budget initial", "0.00 €", "30.00 €", "-30.00 €", true, "100", "–")...)
}

func TestTheYearSelectOffersThisYearThenThePastYearsWithHistories(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	budget := budgetOf(client, "Vacances", 50000)
	for _, year := range []int{2023, 2025, 2019, 2025, 2026} {
		recorded(client, budget, year, 50000, 10000, 20)
	}
	option := func(year string, selected bool) string {
		if selected {
			return `<option value="` + year + `" class="text-gray-900 bg-white" selected>` + year + "</option>"
		}

		return `<option value="` + year + `" class="text-gray-900 bg-white">` + year + "</option>"
	}
	// The whole list in one piece: each year once, this year first even with a history of its own.
	options := func(selected string) string {
		var all []string
		for _, year := range []string{"2026", "2025", "2023", "2019"} {
			all = append(all, option(year, year == selected))
		}

		// Anchored on the end of the select's tag, so nothing comes before.
		return "1.5em 1.5em;\">\n    " + strings.Join(all, "\n    ") + "\n</select>"
	}

	client.Get("/").AssertOK().
		AssertSee(`<select id="year" name="year"`).
		AssertDontSee(`<label for="year"`).
		AssertSee(options("2026"))
	client.Get("/?year=2023").AssertOK().AssertSee(options("2023"))

	// A year not offered, or not a year, falls back to this one.
	for _, year := range []string{"2022", "2027", "abc"} {
		client.Get("/?year=" + year).AssertOK().AssertSee(options("2026"))
	}
}

func TestAnHtmxYearChangeAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	inJune2026(client)
	budget := budgetOf(client, "Vacances", 50000)
	recorded(client, budget, 2025, 50000, 10000, 20)

	client.Get("/").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<form method="GET" action="http://example.com" hx-get="http://example.com" hx-trigger="change" hx-target="#budget-balance-progresses" hx-swap="outerHTML" hx-push-url="true">`)

	client.WithHeader("HX-Request", "true").Get("/?year=2025").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<ul id="budget-balance-progresses"`).
		AssertSee("<div>Vacances</div>").
		AssertDontSee("<html").
		AssertDontSee(`<select id="year"`)
}
