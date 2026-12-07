package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// october is a day of October 2025, pyxis's tests' month.
func october(day int) time.Time {
	return time.Date(2025, time.October, day, 0, 0, 0, 0, time.UTC)
}

// due makes a « Balance » of cents on the account, due on the day's day of the month; change adjusts it.
func due(client *laraveltest.Client, account models.Account, name string, cents int64, day time.Time, change ...func(*models.PeriodicEntry)) models.PeriodicEntry {
	return client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		periodic.Name, periodic.Amount, periodic.ExecutionDate = name, &cents, day
		for _, adjust := range change {
			adjust(periodic)
		}
	})
}

// reread reads the periodic entry back.
func reread(t *testing.T, client *laraveltest.Client, periodic models.PeriodicEntry) models.PeriodicEntry {
	t.Helper()
	stored, err := model.Find[models.PeriodicEntry](client.Context(), periodic.ID)
	if err != nil {
		t.Fatal(err)
	}

	return stored
}

func TestABalanceAppliesAsOneEntryFeedingItsAssignment(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := funding(client, account, "Vacances", 0)
	salary := due(client, account, "Salaire", 250000, october(5), func(periodic *models.PeriodicEntry) { periodic.AssignmentID = &assignment.ID })

	// Without a target date, the day of the run.
	client.TravelTo(time.Date(2025, time.October, 5, 14, 0, 0, 0, time.UTC))
	client.Command("periodic-entries:apply").
		AssertSuccessful().
		AssertErrorOutputContains("The job has been executed successfully.")

	assertFlagged(t, client, models.FlagPeriodicEntry, flaggedEntry{account.ID, "Salaire", 250000, 0, "[periodic_entry]"})
	client.AssertDatabaseHas("entries", db.Values{"name": "Salaire", "assignment_id": assignment.ID, "budget_id": nil})
	if last := reread(t, client, salary).LastExecutionDate; last == nil || !last.Equal(time.Date(2025, time.October, 5, 14, 0, 0, 0, time.UTC)) {
		t.Errorf("last execution date = %v, want the run's", last)
	}
}

func TestAProvisionAppliesTheMonthsShareOfEachActiveBudget(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	budget := func(name string, cents int64, enabled bool) models.Budget {
		return client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Amount, budget.Enabled = name, cents, enabled })
	}
	charges := due(client, account, "Charges", 0, october(5), func(periodic *models.PeriodicEntry) { periodic.Amount = nil })
	for _, budget := range []models.Budget{
		budget("Vacances", 60000, true),
		// 20.00 € a month, one cent more from January to November: October gets it.
		budget("Impôts", 24011, true),
		budget("Ancien", 36000, false),
		budget("Zéro", 0, true),
	} {
		if err := model.Attach(client.Context(), &charges, "budgets", budget.ID); err != nil {
			t.Fatal(err)
		}
	}

	client.Command("periodic-entries:apply --target-date=2025-10-05").AssertSuccessful()

	client.AssertDatabaseCount("entries", 2)
	client.AssertDatabaseHas("entries", db.Values{"account_id": account.ID, "name": "Charges - Vacances", "amount": 5000, "assignment_id": nil})
	client.AssertDatabaseHas("entries", db.Values{"account_id": account.ID, "name": "Charges - Impôts", "amount": 2001, "assignment_id": nil})
	flagged, err := db.Table("entries").WhereJSONContains("flags", models.FlagPeriodicEntry).WhereNotNull("budget_id").Count(client.Context())
	if err != nil || flagged != 2 {
		t.Errorf("entries flagged on a budget = %d, %v; want 2", flagged, err)
	}
	if reread(t, client, charges).LastExecutionDate == nil {
		t.Error("the provision has no last execution date")
	}
}

func TestAProvisionEntryNameIsCutAt255Characters(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Amount = "Vacances", 120000 })
	long := due(client, account, strings.Repeat("é", 250), 0, october(5), func(periodic *models.PeriodicEntry) { periodic.Amount = nil })
	if err := model.Attach(client.Context(), &long, "budgets", budget.ID); err != nil {
		t.Fatal(err)
	}

	client.Command("periodic-entries:apply --target-date=2025-10-05").AssertSuccessful()

	// 250 characters, « - » and the budget name cut after its first two: 255.
	client.AssertDatabaseHas("entries", db.Values{"name": strings.Repeat("é", 250) + " - Va", "amount": 10000})
}

