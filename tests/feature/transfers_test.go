package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheTransferFormOffersTheActiveAccountsAndTheSpendingThenTheActiveBudgets(t *testing.T) {
	client := tests.New(t)
	livretA := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	ldds := client.Create(factories.Account, func(account *models.Account) { account.Name = "LDDS" })
	client.Create(factories.Account, func(account *models.Account) { account.Name, account.Enabled = "Compte clos", false })
	holidays := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	groceries := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	client.Create(factories.Budget, func(budget *models.Budget) { budget.Name, budget.Enabled = "Ancien budget", false })
	spending := `<option value="" class="text-gray-900 bg-white" selected>Dépense</option>`
	courses := fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Courses</option>`, groceries.ID)
	vacances := fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Vacances</option>`, holidays.ID)

	client.Get("/transfers/create").AssertOK().AssertViewIs("transfers.create").
		AssertSee("<title>Transfert · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Transfert</h1>`).
		AssertSee(`<i class="fa-solid fa-right-left"></i>`).
		AssertSee(`action="http://example.com/transfers"`).
		AssertSeeInOrder(
			`<span>Compte</span>`,
			`<select id="account" name="account" required`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>LDDS</option>`, ldds.ID),
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white">Livret A</option>`, livretA.ID),
			"</select>",
			`<span>Budget source</span>`,
			`<select id="budget_source" name="budget_source"`,
			spending, courses, vacances, "</select>",
			`<span>Budget cible</span>`,
			`<select id="budget_target" name="budget_target"`,
			spending, courses, vacances, "</select>",
			`<span>Montant</span>`,
			`<input type="number" step="0.01" id="amount" name="amount" value="" required`,
			`<span class="text-white">Valider</span>`,
		).
		AssertDontSee("Compte clos").
		AssertDontSee("Ancien budget").
		AssertDontSee(`<p class="text-muted text-sm leading-4">`)
}

// flaggedEntry is what an entry made by an operation holds: a spending's has no budget, 0.
type flaggedEntry struct {
	Account int64
	Name    string
	Amount  int64
	Budget  int64
	Flags   string
}

// assertFlagged checks the entries carrying the flag, by id.
func assertFlagged(t *testing.T, client *laraveltest.Client, flag models.EntryFlag, want ...flaggedEntry) {
	t.Helper()
	entries, err := model.Query[models.Entry]().WhereJSONContains("flags", flag).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := make([]flaggedEntry, len(entries))
	for i, entry := range entries {
		got[i] = flaggedEntry{Account: entry.AccountID, Name: entry.Name, Amount: entry.Amount, Flags: fmt.Sprint(entry.Flags.V)}
		if entry.BudgetID != nil {
			got[i].Budget = *entry.BudgetID
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("entries flagged %s = %+v; want %+v", flag, got, want)
	}
}

// assertSplit checks the account's total, spending and provision.
func assertSplit(client *laraveltest.Client, account models.Account, total, spent, forecast string) {
	client.WithHeader("HX-Request", "true").Get(fmt.Sprintf("/accounts/%d/balance", account.ID)).AssertOK().
		AssertSeeInOrder(
			`<span class="text-success">`+total+`</span>`,
			`<small class="text-muted">Dépense</small>`, "<small>"+spent+"</small>",
			`<small class="text-muted">Provision</small>`, "<small>"+forecast+"</small>",
		)
}

// transferForm is a transfer on the account from source to target, nil standing for « Dépense ».
func transferForm(account models.Account, source, target *models.Budget, amount string) url.Values {
	form := url.Values{"account": {fmt.Sprint(account.ID)}, "budget_source": {""}, "budget_target": {""}, "amount": {amount}}
	if source != nil {
		form.Set("budget_source", fmt.Sprint(source.ID))
	}
	if target != nil {
		form.Set("budget_target", fmt.Sprint(target.ID))
	}

	return form
}

// provisioned makes an account with a spending of 500.00 € and a provision of 300.00 € on the budget.
func provisioned(client *laraveltest.Client, budget models.Budget) models.Account {
	account := client.Create(factories.Account)
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) { entry.Amount = 50000 })
	client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Amount, entry.BudgetID = 30000, &budget.ID
	})

	return account
}

func TestATransferMovesAnAmountFromTheSpendingToABudget(t *testing.T) {
	client := tests.New(t)
	groceries := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	holidays := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	account := provisioned(client, groceries)

	client.From("/transfers/create").Post("/transfers", transferForm(account, nil, &holidays, "100")).
		AssertRedirectToRoute("home")

	assertFlagged(t, client, models.FlagTransfer,
		flaggedEntry{account.ID, "Dépense", -10000, 0, "[transfert]"},
		flaggedEntry{account.ID, "Vacances", 10000, holidays.ID, "[transfert]"},
	)
	assertSplit(client, account, "800.00 €", "400.00 €", "400.00 €")
}

