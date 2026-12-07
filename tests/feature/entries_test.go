package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheEntriesListShowsEachEntryWithItsDateAmountTypeAndAccount(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	spending := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount = "Boulangerie", -1250
		entry.CreatedAt = time.Date(2025, time.September, 9, 18, 39, 0, 0, time.UTC)
	})
	provision := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount, entry.BudgetID = "Provision courses", 30000, &budget.ID
		entry.CreatedAt = time.Date(2025, time.September, 1, 8, 0, 0, 0, time.UTC)
	})

	client.Get("/entries").AssertOK().AssertViewIs("entries.index").
		AssertSee("<title>Entrées · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Entrées</h1>`).
		AssertSee(`<i class="fa-solid fa-cash-register"></i>`).
		AssertSeeInOrder(
			fmt.Sprintf(`<li id="entry-%d">`, spending.ID),
			"<span>Boulangerie</span>",
			`<div class="flex-none" data-controller="tooltip" data-tooltip-placement-value="left">`,
			`<small class="text-muted">9 sept. 2025, 20:39</small>`,
			fmt.Sprintf(`<div id="entry-%d-date-tooltip"`, spending.ID),
			"<small>Date de valeur</small>",
			`<span class="text-secondary">-12.50 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-primary">`,
			`<i class="fa-solid fa-leaf"></i>`,
			`<span class="leading-3.5">Balance</span>`,
			"<small>Type</small>",
			`<small class="space-x-1 inline-flex items-center text-muted">`,
			`<i class="fa-solid fa-bank"></i>`,
			`<span class="leading-3.5">Livret A</span>`,
			"<small>Compte</small>",
			fmt.Sprintf(`<li id="entry-%d">`, provision.ID),
			"<span>Provision courses</span>",
			`<small class="text-muted">1 sept. 2025, 10:00</small>`,
			`<span class="text-success">300.00 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-secondary">`,
			`<i class="fa-solid fa-shield-halved"></i>`,
			`<span class="leading-3.5">Provision</span>`,
			"<small>Courses</small>",
			`<span class="leading-3.5">Livret A</span>`,
		).
		AssertDontSee("Aucune donnée").
		AssertDontSee(`aria-label="Pagination"`)
}

// dated makes one entry without flag per date, named after its position, from the newest.
func dated(client *laraveltest.Client, dates ...time.Time) []models.Entry {
	entries := make([]models.Entry, len(dates))
	for i, at := range dates {
		entries[i] = client.Create(factories.Entry, func(entry *models.Entry) {
			entry.Name, entry.CreatedAt = fmt.Sprintf("Entrée %d", i+1), at
		})
	}

	return entries
}

func TestTheEntriesAreListedNewestFirstSixPerPage(t *testing.T) {
	client := tests.New(t)
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	var dates []time.Time
	for i := range 8 {
		dates = append(dates, day.AddDate(0, 0, -i))
	}
	dated(client, dates[1:]...)
	// Created last but older than Entrée 1, as an entry entered after the fact.
	client.Create(factories.Entry, func(entry *models.Entry) { entry.Name, entry.CreatedAt = "Entrée 0", dates[0] })

	client.Get("/entries").AssertOK().
		AssertSeeInOrder("Entrée 0", "Entrée 1", "Entrée 2", "Entrée 3", "Entrée 4", "Entrée 5").
		AssertDontSee("Entrée 6").
		AssertSeeInOrder(
			`<nav role="navigation" aria-label="Pagination">`,
			`<span aria-disabled="true" class="flex items-center justify-center px-3 py-2 text-muted cursor-not-allowed"><i class="fa-solid fa-arrow-left"></i></span>`,
			`<span aria-current="page" class="flex items-center justify-center px-3 py-2 bg-gradient-primary text-white font-medium rounded">1</span>`,
			`<a href="http://example.com/entries?page=2" class="flex items-center justify-center px-3 py-2 text-white hover:text-primary hover:bg-blue-50 transition-colors duration-200">2</a>`,
			`<a href="http://example.com/entries?page=2" rel="next" class="flex items-center justify-center px-3 py-2 text-white hover:text-primary hover:bg-blue-50 transition-colors duration-200"><i class="fa-solid fa-arrow-right"></i></a>`,
		)

	client.Get("/entries?page=2").AssertOK().
		AssertSeeInOrder("Entrée 6", "Entrée 7").
		AssertDontSee("Entrée 5").
		AssertSeeInOrder(
			`<a href="http://example.com/entries?page=1" rel="prev"`,
			`<i class="fa-solid fa-arrow-left"></i></a>`,
			`<a href="http://example.com/entries?page=1" class=`,
			`bg-gradient-primary text-white font-medium rounded">2</span>`,
			`text-muted cursor-not-allowed"><i class="fa-solid fa-arrow-right"></i></span>`,
		)
}

