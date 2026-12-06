package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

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
		AssertDontSee("%</span>")
}

func TestTheAssignmentsListShowsNoProgressWithoutTarget(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Assignment, func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Sans objectif", 160000, nil
	})

	client.Get("/assignments").AssertOK().
		AssertSee(`<span class="text-success">1 600.00 €</span>`).
		AssertDontSee("%</span>").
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

// funded makes an active account holding cents, from one entry without budget.
func funded(client *laraveltest.Client, name string, cents int64) models.Account {
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = name })
	if cents != 0 {
		client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Amount = cents })
	}

	return account
}

func assignmentForm(account models.Account, name, amount, target string) url.Values {
	return url.Values{"account": {fmt.Sprint(account.ID)}, "name": {name}, "amount": {amount}, "target": {target}}
}

func TestTheAssignmentsListLinksToTheNewAssignmentFormAndToEachAssignmentActions(t *testing.T) {
	client := tests.New(t)
	assignment := client.Create(factories.Assignment, func(assignment *models.Assignment) { assignment.Name = "Vacances" })

	client.Get("/assignments").AssertOK().
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/assignments/create">`).
		AssertSee(fmt.Sprintf(`data-overlay-trigger-long-press-target-value="assignment-%d-actions"`, assignment.ID)).
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="assignment-%d-actions" data-controller="overlay"`, assignment.ID),
			`<h3 class="text-xl text-center p-2">Vacances</h3>`,
			fmt.Sprintf(`href="http://example.com/assignments/%d/edit"`, assignment.ID),
			"<small>Editer</small>",
		)
}

func TestAnAssignmentIsCreatedOnAnActiveAccount(t *testing.T) {
	client := tests.New(t)
	livretA := funded(client, "Livret A", 20000)
	ldds := funded(client, "LDDS", 0)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })

	client.Get("/assignments/create").AssertOK().AssertViewIs("assignments.form").
		AssertSee(`<i class="fa-solid fa-bank"></i>`).
		AssertSee(`<p class="text-muted text-sm leading-4">Ajouter</p>`).
		AssertSee(`action="http://example.com/assignments"`).
		AssertSeeInOrder(
			`<span>Compte</span>`,
			`<select id="account" name="account" required`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">LDDS</option>`, ldds.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Livret A</option>`, livretA.ID),
			"</select>",
			`<span>Montant de départ</span>`,
			`<input type="number" step="0.01" id="amount" name="amount" value="0.00" required`,
			`<span>Objectif</span>`,
			"</label>",
			`<input type="number" step="0.01" id="target" name="target" value=""`+"\n",
		).
		AssertDontSee("selected").
		AssertDontSee(fmt.Sprintf(`value="%d"`, closed.ID)).
		AssertDontSee(`name="_method"`)

	client.From("/assignments/create").Post("/assignments", assignmentForm(livretA, "Voiture", "150", "")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseHas("assignments", db.Values{"account_id": livretA.ID, "name": "Voiture", "amount": 15000, "target": nil})

	// An envelope filled over time: no starting amount, a target.
	client.From("/assignments/create").Post("/assignments", assignmentForm(ldds, "Vacances", "0", "2000")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseHas("assignments", db.Values{"account_id": ldds.ID, "name": "Vacances", "amount": 0, "target": 200000})
}

func TestAnAssignmentNeedsAnActiveAccountANameAndValidAmounts(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 1000000)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })
	for _, tc := range []struct {
		account, name, amount, target, field, message string
	}{
		{"", "Vacances", "10", "", "account", "Le choix sélectionné est invalide."},
		{fmt.Sprint(closed.ID), "Vacances", "10", "", "account", "Le choix sélectionné est invalide."},
		{"999", "Vacances", "10", "", "account", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), "", "10", "", "name", "Cette valeur ne doit pas être vide."},
		{fmt.Sprint(account.ID), "Vacances", "-0.01", "", "amount", "Cette valeur doit être supérieure ou égale à zéro."},
		{fmt.Sprint(account.ID), "Vacances", "12.345", "", "amount", "Veuillez saisir un montant valide."},
		{fmt.Sprint(account.ID), "Vacances", "10", "0", "target", "Cette valeur doit être strictement positive."},
		{fmt.Sprint(account.ID), "Vacances", "10", "-500", "target", "Cette valeur doit être strictement positive."},
		{fmt.Sprint(account.ID), "Vacances", "10", "2000.001", "target", "Veuillez saisir un montant valide."},
	} {
		client.From("/assignments/create").
			Post("/assignments", url.Values{"account": {tc.account}, "name": {tc.name}, "amount": {tc.amount}, "target": {tc.target}}).
			AssertRedirectBackWithErrors(tc.field).
			AssertSee(tc.message).
			AssertSee(`id="amount" name="amount" value="` + tc.amount + `" required`).
			AssertSee(`id="target" name="target" value="` + tc.target + `"`)
	}

	client.AssertDatabaseCount("assignments", 0)
}

func TestAnAssignmentCannotSetAsideMoreThanItsAccountHasLeft(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 100000)
	client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Amount = 80000 })

	client.From("/assignments/create").Post("/assignments", assignmentForm(account, "Second", "300", "")).
		AssertRedirectBackWithErrors("amount").
		AssertSee("Ce montant doit être inférieur ou égal au montant encore disponible sur le compte (200.00 €)").
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, account.ID))
	client.AssertDatabaseCount("assignments", 1)

	client.From("/assignments/create").Post("/assignments", assignmentForm(account, "Second", "200", "")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseCount("assignments", 2)
}

func TestAChangedAssignmentIsNotCountedTwice(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 100000)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Amount = 80000 })
	update := fmt.Sprintf("/assignments/%d", assignment.ID)

	client.Post(update, with(assignmentForm(account, "Relevée", "1000", ""), "_method", "PUT")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseHas("assignments", db.Values{"id": assignment.ID, "name": "Relevée", "amount": 100000})
}

func TestTheLinkedEntriesOfAnAssignmentCountInItsLimit(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 100000)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Amount = 80000 })
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Amount, entry.AssignmentID = -30000, &assignment.ID })
	edit, update := fmt.Sprintf("/assignments/%d/edit", assignment.ID), fmt.Sprintf("/assignments/%d", assignment.ID)

	// The account holds 700, the linked entries -300: a starting amount of 1 000 gives a balance of 700, the most.
	client.From(edit).Post(update, with(assignmentForm(account, "Relevée", "1000", ""), "_method", "PUT")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseHas("assignments", db.Values{"id": assignment.ID, "amount": 100000})

	client.From(edit).Post(update, with(assignmentForm(account, "Trop", "1000.01", ""), "_method", "PUT")).
		AssertRedirectBackWithErrors("amount").
		AssertSee("Ce montant doit être inférieur ou égal au montant encore disponible sur le compte (1 000.00 €)")
	client.AssertDatabaseHas("assignments", db.Values{"id": assignment.ID, "name": "Relevée", "amount": 100000})
}

func TestAnAssignmentMovesToAnotherAccountOnlyWithoutLinkedEntries(t *testing.T) {
	client := tests.New(t)
	from, to := funded(client, "Livret A", 500000), funded(client, "LDDS", 30000)
	free := client.Create(factories.Assignment.For("account", from), func(assignment *models.Assignment) { assignment.Amount = 10000 })
	used := client.Create(factories.Assignment.For("account", from), func(assignment *models.Assignment) { assignment.Amount = 10000 })
	client.Create(factories.Entry.For("account", from), func(entry *models.Entry) { entry.Amount, entry.AssignmentID = -5000, &used.ID })

	client.Post(fmt.Sprintf("/assignments/%d", free.ID), with(assignmentForm(to, "Déplacée", "250", ""), "_method", "PUT")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseHas("assignments", db.Values{"id": free.ID, "account_id": to.ID, "amount": 25000})

	edit := fmt.Sprintf("/assignments/%d/edit", used.ID)
	client.From(edit).Post(fmt.Sprintf("/assignments/%d", used.ID), with(assignmentForm(to, "Déplacée", "100", ""), "_method", "PUT")).
		AssertRedirectBackWithErrors("account").
		AssertSee("Le compte ne peut pas changer : des entrées sont liées à cette affectation.").
		AssertDontSee("montant encore disponible")
	client.AssertDatabaseHas("assignments", db.Values{"id": used.ID, "account_id": from.ID})
}

func TestAnAssignmentIsChanged(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 500000)
	funded(client, "LDDS", 0)
	target := int64(200000)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount, assignment.Target = "Vacances", 80000, &target
	})
	edit := fmt.Sprintf("/assignments/%d/edit", assignment.ID)

	client.Get(edit).AssertOK().AssertViewIs("assignments.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Vacances</p>`).
		AssertSee(fmt.Sprintf(`action="http://example.com/assignments/%d"`, assignment.ID)).
		AssertSee(`<input type="hidden" name="_method" value="PUT">`).
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, account.ID)).
		AssertSee(`<input type="text" id="name" name="name" value="Vacances" required`).
		AssertSee(`<input type="number" step="0.01" id="amount" name="amount" value="800.00" required`).
		AssertSee(`<input type="number" step="0.01" id="target" name="target" value="2000.00"`)

	client.From(edit).Post(fmt.Sprintf("/assignments/%d", assignment.ID), with(assignmentForm(account, "Vacances d'été", "1250.5", ""), "_method", "PUT")).
		AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseHas("assignments", db.Values{"id": assignment.ID, "name": "Vacances d'été", "amount": 125050, "target": nil})
}

