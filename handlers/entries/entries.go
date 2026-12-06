package entries

import (
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Entries *pagination.Paginator[models.Entry]
}

// Index lists the entries without flag, six per page as pyxis; htmx gets the list alone.
func Index(r *web.Request) *web.Response {
	entries, err := cqs.Ask(r, actions.FindEntries{Flags: []models.EntryFlag{actions.WithoutFlag}, Page: r.Page(6)})
	if err != nil {
		return web.Fail(err)
	}
	view := web.View("entries.index", index{Entries: entries.OnEachSide(1)})
	if r.Header.Get("HX-Request") != "" {
		view = view.Fragment("list")
	}

	return view.WithHeader("Vary", "HX-Request")
}
