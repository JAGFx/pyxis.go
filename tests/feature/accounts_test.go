package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAccountsListShowsTheActiveAccountsByName(t *testing.T) {
	client := tests.New(t)
	for _, name := range []string{"Livret A", "Assurance vie", "LDDS"} {
		client.Create(factories.Account, func(account *models.Account) { account.Name = name })
	}
	client.Create(factories.Account, func(account *models.Account) {
		account.Name, account.Enabled = "Compte clos", false
	})

	client.Get("/accounts").AssertOK().AssertViewIs("accounts.index").
		AssertSee("<title>Comptes · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Comptes</h1>`).
		AssertSee(`<i class="fa-solid fa-bank"></i>`).
		AssertSeeInOrder("Assurance vie", "LDDS", "Livret A").
		AssertDontSee("Compte clos").
		AssertDontSee("Aucune donnée")
}

func TestTheAccountsListSaysWhenThereIsNoAccount(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })

	client.Get("/accounts").AssertOK().AssertSee("Aucune donnée")
}

func TestTheAccountsListLinksToTheNewAccountFormAndToEachAccountActions(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })

	client.Get("/accounts").AssertOK().
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action data-search-form-target="action" href="http://example.com/accounts/create">`).
		AssertSee("Ajouter").
		AssertSee(fmt.Sprintf(`data-overlay-trigger-long-press-target-value="account-%d-actions"`, account.ID)).
		AssertSeeInOrder(
			fmt.Sprintf(`<div id="account-%d-actions" data-controller="overlay"`, account.ID),
			`<h3 class="text-xl text-center p-2">Livret A</h3>`,
			fmt.Sprintf(`href="http://example.com/accounts/%d/edit"`, account.ID),
			"<small>Editer</small>",
		)
}

func TestAnAccountIsCreatedWithAValidName(t *testing.T) {
	client := tests.New(t)

	client.Get("/accounts/create").AssertOK().AssertViewIs("accounts.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Ajouter</p>`).
		AssertSee(`action="http://example.com/accounts"`).
		AssertSee(`<input type="text" id="name" name="name" value="" required`).
		AssertDontSee(`name="_method"`)

	client.From("/accounts/create").Post("/accounts", url.Values{"name": {"Livret jeune"}}).
		AssertRedirectToRoute("accounts.index")

	client.AssertDatabaseHas("accounts", db.Values{"name": "Livret jeune", "enabled": true})
}

func TestAnAccountNameIsRequiredAndHas255CharactersAtMost(t *testing.T) {
	client := tests.New(t)
	tooLong := strings.Repeat("a", 256)

	client.From("/accounts/create").Post("/accounts", url.Values{"name": {tooLong}}).
		AssertRedirectBackWithErrors("name").
		AssertSessionHasInput("name", tooLong).
		AssertSee("Cette chaîne est trop longue. Elle doit avoir au maximum 255 caractères.").
		AssertSee(`value="` + tooLong + `"`).
		AssertSee("border-secondary")

	client.From("/accounts/create").Post("/accounts", url.Values{"name": {"  "}}).
		AssertRedirectBackWithErrors("name").
		AssertSee("Cette valeur ne doit pas être vide.")

	client.AssertDatabaseCount("accounts", 0)

	accented := strings.Repeat("é", 255)
	client.From("/accounts/create").Post("/accounts", url.Values{"name": {accented}}).
		AssertRedirectToRoute("accounts.index")
	client.AssertDatabaseHas("accounts", db.Values{"name": accented})
}

