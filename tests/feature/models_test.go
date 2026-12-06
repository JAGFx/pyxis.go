package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnAccountIsReadBackWithItsAssignments(t *testing.T) {
	client := tests.New(t)
	target := int64(150000)
	created := client.Create(factories.Account.Has("assignments", 2, factories.Assignment), func(account *models.Account) {
		account.Name = "Livret A"
	})
	client.Create(factories.Assignment.For("account", created), func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Vélo", -2550, &target
	})

	account, err := model.Find[models.Account](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Load(client.Context(), &account, "assignments"); err != nil {
		t.Fatal(err)
	}

	if account.Name != "Livret A" || !account.Enabled || len(account.Assignments) != 3 {
		t.Fatalf("got %+v, want Livret A, enabled, with 3 assignments", account)
	}
	for _, assignment := range account.Assignments {
		if assignment.Name != "Vélo" && assignment.Target != nil {
			t.Errorf("got target %d on %s, want none", *assignment.Target, assignment.Name)
		}
	}
	bike := account.Assignments[slices.IndexFunc(account.Assignments, func(a models.Assignment) bool { return a.Name == "Vélo" })]
	if bike.Amount != -2550 || bike.Target == nil || *bike.Target != target {
		t.Errorf("got %+v, want Vélo at -25.50 euros, target 1,500 euros", bike)
	}
}

func TestABudgetIsCreatedDisabledOrReadOnlyWhenAsked(t *testing.T) {
	client := tests.New(t)

	budget := client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Enabled, budget.ReadOnly = false, true
	})

	stored, err := model.Find[models.Budget](client.Context(), budget.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Enabled || !stored.ReadOnly {
		t.Errorf("got enabled %t and read-only %t, want a disabled, read-only budget", stored.Enabled, stored.ReadOnly)
	}
}

func TestTheDatabaseDefaultsAreThoseOfPyxis(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := db.Table("accounts").Insert(ctx, db.Values{"name": "Livret A"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("budgets").Insert(ctx, db.Values{"name": "Vacances", "amount": 120000}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("accounts", db.Values{"name": "Livret A", "enabled": true})
	client.AssertDatabaseHas("budgets", db.Values{"name": "Vacances", "enabled": true, "read_only": false})
}

func TestAHistoryBudgetIsReadBackWithItsBudget(t *testing.T) {
	client := tests.New(t)
	lastDay, err := date.Parse("2025-12-31")
	if err != nil {
		t.Fatal(err)
	}
	created := client.Create(factories.HistoryBudget, func(history *models.HistoryBudget) {
		history.Date, history.RelativeProgress, history.Amount, history.Spent = lastDay, 87.5, 120000, nil
	})

	history, err := model.Find[models.HistoryBudget](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Load(client.Context(), &history, "budget"); err != nil {
		t.Fatal(err)
	}

	if history.Date != lastDay || history.RelativeProgress != 87.5 || history.Amount != 120000 || history.Spent != nil {
		t.Errorf("got %+v, want 2025-12-31, 87.5 %%, 1,200 euros, nothing spent", history)
	}
	if history.Budget == nil || history.Budget.ID != *created.BudgetID {
		t.Errorf("got budget %+v, want budget %d", history.Budget, *created.BudgetID)
	}
}

func TestRemovingAnAccountRemovesItsAssignments(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account.Has("assignments", 2, factories.Assignment))

	if err := model.Delete(client.Context(), &account); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("assignments", 0)
}
