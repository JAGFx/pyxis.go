package periodicentries

import (
	"fmt"
	"strconv"

	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	PeriodicEntries []models.PeriodicEntry
	Search          search
}

// search is the list's search form, from the query string: Enabled is all, yes or no; a blank Type is any.
type search struct {
	Enabled string           `json:"enabled"`
	Name    string           `json:"name"`
	Type    models.EntryType `json:"type"`
}

func (s *search) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Enabled, rule.In("all", "yes", "no")),
	)
}

// Index lists the periodic entries by name, the active ones without search, as pyxis; htmx searching gets the list
// alone.
func Index(r *web.Request) *web.Response {
	search := search{Enabled: "yes"}
	if err := r.QueryInto(&search); err != nil {
		return web.Fail(err)
	}
	query := actions.FindPeriodicEntries{Name: search.Name, Type: search.Type}
	if search.Enabled != "all" {
		enabled := search.Enabled == "yes"
		query.Enabled = &enabled
	}
	periodicEntries, err := cqs.Ask(r, query)
	if err != nil {
		return web.Fail(err)
	}

	res := web.View("periodic-entries.index", index{PeriodicEntries: periodicEntries, Search: search}).WithHeader("Vary", "HX-Request")
	if r.Header.Get("HX-Request") != "" {
		res = res.Fragment("list")
	}

	return res
}

type form struct {
	PeriodicEntry models.PeriodicEntry
	// AccountShown is the account whose assignments the Affectation field offers: the periodic entry's, or the one
	// the last failed attempt chose.
	AccountShown int64
	Accounts     []models.Account
	Budgets      []models.Budget
	Assignments  []models.Assignment
}

// option is a choice of a select field.
type option struct {
	Value string
	Label string
}

// AccountOptions are the active accounts the periodic entry may sit on, by name.
func (f form) AccountOptions() []option {
	options := make([]option, len(f.Accounts))
	for i, account := range f.Accounts {
		options[i] = option{Value: id(account.ID), Label: account.Name}
	}

	return options
}

// AssignmentOptions are the assignments of the account shown, by name.
func (f form) AssignmentOptions() []option {
	options := make([]option, len(f.Assignments))
	for i, assignment := range f.Assignments {
		options[i] = option{Value: id(assignment.ID), Label: assignment.Name}
	}

	return options
}

// BudgetOptions are the active budgets the periodic entry may provision, by name.
func (f form) BudgetOptions() []option {
	options := make([]option, len(f.Budgets))
	for i, budget := range f.Budgets {
		options[i] = option{Value: id(budget.ID), Label: budget.Name}
	}

	return options
}

// AccountID is the value of the Compte field.
func (f form) AccountID() string {
	return id(f.AccountShown)
}

// Amount is the amount in euros, blank for a provision or a new periodic entry.
func (f form) Amount() string {
	if f.PeriodicEntry.Amount == nil {
		return ""
	}

	return numeric.New(*f.PeriodicEntry.Amount, 2).String()
}

// AssignmentID is the value of the Affectation field, blank without one.
func (f form) AssignmentID() string {
	if f.PeriodicEntry.AssignmentID == nil {
		return ""
	}

	return id(*f.PeriodicEntry.AssignmentID)
}

// ExecutionDate is the value of the date field, blank for a new periodic entry.
func (f form) ExecutionDate() string {
	if f.PeriodicEntry.ID == 0 {
		return ""
	}

	return f.PeriodicEntry.ExecutionDate.UTC().Format("2006-01-02")
}

// BudgetIDs are the budgets selected in the Budgets field.
func (f form) BudgetIDs() []string {
	ids := make([]string, len(f.PeriodicEntry.Budgets))
	for i, budget := range f.PeriodicEntry.Budgets {
		ids[i] = id(budget.ID)
	}

	return ids
}

// Enabled is the value of the Active choice: 1 for Oui, 0 for Non.
func (f form) Enabled() string {
	return yesNo(f.PeriodicEntry.Enabled)
}

// DisableWhenTargetReached is the value of the choice to stop at the assignment's target: 1 for Oui, 0 for Non.
func (f form) DisableWhenTargetReached() string {
	return yesNo(f.PeriodicEntry.DisableWhenTargetReached)
}

func yesNo(value bool) string {
	if value {
		return "1"
	}

	return "0"
}

func id(value int64) string {
	if value == 0 {
		return ""
	}

	return strconv.FormatInt(value, 10)
}

// Create shows the form of a new, enabled periodic entry. htmx changing the account gets the assignment field alone,
// with that account's assignments.
func Create(r *web.Request) *web.Response {
	var shown struct {
		Account int64 `json:"account"`
	}
	if err := r.QueryInto(&shown); err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") != "" {
		assignments, err := assignmentsOf(r, shown.Account)
		if err != nil {
			return web.Fail(err)
		}

		return web.View("periodic-entries.form", form{Assignments: assignments}).Fragment("assignment-field").WithHeader("Vary", "HX-Request")
	}

	return edit(r, models.PeriodicEntry{Enabled: true}).WithHeader("Vary", "HX-Request")
}

func Store(r *web.Request) *web.Response {
	command, err := r.Bind[actions.CreateOrUpdatePeriodicEntry]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("periodic-entries.index")
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("periodic_entry")
	if err != nil {
		return web.Fail(err)
	}
	periodic, err := cqs.Ask(r, actions.GetPeriodicEntry{ID: id})
	if err != nil {
		return web.Fail(err)
	}

	return edit(r, periodic)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("periodic_entry")
	if err != nil {
		return web.Fail(err)
	}
	command, err := r.Bind[actions.CreateOrUpdatePeriodicEntry]()
	if err != nil {
		return web.Fail(err)
	}
	command.ID = id
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("periodic-entries.index")
}

// edit shows the form of the periodic entry with the active accounts and budgets to choose from, and the assignments
// of the account shown: the one the last failed attempt chose, the periodic entry's, or the first one.
func edit(r *web.Request, periodic models.PeriodicEntry) *web.Response {
	enabled := true
	accounts, err := cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}
	budgets, err := cqs.Ask(r, actions.FindBudgets{Enabled: &enabled})
	if err != nil {
		return web.Fail(err)
	}
	view := form{PeriodicEntry: periodic, AccountShown: periodic.AccountID, Accounts: accounts, Budgets: budgets}
	if old, ok := r.Session().OldInput("account"); ok {
		view.AccountShown, _ = strconv.ParseInt(fmt.Sprint(old), 10, 64)
	}
	if view.AccountShown == 0 && len(accounts) > 0 {
		view.AccountShown = accounts[0].ID
	}
	if view.Assignments, err = assignmentsOf(r, view.AccountShown); err != nil {
		return web.Fail(err)
	}

	return web.View("periodic-entries.form", view)
}

// assignmentsOf are the assignments of the account, none without one.
func assignmentsOf(r *web.Request, accountID int64) ([]models.Assignment, error) {
	if accountID == 0 {
		return nil, nil
	}

	return cqs.Ask(r, actions.FindAssignments{AccountID: accountID})
}

// Destroy answers htmx with nothing, the item removing itself, and a plain request with the list.
func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("periodic_entry")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.RemovePeriodicEntry{ID: id}); err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("periodic-entries.index").WithHeader("Vary", "HX-Request")
	}

	return web.Text("").WithHeader("Vary", "HX-Request")
}