func TestATransferMovesAnAmountBetweenTwoBudgets(t *testing.T) {
	client := tests.New(t)
	groceries := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	holidays := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Vacances" })
	account := provisioned(client, groceries)

	client.From("/transfers/create").Post("/transfers", transferForm(account, &groceries, &holidays, "120.5")).
		AssertRedirectToRoute("home")

	assertFlagged(t, client, models.FlagTransfer,
		flaggedEntry{account.ID, "Courses", -12050, groceries.ID, "[transfert]"},
		flaggedEntry{account.ID, "Vacances", 12050, holidays.ID, "[transfert]"},
	)
	assertSplit(client, account, "800.00 €", "500.00 €", "300.00 €")
}

func TestATransferMovesAnAmountFromABudgetToTheSpending(t *testing.T) {
	client := tests.New(t)
	groceries := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	account := provisioned(client, groceries)

	client.From("/transfers/create").Post("/transfers", transferForm(account, &groceries, nil, "300")).
		AssertRedirectToRoute("home")

	assertFlagged(t, client, models.FlagTransfer,
		flaggedEntry{account.ID, "Courses", -30000, groceries.ID, "[transfert]"},
		flaggedEntry{account.ID, "Dépense", 30000, 0, "[transfert]"},
	)
	assertSplit(client, account, "800.00 €", "800.00 €", "0.00 €")
}

func TestATransferNeedsAnActiveAccountTwoDifferentSidesAndAPositiveAmount(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	closed := client.Create(factories.Account, func(account *models.Account) { account.Enabled = false })
	groceries := client.Create(factories.Budget)
	disabled := client.Create(factories.Budget, func(budget *models.Budget) { budget.Enabled = false })
	for _, tc := range []struct {
		account, source, target, amount, field, message string
	}{
		{"", "", fmt.Sprint(groceries.ID), "100", "account", "Le choix sélectionné est invalide."},
		{fmt.Sprint(closed.ID), "", fmt.Sprint(groceries.ID), "100", "account", "Le choix sélectionné est invalide."},
		{"999", "", fmt.Sprint(groceries.ID), "100", "account", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), fmt.Sprint(disabled.ID), fmt.Sprint(groceries.ID), "100", "budget_source", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), "999", fmt.Sprint(groceries.ID), "100", "budget_source", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), "", fmt.Sprint(disabled.ID), "100", "budget_target", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), "", "999", "100", "budget_target", "Le choix sélectionné est invalide."},
		{fmt.Sprint(account.ID), fmt.Sprint(groceries.ID), fmt.Sprint(groceries.ID), "100", "budget_target", "Le budget cible doit être différent du budget source."},
		{fmt.Sprint(account.ID), "", "", "100", "budget_target", "Le budget cible doit être différent du budget source."},
		{fmt.Sprint(account.ID), "", fmt.Sprint(groceries.ID), "", "amount", "Cette valeur doit être strictement positive."},
		{fmt.Sprint(account.ID), "", fmt.Sprint(groceries.ID), "0", "amount", "Cette valeur doit être strictement positive."},
		{fmt.Sprint(account.ID), "", fmt.Sprint(groceries.ID), "-10", "amount", "Cette valeur doit être strictement positive."},
		{fmt.Sprint(account.ID), "", fmt.Sprint(groceries.ID), "12.345", "amount", "Veuillez saisir un montant valide."},
	} {
		client.From("/transfers/create").
			Post("/transfers", url.Values{"account": {tc.account}, "budget_source": {tc.source}, "budget_target": {tc.target}, "amount": {tc.amount}}).
			AssertRedirectBackWithErrors(tc.field).
			AssertSee(tc.message).
			AssertSee(`id="amount" name="amount" value="` + tc.amount + `" required`)
	}

	client.AssertDatabaseCount("entries", 0)
}

func TestAFailedTransferKeepsTheSidesChosen(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	groceries := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })

	client.From("/transfers/create").Post("/transfers", transferForm(account, &groceries, &groceries, "100")).
		AssertRedirectBackWithErrors("budget_target").
		AssertSeeInOrder(
			`<select id="budget_source" name="budget_source"`,
			`<option value="" class="text-gray-900 bg-white">Dépense</option>`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Courses</option>`, groceries.ID),
			`<select id="budget_target" name="budget_target"`,
			`<option value="" class="text-gray-900 bg-white">Dépense</option>`,
			fmt.Sprintf(`<option value="%d" class="text-gray-900 bg-white" selected>Courses</option>`, groceries.ID),
		)
}
