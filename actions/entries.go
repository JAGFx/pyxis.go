package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/cqs"
	"app/models"
)

// WithoutFlag, among FindEntries's Flags, stands for the entries without any flag (pyxis's WITHOUT_FLAG_VALUE).
const WithoutFlag models.EntryFlag = "none"

// FindEntries reads a page of entries, newest first, each with its account and budget: those carrying any of Flags,
// or every entry when Flags is empty.
type FindEntries struct {
	cqs.Returns[*pagination.Paginator[models.Entry]]

	Flags []models.EntryFlag
	Page  pagination.Page
}

func findEntries(ctx context.Context, query FindEntries) (*pagination.Paginator[models.Entry], error) {
	entries := model.Query[models.Entry]().With("account").With("budget").Latest("created_at").Latest("id")
	if len(query.Flags) > 0 {
		entries = entries.WhereGroup(func(flagged *model.Builder[models.Entry]) *model.Builder[models.Entry] {
			for _, flag := range query.Flags {
				flagged = flagged.OrWhereGroup(func(entry *model.Builder[models.Entry]) *model.Builder[models.Entry] {
					if flag == WithoutFlag {
						return entry.WhereJSONLength("flags", "=", 0)
					}

					return entry.WhereJSONContains("flags", flag)
				})
			}

			return flagged
		})
	}

	return entries.Paginate(ctx, query.Page)
}