func TestEntriesOfTheSameMomentKeepTheirOrderAcrossPages(t *testing.T) {
	client := tests.New(t)
	at := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	entries := dated(client, at, at, at, at, at, at, at)

	client.Get("/entries").AssertOK().
		AssertSeeInOrder("Entrée 7", "Entrée 6", "Entrée 5", "Entrée 4", "Entrée 3", "Entrée 2").
		AssertDontSee(fmt.Sprintf(`<li id="entry-%d">`, entries[0].ID))
	client.Get("/entries?page=2").AssertOK().
		AssertSee(fmt.Sprintf(`<li id="entry-%d">`, entries[0].ID)).
		AssertDontSee("Entrée 2")
}

func TestTheEntriesListLeavesOutTheFlaggedEntries(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = "Courses" })
	for _, flag := range []models.EntryFlag{models.FlagBalance, models.FlagTransfer, models.FlagPeriodicEntry, models.FlagHidden} {
		client.Create(factories.Entry, func(entry *models.Entry) {
			entry.Name, entry.Flags.V = "Étiquetée "+string(flag), models.EntryFlags{flag}
		})
	}

	client.Get("/entries").AssertOK().
		AssertSee("<span>Courses</span>").
		AssertDontSee("Étiquetée")
}

func TestTheEntriesListSaysWhenThereIsNoEntry(t *testing.T) {
	client := tests.New(t)

	client.Get("/entries").AssertOK().
		AssertSee("Aucune donnée").
		AssertDontSee(`aria-label="Pagination"`)
}

func TestAWrongPageReadsAsTheFirstAndOnePastTheLastIsEmpty(t *testing.T) {
	client := tests.New(t)
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	dated(client, day, day.AddDate(0, 0, -1), day.AddDate(0, 0, -2), day.AddDate(0, 0, -3), day.AddDate(0, 0, -4), day.AddDate(0, 0, -5), day.AddDate(0, 0, -6))

	for _, page := range []string{"abc", "0", "-3"} {
		client.Get("/entries?page=" + page).AssertOK().
			AssertSee("Entrée 1").
			AssertSee(`bg-gradient-primary text-white font-medium rounded">1</span>`)
	}
	client.Get("/entries?page=3").AssertOK().
		AssertSee("Aucune donnée").
		AssertDontSee("<span>Entrée")
}

func TestAnHtmxPageAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = "Courses" })

	client.WithHeader("HX-Request", "true").Get("/entries?page=1").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<div id="entries">`).
		AssertSee("<span>Courses</span>").
		AssertDontSee("<html")

	client.Get("/entries").AssertHeader("Vary", "HX-Request").
		AssertSee("<html").
		AssertSee(`<div class="mt-4 flex justify-center items-center" hx-boost="true" hx-target="#entries" hx-swap="outerHTML">`)
}

func TestTheEntriesListLinksToTheNewEntryFormAndToEachEntryActions(t *testing.T) {
	client := tests.New(t)
	entry := client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = "Courses" })

	client.Get("/entries").AssertOK().
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/entries/create">`).
		AssertSee(fmt.Sprintf(`data-overlay-trigger-long-press-target-value="entry-%d-actions"`, entry.ID)).
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="entry-%d-actions" data-controller="overlay"`, entry.ID),
			`<h3 class="text-xl text-center p-2">Courses</h3>`,
			fmt.Sprintf(`href="http://example.com/entries/%d/edit"`, entry.ID),
			"<small>Editer</small>",
		)
}

// entryForm is the form of an entry, the assignment left out when blank.
func entryForm(account models.Account, name, amount string, budget *models.Budget, assignment *models.Assignment) url.Values {
	form := url.Values{"account": {fmt.Sprint(account.ID)}, "name": {name}, "amount": {amount}, "budget": {""}}
	if budget != nil {
		form.Set("budget", fmt.Sprint(budget.ID))
	}
	if assignment != nil {
		form.Set("assignment", fmt.Sprint(assignment.ID))
	}

	return form
}

// funding makes an assignment of the account holding cents, without target.
func funding(client *laraveltest.Client, account models.Account, name string, cents int64) models.Assignment {
	return client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = name, cents, nil
	})
}

func TestTheNewEntryFormOffersTheActiveAccountsAndBudgetsAndTheFirstAccountsAssignments(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	closed := client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })
	groceries := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	old := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Enabled = "Ancien budget", false })
	holidays := funding(client, ldds, "Vacances", 10000)
	works := funding(client, livretA, "Travaux", 10000)

	client.Get("/entries/create").AssertOK().AssertViewIs("entries.form").
		AssertSee("<title>Entrées · Pyxis</title>").
		AssertSee(`<i class="fa-solid fa-cash-register"></i>`).
		AssertSee(`<p class="text-muted text-sm leading-4">Ajouter</p>`).
		AssertSee(`href="http://example.com/entries"`).
		AssertSee(`action="http://example.com/entries"`).
		AssertSeeInOrder(
			`<span>Compte</span>`,
			`<select id="account" name="account" required hx-get="http://example.com/entries/create" hx-swap="outerHTML" hx-target="#assignment-field"`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>LDDS</option>`, ldds.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Livret A</option>`, livretA.ID),
			"</select>",
			`<span>Nom</span>`,
			`<input type="text" id="name" name="name" value="" required`,
			`<span>Budget</span>`,
			`<select id="budget" name="budget"`,
			`<option value="" class="text-white/30">-- Pas de budget --</option>`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Courses</option>`, groceries.ID),
			"</select>",
			`<span>Montant</span>`,
			`<input type="number" step="0.01" id="amount" name="amount" value="" required`,
			`<div id="assignment-field">`,
			`<span>Affectation à utiliser</span>`,
			`<select id="assignment" name="assignment"`,
			`<option value="" class="text-white/30">-- Pas d&#39;affectation --</option>`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Vacances</option>`, holidays.ID),
			"</select>",
			`<span class="text-white">Valider</span>`,
		).
		AssertDontSee(fmt.Sprintf(`value="%d" class="text-gray-900 bg-white">Travaux`, works.ID)).
		AssertDontSee(fmt.Sprintf(`value="%d"`, closed.ID)).
		AssertDontSee(fmt.Sprintf(`value="%d" class="text-gray-900 bg-white">Ancien budget`, old.ID)).
		AssertDontSee(`name="_method"`)
}

func TestTheAssignmentFieldFollowsTheAccount(t *testing.T) {
	client := tests.New(t)
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	funding(client, ldds, "Vacances", 10000)
	works := funding(client, livretA, "Travaux", 10000)

	client.WithHeader("HX-Request", "true").Get(fmt.Sprintf("/entries/create?account=%d", livretA.ID)).AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSeeInOrder(`<div id="assignment-field">`, fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Travaux</option>`, works.ID)).
		AssertDontSee("Vacances").
		AssertDontSee(`id="account"`).
		AssertDontSee("<html")

	// Without JavaScript, the same URL is the whole form for that account.
	client.Get(fmt.Sprintf("/entries/create?account=%d", livretA.ID)).AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, livretA.ID)).
		AssertSee("Travaux").
		AssertDontSee("Vacances")

	// A blank account has no assignment.
	client.WithHeader("HX-Request", "true").Get("/entries/create?account=").AssertOK().
		AssertSee(`<div id="assignment-field">`).
		AssertDontSee("Travaux").
		AssertDontSee("Vacances")
}

func TestAnEntryIsEnteredAsASpendingOrAProvision(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })

	// A flag sent with the form is not stored: only the application flags its entries.
	client.From("/entries/create").Post("/entries", with(entryForm(account, "Boulangerie", "-12.5", nil, nil), "flags[]", string(models.FlagBalance))).
		AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"account_id": account.ID, "name": "Boulangerie", "amount": -1250, "budget_id": nil, "assignment_id": nil})

	client.From("/entries/create").Post("/entries", entryForm(account, "Provision courses", "300", &budget, nil)).
		AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"account_id": account.ID, "name": "Provision courses", "amount": 30000, "budget_id": budget.ID})

	client.Get("/entries").AssertOK().
		AssertSeeInOrder("<span>Provision courses</span>", "<span>Boulangerie</span>")
	unflagged, err := db.Table("entries").WhereJSONLength("flags", "=", 0).Count(client.Context())
	if err != nil || unflagged != 2 {
		t.Fatalf("entries without flag = %d, %v; want 2", unflagged, err)
	}
}