func TestAPeriodicEntryAppliesOnItsDayOfTheMonthOnly(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	for _, day := range []time.Time{october(1), october(5), october(15), october(5), october(5).AddDate(-1, -1, 0), october(10).AddDate(1, 1, 0)} {
		due(client, account, fmt.Sprintf("Le %d", day.Day()), 1000, day)
	}

	client.Command("periodic-entries:apply --target-date=2025-10-05").
		AssertSuccessful().
		AssertErrorOutputContains("the periodic entry is not scheduled for today.")

	// The two of the 5th and the one of the 5th a month and a year before.
	client.AssertDatabaseCount("entries", 3)
	client.AssertDatabaseMissing("entries", db.Values{"name": "Le 1"})
	client.AssertDatabaseMissing("entries", db.Values{"name": "Le 15"})
	client.AssertDatabaseMissing("entries", db.Values{"name": "Le 10"})
}

func TestAPeriodicEntryAppliesOnceAMonth(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := funding(client, account, "Vacances", 100000)
	saving := due(client, account, "Épargne", 10000, october(5), func(periodic *models.PeriodicEntry) { periodic.AssignmentID = &assignment.ID })
	lastMonth := october(5).AddDate(0, -1, 0)
	monthly := due(client, account, "Loyer", 50000, october(5), func(periodic *models.PeriodicEntry) { periodic.LastExecutionDate = &lastMonth })

	client.Command("periodic-entries:apply --target-date=2025-10-05").AssertSuccessful()
	client.Command("periodic-entries:apply --target-date=2025-10-05").
		AssertSuccessful().
		AssertErrorOutputContains(fmt.Sprintf("Periodic entry #%d: the periodic entry has already been applied this month.", saving.ID))

	client.AssertDatabaseCount("entries", 2)
	client.AssertDatabaseHas("entries", db.Values{"name": "Loyer", "amount": 50000})
	assignments, err := model.Query[models.Assignment]().WithSum("entries", "amount").Find(client.Context(), assignment.ID)
	if err != nil || assignments.Balance() != 110000 {
		t.Errorf("assignment balance = %d, %v; want 110000", assignments.Balance(), err)
	}
	if last := reread(t, client, monthly).LastExecutionDate; last == nil || !last.Equal(october(5)) {
		t.Errorf("last execution date = %v, want 2025-10-05", last)
	}
}

func TestAPeriodicEntryOfADayTheMonthLacksAppliesOnItsLastDay(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	due(client, account, "Loyer", 50000, time.Date(2025, time.January, 31, 0, 0, 0, 0, time.UTC))
	run := func(day string, entries int) {
		t.Helper()
		client.Command("periodic-entries:apply --target-date=" + day).AssertSuccessful()
		client.AssertDatabaseCount("entries", entries)
	}

	run("2025-11-29", 0)
	run("2025-11-30", 1)
	run("2025-12-30", 1)
	run("2025-12-31", 2)
	run("2026-02-28", 3)
}

func TestAFailingPeriodicEntryStopsNoneOfTheOthers(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	// Its balance stays below zero after the entry: the entry is refused.
	overdrawn := funding(client, account, "Découvert", -100000)
	failing := due(client, account, "Échoue", 10000, october(5), func(periodic *models.PeriodicEntry) { periodic.AssignmentID = &overdrawn.ID })
	valid := due(client, account, "Passe", 5000, october(5))

	client.Command("periodic-entries:apply --target-date=2025-10-05").
		AssertExitCode(1).
		AssertErrorOutputContains(fmt.Sprintf("Periodic entry #%d: ", failing.ID)).
		AssertErrorOutputContains("The job has been executed with 1 failure(s).")

	client.AssertDatabaseCount("entries", 1)
	client.AssertDatabaseHas("entries", db.Values{"name": "Passe"})
	if reread(t, client, failing).LastExecutionDate != nil {
		t.Error("the failing periodic entry has a last execution date")
	}
	if reread(t, client, valid).LastExecutionDate == nil {
		t.Error("the valid periodic entry has no last execution date")
	}
}

