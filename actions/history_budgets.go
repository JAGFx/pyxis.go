package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/cqs"
	"app/models"
)

// FindBudgetProgresses lists, by budget id, the budgets spent on in the year Year, with their spending in positive:
// their entries of the year, negative and without flag, on any account (pyxis's FindBudgetVOQuery without credits).
type FindBudgetProgresses struct {
	cqs.Returns[[]models.BudgetProgress]

	Year int
}

func findBudgetProgresses(ctx context.Context, query FindBudgetProgresses) ([]models.BudgetProgress, error) {
	from := time.Date(query.Year, time.January, 1, 0, 0, 0, 0, time.UTC)

	return db.Table("budgets as b").
		Join("entries as e", "e.budget_id", "=", "b.id").
		Select("b.id as budget_id", "b.name", "b.amount", "b.enabled").
		SelectRaw("-sum(e.amount) as progress").
		WhereLt("e.amount", 0).
		WhereJSONLength("e.flags", "=", 0).
		WhereGe("e.created_at", from).
		WhereLt("e.created_at", from.AddDate(1, 0, 0)).
		GroupBy("b.id", "b.name", "b.amount", "b.enabled").
		OrderBy("b.id").
		Get[models.BudgetProgress](ctx)
}

// FindHistoryBudgets lists the budgets' histories of the year Year, each with its budget.
type FindHistoryBudgets struct {
	cqs.Returns[[]models.HistoryBudget]

	Year int
}

func findHistoryBudgets(ctx context.Context, query FindHistoryBudgets) ([]models.HistoryBudget, error) {
	from := date.Date{Year: query.Year, Month: time.January, Day: 1}

	return model.Query[models.HistoryBudget]().
		With("budget").
		WhereGe("date", from).
		WhereLt("date", from.AddYears(1)).
		OrderBy("id").
		Get(ctx)
}

// GenerateHistoryBudgetsForYear records the year Year of each budget spent on that year: its spending against its
// amount, dated 1 January of the year. A budget already historized for the year is skipped, so a rerun adds only what
// is missing.
type GenerateHistoryBudgetsForYear struct {
	Year int
}

func generateHistoryBudgetsForYear(ctx context.Context, command GenerateHistoryBudgetsForYear) error {
	progresses, err := cqs.Ask(ctx, FindBudgetProgresses{Year: command.Year})
	if err != nil {
		return err
	}
	histories, err := cqs.Ask(ctx, FindHistoryBudgets{Year: command.Year})
	if err != nil {
		return err
	}
	historized := make(map[int64]bool, len(histories))
	for _, history := range histories {
		if history.BudgetID != nil {
			historized[*history.BudgetID] = true
		}
	}

	for _, progress := range progresses {
		if historized[progress.BudgetID] {
			continue
		}
		err := model.Create(ctx, &models.HistoryBudget{
			BudgetID:         &progress.BudgetID,
			Date:             date.Date{Year: command.Year, Month: time.January, Day: 1},
			RelativeProgress: progress.RelativeProgress(),
			Amount:           progress.Amount,
			Spent:            &progress.Progress,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// GetBudgetBalanceProgresses lists the budgets' year Year as the home page shows it, by budget id: this year, the
// budgets spent on so far, their progress computed; a past year, its histories as they were recorded.
type GetBudgetBalanceProgresses struct {
	cqs.Returns[[]models.BudgetBalanceProgress]

	Year int
}

func getBudgetBalanceProgresses(ctx context.Context, query GetBudgetBalanceProgresses) ([]models.BudgetBalanceProgress, error) {
	if query.Year == date.Now(ctx).UTC().Year() {
		progresses, err := cqs.Ask(ctx, FindBudgetProgresses{Year: query.Year})
		if err != nil {
			return nil, err
		}
		balances := make([]models.BudgetBalanceProgress, len(progresses))
		for i, progress := range progresses {
			balances[i] = models.BudgetBalanceProgress{
				Name: progress.Name, Amount: progress.Amount, Spent: progress.Progress, RelativeProgress: progress.RelativeProgress(),
			}
		}

		return balances, nil
	}

	histories, err := cqs.Ask(ctx, FindHistoryBudgets{Year: query.Year})
	if err != nil {
		return nil, err
	}
	balances := make([]models.BudgetBalanceProgress, len(histories))
	for i, history := range histories {
		balances[i] = models.BudgetBalanceProgress{Amount: history.Amount, RelativeProgress: history.RelativeProgress}
		if history.Budget != nil {
			balances[i].Name = history.Budget.Name
		}
		if history.Spent != nil {
			balances[i].Spent = *history.Spent
		}
	}

	return balances, nil
}

// GetHistoryAvailableYears lists the years the budgets' histories record, most recent first.
type GetHistoryAvailableYears struct {
	cqs.Returns[[]int]
}

func getHistoryAvailableYears(ctx context.Context, _ GetHistoryAvailableYears) ([]int, error) {
	type row struct{ Year int }
	rows, err := db.Table("history_budgets").SelectRaw("distinct year(date) as year").OrderByDesc("year").Get[row](ctx)
	if err != nil {
		return nil, err
	}
	years := make([]int, len(rows))
	for i, row := range rows {
		years[i] = row.Year
	}

	return years, nil
}
