package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// in2025 is a day of 2025, the year the scheduled run of 1 January 2026 historizes.
var in2025 = time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC)

// budgetOf makes an active budget of cents; change adjusts it.
func budgetOf(client *laraveltest.Client, name string, cents int64, change ...func(*models.Budget)) models.Budget {
	return client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Name, budget.Amount, budget.Enabled, budget.ReadOnly = name, cents, true, false
		for _, adjust := range change {
			adjust(budget)
		}
	})
}

// spendingOn makes an entry of cents on the budget and the account, made at the time, marked with the flags.
func spendingOn(client *laraveltest.Client, budget models.Budget, account models.Account, cents int64, at time.Time, flags ...models.EntryFlag) {
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.BudgetID, entry.Amount, entry.CreatedAt, entry.Flags.V = &budget.ID, cents, at, flags
	})
}

// historize runs the command at its scheduled time, 1 January 2026 at 01:00 UTC, which historizes 2025.
func historize(client *laraveltest.Client) {
	client.TravelTo(time.Date(2026, time.January, 1, 1, 0, 0, 0, time.UTC))
	client.Command("budgets:historize").AssertSuccessful()
}

// history is what a budget's history records.
type history struct {
	Budget           int64
	Date             string
	Amount, Spent    int64
	RelativeProgress float64
}

// assertHistories checks every history, by id.
func assertHistories(t *testing.T, client *laraveltest.Client, want ...history) {
	t.Helper()
	stored, err := model.Query[models.HistoryBudget]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := make([]history, len(stored))
	for i, h := range stored {
		got[i] = history{Date: h.Date.String(), Amount: h.Amount, RelativeProgress: h.RelativeProgress}
		if h.BudgetID != nil {
			got[i].Budget = *h.BudgetID
		}
		if h.Spent != nil {
			got[i].Spent = *h.Spent
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("histories = %+v; want %+v", got, want)
	}
}

func TestBudgetsAreHistorizedEach1JanuaryForTheYearBefore(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	vacances := budgetOf(client, "Vacances", 120000)
	spendingOn(client, vacances, account, -30000, time.Date(2025, time.August, 10, 9, 0, 0, 0, time.UTC))
	spendingOn(client, vacances, account, -10000, time.Date(2026, time.January, 1, 0, 30, 0, 0, time.UTC))

	client.TravelTo(time.Date(2026, time.January, 1, 1, 0, 0, 0, time.UTC))
	client.Command("budgets:historize").
		AssertSuccessful().
		AssertErrorOutputContains("Historizing the budgets of 2025.").
		AssertErrorOutputContains("The job has been executed successfully.")

	assertHistories(t, client, history{vacances.ID, "2025-01-01", 120000, 30000, 25})

	client.Command("schedule:list").
		AssertSuccessful().
		AssertOutputContains("budgets:historize       0 1 1 1 *")
}

func TestABudgetWithoutSpendingInTheYearHasNoHistory(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	budgetOf(client, "Sans entrée", 50000)
	withEntries := budgetOf(client, "Avec entrées", 30000)
	spendingOn(client, withEntries, account, -15000, time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC))

	historize(client)

	assertHistories(t, client, history{withEntries.ID, "2025-01-01", 30000, 15000, 50})
}

func TestEachBudgetSpentOnIsHistorizedWithItsSpendingAgainstItsAmount(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	moderate := budgetOf(client, "Essence", 50000)
	spendingOn(client, moderate, account, -20000, in2025)
	full := budgetOf(client, "Achat complet", 40000)
	spendingOn(client, full, account, -40000, in2025)
	overspent := budgetOf(client, "Dépassé", 20000)
	spendingOn(client, overspent, account, -15000, in2025)
	spendingOn(client, overspent, account, -10000, in2025)

	historize(client)

	assertHistories(t, client,
		history{moderate.ID, "2025-01-01", 50000, 20000, 40},
		history{full.ID, "2025-01-01", 40000, 40000, 100},
		history{overspent.ID, "2025-01-01", 20000, 25000, 125},
	)
}

func TestTenBudgetsAreHistorizedInOneRun(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	var want []history
	for i := range int64(10) {
		amount, count := (i+1)*10000, i%3+1
		budget := budgetOf(client, fmt.Sprintf("Catégorie %d", i+1), amount)
		// 80 % of the budget, in one to three entries: a third loses its cents.
		each := amount * 80 / 100 / count
		for range count {
			spendingOn(client, budget, account, -each, in2025)
		}
		spent := each * count
		want = append(want, history{budget.ID, "2025-01-01", amount, spent, float64(spent) * 100 / float64(amount)})
	}

	historize(client)

	assertHistories(t, client, want...)
}