func TestAPeriodicEntryStopsOnceItsAssignmentReachesItsTarget(t *testing.T) {
	for name, c := range map[string]struct {
		amount  int64
		stops   bool
		enabled bool
	}{
		"The target reached, the option on":     {170000, true, false},
		"The target not reached":                {100000, true, true},
		"The target reached, the option off":    {170000, false, true},
		"The target passed, the option on":      {200000, true, false},
		"Below the target by a cent, option on": {169999, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			account := client.Create(factories.Account)
			target := int64(200000)
			assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
				assignment.Amount, assignment.Target = 0, &target
			})
			client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
				entry.Amount, entry.AssignmentID = 30000, &assignment.ID
			})
			saving := due(client, account, "Épargne", c.amount, october(5), func(periodic *models.PeriodicEntry) {
				periodic.AssignmentID, periodic.DisableWhenTargetReached = &assignment.ID, c.stops
			})

			client.Command("periodic-entries:apply --target-date=2025-10-05").AssertSuccessful()

			client.AssertDatabaseHas("entries", db.Values{"name": "Épargne", "amount": c.amount, "assignment_id": assignment.ID})
			if got := reread(t, client, saving).Enabled; got != c.enabled {
				t.Errorf("enabled = %v, want %v", got, c.enabled)
			}
		})
	}
}

func TestAPeriodicEntryWhoseTargetIsAlreadyReachedIsDisabledWithoutBeingApplied(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	target := int64(200000)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		assignment.Amount, assignment.Target = 200000, &target
	})
	saving := due(client, account, "Épargne relancée", 10000, october(5), func(periodic *models.PeriodicEntry) {
		periodic.AssignmentID, periodic.DisableWhenTargetReached = &assignment.ID, true
	})

	client.Command("periodic-entries:apply --target-date=2025-10-05").AssertSuccessful()

	client.AssertDatabaseCount("entries", 0)
	stored := reread(t, client, saving)
	if stored.Enabled || stored.LastExecutionDate != nil {
		t.Errorf("enabled = %v, last execution date = %v; want disabled and not applied", stored.Enabled, stored.LastExecutionDate)
	}
}

func TestADisabledPeriodicEntryIsNotApplied(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	off := due(client, account, "Désactivée", 10000, october(5), func(periodic *models.PeriodicEntry) { periodic.Enabled = false })

	client.Command("periodic-entries:apply --target-date=2025-10-05").
		AssertSuccessful().
		AssertErrorOutputMissing(fmt.Sprintf("Periodic entry #%d", off.ID))

	client.AssertDatabaseCount("entries", 0)
}

func TestAPeriodicEntryOfADisabledAccountStillApplies(t *testing.T) {
	client := tests.New(t)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Amount = 120000 })
	due(client, closed, "Loyer", 50000, october(5))
	charges := due(client, closed, "Charges", 0, october(5), func(periodic *models.PeriodicEntry) { periodic.Amount = nil })
	if err := model.Attach(client.Context(), &charges, "budgets", budget.ID); err != nil {
		t.Fatal(err)
	}

	client.Command("periodic-entries:apply --target-date=2025-10-05").AssertSuccessful()

	client.AssertDatabaseHas("entries", db.Values{"account_id": closed.ID, "name": "Loyer", "amount": 50000})
	client.AssertDatabaseHas("entries", db.Values{"account_id": closed.ID, "amount": 10000, "budget_id": budget.ID})
}

func TestTheTargetDateIsADay(t *testing.T) {
	client := tests.New(t)

	client.Command("periodic-entries:apply --target-date=05/10/2025").
		AssertFailed().
		AssertErrorOutputContains("--target-date")
}

func TestThePeriodicEntriesAreAppliedEachDayAt14UTC(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list").
		AssertSuccessful().
		AssertOutputContains("periodic-entries:apply  0 14 * * *")
}
