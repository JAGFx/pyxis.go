package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// leftOver makes an entry of last year on the budget and the account: what the past years left on it.
func leftOver(client *laraveltest.Client, account models.Account, budget models.Budget, cents int64) {
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.BudgetID, entry.Amount, entry.CreatedAt = &budget.ID, cents, client.Now().AddDate(-1, 0, 0)
	})
}

// balanceLink is the overlay's « Équilibrer » of the budget.
func balanceLink(budget models.Budget) string {
	return fmt.Sprintf(`href="http://example.com/budgets/%d/balances/create"`, budget.ID)
}

func TestTheOverlayOffersToBalanceABudgetCarryingSomething(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	named := func(name string, change func(*models.Budget)) models.Budget {
		return client.Create(factories.Budget, func(budget *models.Budget) {
			budget.Name = name
			if change != nil {
				change(budget)
			}
		})
	}
	holidays := named("Vacances", nil)
	leftOver(client, account, holidays, 20000)
	disabled := named("Ancien budget", func(budget *models.Budget) { budget.Enabled = false })
	leftOver(client, account, disabled, 10000)
	readOnly := named("Lecture seule", func(budget *models.Budget) { budget.ReadOnly = true })
	leftOver(client, account, readOnly, 20000)
	cancelled := named("Noël", nil)
	leftOver(client, account, cancelled, 5000)
	leftOver(client, account, cancelled, -5000)
	thisYear := named("Impôts", nil)
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.BudgetID, entry.Amount = &thisYear.ID, 20000 })

	client.Get("/budgets?enabled=all").AssertOK().
		AssertSeeInOrder(
			balanceLink(disabled),
			balanceLink(holidays), `<i class="fa-solid fa-scale-balanced text-[1.2rem]"></i>`, "<small>Équilibrer</small>",
		).
		AssertDontSee(balanceLink(readOnly)).
		AssertDontSee(balanceLink(cancelled)).
		AssertDontSee(balanceLink(thisYear))
}

func TestTheBalanceFormOffersTheActiveAccountsCarryingSomethingForTheBudgetByID(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	named := func(name string, enabled bool) models.Account {
		return client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = name, enabled })
	}
	livretA, ldds, closed := named("Livret A", true), named("LDDS", true), named("Compte clos", false)
	named("PEL", true)
	leftOver(client, livretA, budget, 15000)
	leftOver(client, ldds, budget, -7500)
	leftOver(client, closed, budget, 500)

	client.Get(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).AssertOK().AssertViewIs("budgets.balances.create").
		AssertSee("<title>Budgets · Pyxis</title>").
		AssertSeeInOrder(
			`href="http://example.com/budgets"`,
			`<i class="fa-solid fa-bank"></i>`,
			`<h1 class="text-xl text-white leading-6">Budgets</h1>`,
			`<p class="text-muted text-sm leading-4">Vacances - Équilibrer</p>`,
			fmt.Sprintf(`action="http://example.com/budgets/%d/balances"`, budget.ID),
			`<span>Compte</span>`,
			`<select id="account" name="account" required`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Livret A</option>`, livretA.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">LDDS</option>`, ldds.ID),
			"</select>",
			`<span class="text-white">Valider</span>`,
		).
		AssertDontSee("PEL").
		AssertDontSee("Compte clos")
}

// assertBalanced balances, on an account provisioning 500.00 € for « Vacances » this year, what the past years left
// on it: a surplus or an overrun; the spending takes it back, the account's total is kept.
func assertBalanced(t *testing.T, carried int64, total, spent string) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	account := client.Create(factories.Account)
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.BudgetID, entry.Amount = &budget.ID, 50000 })
	leftOver(client, account, budget, carried)
	assertSplit(client, account, total, "0.00 €", total)

	client.From(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).
		Post(fmt.Sprintf("/budgets/%d/balances", budget.ID), url.Values{"account": {fmt.Sprint(account.ID)}}).
		AssertRedirectToRoute("budgets.index")

	assertFlagged(t, client, models.FlagBalance,
		flaggedEntry{account.ID, "Vacances", carried, 0, "[balance]"},
		flaggedEntry{account.ID, "Vacances", -carried, budget.ID, "[balance]"},
	)
	assertSplit(client, account, total, spent, "500.00 €")
	client.Get("/budgets").AssertOK().
		AssertSee("Vacances").
		AssertDontSee(fmt.Sprintf("budget-%d-tooltip", budget.ID)).
		AssertDontSee("Voir la répartition").
		AssertDontSee(balanceLink(budget))
}

