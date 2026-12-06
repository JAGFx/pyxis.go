package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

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
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/budgets/create">`).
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

func TestTheBudgetsAreSearchedByStateAndName(t *testing.T) {
	client := tests.New(t)
	for _, name := range []string{"Vacances", "Noël", "Taux 100%", "Taux 1000", "Impôts_locaux", "Impôts locaux"} {
		client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = name })
	}
	client.Create(factories.Budget, func(budget *models.Budget) {
		budget.Name, budget.Enabled = "Vacances 2020", false
	})
	active := []string{"Impôts locaux", "Impôts_locaux", "Noël", "Taux 100%", "Taux 1000", "Vacances"}

	for _, search := range []struct {
		query string
		want  []string
	}{
		{"", active},
		{"?enabled=no", []string{"Vacances 2020"}},
		{"?enabled=all", []string{"Impôts locaux", "Impôts_locaux", "Noël", "Taux 100%", "Taux 1000", "Vacances", "Vacances 2020"}},
		{"?enabled=yes&name=vacances", []string{"Vacances"}},
		{"?enabled=all&name=VACANCES", []string{"Vacances", "Vacances 2020"}},
		{"?name=100%25", []string{"Taux 100%"}},
		{"?name=s_l", []string{"Impôts_locaux"}},
		{"?enabled=maybe&name=", active},
		{"?name=Assurance", nil},
	} {
		client.Get("/budgets"+search.query).AssertOK().
			AssertViewWhere("Budgets", func(budgets []models.Budget) bool {
				var names []string
				for _, budget := range budgets {
					names = append(names, budget.Name)
				}
				if !slices.Equal(names, search.want) {
					t.Errorf("/budgets%s listed %q, want %q", search.query, names, search.want)
				}
				return true
			})
	}
}

func TestTheBudgetsSearchFormShowsTheSearchOfThePage(t *testing.T) {
	client := tests.New(t)

	client.Get("/budgets").AssertOK().
		AssertSee(`<button class="space-x-2 flex items-center" data-action="search-form#toggle" data-menu-action data-search-form-target="action" type="button">`).
		AssertSee(`<form method="GET" action="http://example.com/budgets" hx-get="http://example.com/budgets" hx-target="#budgets" hx-swap="outerHTML" hx-push-url="true"`).
		AssertSeeInOrder("Actif", "Tout", "Oui", "Non", "Nom", "Retour", "Chercher").
		AssertSee(`<input type="radio" id="enabled_yes" name="enabled" value="yes" checked`)

	client.Get("/budgets?enabled=no&name=vac").AssertOK().
		AssertSee(`<input type="radio" id="enabled_no" name="enabled" value="no" checked`).
		AssertDontSee(`value="yes" checked`).
		AssertSee(`<input type="text" id="name" name="name" value="vac"`)
}

func TestAnHtmxSearchOfBudgetsAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })

	client.WithHeader("HX-Request", "true").Get("/budgets?name=vac").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<ul id="budgets"`).
		AssertSee("Vacances").
		AssertDontSee("<html").
		AssertDontSee(`data-search-form-target="panel"`)

	client.Get("/budgets").AssertHeader("Vary", "HX-Request").AssertSee("<html")
}

func TestThePastYearsLeaveTheirEntriesAndTheBalancingOnesOnEachBudget(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2031, time.June, 15, 12, 0, 0, 0, time.UTC))
	lastYear := time.Date(2030, time.June, 15, 14, 0, 0, 0, time.UTC)
	first, second := client.Create(factories.Account), client.Create(factories.Account)
	budget := func(name string) models.Budget {
		return client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = name })
	}
	entry := func(budget models.Budget, account models.Account, amount int64, at time.Time, flags ...models.EntryFlag) {
		client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
			entry.BudgetID, entry.Amount, entry.CreatedAt, entry.Flags.V = &budget.ID, amount, at, flags
		})
	}

	sameSecond := budget("Même seconde")
	for range 3 {
		entry(sameSecond, first, 10000, lastYear)
	}
	opposite := budget("Opposés")
	entry(opposite, first, 5000, lastYear)
	entry(opposite, second, -5000, lastYear.Add(-time.Hour))
	balanced := budget("Équilibré")
	entry(balanced, first, 10, lastYear)
	entry(balanced, first, 20, lastYear.Add(-time.Hour))
	entry(balanced, first, -30, lastYear.Add(-2*time.Hour))
	thisYear := budget("Cette année")
	entry(thisYear, first, 5000, time.Date(2031, time.March, 1, 9, 0, 0, 0, time.UTC))
	entry(thisYear, first, -2000, time.Date(2031, time.March, 2, 9, 0, 0, 0, time.UTC), models.FlagBalance)
	newYear := budget("Nouvel an")
	entry(newYear, first, 100, time.Date(2030, time.December, 31, 23, 59, 59, 0, time.UTC))
	entry(newYear, first, 200, time.Date(2031, time.January, 1, 0, 0, 0, 0, time.UTC))
	budget("Sans entrée")
	client.Create(factories.Entry.For("account", first), func(entry *models.Entry) { entry.CreatedAt = lastYear })

	type carried struct {
		cashFlow                      int64
		positive, negative, toBalance bool
	}
	want := map[string]carried{
		"Même seconde": {30000, true, false, true},
		"Opposés":      {0, false, false, true},
		"Équilibré":    {0, false, false, false},
		"Cette année":  {-2000, false, true, true},
		"Nouvel an":    {100, true, false, true},
		"Sans entrée":  {0, false, false, false},
	}
	client.Get("/budgets").AssertOK().AssertViewWhere("Budgets", func(budgets []models.Budget) bool {
		if len(budgets) != len(want) {
			t.Errorf("listed %d budgets, want %d", len(budgets), len(want))
		}
		for _, budget := range budgets {
			got := carried{budget.CashFlow(), budget.HasPositiveCashFlow(), budget.HasNegativeCashFlow(), budget.HasCashFlowToBalance()}
			if got != want[budget.Name] {
				t.Errorf("%s carries %+v, want %+v", budget.Name, got, want[budget.Name])
			}
		}
		return true
	})
}

func TestTheBudgetsListShowsWhatThePastYearsLeftAndOffersItsSplit(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	lastYear := client.Now().AddDate(-1, 0, 0)
	carrying := func(name string, amount int64) models.Budget {
		budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = name })
		client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
			entry.BudgetID, entry.Amount, entry.CreatedAt = &budget.ID, amount, lastYear
		})
		return budget
	}
	overrun := carrying("Noël", -15000)
	surplus := carrying("Vacances", 30000)
	nothing := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Impôts" })

	page := client.Get("/budgets").AssertOK().
		AssertSeeInOrder(
			"Noël",
			`<div class="inline" data-controller="tooltip" data-tooltip-placement-value="right">`,
			`<small><span class="text-secondary">-150.00 €</span></small>`,
			fmt.Sprintf(`<div id="budget-%d-tooltip" data-tooltip-target="tip" role="tooltip"`, overrun.ID),
			"<small>Dépassement sur N-1</small>",
			fmt.Sprintf(`hx-get="http://example.com/budgets/%d/cash-flows" hx-target="#budget-%d-cash-flows"`, overrun.ID, overrun.ID),
			"Voir la répartition",
			fmt.Sprintf(`<div id="budget-%d-cash-flows"></div>`, overrun.ID),
			"Vacances",
			`<small><span class="text-success">&#43;300.00 €</span></small>`,
			"<small>Surplus sur N-1</small>",
			fmt.Sprintf(`hx-get="http://example.com/budgets/%d/cash-flows"`, surplus.ID),
		).
		AssertDontSee(fmt.Sprintf("budget-%d-cash-flows", nothing.ID))
	page.AssertDontSee(fmt.Sprintf("budget-%d-tooltip", nothing.ID))

	client.WithHeader("HX-Request", "true").Post(fmt.Sprintf("/budgets/%d/disabled", surplus.ID), nil).AssertOK().
		AssertSee("<small>Surplus sur N-1</small>").
		AssertSee(`<span class="text-success">&#43;300.00 €</span>`).
		AssertSee("Voir la répartition")
}

func TestTheSplitListsWhatEachActiveAccountCarriesByAccountID(t *testing.T) {
	client := tests.New(t)
	lastYear := client.Now().AddDate(-1, 0, 0)
	budget := client.Create(factories.Budget)
	entry := func(account models.Account, amount int64) {
		client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
			entry.BudgetID, entry.Amount, entry.CreatedAt = &budget.ID, amount, lastYear
		})
	}
	named := func(name string, enabled bool) models.Account {
		return client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = name, enabled })
	}
	livretA, ldds, balanced, closed := named("Livret A", true), named("LDDS", true), named("Compte équilibré", true), named("Compte clos", false)
	entry(livretA, 15000)
	entry(ldds, -7500)
	entry(balanced, 100)
	entry(balanced, -100)
	entry(closed, 500)
	split := fmt.Sprintf("/budgets/%d/cash-flows", budget.ID)
	htmx := client.WithHeader("HX-Request", "true")

	htmx.Get(split).AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSeeInOrder(
			`<small class="ms-4 flex-auto"><span class="text-success">150.00 €</span></small>`, "Livret A",
			`<small class="ms-4 flex-auto"><span class="text-secondary">-75.00 €</span></small>`, "LDDS",
		).
		AssertDontSee("Compte équilibré").
		AssertDontSee("Compte clos").
		AssertDontSee("<html")

	client.Get(split).AssertRedirectToRoute("budgets.index")

	empty := client.Create(factories.Budget)
	htmx.Get(fmt.Sprintf("/budgets/%d/cash-flows", empty.ID)).AssertOK().
		AssertSee(`<div class="mt-2 space-y-1">`).
		AssertDontSee(`<small class="flex-none">`)

	htmx.Get("/budgets/999/cash-flows").AssertNotFound()
	client.Get("/budgets/999/cash-flows").AssertNotFound()
}
