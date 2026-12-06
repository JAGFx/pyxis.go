package feature_test

import (
	"fmt"
	"html"
	"net/url"
	"slices"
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

func TestThePeriodicEntriesListShowsTheActiveOnesByNameWithTheirTotalTypeAccountAndDay(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	vacances := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Name = "Vacances" })
	budget := func(name string, cents int64, enabled bool) models.Budget {
		return client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Amount, budget.Enabled = name, cents, enabled })
	}
	courses, impots, ancien := budget("Courses", 120000, true), budget("Impôts", 60100, true), budget("Ancien", 30000, false)
	saving := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		amount := int64(7500)
		periodic.Name, periodic.Amount, periodic.AssignmentID = "Épargne vacances", &amount, &vacances.ID
		periodic.ExecutionDate = time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC)
	})
	split := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		periodic.Name, periodic.Amount = "Charges", nil
		periodic.ExecutionDate = time.Date(2026, time.March, 28, 0, 0, 0, 0, time.UTC)
	})
	for _, budget := range []models.Budget{courses, impots, ancien} {
		if err := model.Attach(client.Context(), &split, "budgets", budget.ID); err != nil {
			t.Fatal(err)
		}
	}
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name, periodic.Enabled = "Ancienne", false })

	client.Get("/periodic-entries").AssertOK().AssertViewIs("periodic-entries.index").
		AssertSee("<title>Entrées périodiques · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Entrées périodiques</h1>`).
		AssertSee(`<i class="fa-solid fa-file-invoice fa-regular fa-clock"></i>`).
		AssertSeeInOrder(
			fmt.Sprintf(`<li id="periodic-entry-%d">`, split.ID),
			"<span>Charges</span>",
			// 100.00 + 50.08: the active budgets' base monthly shares.
			`<span class="text-success">150.08 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-secondary">`, `<i class="fa-solid fa-shield-halved"></i>`, `<span class="leading-3.5">Provision</span>`, "<small>Type</small>",
			`<i class="fa-solid fa-bank"></i>`, `<span class="leading-3.5">Livret A</span>`, "<small>Compte</small>",
			`<i class="fa-solid fa-calendar-day"></i>`, `<span class="leading-3.5">Jour 28</span>`, "<small>Date d&#39;exécution</small>",
			`<i class="fa-solid fa-coins"></i>`, `<span class="leading-3.5">2</span>`, "<small>Nombre de budget(s) actif</small>",
			fmt.Sprintf(`<li id="periodic-entry-%d">`, saving.ID),
			"<span>Épargne vacances</span>",
			`<span class="text-success">75.00 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-primary">`, `<i class="fa-solid fa-leaf"></i>`, `<span class="leading-3.5">Balance</span>`, "<small>Type</small>",
			`<span class="leading-3.5">Livret A</span>`,
			`<span class="leading-3.5">Jour 5</span>`,
			`<i class="fa-solid fa-circle-dollar-to-slot"></i>`, `<span class="leading-3.5">Vacances</span>`, "<small>Affectation</small>",
		).
		AssertDontSee("Ancienne").
		AssertDontSee("Aucune donnée")
}

func TestThePeriodicEntriesListShowsNoAssignmentNorBudgetCountForASavingWithout(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name = "Épargne" })

	client.Get("/periodic-entries").AssertOK().
		AssertSee("<span>Épargne</span>").
		AssertDontSee("<small>Affectation</small>").
		AssertDontSee("<small>Nombre de budget(s) actif</small>")
}

func TestThePeriodicEntriesListSaysWhenThereIsNone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Enabled = false })

	client.Get("/periodic-entries").AssertOK().AssertSee("Aucune donnée")
}

