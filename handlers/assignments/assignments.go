package assignments

import (
	"strconv"

	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Assignments []models.Assignment
	Accounts    []models.Account
	Search      search
}

// search is the list's search form, from the query string: Account is an account's id, 0 for all.
type search struct {
	Account int64  `json:"account"`
	Name    string `json:"name"`
}

// AccountOptions are the active accounts to search the assignments of, by name.
func (i index) AccountOptions() []option {
	return accountOptions(i.Accounts)
}

// AccountValue is the value of the search's Compte field: blank for all.
func (s search) AccountValue() string {
	if s.Account == 0 {
		return ""
	}

	return strconv.FormatInt(s.Account, 10)
}

type form struct {
	Assignment models.Assignment
	Accounts   []models.Account
}

// option is a choice of a select field.
type option struct {
	Value string
	Label string
}

// AccountOptions are the active accounts the assignment may sit on, by name.
func (f form) AccountOptions() []option {
	return accountOptions(f.Accounts)
}

func accountOptions(accounts []models.Account) []option {
	options := make([]option, len(accounts))
	for i, account := range accounts {
		options[i] = option{Value: strconv.FormatInt(account.ID, 10), Label: account.Name}
	}

	return options
}

// AccountID is the value of the Compte field: blank for a new assignment, so the browser selects the first account.
func (f form) AccountID() string {
	if f.Assignment.AccountID == 0 {
		return ""
	}

	return strconv.FormatInt(f.Assignment.AccountID, 10)
}

// Amount is the starting amount in euros, 0.00 for a new assignment: an envelope filled over time.
func (f form) Amount() string {
	return numeric.New(f.Assignment.Amount, 2).String()
}

// Target is the target in euros, blank without one.
func (f form) Target() string {
	if f.Assignment.Target == nil {
		return ""
	}

	return numeric.New(*f.Assignment.Target, 2).String()
}

func Index(r *web.Request) *web.Response {
	var search search
	if err := r.QueryInto(&search); err != nil {
		return web.Fail(err)
	}
	assignments, err := cqs.Ask(r, actions.FindAssignments{AccountID: search.Account, Name: search.Name})
	if err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") != "" {
		return web.View("assignments.index", index{Assignments: assignments}).Fragment("list").WithHeader("Vary", "HX-Request")
	}
	accounts, err := activeAccounts(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("assignments.index", index{Assignments: assignments, Accounts: accounts, Search: search}).WithHeader("Vary", "HX-Request")
}

func Create(r *web.Request) *web.Response {
	return edit(r, models.Assignment{})
}

func Store(r *web.Request) *web.Response {
	command, err := r.Bind[actions.CreateOrUpdateAssignment]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("assignments.index")
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("assignment")
	if err != nil {
		return web.Fail(err)
	}
	assignment, err := cqs.Ask(r, actions.GetAssignment{ID: id})
	if err != nil {
		return web.Fail(err)
	}

	return edit(r, assignment)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("assignment")
	if err != nil {
		return web.Fail(err)
	}
	command, err := r.Bind[actions.CreateOrUpdateAssignment]()
	if err != nil {
		return web.Fail(err)
	}
	command.ID = id
	if err := cqs.Dispatch(r, command); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("assignments.index")
}

// edit shows the form of the assignment, with the active accounts to choose from.
func edit(r *web.Request, assignment models.Assignment) *web.Response {
	accounts, err := activeAccounts(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("assignments.form", form{Assignment: assignment, Accounts: accounts})
}

// activeAccounts are the accounts the account fields offer, by name.
func activeAccounts(r *web.Request) ([]models.Account, error) {
	enabled := true

	return cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
}

// Destroy answers htmx with nothing, the item removing itself, and a plain request with the list.
func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("assignment")
	if err != nil {
		return web.Fail(err)
	}
	if err := cqs.Dispatch(r, actions.RemoveAssignment{ID: id}); err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") == "" {
		return web.RedirectRoute("assignments.index").WithHeader("Vary", "HX-Request")
	}

	return web.Text("").WithHeader("Vary", "HX-Request")
}