func TestAnEntryNeedsAnActiveAccountANameAnAmountOtherThanZeroAndAnActiveBudget(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })
	disabled := client.Create(factories.Budget, func(budget *models.Budget) { budget.Enabled = false })
	for _, tc := range []struct {
		account, name, amount, budget, field, message string
	}{
		{"", "Courses", "-10", "", "account", "Le choix sélectionné est invalide."},
		{fmt.Sprint(closed.ID), "Courses", "-10", "", "account", "Le choix sélectionné est invalide."},
		{"999", "Courses", "-10", "", "account", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), "", "-10", "", "name", "Cette valeur ne doit pas être vide."},
		{fmt.Sprint(account.ID), strings.Repeat("a", 256), "-10", "", "name", "Cette chaîne est trop longue. Elle doit avoir au maximum 255 caractères."},
		{fmt.Sprint(account.ID), "Courses", "0", "", "amount", "Cette valeur ne doit pas être égale à 0."},
		{fmt.Sprint(account.ID), "Courses", "-0.00", "", "amount", "Cette valeur ne doit pas être égale à 0."},
		{fmt.Sprint(account.ID), "Courses", "-12.345", "", "amount", "Veuillez saisir un montant valide."},
		{fmt.Sprint(account.ID), "Courses", "-10", fmt.Sprint(disabled.ID), "budget", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), "Courses", "-10", "999", "budget", "Le choix sélectionné est invalide."},
	} {
		client.From("/entries/create").
			Post("/entries", url.Values{"account": {tc.account}, "name": {tc.name}, "amount": {tc.amount}, "budget": {tc.budget}}).
			AssertRedirectBackWithErrors(tc.field).
			AssertSee(tc.message).
			AssertSee(`id="amount" name="amount" value="` + tc.amount + `" required`)
	}

	client.AssertDatabaseCount("entries", 0)
	// 255 accented characters are 255 characters.
	client.From("/entries/create").Post("/entries", url.Values{"account": {fmt.Sprint(account.ID)}, "name": {strings.Repeat("é", 255)}, "amount": {"-10"}}).
		AssertRedirectToRoute("entries.index")
}

