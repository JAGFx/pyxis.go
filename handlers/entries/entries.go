package entries

import (
	"fmt"
	"strconv"

	"go.laravel.com/numeric"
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

type form struct {
	Entry       models.Entry
	Accounts    []models.Account
	Budgets     []models.Budget
	Assignments []models.Assignment
}

// option is a choice of a select field.
type option struct {
	Value string
	Label string
}

// AccountOptions are the active accounts the entry may sit on, by name.
func (f form) AccountOptions() []option {
	options := make([]option, len(f.Accounts))
	for i, account := range f.Accounts {
		options[i] = option{Value: strconv.FormatInt(account.ID, 10), Label: account.Name}
	}

	return options
}

// BudgetOptions are the active budgets an entry may provision, by name.
func (f form) BudgetOptions() []option {
	options := make([]option, len(f.Budgets))
	for i, budget := range f.Budgets {
		options[i] = option{Value: strconv.FormatInt(budget.ID, 10), Label: budget.Name}
	}

	return options
}

// AssignmentOptions are the assignments of the account shown, by name, which a new entry may draw on.
func (f form) AssignmentOptions() []option {
	options := make([]option, len(f.Assignments))
	for i, assignment := range f.Assignments {
		options[i] = option{Value: strconv.FormatInt(assignment.ID, 10), Label: assignment.Name}
	}

	return options
}

// AccountID is the value of the Compte field.
func (f form) AccountID() string {
	return id(f.Entry.AccountID)
}

// BudgetID is the value of the Budget field: blank for a spending.
func (f form) BudgetID() string {
	if f.Entry.BudgetID == nil {
		return ""
	}

	return id(*f.Entry.BudgetID)
}

// Amount is the amount in euros, blank for a new entry: 0 is not an entry.
func (f form) Amount() string {
	if f.Entry.ID == 0 {
		return ""
	}

	return numeric.New(f.Entry.Amount, 2).String()
}

func id(value int64) string {
	if value == 0 {
		return ""
	}

	return strconv.FormatInt(value, 10)
}

// Create shows the form of a new entry on the account the query string names, or the one the last failed attempt
// chose, or the first one. htmx changing the account gets the assignment field alone, with that account's assignments.
func Create(r *web.Request) *web.Response {
	var shown struct {
		Account int64 `json:"account"`
	}
	if err := r.QueryInto(&shown); err != nil {
		return web.Fail(err)
	}
	if shown.Account == 0 {
		if old, ok := r.Session().OldInput("account"); ok {
			shown.Account, _ = strconv.ParseInt(fmt.Sprint(old), 10, 64)
		}
	}
	entry := models.Entry{AccountID: shown.Account}
	if r.Header.Get("HX-Request") != "" {
		assignments, err := assignmentsOf(r, entry.AccountID)
		if err != nil {
			return web.Fail(err)
		}

		return web.View("entries.form", form{Entry: entry, Assignments: assignments}).Fragment("assignment-field").WithHeader("Vary", "HX-Request")
	}

	return edit(r, entry).WithHeader("Vary", "HX-Request")
}

func Store(r *web.Request) *web.Response {
	command, err := r.Bind[actions.CreateOrUpdateEntry]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("entries.index")
}

// Edit shows the form of an entry, unless the application made it.
func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("entry")
	if err != nil {
		return web.Fail(err)
	}
	entry, err := cqs.Ask(r, actions.GetEntry{ID: id})
	if err != nil {
		return web.Fail(err)
	}
	if !entry.CanManage() {
		return web.Fail(actions.ErrFlaggedEntry)
	}

	return edit(r, entry)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("entry")
	if err != nil {
		return web.Fail(err)
	}
	command, err := r.Bind[actions.CreateOrUpdateEntry]()
	if err != nil {
		return web.Fail(err)
	}
	command.ID = id
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("entries.index")
}

// edit shows the form of the entry with the active accounts and budgets to choose from and, for a new entry, the
// assignments of its account, the first account's when it has none yet.
func edit(r *web.Request, entry models.Entry) *web.Response {
	enabled := true
	accounts, err := cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}
	budgets, err := cqs.Ask(r, actions.FindBudgets{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}
	view := form{Entry: entry, Accounts: accounts, Budgets: budgets}
	if entry.ID == 0 {
		if entry.AccountID == 0 && len(accounts) > 0 {
			view.Entry.AccountID = accounts[0].ID
		}
		if view.Assignments, err = assignmentsOf(r, view.Entry.AccountID); err != nil {
			return web.Fail(err)
		}
	}

	return web.View("entries.form", view)
}

// assignmentsOf are the assignments of the account, none without one.
func assignmentsOf(r *web.Request, accountID int64) ([]models.Assignment, error) {
	if accountID == 0 {
		return nil, nil
	}

	return cqs.Ask(r, actions.FindAssignments{AccountID: accountID})
}

// Destroy answers htmx with nothing, the item removing itself, and the balance to reload; a plain request with the
// list.
func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("entry")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.RemoveEntry{ID: id}); err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("entries.index").WithHeader("Vary", "HX-Request")
	}

	return web.Text("").WithHeader("HX-Trigger", "balance-changed").WithHeader("Vary", "HX-Request")
}
