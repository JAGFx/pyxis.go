package actions

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cqs"
	"app/models"
	"app/rules"
)

// FindBudgets lists the budgets by name: the active ones when Enabled is true, the disabled ones when false, all when nil;
// only those whose name contains Name, whatever its case, when given.
type FindBudgets struct {
	cqs.Returns[[]models.Budget]

	Enabled *bool
	Name    string
}

func findBudgets(ctx context.Context, query FindBudgets) ([]models.Budget, error) {
	budgets := model.Query[models.Budget]().OrderBy("name")
	if query.Enabled != nil {
		budgets = budgets.WhereEq("enabled", *query.Enabled)
	}
	if query.Name != "" {
		budgets = budgets.WhereLike("name", contains(query.Name), false)
	}
	found, err := budgets.Get(ctx)
	if err != nil {
		return nil, err
	}
	if err := withCashFlows(ctx, found); err != nil {
		return nil, err
	}

	return found, nil
}

type GetBudget struct {
	cqs.Returns[models.Budget]

	ID int64
}

func getBudget(ctx context.Context, query GetBudget) (models.Budget, error) {
	budget, err := model.Find[models.Budget](ctx, query.ID)
	if err != nil {
		return models.Budget{}, err
	}
	budgets := []models.Budget{budget}
	if err := withCashFlows(ctx, budgets); err != nil {
		return models.Budget{}, err
	}

	return budgets[0], nil
}

// GetBudgetCashFlowsByAccount lists what the past years left on the budget for each active account, by account id as
// pyxis; an account left with nothing is not listed.
type GetBudgetCashFlowsByAccount struct {
	cqs.Returns[[]models.BudgetCashFlow]

	BudgetID int64
}

func getBudgetCashFlowsByAccount(ctx context.Context, query GetBudgetCashFlowsByAccount) ([]models.BudgetCashFlow, error) {
	budget, err := getBudget(ctx, GetBudget{ID: query.BudgetID})
	if err != nil || !budget.HasCashFlowToBalance() {
		return nil, err
	}
	ids := make([]int64, len(budget.CashFlows))
	for i, cashFlow := range budget.CashFlows {
		ids[i] = cashFlow.AccountID
	}
	accounts, err := model.Query[models.Account]().WhereIn("id", ids).WhereEq("enabled", true).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	cashFlows := make([]models.BudgetCashFlow, 0, len(accounts))
	for _, account := range accounts {
		i := slices.IndexFunc(budget.CashFlows, func(cashFlow models.BudgetCashFlow) bool { return cashFlow.AccountID == account.ID })
		cashFlows = append(cashFlows, models.BudgetCashFlow{AccountID: account.ID, CashFlow: budget.CashFlows[i].CashFlow, Account: &account})
	}

	return cashFlows, nil
}

// withCashFlows reads, in one query, what the past years left on each budget by account (pyxis's Budget::getCashFlow):
// the sum of its entries made before 1 January of this year, and of its balancing entries; an account whose sum is zero
// is left out.
func withCashFlows(ctx context.Context, budgets []models.Budget) error {
	if len(budgets) == 0 {
		return nil
	}
	ids := make([]int64, len(budgets))
	for i, budget := range budgets {
		ids[i] = budget.ID
	}
	thisYear := time.Date(date.Now(ctx).UTC().Year(), time.January, 1, 0, 0, 0, 0, time.UTC)

	type cashFlow struct {
		BudgetID  int64
		AccountID int64
		CashFlow  int64
	}
	rows, err := db.Table("entries").
		Select("budget_id", "account_id").
		SelectRaw("sum(amount) as cash_flow").
		WhereIn("budget_id", ids).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLt("created_at", thisYear).OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereJSONContains("flags", models.FlagBalance)
			})
		}).
		GroupBy("budget_id", "account_id").
		HavingRaw("sum(amount) <> 0").
		OrderBy("account_id").
		Get[cashFlow](ctx)
	if err != nil {
		return err
	}

	for _, row := range rows {
		i := slices.IndexFunc(budgets, func(budget models.Budget) bool { return budget.ID == row.BudgetID })
		budgets[i].CashFlows = append(budgets[i].CashFlows, models.BudgetCashFlow{AccountID: row.AccountID, CashFlow: row.CashFlow})
	}

	return nil
}

// CreateOrUpdateBudget creates a budget when ID is 0, changes the budget ID otherwise. Amount is in euros, as typed.
// ID comes from the route, never from the form.
type CreateOrUpdateBudget struct {
	ID      int64           `json:"-"`
	Name    string          `json:"name"`
	Amount  numeric.Decimal `json:"amount"`
	Enabled bool            `json:"enabled"`
}