func TestThePeriodicEntriesListLinksToTheNewFormAndToEachPeriodicEntryActions(t *testing.T) {
	client := tests.New(t)
	periodic := client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name = "Loyer" })

	client.Get("/periodic-entries").AssertOK().
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/periodic-entries/create">`).
		AssertSee(fmt.Sprintf(`data-overlay-trigger-long-press-target-value="periodic-entry-%d-actions"`, periodic.ID)).
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="periodic-entry-%d-actions" data-controller="overlay"`, periodic.ID),
			`<h3 class="text-xl text-center p-2">Loyer</h3>`,
			fmt.Sprintf(`href="http://example.com/periodic-entries/%d/edit"`, periodic.ID),
			"<small>Editer</small>",
		)
}

func TestTheNewPeriodicEntryFormOffersTheActiveAccountsAndBudgetsAndTheFirstAccountsAssignmentsAfterTheAmount(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	closed := client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })
	impots := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Impôts" })
	courses := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	old := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Enabled = "Ancien budget", false })
	holidays := funding(client, ldds, "Vacances", 10000)
	works := funding(client, livretA, "Travaux", 10000)

	client.Get("/periodic-entries/create").AssertOK().AssertViewIs("periodic-entries.form").
		AssertSee("<title>Entrées périodiques · Pyxis</title>").
		AssertSee(`<i class="fa-solid fa-file-invoice fa-regular fa-clock"></i>`).
		AssertSee(`<p class="text-muted text-sm leading-4">Ajouter</p>`).
		AssertSee(`href="http://example.com/periodic-entries"`).
		AssertSee(`action="http://example.com/periodic-entries"`).
		AssertSeeInOrder(
			`<span>Compte</span>`,
			`<select id="account" name="account" required hx-get="http://example.com/periodic-entries/create" hx-swap="outerHTML" hx-target="#assignment-field"`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>LDDS</option>`, ldds.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Livret A</option>`, livretA.ID),
			"</select>",
			`<span>Nom</span>`,
			`<input type="text" id="name" name="name" value="" required`,
			`<span>Montant</span>`,
			`<input type="number" step="0.01" id="amount" name="amount" value=""`+"\n",
			`<div id="assignment-field">`,
			`<span>Affectation à alimenter</span>`,
			`<select id="assignment" name="assignment"`,
			`<option value="" class="text-white/30">-- Pas d&#39;affectation --</option>`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Vacances</option>`, holidays.ID),
			"</select>",
			`<span>Désactiver une fois l&#39;objectif de l&#39;affectation atteint</span>`,
			`id="disable_when_target_reached_0" name="disable_when_target_reached" value="0" checked`,
			`<span>Date d&#39;exécution</span>`,
			`<input type="date" id="execution_date" name="execution_date" value="" required`,
			`<span>Budgets</span>`,
			`<select id="budgets" name="budgets[]" multiple`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Courses</option>`, courses.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Impôts</option>`, impots.ID),
			"</select>",
			`<span>Active</span>`,
			`id="enabled_1" name="enabled" value="1" checked`,
			`<span class="text-white">Valider</span>`,
		).
		AssertDontSee(fmt.Sprintf(`value="%d" class="text-gray-900 bg-white">Travaux`, works.ID)).
		AssertDontSee(fmt.Sprintf(`value="%d"`, closed.ID)).
		AssertDontSee(fmt.Sprintf(`value="%d" class="text-gray-900 bg-white">Ancien budget`, old.ID)).
		AssertDontSee(`name="_method"`)
}