func TestAnEntryDrawsOnAnAssignmentOfItsAccountWithinItsBalance(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := funding(client, account, "Vacances", 10000)
	enter := func(name, amount string) *webtest.Response {
		return client.From("/entries/create").Post("/entries", entryForm(account, name, amount, nil, &assignment))
	}

	enter("Trop", "-200").AssertRedirectBackWithErrors("amount").
		AssertSee("Le montant de l&#39;affectation doit être inférieur ou égal au montant restant de l&#39;affectation : 100.00 €.").
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Vacances</option>`, assignment.ID))
	enter("Hôtel", "-50").AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"name": "Hôtel", "amount": -5000, "assignment_id": assignment.ID})
	enter("Train", "-50").AssertRedirectToRoute("entries.index")
	enter("Un centime", "-0.01").AssertRedirectBackWithErrors("amount").
		AssertSee("montant restant de l&#39;affectation : 0.00 €.")
	// A positive entry adds to the assignment.
	enter("Remboursement", "20").AssertRedirectToRoute("entries.index")
	enter("Taxi", "-20").AssertRedirectToRoute("entries.index")

	client.AssertDatabaseCount("entries", 4)
	client.AssertDatabaseMissing("entries", db.Values{"name": "Trop"})
}

func TestAnEntryDrawsOnNoOtherAccountsAssignmentAndNotForAProvision(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	other := funding(client, client.Create(factories.Account), "Ailleurs", 100000)
	assignment := funding(client, account, "Vacances", 100000)
	budget := client.Create(factories.Budget)

	client.From("/entries/create").Post("/entries", entryForm(account, "Hôtel", "-50", nil, &other)).
		AssertRedirectBackWithErrors("assignment").
		AssertSee("Le choix sélectionné est invalide.").
		AssertDontSee("montant restant")
	client.From("/entries/create").Post("/entries", with(entryForm(account, "Hôtel", "-50", nil, nil), "assignment", "999")).
		AssertRedirectBackWithErrors("assignment").
		AssertSee("Le choix sélectionné est invalide.")
	client.From("/entries/create").Post("/entries", entryForm(account, "Hôtel", "-50", &budget, &assignment)).
		AssertRedirectBackWithErrors("assignment").
		AssertSee("Une affectation ne peut être utilisée que pour une entrée sans budget.")

	client.AssertDatabaseCount("entries", 0)
}

func TestAnEntryIsChanged(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	at := time.Date(2025, time.September, 9, 18, 39, 0, 0, time.UTC)
	entry := client.Create(factories.Entry.For("account", livretA), func(entry *models.Entry) {
		entry.Name, entry.Amount, entry.BudgetID, entry.CreatedAt = "Boulangerie", -1250, &budget.ID, at
	})
	edit, update := fmt.Sprintf("/entries/%d/edit", entry.ID), fmt.Sprintf("/entries/%d", entry.ID)

	client.Get(edit).AssertOK().AssertViewIs("entries.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Boulangerie</p>`).
		AssertSee(fmt.Sprintf(`action="http://example.com/entries/%d"`, entry.ID)).
		AssertSee(`<input type="hidden" name="_method" value="PUT">`).
		AssertSeeInOrder(
			`<select id="account" name="account" required`+"\n",
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, livretA.ID),
			`value="Boulangerie"`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Courses</option>`, budget.ID),
			`<input type="number" step="0.01" id="amount" name="amount" value="-12.50" required`,
		).
		AssertDontSee(`hx-target="#assignment-field"`).
		AssertDontSee("Affectation à utiliser")

	client.From(edit).Post(update, with(entryForm(ldds, "Boulangerie du coin", "-13", nil, nil), "_method", "PUT")).
		AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"id": entry.ID, "account_id": ldds.ID, "name": "Boulangerie du coin", "amount": -1300, "budget_id": nil})
	changed, err := model.Find[models.Entry](client.Context(), entry.ID)
	if err != nil || !changed.CreatedAt.Equal(at) {
		t.Fatalf("created_at = %v, %v; want %v, its date kept", changed.CreatedAt, err, at)
	}

	client.From(edit).Post(update, with(entryForm(ldds, "", "0", nil, nil), "_method", "PUT")).
		AssertRedirectBackWithErrors("name", "amount").
		AssertSee(`<p class="text-muted text-sm leading-4">Boulangerie du coin</p>`)
}

func TestAChangedEntryKeepsItsAssignmentWithinItsBalance(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := funding(client, account, "Vacances", 100000)
	other := funding(client, account, "Voiture", 100000)
	entry := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount, entry.AssignmentID = "Hôtel", -15000, &assignment.ID
	})
	edit, update := fmt.Sprintf("/entries/%d/edit", entry.ID), fmt.Sprintf("/entries/%d", entry.ID)

	// The stored -150 leaves the balance of 850 first: up to -1 000.
	client.From(edit).Post(update, with(entryForm(account, "Hôtel", "-1000.01", nil, nil), "_method", "PUT")).
		AssertRedirectBackWithErrors("amount").
		AssertSee("montant restant de l&#39;affectation : 1 000.00 €.")
	client.From(edit).Post(update, with(entryForm(account, "Hôtel", "-400", nil, &other), "_method", "PUT")).
		AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"id": entry.ID, "amount": -40000, "assignment_id": assignment.ID})
	client.Get("/assignments").AssertOK().
		AssertSeeInOrder("Vacances", `<span class="text-success">600.00 €</span>`, "Voiture", `<span class="text-success">1 000.00 €</span>`)
}

func TestALinkedEntryTakesNoBudgetAndStaysOnItsAccount(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	another := client.Create(factories.Account)
	budget := client.Create(factories.Budget)
	assignment := funding(client, account, "Vacances", 100000)
	linked := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount, entry.AssignmentID = "Hôtel", -15000, &assignment.ID
	})
	free := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Name, entry.Amount = "Courses", -5000 })
	change := func(entry models.Entry, form url.Values) *webtest.Response {
		return client.From(fmt.Sprintf("/entries/%d/edit", entry.ID)).Post(fmt.Sprintf("/entries/%d", entry.ID), with(form, "_method", "PUT"))
	}

	change(linked, entryForm(account, "Hôtel", "-150", &budget, nil)).
		AssertRedirectBackWithErrors("budget").
		AssertSee("Une affectation ne peut être utilisée que pour une entrée sans budget.")
	change(linked, entryForm(another, "Hôtel", "-150", nil, nil)).
		AssertRedirectBackWithErrors("account").
		AssertSee("L&#39;affectation doit appartenir au compte sélectionné.")
	client.AssertDatabaseHas("entries", db.Values{"id": linked.ID, "account_id": account.ID, "budget_id": nil})

	change(free, entryForm(another, "Courses", "-50", &budget, nil)).AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"id": free.ID, "account_id": another.ID, "budget_id": budget.ID})
}

func TestAFlaggedEntryIsNeitherChangedNorRemoved(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	entry := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount, entry.Flags.V = "Équilibrage", -5000, models.EntryFlags{models.FlagBalance}
	})

	client.Get(fmt.Sprintf("/entries/%d/edit", entry.ID)).AssertForbidden().
		AssertSee("Une entrée étiquetée ne peut être ni modifiée ni supprimée.")
	client.Post(fmt.Sprintf("/entries/%d", entry.ID), with(entryForm(account, "Changée", "-10", nil, nil), "_method", "PUT")).
		AssertForbidden()
	client.WithHeader("HX-Request", "true").Delete(fmt.Sprintf("/entries/%d", entry.ID)).AssertForbidden()
	client.Delete(fmt.Sprintf("/entries/%d", entry.ID)).AssertForbidden()
	client.AssertDatabaseHas("entries", db.Values{"id": entry.ID, "name": "Équilibrage", "amount": -5000})
}

func TestAnUnknownEntryIsNotFound(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)

	client.Get("/entries/999/edit").AssertNotFound()
	client.Get("/entries/abc/edit").AssertNotFound()
	client.Post("/entries/999", with(entryForm(account, "Courses", "-10", nil, nil), "_method", "PUT")).AssertNotFound()
	client.WithHeader("HX-Request", "true").Delete("/entries/999").AssertNotFound()
	client.Delete("/entries/abc").AssertNotFound()
	client.AssertDatabaseCount("entries", 0)
}

func TestAnEntryIsRemovedAfterConfirmationAndTheBalanceReloaded(t *testing.T) {
	client := tests.New(t)
	entry := client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = `Courses "bio"` })
	kept := client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = "Loyer" })
	remove := fmt.Sprintf("/entries/%d", entry.ID)

	client.Get("/entries").AssertOK().
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="entry-%d-actions" data-controller="overlay"`, entry.ID),
			"<small>Editer</small>",
			fmt.Sprintf(`space-y-2" hx-confirm="Supprimer « Courses &#34;bio&#34; » ? Cette action est définitive." hx-delete="http://example.com%s" hx-swap="delete" hx-target="#entry-%d" type="button"`, remove, entry.ID),
			`<div class="w-12 h-12 rounded-full p-2 flex justify-center items-center bg-gradient-secondary text-white">`,
			`<i class="fa-solid fa-trash-can text-[1.2rem]"></i>`,
			"<small>Supprimer</small>",
		)

	removed := client.WithHeader("HX-Request", "true").Delete(remove).AssertOK().
		AssertHeader("HX-Trigger", "balance-changed").AssertHeader("Vary", "HX-Request")
	if removed.Body != "" {
		t.Errorf("the removal answers %q, want nothing: htmx removes the item itself", removed.Body)
	}
	client.AssertDatabaseMissing("entries", db.Values{"id": entry.ID})
	client.AssertDatabaseHas("entries", db.Values{"id": kept.ID})

	client.Delete(fmt.Sprintf("/entries/%d", kept.ID)).AssertRedirectToRoute("entries.index")
	client.AssertDatabaseCount("entries", 0)
}

