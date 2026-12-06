package feature_test

import (
	"testing"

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
