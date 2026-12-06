package feature_test

import (
	"fmt"
	"net/url"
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
		AssertSee(`<a class="space-x-2 flex items-center justify-end" data-menu-action href="http://example.com/accounts/create">`).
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