func TestTheYearRunsFrom1JanuaryIncludedTo1JanuaryExcluded(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	bounds := budgetOf(client, "Bornes", 100000)
	spendingOn(client, bounds, account, -1, time.Date(2024, time.December, 31, 23, 59, 59, 999999000, time.UTC))
	spendingOn(client, bounds, account, -10, time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC))
	spendingOn(client, bounds, account, -100, time.Date(2025, time.December, 31, 23, 59, 59, 999999000, time.UTC))
	spendingOn(client, bounds, account, -1000, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))

	historize(client)

	assertHistories(t, client, history{bounds.ID, "2025-01-01", 100000, 110, 0.11})
}

func TestOnlyTheUnflaggedSpendingOfEveryAccountCounts(t *testing.T) {
	client := tests.New(t)
	first, second := client.Create(factories.Account), client.Create(factories.Account)
	courses := budgetOf(client, "Courses", 60000)
	spendingOn(client, courses, first, -10000, in2025)
	spendingOn(client, courses, second, -5000, in2025)
	spendingOn(client, courses, first, 20000, in2025)
	for _, flag := range models.Flags {
		spendingOn(client, courses, first, -3000, in2025, flag)
	}
	client.Create(factories.Entry.For("account", first), func(entry *models.Entry) { entry.Amount, entry.CreatedAt = -7000, in2025 })
	transfers := budgetOf(client, "Transferts", 10000)
	spendingOn(client, transfers, first, -2000, in2025, models.FlagTransfer)
	spendingOn(client, transfers, first, 4000, in2025)

	historize(client)

	assertHistories(t, client, history{courses.ID, "2025-01-01", 60000, 15000, 25})
}

func TestDisabledReadOnlyAndZeroBudgetsAreHistorizedToo(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	disabled := budgetOf(client, "Désactivé", 10000, func(budget *models.Budget) { budget.Enabled = false })
	readOnly := budgetOf(client, "Lecture seule", 10000, func(budget *models.Budget) { budget.ReadOnly = true })
	zero := budgetOf(client, "Sans montant", 0)
	for _, budget := range []models.Budget{disabled, readOnly, zero} {
		spendingOn(client, budget, account, -5000, in2025)
	}

	historize(client)

	assertHistories(t, client,
		history{disabled.ID, "2025-01-01", 10000, 5000, 50},
		history{readOnly.ID, "2025-01-01", 10000, 5000, 50},
		history{zero.ID, "2025-01-01", 0, 5000, 0},
	)
}

func TestARerunAddsOnlyTheBudgetsNotYetHistorized(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	idempotent := budgetOf(client, "Idempotent", 50000)
	spendingOn(client, idempotent, account, -25000, in2025)
	// The histories of other years, before or after, do not count.
	for _, year := range []int{2024, 2026} {
		spent := int64(10000)
		client.Create(factories.HistoryBudget.For("budget", idempotent), func(history *models.HistoryBudget) {
			history.Date, history.Amount, history.Spent, history.RelativeProgress = date.Date{Year: year, Month: time.January, Day: 1}, 50000, &spent, 20
		})
	}

	historize(client)
	historize(client)
	assertHistories(t, client,
		history{idempotent.ID, "2024-01-01", 50000, 10000, 20},
		history{idempotent.ID, "2026-01-01", 50000, 10000, 20},
		history{idempotent.ID, "2025-01-01", 50000, 25000, 50},
	)

	// Typed later, dated last year: a rerun by hand adds the budget missing, and leaves the one historized as it is.
	late := budgetOf(client, "Saisie tardive", 10000)
	spendingOn(client, late, account, -5000, time.Date(2025, time.December, 31, 18, 0, 0, 0, time.UTC))
	spendingOn(client, idempotent, account, -10000, in2025)
	client.TravelTo(time.Date(2026, time.March, 3, 10, 0, 0, 0, time.UTC))
	client.Command("budgets:historize").AssertSuccessful()

	assertHistories(t, client,
		history{idempotent.ID, "2024-01-01", 50000, 10000, 20},
		history{idempotent.ID, "2026-01-01", 50000, 10000, 20},
		history{idempotent.ID, "2025-01-01", 50000, 25000, 50},
		history{late.ID, "2025-01-01", 10000, 5000, 50},
	)
}