func TestAnAccountIsRenamed(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	edit := fmt.Sprintf("/accounts/%d/edit", account.ID)

	client.Get(edit).AssertOK().AssertViewIs("accounts.form").
		AssertSee(`<p class="text-muted text-sm leading-4">Livret A</p>`).
		AssertSee(fmt.Sprintf(`action="http://example.com/accounts/%d"`, account.ID)).
		AssertSee(`<input type="hidden" name="_method" value="PUT">`).
		AssertSee(`<input type="text" id="name" name="name" value="Livret A" required`)

	update := fmt.Sprintf("/accounts/%d", account.ID)
	client.From(edit).Post(update, url.Values{"_method": {"PUT"}, "name": {""}}).
		AssertRedirectBackWithErrors("name").
		AssertSee(`<p class="text-muted text-sm leading-4">Livret A</p>`).
		AssertSee(`<input type="text" id="name" name="name" value="" required`)

	client.From(edit).Post(update, url.Values{"_method": {"PUT"}, "name": {"Livret A+"}}).
		AssertRedirectToRoute("accounts.index")
	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "name": "Livret A+"})
}

func TestAnUnknownAccountIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/accounts/999/edit").AssertNotFound().AssertSee("Page introuvable")
	client.Get("/accounts/abc/edit").AssertNotFound()
	client.Post("/accounts/999", url.Values{"_method": {"PUT"}, "name": {"Livret A"}}).AssertNotFound()
	client.AssertDatabaseCount("accounts", 0)
}

func TestAnIDSentWithANewAccountDoesNotRenameAnother(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })

	client.Post("/accounts", url.Values{"id": {fmt.Sprint(account.ID)}, "name": {"LDDS"}}).
		AssertRedirectToRoute("accounts.index")

	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "name": "Livret A"})
	client.AssertDatabaseHas("accounts", db.Values{"name": "LDDS"})
}

func TestAnAccountWithoutEntryNorAssignmentIsDisabledThenEnabledAgain(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	disabled := fmt.Sprintf("/accounts/%d/disabled", account.ID)
	htmx := client.WithHeader("HX-Request", "true")

	client.Get("/accounts").AssertOK().
		AssertSee(fmt.Sprintf(`hx-post="http://example.com%s" hx-swap="outerHTML" hx-target="#account-%d" type="button"`, disabled, account.ID)).
		AssertSee("<small>Désactiver</small>").
		AssertDontSee("<small>Activer</small>")

	htmx.Post(disabled, nil).AssertOK().
		AssertSee(fmt.Sprintf(`<li id="account-%d">`, account.ID)).
		AssertSee(`<span class="line-through text-muted">Livret A</span>`).
		AssertSee(fmt.Sprintf(`hx-delete="http://example.com%s"`, disabled)).
		AssertSee("<small>Activer</small>").
		AssertDontSee("<small>Désactiver</small>").
		AssertDontSee("<html")
	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "enabled": false})

	htmx.Delete(disabled).AssertOK().
		AssertSee(`<span>Livret A</span>`).
		AssertSee("<small>Désactiver</small>").
		AssertDontSee("<small>Activer</small>").
		AssertDontSee("<html")
	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "enabled": true})
}

func TestAnAccountWithAnEntryOrAnAssignmentCannotBeDisabled(t *testing.T) {
	client := tests.New(t)
	withEntry := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	client.Create(factories.Entry.For("account", withEntry))
	withAssignment := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	client.Create(factories.Assignment.For("account", withAssignment))

	client.Get("/accounts").AssertOK().AssertDontSee("Désactiver")

	for _, account := range []models.Account{withEntry, withAssignment} {
		client.WithHeader("HX-Request", "true").Post(fmt.Sprintf("/accounts/%d/disabled", account.ID), nil).
			AssertForbidden().
			AssertSee("Seul un compte actif sans entrée ni affectation peut être désactivé.")
		client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "enabled": true})
	}
}

func TestADisabledAccountCannotBeDisabledNorAnActiveOneEnabled(t *testing.T) {
	client := tests.New(t)
	active := client.Create(factories.Account)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })

	client.Delete(fmt.Sprintf("/accounts/%d/disabled", active.ID)).
		AssertForbidden().AssertSee("Ce compte est déjà actif.")
	client.Post(fmt.Sprintf("/accounts/%d/disabled", closed.ID), nil).
		AssertForbidden().AssertSee("Seul un compte actif sans entrée ni affectation peut être désactivé.")

	client.AssertDatabaseHas("accounts", db.Values{"id": active.ID, "enabled": true})
	client.AssertDatabaseHas("accounts", db.Values{"id": closed.ID, "enabled": false})
}