func TestAnUnknownAssignmentIsNotFound(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 100000)

	client.Get("/assignments/999/edit").AssertNotFound().AssertSee("Page introuvable")
	client.Get("/assignments/abc/edit").AssertNotFound()
	client.Post("/assignments/999", with(assignmentForm(account, "Vacances", "10", ""), "_method", "PUT")).AssertNotFound()
	client.AssertDatabaseCount("assignments", 0)
}

func TestAnIDSentWithANewAssignmentDoesNotChangeAnother(t *testing.T) {
	client := tests.New(t)
	account := funded(client, "Livret A", 100000)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		assignment.Name, assignment.Amount = "Vacances", 0
	})

	client.Post("/assignments", with(assignmentForm(account, "Noël", "10", ""), "id", fmt.Sprint(assignment.ID))).
		AssertRedirectToRoute("assignments.index")

	client.AssertDatabaseHas("assignments", db.Values{"id": assignment.ID, "name": "Vacances"})
	client.AssertDatabaseHas("assignments", db.Values{"name": "Noël", "amount": 1000})
}

// with returns the form with one more field.
func with(form url.Values, key, value string) url.Values {
	form.Set(key, value)

	return form
}

func TestAnAssignmentIsRemovedAfterConfirmationItsEntriesKept(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	assignment := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Name = `Vacances "été"` })
	kept := client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) { assignment.Name = "Voiture" })
	entry := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.AssignmentID = &assignment.ID })
	remove := fmt.Sprintf("/assignments/%d", assignment.ID)

	client.Get("/assignments").AssertOK().
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="assignment-%d-actions" data-controller="overlay"`, assignment.ID),
			"<small>Editer</small>",
			fmt.Sprintf(`space-y-2" hx-confirm="Supprimer « Vacances &#34;été&#34; » ? Cette action est définitive." hx-delete="http://example.com%s" hx-swap="delete" hx-target="#assignment-%d" type="button"`, remove, assignment.ID),
			`<div class="w-12 h-12 rounded-full p-2 flex justify-center items-center bg-gradient-secondary text-white">`,
			`<i class="fa-solid fa-trash-can text-[1.2rem]"></i>`,
			"<small>Supprimer</small>",
		)

	removed := client.WithHeader("HX-Request", "true").Delete(remove).AssertOK().AssertHeader("Vary", "HX-Request")
	if removed.Body != "" {
		t.Errorf("the removal answers %q, want nothing: htmx removes the item itself", removed.Body)
	}
	client.AssertDatabaseMissing("assignments", db.Values{"id": assignment.ID})
	client.AssertDatabaseHas("assignments", db.Values{"id": kept.ID})
	client.AssertDatabaseHas("entries", db.Values{"id": entry.ID, "assignment_id": nil})

	client.Delete(fmt.Sprintf("/assignments/%d", kept.ID)).AssertRedirectToRoute("assignments.index")
	client.AssertDatabaseCount("assignments", 0)
}

