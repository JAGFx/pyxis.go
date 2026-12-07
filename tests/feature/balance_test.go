package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEveryPageLoadsTheBalanceOnceShownAndWhenItChanges(t *testing.T) {
	client := tests.New(t)
	loader := `<div id="balance" class="flex-none" hx-get="http://example.com/balance" hx-trigger="load, balance-changed from:body"></div>`

	client.Get("/").AssertOK().AssertSee(loader)
	client.Get("/entries").AssertOK().AssertSee(loader)
	client.Get("/accounts").AssertOK().AssertSee(loader)
}

// holding makes an account with a spending, a provision and an assignment, in cents.
func holding(client *laraveltest.Client, name string, spent, forecast, assigned int64) models.Account {
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = name })
	budget := client.Create(factories.Budget)
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Amount = spent })
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Amount, entry.BudgetID = forecast, &budget.ID
	})
	client.Create(factories.Assignment.For("account", account), func(assignment *models.Assignment) {
		assignment.Amount = assigned
	})

	return account
}

func TestTheBalanceSplitsTheMoneyOfAllTheAccounts(t *testing.T) {
	client := tests.New(t)
	holding(client, "Livret A", 60000, 30000, 15000)
	holding(client, "LDDS", 20000, 15000, 5000)

	client.Get("/balance").AssertOK().AssertViewIs("balance.show").
		AssertSee(`<div class="rounded-3xl text-white bg-gradient-primary">`).
		AssertSeeInOrder(
			`<small class="text-muted">Balance</small>`,
			`<div class="text-3xl"><span>1 250.00 €</span></div>`,
			`<small class="text-muted"><i class="fa-solid fa-leaf"></i> Dépense</small>`,
			"<span>600.00 €</span>",
			`href="http://example.com/transfers/create"`,
			`<div class="w-8 h-8 rounded-full p-2 flex justify-center items-center bg-white/25 text-white">`,
			`<i class="fa-solid fa-right-left"></i>`,
			`<small class="text-muted"><i class="fa-solid fa-shield-halved"></i> Provision</small>`,
			"<span>450.00 €</span>",
		).
		AssertDontSee("<html")
}

func TestTheBalanceShowsTheFirstThreeAccountsByNameThenALinkToAll(t *testing.T) {
	client := tests.New(t)
	holding(client, "Livret A", 60000, 30000, 15000)
	holding(client, "LDDS", 20000, 15000, 5000)
	client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })

	client.Get("/balance").AssertOK().
		AssertSeeInOrder(
			`<hr class="w-1/2 border-white/15">`,
			`<div class="flex flex-col flex-initial w-auto items-center justify-center">`,
			`<small class="text-muted">Compte clos</small>`, "<small>0.00 €</small>",
			`<small class="text-muted">LDDS</small>`, "<small>350.00 €</small>",
			`<small class="text-muted">Livret A</small>`, "<small>900.00 €</small>",
		).
		AssertDontSee("Voir tous les comptes")

	holding(client, "PEL", 10000, 0, 0)
	holding(client, "Assurance vie", 10000, 0, 0)

	client.Get("/balance").AssertOK().
		AssertSeeInOrder(
			`<small class="text-muted">Assurance vie</small>`,
			`<small class="text-muted">Compte clos</small>`,
			`<small class="text-muted">LDDS</small>`,
			`<a href="http://example.com/accounts" class="text-muted flex items-center">`,
			`<span class="leading-0">Voir tous les comptes</span>`,
		).
		AssertDontSee(`<small class="text-muted">Livret A</small>`).
		AssertDontSee(`<small class="text-muted">PEL</small>`)
}

func TestTheBalanceIsZeroWithoutAccountNorEntry(t *testing.T) {
	client := tests.New(t)

	client.Get("/balance").AssertOK().
		AssertSeeInOrder(`<div class="text-3xl"><span>0.00 €</span></div>`, "<span>0.00 €</span>", "<span>0.00 €</span>").
		AssertDontSee("<hr")

	client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })

	client.Get("/balance").AssertOK().
		AssertSee(`<div class="text-3xl"><span>0.00 €</span></div>`).
		AssertSeeInOrder(`<small class="text-muted">Livret A</small>`, "<small>0.00 €</small>")
}
