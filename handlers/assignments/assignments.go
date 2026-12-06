package assignments

import (
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Assignments []models.Assignment
}

func Index(r *web.Request) *web.Response {
	assignments, err := cqs.Ask(r, actions.FindAssignments{})
	if err != nil {
		return web.Fail(err)
	}

	return web.View("assignments.index", index{Assignments: assignments})
}