func TestAnUnknownAssignmentIsNotRemoved(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("HX-Request", "true").Delete("/assignments/999").AssertNotFound()
	client.Delete("/assignments/abc").AssertNotFound()
}

func TestTheAssignmentsAreSearchedByAccountAndName(t *testing.T) {
	client := tests.New(t)
	livretA, ldds := funded(client, "Livret A", 0), funded(client, "LDDS", 0)
	for account, names := range map[*models.Account][]string{
		&livretA: {"Vacances", "Taux 100%", "Impôts_locaux"},
		&ldds:    {"Vacances d'hiver", "Taux 1000", "Impôts locaux"},
	} {
		for _, name := range names {
			client.Create(factories.Assignment.For("account", *account), func(assignment *models.Assignment) { assignment.Name = name })
		}
	}
	all := []string{"Impôts locaux", "Impôts_locaux", "Taux 100%", "Taux 1000", "Vacances", "Vacances d'hiver"}

	for _, search := range []struct {
		query string
		want  []string
	}{
		{"", all},
		{fmt.Sprintf("?account=%d", livretA.ID), []string{"Impôts_locaux", "Taux 100%", "Vacances"}},
		{fmt.Sprintf("?account=%d&name=", ldds.ID), []string{"Impôts locaux", "Taux 1000", "Vacances d'hiver"}},
		{"?account=&name=VACANCES", []string{"Vacances", "Vacances d'hiver"}},
		{fmt.Sprintf("?account=%d&name=vacances", ldds.ID), []string{"Vacances d'hiver"}},
		{"?name=100%25", []string{"Taux 100%"}},
		{"?name=s_l", []string{"Impôts_locaux"}},
		{"?account=abc", all},
		{"?account=999", nil},
		{"?name=Voiture", nil},
	} {
		client.Get("/assignments"+search.query).AssertOK().
			AssertViewWhere("Assignments", func(assignments []models.Assignment) bool {
				var names []string
				for _, assignment := range assignments {
					names = append(names, assignment.Name)
				}
				if !slices.Equal(names, search.want) {
					t.Errorf("/assignments%s listed %q, want %q", search.query, names, search.want)
				}
				return true
			})
	}
}