func TestARemovedEntryGivesItsAmountBackToItsAssignment(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := funding(client, account, "Vacances", 10000)
	enter := func(name, amount string) *webtest.Response {
		return client.From("/entries/create").Post("/entries", entryForm(account, name, amount, nil, &assignment))
	}
	enter("Hôtel", "-80").AssertRedirectToRoute("entries.index")
	hotel, err := model.Query[models.Entry]().Where("name", "=", "Hôtel").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	enter("Train", "-50").AssertRedirectBackWithErrors("amount").AssertSee("montant restant de l&#39;affectation : 20.00 €.")
	client.Delete(fmt.Sprintf("/entries/%d", hotel.ID)).AssertRedirectToRoute("entries.index")
	enter("Train", "-50").AssertRedirectToRoute("entries.index")
	client.AssertDatabaseHas("entries", db.Values{"name": "Train", "assignment_id": assignment.ID})
}

// listed are the names of the entries a page of the list shows, in order.
func listed(t *testing.T, client *laraveltest.Client, query string) []string {
	t.Helper()
	var names []string
	client.Get("/entries"+query).AssertOK().
		AssertViewWhere("Entries", func(entries *pagination.Paginator[models.Entry]) bool {
			for _, entry := range entries.Items() {
				names = append(names, entry.Name)
			}
			return true
		})

	return names
}

