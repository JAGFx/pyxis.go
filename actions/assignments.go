package actions

import (
	"context"

	"go.laravel.com/model"

	"app/cqs"
	"app/models"
)

// FindAssignments lists every assignment by name, each with its balance and its account.
type FindAssignments struct {
	cqs.Returns[[]models.Assignment]
}

func findAssignments(ctx context.Context, _ FindAssignments) ([]models.Assignment, error) {
	return model.Query[models.Assignment]().With("account").WithSum("entries", "amount").OrderBy("name").Get(ctx)
}