func TestThePeriodicEntryAssignmentFieldFollowsTheAccount(t *testing.T) {
	client := tests.New(t)
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	funding(client, ldds, "Vacances", 10000)
	works := funding(client, livretA, "Travaux", 10000)

	client.WithHeader("HX-Request", "true").Get(fmt.Sprintf("/periodic-entries/create?account=%d", livretA.ID)).AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSeeInOrder(`<div id="assignment-field">`, "Affectation à alimenter", fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Travaux</option>`, works.ID)).
		AssertDontSee("Vacances").
		AssertDontSee(`id="account"`).
		AssertDontSee("<html")
}

// periodicForm is the form of an enabled « Balance » of amount on the account, due on 2026-01-05, without assignment
// nor budget; budgets add their ids.
func periodicForm(account models.Account, name, amount string, budgets ...models.Budget) url.Values {
	form := url.Values{
		"account": {fmt.Sprint(account.ID)}, "name": {name}, "amount": {amount}, "assignment": {""},
		"disable_when_target_reached": {"0"}, "execution_date": {"2026-01-05"}, "enabled": {"1"},
	}
	for _, budget := range budgets {
		form.Add("budgets[]", fmt.Sprint(budget.ID))
	}

	return form
}

// stored reads the periodic entry named name back, with its budgets.
func stored(t *testing.T, client *laraveltest.Client, name string) models.PeriodicEntry {
	t.Helper()
	periodic, err := model.Query[models.PeriodicEntry]().With("budgets").Where("name", "=", name).First(client.Context())
	if err != nil {
		t.Fatalf("periodic entry %q: %v", name, err)
	}

	return periodic
}

func budgetIDs(periodic models.PeriodicEntry) []int64 {
	ids := make([]int64, len(periodic.Budgets))
	for i, budget := range periodic.Budgets {
		ids[i] = budget.ID
	}
	slices.Sort(ids)

	return ids
}

func TestAPeriodicEntryIsCreatedAsABalanceFeedingAnAssignmentOrAsAProvision(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	holidays := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		target := int64(200000)
		assignment.Name, assignment.Target = "Vacances", &target
	})
	courses, impots := client.Create(factories.Budget), client.Create(factories.Budget)

	saving := with(with(periodicForm(account, "Épargne vacances", "75.5"), "assignment", fmt.Sprint(holidays.ID)), "disable_when_target_reached", "1")
	client.From("/periodic-entries/create").Post("/periodic-entries", saving).AssertRedirectToRoute("periodic-entries.index")
	client.AssertDatabaseHas("periodic_entries", db.Values{
		"account_id": account.ID, "name": "Épargne vacances", "amount": 7550, "assignment_id": holidays.ID,
		"enabled": true, "disable_when_target_reached": true, "last_execution_date": nil,
	})
	if got := stored(t, client, "Épargne vacances"); !got.ExecutionDate.Equal(time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC)) || len(got.Budgets) != 0 {
		t.Errorf("got %+v, want due on 2026-01-05 at midnight UTC, without budget", got)
	}

	split := with(periodicForm(account, "Charges", "", courses, impots), "enabled", "0")
	client.From("/periodic-entries/create").Post("/periodic-entries", split).AssertRedirectToRoute("periodic-entries.index")
	client.AssertDatabaseHas("periodic_entries", db.Values{"name": "Charges", "amount": nil, "assignment_id": nil, "enabled": false})
	if got := budgetIDs(stored(t, client, "Charges")); !slices.Equal(got, []int64{courses.ID, impots.ID}) {
		t.Errorf("budgets = %v, want %v", got, []int64{courses.ID, impots.ID})
	}
}

func TestAPeriodicEntryFollowsPyxisRules(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	other := client.Create(factories.Account)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })
	courses := client.Create(factories.Budget)
	disabled := client.Create(factories.Budget, func(budget *models.Budget) { budget.Enabled = false })
	withoutTarget := funding(client, account, "Travaux", 10000)
	elsewhere := funding(client, other, "Vacances", 10000)
	valid := func() url.Values { return periodicForm(account, "Loyer", "750") }
	assignment := func(form url.Values, assignment models.Assignment) url.Values {
		return with(form, "assignment", fmt.Sprint(assignment.ID))
	}
	for name, tc := range map[string]struct {
		form           url.Values
		field, message string
	}{
		"A blank account":              {with(valid(), "account", ""), "account", "Le choix sélectionné est invalide."},
		"A closed account":             {with(valid(), "account", fmt.Sprint(closed.ID)), "account", "Le choix sélectionné est invalide."},
		"A blank name":                 {with(valid(), "name", ""), "name", "Cette valeur ne doit pas être vide."},
		"A name too long":              {with(valid(), "name", strings.Repeat("a", 256)), "name", "Cette chaîne est trop longue. Elle doit avoir au maximum 255 caractères."},
		"No date":                      {with(valid(), "execution_date", ""), "execution_date", "Cette valeur ne doit pas être vide."},
		"Neither amount nor budget":    {with(valid(), "amount", ""), "budgets", "Renseignez un montant ou au moins un budget."},
		"An amount of 0":               {with(valid(), "amount", "0"), "amount", "Cette valeur doit être supérieure à 0."},
		"A negative amount":            {with(valid(), "amount", "-10"), "amount", "Cette valeur doit être supérieure à 0."},
		"An amount of three decimals":  {with(valid(), "amount", "12.345"), "amount", "Veuillez saisir un montant valide."},
		"An amount and budgets":        {periodicForm(account, "Charges", "10", courses), "amount", "Cette valeur doit être nulle."},
		"A disabled budget":            {periodicForm(account, "Charges", "", courses, disabled), "budgets", "Le choix sélectionné est invalide."},
		"An assignment and budgets":    {assignment(periodicForm(account, "Charges", "", courses), withoutTarget), "assignment", "Une affectation ne peut être utilisée que pour une entrée périodique sans budget."},
		"Another account's assignment": {assignment(valid(), elsewhere), "assignment", "Le choix sélectionné est invalide."},
		"An unknown assignment":        {with(valid(), "assignment", "999"), "assignment", "Le choix sélectionné est invalide."},
		"Stopping without assignment":  {with(valid(), "disable_when_target_reached", "1"), "disable_when_target_reached", "L'arrêt automatique nécessite une affectation avec un objectif."},
		"Stopping without target":      {with(assignment(valid(), withoutTarget), "disable_when_target_reached", "1"), "disable_when_target_reached", "L'arrêt automatique nécessite une affectation avec un objectif."},
	} {
		t.Run(name, func(t *testing.T) {
			client.From("/periodic-entries/create").Post("/periodic-entries", tc.form).
				AssertRedirectBackWithErrors(tc.field).
				AssertSee(html.EscapeString(tc.message))
		})
	}

	client.AssertDatabaseCount("periodic_entries", 0)
}

func TestAFailedAttemptKeepsTheChosenAccountAssignmentAndBudgets(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	works := funding(client, livretA, "Travaux", 10000)
	courses := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	impots := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Impôts" })
	other := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Noël" })

	client.From("/periodic-entries/create").Post("/periodic-entries", with(with(periodicForm(livretA, "", "10"), "assignment", fmt.Sprint(works.ID)), "enabled", "0")).
		AssertRedirectBackWithErrors("name").
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, livretA.ID)).
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Travaux</option>`, works.ID)).
		AssertSee(`name="amount" value="10"`).
		AssertSee(`name="execution_date" value="2026-01-05"`).
		AssertSee(`id="enabled_0" name="enabled" value="0" checked`)

	client.From("/periodic-entries/create").Post("/periodic-entries", periodicForm(livretA, "", "", courses, impots)).
		AssertRedirectBackWithErrors("name").
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Courses</option>`, courses.ID)).
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Impôts</option>`, impots.ID)).
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Noël</option>`, other.ID))
}

func TestAPeriodicEntryIsChangedFromABalanceToAProvision(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	works := funding(client, livretA, "Travaux", 10000)
	courses := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	applied := time.Date(2026, time.November, 5, 0, 0, 0, 0, time.UTC)
	periodic := client.Create(factories.PeriodicEntry.For("account", livretA), func(periodic *models.PeriodicEntry) {
		amount := int64(7500)
		periodic.Name, periodic.Amount, periodic.AssignmentID = "Épargne", &amount, &works.ID
		periodic.ExecutionDate, periodic.LastExecutionDate = time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC), &applied
	})
	edit, update := fmt.Sprintf("/periodic-entries/%d/edit", periodic.ID), fmt.Sprintf("/periodic-entries/%d", periodic.ID)

	client.Get(edit).AssertOK().AssertViewIs("periodic-entries.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Épargne</p>`).
		AssertSee(fmt.Sprintf(`action="http://example.com/periodic-entries/%d"`, periodic.ID)).
		AssertSee(`<input type="hidden" name="_method" value="PUT">`).
		AssertSeeInOrder(
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, livretA.ID),
			`value="Épargne"`,
			`name="amount" value="75.00"`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Travaux</option>`, works.ID),
			`id="disable_when_target_reached_0" name="disable_when_target_reached" value="0" checked`,
			`name="execution_date" value="2026-01-05"`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Courses</option>`, courses.ID),
			`id="enabled_1" name="enabled" value="1" checked`,
		)

	client.From(edit).Post(update, with(with(periodicForm(ldds, "Charges", "", courses), "execution_date", "2026-02-10"), "_method", "PUT")).
		AssertRedirectToRoute("periodic-entries.index")
	client.AssertDatabaseHas("periodic_entries", db.Values{"id": periodic.ID, "account_id": ldds.ID, "name": "Charges", "amount": nil, "assignment_id": nil})
	changed := stored(t, client, "Charges")
	if !changed.ExecutionDate.Equal(time.Date(2026, time.February, 10, 0, 0, 0, 0, time.UTC)) || changed.LastExecutionDate == nil || !changed.LastExecutionDate.Equal(applied) ||
		!slices.Equal(budgetIDs(changed), []int64{courses.ID}) {
		t.Errorf("got %+v, want due on 2026-02-10, last applied on %v, split over Courses", changed, applied)
	}

	client.Get(edit).AssertOK().
		AssertSee(`name="amount" value=""`).
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Courses</option>`, courses.ID))
}

func TestADisabledPeriodicEntryIsEnabledAgain(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	periodic := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		periodic.Name, periodic.Enabled = "Loyer", false
	})

	client.Get(fmt.Sprintf("/periodic-entries/%d/edit", periodic.ID)).AssertOK().
		AssertSee(`id="enabled_0" name="enabled" value="0" checked`)
	client.Post(fmt.Sprintf("/periodic-entries/%d", periodic.ID), with(periodicForm(account, "Loyer", "750"), "_method", "PUT")).
		AssertRedirectToRoute("periodic-entries.index")
	client.AssertDatabaseHas("periodic_entries", db.Values{"id": periodic.ID, "enabled": true})
}

func TestABudgetDisabledSinceLeavesThePeriodicEntryWhenSaved(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	courses := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	old := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Enabled = "Ancien budget", false })
	periodic := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		periodic.Name, periodic.Amount = "Charges", nil
	})
	for _, budget := range []models.Budget{courses, old} {
		if err := model.Attach(client.Context(), &periodic, "budgets", budget.ID); err != nil {
			t.Fatal(err)
		}
	}

	client.Get(fmt.Sprintf("/periodic-entries/%d/edit", periodic.ID)).AssertOK().
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Courses</option>`, courses.ID)).
		AssertDontSee("Ancien budget")
	client.Post(fmt.Sprintf("/periodic-entries/%d", periodic.ID), with(periodicForm(account, "Charges", "", courses), "_method", "PUT")).
		AssertRedirectToRoute("periodic-entries.index")
	if got := budgetIDs(stored(t, client, "Charges")); !slices.Equal(got, []int64{courses.ID}) {
		t.Errorf("budgets = %v, want Courses alone", got)
	}
}