func TestTheEntriesAreSearchedByNameTypeAccountAndBudget(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	vacances := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	impots := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Impôts" })
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	for i, entry := range []struct {
		name    string
		account models.Account
		budget  *models.Budget
	}{
		{"Courses 100%", livretA, nil},
		{"Courses_bio", ldds, nil},
		{"Hôtel", livretA, &vacances},
		{"Train", ldds, &vacances},
		{"Taxe foncière", livretA, &impots},
	} {
		client.Create(factories.Entry.For("account", entry.account), func(created *models.Entry) {
			created.Name, created.CreatedAt = entry.name, day.Add(-time.Duration(i)*time.Hour)
			if entry.budget != nil {
				created.BudgetID = &entry.budget.ID
			}
		})
	}
	all := []string{"Courses 100%", "Courses_bio", "Hôtel", "Train", "Taxe foncière"}

	for _, search := range []struct {
		query string
		want  []string
	}{
		{"", all},
		{"?name=COURSES", []string{"Courses 100%", "Courses_bio"}},
		{"?name=100%25", []string{"Courses 100%"}},
		{"?name=s_b", []string{"Courses_bio"}},
		{"?type=forecast", []string{"Hôtel", "Train", "Taxe foncière"}},
		{"?type=spent", []string{"Courses 100%", "Courses_bio"}},
		{"?type=", all},
		{"?type=other", all},
		{fmt.Sprintf("?account=%d", ldds.ID), []string{"Courses_bio", "Train"}},
		{fmt.Sprintf("?budget=%d", vacances.ID), []string{"Hôtel", "Train"}},
		{fmt.Sprintf("?account=%d&budget=%d", livretA.ID, vacances.ID), []string{"Hôtel"}},
		{fmt.Sprintf("?account=%d&type=spent&name=courses", livretA.ID), []string{"Courses 100%"}},
		{"?account=abc&budget=", all},
		{"?account=999", nil},
		{"?name=Voiture", nil},
	} {
		if names := listed(t, client, search.query); !slices.Equal(names, search.want) {
			t.Errorf("/entries%s listed %q, want %q", search.query, names, search.want)
		}
	}
}

func TestTheEntriesAreSearchedByFlagsEachShownAsABadge(t *testing.T) {
	client := tests.New(t)
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	for i, entry := range []struct {
		name  string
		flags models.EntryFlags
	}{
		{"Courses", nil},
		{"Équilibrage LDDS", models.EntryFlags{models.FlagBalance}},
		{"Virement", models.EntryFlags{models.FlagTransfer}},
		{"Loyer", models.EntryFlags{models.FlagPeriodicEntry, models.FlagHidden}},
	} {
		client.Create(factories.Entry, func(created *models.Entry) {
			created.Name, created.Flags.V, created.CreatedAt = entry.name, entry.flags, day.Add(-time.Duration(i)*time.Hour)
		})
	}

	for _, search := range []struct {
		query string
		want  []string
	}{
		{"", []string{"Courses"}},
		{"?flags[]=all", []string{"Courses", "Équilibrage LDDS", "Virement", "Loyer"}},
		{"?flags[]=all&flags[]=none", []string{"Courses"}},
		{"?flags[]=all&flags[]=balance", []string{"Équilibrage LDDS"}},
		{"?flags[]=all&flags[]=none&flags[]=hidden", []string{"Courses", "Loyer"}},
		{"?flags[]=all&flags[]=transfert&flags[]=periodic_entry", []string{"Virement", "Loyer"}},
		{"?flags[]=balance", []string{"Équilibrage LDDS"}},
		{"?flags[]=all&flags[]=unknown", nil},
	} {
		if names := listed(t, client, search.query); !slices.Equal(names, search.want) {
			t.Errorf("/entries%s listed %q, want %q", search.query, names, search.want)
		}
	}

	badge := `<div class="flex bg-gradient-primary rounded-3xl px-2 text-black/75"><small>%s</small></div>`
	client.Get("/entries?flags[]=all").AssertOK().
		AssertSeeInOrder("<span>Équilibrage LDDS</span>", fmt.Sprintf(badge, "Équilibrage")).
		AssertSeeInOrder("<span>Virement</span>", fmt.Sprintf(badge, "Transfert")).
		AssertSeeInOrder("<span>Loyer</span>", fmt.Sprintf(badge, "Entrée périodique"), fmt.Sprintf(badge, "Caché"))
	client.Get("/entries").AssertOK().AssertDontSee("rounded-3xl px-2 text-black/75")
}