func (c *CreateOrUpdateBudget) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rules.Required, rules.MaxLength(255)),
		// A blank amount reads as 0: the positive rule answers it.
		rule.Field(&c.Amount, rules.Money, rules.PositiveAmount),
	)
}

func createOrUpdateBudget(ctx context.Context, command CreateOrUpdateBudget) error {
	amount, err := cents(command.Amount)
	if err != nil {
		return err
	}
	if command.ID == 0 {
		return model.Create(ctx, &models.Budget{Name: command.Name, Amount: amount, Enabled: command.Enabled})
	}

	budget, err := model.Find[models.Budget](ctx, command.ID)
	if err != nil {
		return err
	}
	if !budget.CanManage() {
		return web.Errorf(http.StatusForbidden, "Un budget en lecture seule ne peut pas être modifié.")
	}
	budget.Name, budget.Amount, budget.Enabled = command.Name, amount, command.Enabled

	return model.Save(ctx, &budget)
}

type DisableBudget struct {
	ID int64
}

func disableBudget(ctx context.Context, command DisableBudget) error {
	budget, err := model.Find[models.Budget](ctx, command.ID)
	if err != nil {
		return err
	}
	if !budget.CanDisable() {
		return web.Errorf(http.StatusForbidden, "Seul un budget actif, hors lecture seule, peut être désactivé.")
	}

	return model.Update(ctx, &budget, db.Values{"enabled": false})
}

type EnableBudget struct {
	ID int64
}

func enableBudget(ctx context.Context, command EnableBudget) error {
	budget, err := model.Find[models.Budget](ctx, command.ID)
	if err != nil {
		return err
	}
	if !budget.CanEnable() {
		return web.Errorf(http.StatusForbidden, "Seul un budget désactivé, hors lecture seule, peut être activé.")
	}

	return model.Update(ctx, &budget, db.Values{"enabled": true})
}

// ErrCannotBalance refuses to balance a read-only budget, or one the past years left nothing on (pyxis's
// BudgetVoter::BALANCE).
var ErrCannotBalance = web.Errorf(http.StatusForbidden, "Seul un budget hors lecture seule, avec un report des années passées, peut être équilibré.")

// ApplyBudgetAccountBalance brings back to the spending of the account AccountID what the past years left on the budget
// BudgetID for it: two entries flagged « Équilibrage », named after the budget, the spending's taking the carry-over
// and the budget's giving it up. BudgetID comes from the route.
type ApplyBudgetAccountBalance struct {
	BudgetID  int64 `json:"-"`
	AccountID int64 `json:"account"`
}

func (c *ApplyBudgetAccountBalance) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.AccountID, rule.Func(c.carriesSomething)),
	)
}

// carriesSomething refuses a budget that cannot be balanced, as pyxis's voter did before its form, then offers the
// active accounts the past years left something on (pyxis's choice list).
func (c *ApplyBudgetAccountBalance) carriesSomething(ctx context.Context, field validation.Field) error {
	budget, err := cqs.Ask(ctx, GetBudget{ID: c.BudgetID})
	if err != nil {
		return err
	}
	if !budget.CanBalance() {
		return ErrCannotBalance
	}
	cashFlows, err := cqs.Ask(ctx, GetBudgetCashFlowsByAccount{BudgetID: c.BudgetID})
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(cashFlows, func(cashFlow models.BudgetCashFlow) bool { return cashFlow.AccountID == c.AccountID }) {
		return field.Fail("Le choix sélectionné est invalide.")
	}

	return nil
}

func applyBudgetAccountBalance(ctx context.Context, command ApplyBudgetAccountBalance) error {
	budget, err := cqs.Ask(ctx, GetBudget{ID: command.BudgetID})
	if err != nil {
		return err
	}
	cashFlow := budget.CashFlowOn(command.AccountID)
	balancing := models.EntryFlags{models.FlagBalance}
	for _, entry := range []CreateOrUpdateEntry{
		{AccountID: command.AccountID, Name: budget.Name, Amount: numeric.New(cashFlow, 2), Flags: balancing},
		{AccountID: command.AccountID, Name: budget.Name, Amount: numeric.New(-cashFlow, 2), BudgetID: &budget.ID, Flags: balancing},
	} {
		if err := cqs.Dispatch(ctx, entry); err != nil {
			return err
		}
	}

	return nil
}

// cents converts an amount in euros, of two decimals at most, into cents.
func cents(euros numeric.Decimal) (int64, error) {
	return strconv.ParseInt(euros.Mul(numeric.FromInt(100)).Round(0).String(), 10, 64)
}