func TestABudgetIsBalancedOnAnAccountWithASurplus(t *testing.T) {
	assertBalanced(t, 20000, "700.00 €", "200.00 €")
}

func TestABudgetIsBalancedOnAnAccountWithAnOverrun(t *testing.T) {
	assertBalanced(t, -20000, "300.00 €", "-200.00 €")
}

func TestOnlyTheChosenAccountIsBalanced(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	first := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	second := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	leftOver(client, first, budget, 30000)
	leftOver(client, second, budget, -10000)
	balance := func(account models.Account) {
		client.From(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).
			Post(fmt.Sprintf("/budgets/%d/balances", budget.ID), url.Values{"account": {fmt.Sprint(account.ID)}}).
			AssertRedirectToRoute("budgets.index")
	}

	balance(first)
	assertFlagged(t, client, models.FlagBalance,
		flaggedEntry{first.ID, "Vacances", 30000, 0, "[balance]"},
		flaggedEntry{first.ID, "Vacances", -30000, budget.ID, "[balance]"},
	)
	client.WithHeader("HX-Request", "true").Get(fmt.Sprintf("/budgets/%d/cash-flows", budget.ID)).AssertOK().
		AssertSeeInOrder(`<span class="text-secondary">-100.00 €</span>`, "LDDS").
		AssertDontSee("Livret A")
	client.Get("/budgets").AssertOK().AssertSee(balanceLink(budget))

	balance(second)
	client.Get("/budgets").AssertOK().
		AssertDontSee(fmt.Sprintf("budget-%d-tooltip", budget.ID)).
		AssertDontSee(balanceLink(budget))
	client.Get(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).AssertForbidden()
}

func TestADisabledBudgetIsBalanced(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Enabled = "Ancien budget", false })
	account := client.Create(factories.Account)
	leftOver(client, account, budget, 10000)

	client.Get(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).AssertOK()
	client.From(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).
		Post(fmt.Sprintf("/budgets/%d/balances", budget.ID), url.Values{"account": {fmt.Sprint(account.ID)}}).
		AssertRedirectToRoute("budgets.index")

	assertFlagged(t, client, models.FlagBalance,
		flaggedEntry{account.ID, "Ancien budget", 10000, 0, "[balance]"},
		flaggedEntry{account.ID, "Ancien budget", -10000, budget.ID, "[balance]"},
	)
}

func TestABalanceNeedsAnAccountCarryingSomethingForTheBudget(t *testing.T) {
	client := tests.New(t)
	budget := client.Create(factories.Budget)
	account := client.Create(factories.Account)
	other := client.Create(factories.Account)
	leftOver(client, account, budget, 20000)
	create := fmt.Sprintf("/budgets/%d/balances/create", budget.ID)

	for _, chosen := range []string{"", fmt.Sprint(other.ID), "999"} {
		client.From(create).Post(fmt.Sprintf("/budgets/%d/balances", budget.ID), url.Values{"account": {chosen}}).
			AssertRedirectBackWithErrors("account").
			AssertSee("Le choix sélectionné est invalide.")
	}

	client.AssertDatabaseCount("entries", 1)
}

func TestABudgetReadOnlyOrCarryingNothingIsNotBalanced(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	readOnly := client.Create(factories.Budget, func(budget *models.Budget) { budget.ReadOnly = true })
	leftOver(client, account, readOnly, 20000)
	nothing := client.Create(factories.Budget)
	form := url.Values{"account": {fmt.Sprint(account.ID)}}

	for _, budget := range []models.Budget{readOnly, nothing} {
		client.Get(fmt.Sprintf("/budgets/%d/balances/create", budget.ID)).AssertForbidden().
			AssertSee("Seul un budget hors lecture seule, avec un report des années passées, peut être équilibré.")
		client.Post(fmt.Sprintf("/budgets/%d/balances", budget.ID), form).AssertForbidden().
			AssertSee("Seul un budget hors lecture seule, avec un report des années passées, peut être équilibré.")
	}
	client.Get("/budgets/999/balances/create").AssertNotFound()
	client.Get("/budgets/abc/balances/create").AssertNotFound()
	client.Post("/budgets/999/balances", form).AssertNotFound()

	client.AssertDatabaseCount("entries", 1)
}