func TestTheEntriesSearchFormShowsTheSearchOfThePage(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })
	vacances := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Enabled = "Ancien budget", false })
	option := func(value any, label string, selected bool) string {
		if selected {
			return fmt.Sprintf(`<option value="%v" class="text-gray-900 bg-white" selected>%s</option>`, value, label)
		}
		return fmt.Sprintf(`<option value="%v" class="text-gray-900 bg-white">%s</option>`, value, label)
	}

	client.Get("/entries").AssertOK().
		AssertSee(`<button class="space-x-2 flex items-center" data-action="search-form#toggle" data-menu-action data-search-form-target="action" type="button">`).
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/entries/create">`).
		AssertSee(`<form method="GET" action="http://example.com/entries" hx-get="http://example.com/entries" hx-target="#entries" hx-swap="outerHTML" hx-push-url="true"`).
		AssertSeeInOrder(
			`<span>Nom</span>`, `<input type="text" id="name" name="name" value=""`,
			`<span>Type</span>`,
			`<input type="radio" id="type_" name="type" value="" checked`, `<label for="type_"`, "Tout</label>",
			`<input type="radio" id="type_forecast" name="type" value="forecast"`, "Provision</label>",
			`<input type="radio" id="type_spent" name="type" value="spent"`, "Dépense</label>",
			`<input type="hidden" name="flags[]" value="all">`,
			`<label for="flags"`, `<span>Étiquettes</span>`,
			`<select id="flags" name="flags[]" multiple`+"\n",
			option("none", "Sans étiquette", true), option("balance", "Équilibrage", false), option("transfert", "Transfert", false),
			option("periodic_entry", "Entrée périodique", false), option("hidden", "Caché", false),
			"</select>",
			`<span>Compte</span>`, `<option value="" class="text-white/30">Tout</option>`,
			option(ldds.ID, "LDDS", false), option(livretA.ID, "Livret A", false), "</select>",
			`<span>Budget</span>`, `<option value="" class="text-white/30">Tout</option>`,
			option(vacances.ID, "Vacances", false), "</select>",
			"Retour", "Chercher",
		).
		AssertDontSee("Compte clos").
		AssertDontSee("Ancien budget")

	client.Get(fmt.Sprintf("/entries?name=bio&type=spent&flags[]=all&flags[]=balance&flags[]=hidden&account=%d&budget=%d", livretA.ID, vacances.ID)).AssertOK().
		AssertSee(`<input type="text" id="name" name="name" value="bio"`).
		AssertSee(`<input type="radio" id="type_spent" name="type" value="spent" checked`).
		AssertSee(`<input type="radio" id="type_" name="type" value=""` + "\n").
		AssertSee(option("none", "Sans étiquette", false)).
		AssertSee(option("balance", "Équilibrage", true)).
		AssertSee(option("hidden", "Caché", true)).
		AssertSee(option(livretA.ID, "Livret A", true)).
		AssertSee(option(vacances.ID, "Vacances", true))

	client.Get("/entries?flags[]=all").AssertOK().AssertDontSee(" selected>")
}

func TestTheSearchIsKeptAcrossThePagesAndAnHtmxSearchAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	for i := range 7 {
		client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
			entry.Name, entry.CreatedAt, entry.Flags.V = fmt.Sprintf("Virement %d", i+1), day.AddDate(0, 0, -i), models.EntryFlags{models.FlagTransfer}
		})
	}
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Name = "Courses" })
	search := fmt.Sprintf("/entries?name=virement&flags[]=all&flags[]=transfert&account=%d", account.ID)
	linked := fmt.Sprintf("http://example.com/entries?name=virement&amp;flags%%5B%%5D=all&amp;flags%%5B%%5D=transfert&amp;account=%d", account.ID)

	client.WithHeader("HX-Request", "true").Get(search).AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<div id="entries">`).
		AssertSeeInOrder("Virement 1", "Virement 6").
		AssertDontSee("Virement 7").
		AssertDontSee("Courses").
		AssertDontSee("<html").
		AssertDontSee(`data-search-form-target="panel"`).
		AssertSee(fmt.Sprintf(`<a href="%s&amp;page=2" rel="next"`, linked))

	client.Get(search + "&page=2").AssertOK().
		AssertSee("Virement 7").
		AssertDontSee("Virement 6").
		AssertSee(fmt.Sprintf(`<a href="%s&amp;page=1" rel="prev"`, linked))
}