func TestAnAccountDisabledWithoutHtmxGoesBackToTheList(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)

	client.Post(fmt.Sprintf("/accounts/%d/disabled", account.ID), nil).
		AssertRedirectToRoute("accounts.index").
		AssertViewIs("accounts.index")
	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "enabled": false})
}

func TestAnUnknownAccountIsNeitherDisabledNorEnabled(t *testing.T) {
	client := tests.New(t)

	client.Post("/accounts/999/disabled", nil).AssertNotFound()
	client.Delete("/accounts/999/disabled").AssertNotFound()
	client.Post("/accounts/abc/disabled", nil).AssertNotFound()
}

func TestTheAccountsAreSearchedByStateAndName(t *testing.T) {
	client := tests.New(t)
	for _, name := range []string{"Livret A", "LDDS", "Taux 100%", "Taux 1000", "Compte_titres", "Compte titres"} {
		client.Create(factories.Account, func(account *models.Account) { account.Name = name })
	}
	client.Create(factories.Account, func(account *models.Account) {
		account.Name, account.Enabled = "Livret clos", false
	})
	active := []string{"Compte titres", "Compte_titres", "LDDS", "Livret A", "Taux 100%", "Taux 1000"}

	for _, search := range []struct {
		query string
		want  []string
	}{
		{"", active},
		{"?enabled=no", []string{"Livret clos"}},
		{"?enabled=all", []string{"Compte titres", "Compte_titres", "LDDS", "Livret A", "Livret clos", "Taux 100%", "Taux 1000"}},
		{"?enabled=yes&name=livret", []string{"Livret A"}},
		{"?enabled=all&name=LIVRET", []string{"Livret A", "Livret clos"}},
		{"?name=100%25", []string{"Taux 100%"}},
		{"?name=e_t", []string{"Compte_titres"}},
		{"?enabled=maybe&name=", active},
		{"?name=PEL", nil},
	} {
		client.Get("/accounts"+search.query).AssertOK().
			AssertViewWhere("Accounts", func(accounts []models.Account) bool {
				var names []string
				for _, account := range accounts {
					names = append(names, account.Name)
				}
				if !slices.Equal(names, search.want) {
					t.Errorf("/accounts%s listed %q, want %q", search.query, names, search.want)
				}
				return true
			})
	}
}

func TestTheSearchFormShowsTheSearchOfThePage(t *testing.T) {
	client := tests.New(t)

	client.Get("/accounts").AssertOK().
		AssertSee(`<button class="space-x-2 flex items-center" data-action="search-form#toggle" data-menu-action data-search-form-target="action" type="button">`).
		AssertSee(`<button class="space-x-2 flex items-center" data-action="search-form#close" type="button">`).
		AssertSee("Chercher").
		AssertSee(`<form method="GET" action="http://example.com/accounts" hx-get="http://example.com/accounts" hx-target="#accounts" hx-swap="outerHTML" hx-push-url="true"`).
		AssertSeeInOrder("Actif", "Tout", "Oui", "Non", "Nom", "Retour", "Chercher").
		AssertSee(`<input type="radio" id="enabled_yes" name="enabled" value="yes" checked`).
		AssertDontSee(`value="all" checked`)

	client.Get("/accounts?enabled=all&name=liv").AssertOK().
		AssertSee(`<input type="radio" id="enabled_all" name="enabled" value="all" checked`).
		AssertDontSee(`value="yes" checked`).
		AssertSee(`<input type="text" id="name" name="name" value="liv"`)

	client.Get("/").AssertOK().AssertDontSee(`data-search-form-target="panel"`)
}

func TestAnHtmxSearchAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })

	client.WithHeader("HX-Request", "true").Get("/accounts?name=livret").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<ul id="accounts"`).
		AssertSee("Livret A").
		AssertDontSee("<html").
		AssertDontSee(`data-search-form-target="panel"`)

	client.Get("/accounts").AssertHeader("Vary", "HX-Request").AssertSee("<html")
}