func TestAnUnknownPeriodicEntryIsNotFound(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)

	client.Get("/periodic-entries/999/edit").AssertNotFound()
	client.Get("/periodic-entries/abc/edit").AssertNotFound()
	client.Post("/periodic-entries/999", with(periodicForm(account, "Loyer", "750"), "_method", "PUT")).AssertNotFound()
	client.WithHeader("HX-Request", "true").Delete("/periodic-entries/999").AssertNotFound()
	client.Delete("/periodic-entries/abc").AssertNotFound()
	client.AssertDatabaseCount("periodic_entries", 0)
}

func TestAPeriodicEntryIsRemovedAfterConfirmationItsEntriesAndBudgetsKept(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	budget := client.Create(factories.Budget)
	periodic := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) {
		periodic.Name, periodic.Amount = `Charges "maison"`, nil
	})
	if err := model.Attach(client.Context(), &periodic, "budgets", budget.ID); err != nil {
		t.Fatal(err)
	}
	kept := client.Create(factories.PeriodicEntry.For("account", account), func(periodic *models.PeriodicEntry) { periodic.Name = "Loyer" })
	made := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Flags.V = `Charges "maison"`, models.EntryFlags{models.FlagPeriodicEntry}
	})
	remove := fmt.Sprintf("/periodic-entries/%d", periodic.ID)

	client.Get("/periodic-entries").AssertOK().
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="periodic-entry-%d-actions" data-controller="overlay"`, periodic.ID),
			"<small>Editer</small>",
			fmt.Sprintf(`space-y-2" hx-confirm="Supprimer « Charges &#34;maison&#34; » ? Cette action est définitive." hx-delete="http://example.com%s" hx-swap="delete" hx-target="#periodic-entry-%d" type="button"`, remove, periodic.ID),
			`<div class="w-12 h-12 rounded-full p-2 flex justify-center items-center bg-gradient-secondary text-white">`,
			`<i class="fa-solid fa-trash-can text-[1.2rem]"></i>`,
			"<small>Supprimer</small>",
		)

	removed := client.WithHeader("HX-Request", "true").Delete(remove).AssertOK().AssertHeader("Vary", "HX-Request")
	if removed.Body != "" {
		t.Errorf("the removal answers %q, want nothing: htmx removes the item itself", removed.Body)
	}
	client.AssertDatabaseMissing("periodic_entries", db.Values{"id": periodic.ID})
	client.AssertDatabaseCount("budget_periodic_entry", 0)
	client.AssertDatabaseHas("budgets", db.Values{"id": budget.ID})
	client.AssertDatabaseHas("entries", db.Values{"id": made.ID})
	client.AssertDatabaseHas("periodic_entries", db.Values{"id": kept.ID})

	client.Delete(fmt.Sprintf("/periodic-entries/%d", kept.ID)).AssertRedirectToRoute("periodic-entries.index")
	client.AssertDatabaseCount("periodic_entries", 0)
}

