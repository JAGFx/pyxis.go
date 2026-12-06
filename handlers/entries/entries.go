package entries

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type index struct {
	Entries  *pagination.Paginator[models.Entry]
	Accounts []models.Account
	Budgets  []models.Budget
	Search   search
}

// AccountOptions are the active accounts to search the entries of, by name.
func (i index) AccountOptions() []option {
	return accountOptions(i.Accounts)
}

// BudgetOptions are the active budgets to search the entries of, by name.
func (i index) BudgetOptions() []option {
	return budgetOptions(i.Budgets)
}

// FlagOptions are the flags to search by, « Sans étiquette » first for the entries without any.
func (i index) FlagOptions() []option {
	options := []option{{Value: string(actions.WithoutFlag), Label: "Sans étiquette"}}
	for _, flag := range models.Flags {
		options = append(options, option{Value: string(flag), Label: flag.Label()})
	}

	return options
}

// search is the list's search form, from the query string: Account and Budget are ids, 0 for all; Flags is nil when
// the URL has none, the list without search.
type search struct {
	Name    string             `json:"name"`
	Type    models.EntryType   `json:"type"`
	Flags   []models.EntryFlag `json:"flags"`
	Account int64              `json:"account"`
	Budget  int64              `json:"budget"`
}

// anyFlag, always sent by the search form among the flags, tells a search without flag chosen, which shows every
// entry, from the list without search, which shows the entries without flag; a blank value would not do, Laravel
// dropping a list that holds one.
const anyFlag models.EntryFlag = "all"

// ChosenFlags are the flags the entries are searched by: none at all without search, as pyxis's list; those chosen
// otherwise, every entry when none is.
func (s search) ChosenFlags() []models.EntryFlag {
	if s.Flags == nil {
		return []models.EntryFlag{actions.WithoutFlag}
	}

	return slices.DeleteFunc(slices.Clone(s.Flags), func(flag models.EntryFlag) bool { return flag == anyFlag })
}

// AccountValue is the value of the search's Compte field: blank for all.
func (s search) AccountValue() string {
	return id(s.Account)
}

// BudgetValue is the value of the search's Budget field: blank for all.
func (s search) BudgetValue() string {
	return id(s.Budget)
}

// query is the search for the page links, without its blank fields.
func (s search) query() url.Values {
	query := url.Values{"name": {s.Name}, "type": {string(s.Type)}, "account": {s.AccountValue()}, "budget": {s.BudgetValue()}}
	for _, flag := range s.Flags {
		query.Add("flags[]", string(flag))
	}

	return query
}

// Index lists the entries searched, without flag by default, six per page as pyxis; htmx gets the list alone, for a
// search or a page.
func Index(r *web.Request) *web.Response {
	var search search
	if err := r.QueryInto(&search); err != nil {
		return web.Fail(err)
	}
	entries, err := cqs.Ask(r, actions.FindEntries{
		Name: search.Name, Type: search.Type, Flags: search.ChosenFlags(), AccountID: search.Account, BudgetID: search.Budget,
		Page: r.Page(6),
	})
	if err != nil {
		return web.Fail(err)
	}
	entries = entries.OnEachSide(1).Appends(search.query())
	if r.Header.Get("HX-Request") != "" {
		return web.View("entries.index", index{Entries: entries}).Fragment("list").WithHeader("Vary", "HX-Request")
	}
	accounts, budgets, err := choices(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("entries.index", index{Entries: entries, Accounts: accounts, Budgets: budgets, Search: search}).
		WithHeader("Vary", "HX-Request")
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
	return accountOptions(f.Accounts)
}

// BudgetOptions are the active budgets an entry may provision, by name.
func (f form) BudgetOptions() []option {
	return budgetOptions(f.Budgets)
}

func accountOptions(accounts []models.Account) []option {
	options := make([]option, len(accounts))
	for i, account := range accounts {
		options[i] = option{Value: strconv.FormatInt(account.ID, 10), Label: account.Name}
	}

	return options
}

func budgetOptions(budgets []models.Budget) []option {
	options := make([]option, len(budgets))
	for i, budget := range budgets {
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
	accounts, budgets, err := choices(r)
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

// choices are the active accounts and budgets the fields offer, by name.
func choices(r *web.Request) ([]models.Account, []models.Budget, error) {
	enabled := true
	accounts, err := cqs.Ask(r, actions.FindAccounts{Enabled: &enabled})
	if err != nil {
		return nil, nil, err
	}
	budgets, err := cqs.Ask(r, actions.FindBudgets{Enabled: &enabled})

	return accounts, budgets, err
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