func TestTheAssignmentsSearchFormShowsTheSearchOfThePage(t *testing.T) {
	client := tests.New(t)
	livretA, ldds := funded(client, "Livret A", 0), funded(client, "LDDS", 0)
	client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })

	client.Get("/assignments").AssertOK().
		AssertSee(`<button class="space-x-2 flex items-center" data-action="search-form#toggle" data-menu-action data-search-form-target="action" type="button">`).
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/assignments/create">`).
		AssertSee(`<form method="GET" action="http://example.com/assignments" hx-get="http://example.com/assignments" hx-target="#assignments" hx-swap="outerHTML" hx-push-url="true"`).
		AssertSeeInOrder(
			`<span>Compte</span>`,
			`<select id="account" name="account"`+"\n",
			`<option value="" class="text-white/30">Tout</option>`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">LDDS</option>`, ldds.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Livret A</option>`, livretA.ID),
			"</select>",
			`<span>Nom</span>`, "Retour", "Chercher",
		).
		AssertDontSee("Compte clos").
		AssertDontSee("selected")

	client.Get(fmt.Sprintf("/assignments?account=%d&name=vac", livretA.ID)).AssertOK().
		AssertSee(fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, livretA.ID)).
		AssertSee(`<input type="text" id="name" name="name" value="vac"`)
}

func TestAnHtmxSearchOfAssignmentsAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Assignment, func(assignment *models.Assignment) { assignment.Name = "Vacances" })

	client.WithHeader("HX-Request", "true").Get("/assignments?name=vac").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<ul id="assignments"`).
		AssertSee("Vacances").
		AssertDontSee("<html").
		AssertDontSee(`data-search-form-target="panel"`)

	client.Get("/assignments").AssertHeader("Vary", "HX-Request").AssertSee("<html")
}