func TestThePeriodicEntriesAreSearchedByStateNameAndType(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget)
	balance := func(name string, enabled bool) {
		client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name, periodic.Enabled = name, enabled })
	}
	provision := func(name string, enabled bool) {
		periodic := client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) {
			periodic.Name, periodic.Amount, periodic.Enabled = name, nil, enabled
		})
		if err := model.Attach(client.Context(), &periodic, "budgets", budget.ID); err != nil {
			t.Fatal(err)
		}
	}
	balance("Loyer", true)
	balance("Taux 100%", true)
	balance("Épargne_vacances", true)
	provision("Épargne vacances", true)
	provision("Charges", true)
	balance("Ancien loyer", false)
	provision("Anciennes charges", false)
	// Neither type, as pyxis's repository: the rules refuse an amount with budgets, only older data holds one.
	both := client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name = "Incohérente" })
	if err := model.Attach(client.Context(), &both, "budgets", budget.ID); err != nil {
		t.Fatal(err)
	}
	active := []string{"Charges", "Épargne vacances", "Épargne_vacances", "Incohérente", "Loyer", "Taux 100%"}

	for _, search := range []struct {
		query string
		want  []string
	}{
		{"", active},
		{"?enabled=no", []string{"Ancien loyer", "Anciennes charges"}},
		{"?enabled=all", []string{"Ancien loyer", "Anciennes charges", "Charges", "Épargne vacances", "Épargne_vacances", "Incohérente", "Loyer", "Taux 100%"}},
		{"?enabled=all&name=LOYER", []string{"Ancien loyer", "Loyer"}},
		{"?name=100%25", []string{"Taux 100%"}},
		{"?name=e_v", []string{"Épargne_vacances"}},
		{"?type=spent", []string{"Épargne_vacances", "Loyer", "Taux 100%"}},
		{"?type=forecast", []string{"Charges", "Épargne vacances"}},
		{"?enabled=all&type=forecast&name=charges", []string{"Anciennes charges", "Charges"}},
		{"?enabled=maybe&name=&type=", active},
		{"?name=Assurance", nil},
	} {
		client.Get("/periodic-entries"+search.query).AssertOK().
			AssertViewWhere("PeriodicEntries", func(periodicEntries []models.PeriodicEntry) bool {
				var names []string
				for _, periodic := range periodicEntries {
					names = append(names, periodic.Name)
				}
				if !slices.Equal(names, search.want) {
					t.Errorf("/periodic-entries%s listed %q, want %q", search.query, names, search.want)
				}
				return true
			})
	}
}

