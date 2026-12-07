package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

// seeded loads the seeders on 15 June 2026 at noon, the day their dates count from.
func seeded(t *testing.T, seeders ...string) *laraveltest.Client {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC))
	client.Seed(seeders...)

	return client
}

func TestTheDemoSeederWritesPyxisDevFixtures(t *testing.T) {
	client := seeded(t, "demo")

	client.AssertDatabaseCount("accounts", 2)
	client.AssertDatabaseCount("budgets", 6)
	client.AssertDatabaseCount("history_budgets", 4)
	client.AssertDatabaseCount("assignments", 1)
	client.AssertDatabaseCount("entries", 20)
	client.AssertDatabaseCount("periodic_entries", 2)
	client.AssertDatabaseCount("budget_periodic_entry", 2)
	client.AssertDatabaseHas("budgets", db.Values{"name": "Budget disabled", "enabled": false})
	client.AssertDatabaseHas("budgets", db.Values{"name": "Budget initial value", "amount": 0, "read_only": true})
	client.AssertDatabaseHas("history_budgets", db.Values{"date": "2025-01-01", "amount": 20000, "spent": nil})
	client.AssertDatabaseHas("history_budgets", db.Values{"date": "2024-01-01", "amount": 20000, "spent": nil})

	// The initial entries hidden, last year's spending carried on its budget.
	client.Get("/entries").AssertOK().AssertSee("Entry current year 7")
	client.Get("/entries?name=Initial").AssertOK().AssertSee("<div>Aucune donnée</div>")
	client.Get("/entries?name=Initial&flags[]=all&flags[]=hidden").AssertOK().
		AssertSee("Initial entry spent").AssertSee("Initial entry budget").AssertSee("Initial entry LDDS")
	client.Get("/budgets").AssertOK().AssertViewWhere("Budgets", func(budgets []models.Budget) bool {
		carried := map[string]int64{}
		for _, budget := range budgets {
			carried[budget.Name] = budget.CashFlow()
		}
		if _, listed := carried["Budget disabled"]; listed || len(carried) != 5 || carried["Budget Over"] != -50000 || carried["Budget full"] != 0 {
			t.Errorf("budgets carry %v", carried)
		}

		return true
	})
	// Last year's and the year before's histories offered on the home page, this year's spending shown.
	client.Get("/").AssertOK().
		AssertSeeInOrder(`<option value="2026"`, `<option value="2025"`, `<option value="2024"`).
		AssertSee("<div>Budget current year</div>")
	client.Get("/?year=2025").AssertOK().
		AssertSeeInOrder("<div>Budget Over</div>", `<small class="relative text-white">250%</small>`, "<div>Budget full</div>", "<div>Budget empty</div>")

	// Both periodic entries are due on the day of the load: one applied, the provision's disabled budget skipped.
	client.Command("periodic-entries:apply").AssertSuccessful()
	client.AssertDatabaseHas("entries", db.Values{"name": "Periodic dépence", "amount": 125356})
	client.AssertDatabaseHas("entries", db.Values{"name": "Periodic provision - Budget full", "amount": 1667})
	client.AssertDatabaseMissing("entries", db.Values{"name": "Periodic provision - Budget disabled"})
}

func TestTheScenariosSeederWritesPyxisScenariosOnTheDemo(t *testing.T) {
	client := seeded(t, "scenarios")

	client.AssertDatabaseCount("accounts", 2)
	client.AssertDatabaseCount("budgets", 9)
	client.AssertDatabaseCount("assignments", 3)
	client.AssertDatabaseCount("entries", 29)
	client.AssertDatabaseCount("periodic_entries", 4)

	client.Get("/budgets").AssertOK().AssertViewWhere("Budgets", func(budgets []models.Budget) bool {
		carried := map[string][]int64{}
		for _, budget := range budgets {
			for _, cashFlow := range budget.CashFlows {
				carried[budget.Name] = append(carried[budget.Name], cashFlow.CashFlow)
			}
		}
		// By account id: Livret A, then LDDS.
		for name, want := range map[string]string{
			"Scénario - Entrées à la même seconde": "[30000]",
			"Scénario - Cash-flow multi-comptes":   "[30000 -10000]",
			"Scénario - Cash-flows opposés":        "[5000 -5000]",
		} {
			if got := fmt.Sprint(carried[name]); got != want {
				t.Errorf("%s carries %s by account, want %s", name, got, want)
			}
		}

		return true
	})
	client.Get("/assignments").AssertOK().
		AssertSeeInOrder("Scénario - Enveloppe vacances", `<span class="leading-3.5">15%</span>`)

	// The failing one stops none of the others; the envelope reaches its target and stops.
	client.Command("periodic-entries:apply").
		AssertExitCode(1).
		AssertErrorOutputContains("1 failure(s)")
	client.AssertDatabaseHas("periodic_entries", db.Values{"name": "Scénario - Épargne mensuelle vacances", "enabled": false})
	client.AssertDatabaseMissing("entries", db.Values{"name": "Scénario - Écriture périodique en échec"})
	client.AssertDatabaseHas("entries", db.Values{"name": "Periodic dépence"})
}
