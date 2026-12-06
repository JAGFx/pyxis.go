package actions

import (
	"context"

	"go.laravel.com/model"

	"app/cqs"
	"app/models"
)

// FindAssignments lists the assignments by name, each with its balance and its account: those of the account AccountID
// when given, all of them otherwise.
type FindAssignments struct {
	cqs.Returns[[]models.Assignment]

	AccountID int64
}

func findAssignments(ctx context.Context, query FindAssignments) ([]models.Assignment, error) {
	assignments := model.Query[models.Assignment]().With("account").WithSum("entries", "amount").OrderBy("name")
	if query.AccountID != 0 {
		assignments = assignments.WhereEq("account_id", query.AccountID)
	}

	return assignments.Get(ctx)
}