func TestThePeriodicEntriesSearchFormShowsTheSearchOfThePage(t *testing.T) {
	client := tests.New(t)

	client.Get("/periodic-entries").AssertOK().
		AssertSee(`<button class="space-x-2 flex items-center" data-action="search-form#toggle" data-menu-action data-search-form-target="action" type="button">`).
		AssertSee(`<form method="GET" action="http://example.com/periodic-entries" hx-get="http://example.com/periodic-entries" hx-target="#periodic-entries" hx-swap="outerHTML" hx-push-url="true"`).
		AssertSeeInOrder("Active", "Tout", "Oui", "Non", "Nom", "Type", "Tout", "Provision", "Dépense", "Retour", "Chercher").
		AssertSee(`<input type="radio" id="enabled_yes" name="enabled" value="yes" checked`).
		AssertSee(`<input type="radio" id="type_" name="type" value="" checked`)

	client.Get("/periodic-entries?enabled=no&name=loy&type=spent").AssertOK().
		AssertSee(`<input type="radio" id="enabled_no" name="enabled" value="no" checked`).
		AssertDontSee(`value="yes" checked`).
		AssertSee(`<input type="text" id="name" name="name" value="loy"`).
		AssertSee(`<input type="radio" id="type_spent" name="type" value="spent" checked`).
		AssertDontSee(`value="" checked`)
}

func TestAnHtmxSearchOfPeriodicEntriesAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.PeriodicEntry, func(periodic *models.PeriodicEntry) { periodic.Name = "Loyer" })

	client.WithHeader("HX-Request", "true").Get("/periodic-entries?name=loy").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<ul id="periodic-entries"`).
		AssertSee("Loyer").
		AssertDontSee("<html").
		AssertDontSee(`data-search-form-target="panel"`)

	client.Get("/periodic-entries").AssertHeader("Vary", "HX-Request").AssertSee("<html")
}
