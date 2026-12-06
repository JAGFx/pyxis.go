package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheEntriesListShowsEachEntryWithItsDateAmountTypeAndAccount(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(account *models.Account) { account.Name = "Livret A" })
	budget := client.Create(factories.Budget, func(budget *models.Budget) { budget.Name = "Courses" })
	spending := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount = "Boulangerie", -1250
		entry.CreatedAt = time.Date(2025, time.September, 9, 18, 39, 0, 0, time.UTC)
	})
	provision := client.Create(factories.Entry.For("account", account), func(entry *models.Entry) {
		entry.Name, entry.Amount, entry.BudgetID = "Provision courses", 30000, &budget.ID
		entry.CreatedAt = time.Date(2025, time.September, 1, 8, 0, 0, 0, time.UTC)
	})

	client.Get("/entries").AssertOK().AssertViewIs("entries.index").
		AssertSee("<title>Entrées · Pyxis</title>").
		AssertSee(`<h1 class="text-xl text-white leading-6">Entrées</h1>`).
		AssertSee(`<i class="fa-solid fa-cash-register"></i>`).
		AssertSeeInOrder(
			fmt.Sprintf(`<li id="entry-%d">`, spending.ID),
			"<span>Boulangerie</span>",
			`<div class="flex-none" data-controller="tooltip" data-tooltip-placement-value="left">`,
			`<small class="text-muted">9 sept. 2025, 20:39</small>`,
			fmt.Sprintf(`<div id="entry-%d-date-tooltip"`, spending.ID),
			"<small>Date de valeur</small>",
			`<span class="text-secondary">-12.50 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-primary">`,
			`<i class="fa-solid fa-leaf"></i>`,
			`<span class="leading-3.5">Balance</span>`,
			"<small>Type</small>",
			`<small class="space-x-1 inline-flex items-center text-muted">`,
			`<i class="fa-solid fa-bank"></i>`,
			`<span class="leading-3.5">Livret A</span>`,
			"<small>Compte</small>",
			fmt.Sprintf(`<li id="entry-%d">`, provision.ID),
			"<span>Provision courses</span>",
			`<small class="text-muted">1 sept. 2025, 10:00</small>`,
			`<span class="text-success">300.00 €</span>`,
			`<small class="space-x-1 inline-flex items-center text-secondary">`,
			`<i class="fa-solid fa-shield-halved"></i>`,
			`<span class="leading-3.5">Provision</span>`,
			"<small>Courses</small>",
			`<span class="leading-3.5">Livret A</span>`,
		).
		AssertDontSee("Aucune donnée").
		AssertDontSee(`aria-label="Pagination"`)
}

// dated makes one entry without flag per date, named after its position, from the newest.
func dated(client *laraveltest.Client, dates ...time.Time) []models.Entry {
	entries := make([]models.Entry, len(dates))
	for i, at := range dates {
		entries[i] = client.Create(factories.Entry, func(entry *models.Entry) {
			entry.Name, entry.CreatedAt = fmt.Sprintf("Entrée %d", i+1), at
		})
	}

	return entries
}

func TestTheEntriesAreListedNewestFirstSixPerPage(t *testing.T) {
	client := tests.New(t)
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	var dates []time.Time
	for i := range 8 {
		dates = append(dates, day.AddDate(0, 0, -i))
	}
	dated(client, dates[1:]...)
	// Created last but older than Entrée 1, as an entry entered after the fact.
	client.Create(factories.Entry, func(entry *models.Entry) { entry.Name, entry.CreatedAt = "Entrée 0", dates[0] })

	client.Get("/entries").AssertOK().
		AssertSeeInOrder("Entrée 0", "Entrée 1", "Entrée 2", "Entrée 3", "Entrée 4", "Entrée 5").
		AssertDontSee("Entrée 6").
		AssertSeeInOrder(
			`<nav role="navigation" aria-label="Pagination">`,
			`<span aria-disabled="true" class="flex items-center justify-center px-3 py-2 text-muted cursor-not-allowed"><i class="fa-solid fa-arrow-left"></i></span>`,
			`<span aria-current="page" class="flex items-center justify-center px-3 py-2 bg-gradient-primary text-white font-medium rounded">1</span>`,
			`<a href="http://example.com/entries?page=2" class="flex items-center justify-center px-3 py-2 text-white hover:text-primary hover:bg-blue-50 transition-colors duration-200">2</a>`,
			`<a href="http://example.com/entries?page=2" rel="next" class="flex items-center justify-center px-3 py-2 text-white hover:text-primary hover:bg-blue-50 transition-colors duration-200"><i class="fa-solid fa-arrow-right"></i></a>`,
		)

	client.Get("/entries?page=2").AssertOK().
		AssertSeeInOrder("Entrée 6", "Entrée 7").
		AssertDontSee("Entrée 5").
		AssertSeeInOrder(
			`<a href="http://example.com/entries?page=1" rel="prev"`,
			`<i class="fa-solid fa-arrow-left"></i></a>`,
			`<a href="http://example.com/entries?page=1" class=`,
			`bg-gradient-primary text-white font-medium rounded">2</span>`,
			`text-muted cursor-not-allowed"><i class="fa-solid fa-arrow-right"></i></span>`,
		)
}

func TestEntriesOfTheSameMomentKeepTheirOrderAcrossPages(t *testing.T) {
	client := tests.New(t)
	at := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	entries := dated(client, at, at, at, at, at, at, at)

	client.Get("/entries").AssertOK().
		AssertSeeInOrder("Entrée 7", "Entrée 6", "Entrée 5", "Entrée 4", "Entrée 3", "Entrée 2").
		AssertDontSee(fmt.Sprintf(`<li id="entry-%d">`, entries[0].ID))
	client.Get("/entries?page=2").AssertOK().
		AssertSee(fmt.Sprintf(`<li id="entry-%d">`, entries[0].ID)).
		AssertDontSee("Entrée 2")
}

func TestTheEntriesListLeavesOutTheFlaggedEntries(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = "Courses" })
	for _, flag := range []models.EntryFlag{models.FlagBalance, models.FlagTransfer, models.FlagPeriodicEntry, models.FlagHidden} {
		client.Create(factories.Entry, func(entry *models.Entry) {
			entry.Name, entry.Flags.V = "Étiquetée "+string(flag), models.EntryFlags{flag}
		})
	}

	client.Get("/entries").AssertOK().
		AssertSee("<span>Courses</span>").
		AssertDontSee("Étiquetée")
}

func TestTheEntriesListSaysWhenThereIsNoEntry(t *testing.T) {
	client := tests.New(t)

	client.Get("/entries").AssertOK().
		AssertSee("Aucune donnée").
		AssertDontSee(`aria-label="Pagination"`)
}

func TestAWrongPageReadsAsTheFirstAndOnePastTheLastIsEmpty(t *testing.T) {
	client := tests.New(t)
	day := time.Date(2025, time.September, 1, 12, 0, 0, 0, time.UTC)
	dated(client, day, day.AddDate(0, 0, -1), day.AddDate(0, 0, -2), day.AddDate(0, 0, -3), day.AddDate(0, 0, -4), day.AddDate(0, 0, -5), day.AddDate(0, 0, -6))

	for _, page := range []string{"abc", "0", "-3"} {
		client.Get("/entries?page=" + page).AssertOK().
			AssertSee("Entrée 1").
			AssertSee(`bg-gradient-primary text-white font-medium rounded">1</span>`)
	}
	client.Get("/entries?page=3").AssertOK().
		AssertSee("Aucune donnée").
		AssertDontSee("<span>Entrée")
}

func TestAnHtmxPageAnswersTheListAlone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Entry, func(entry *models.Entry) { entry.Name = "Courses" })

	client.WithHeader("HX-Request", "true").Get("/entries?page=1").AssertOK().
		AssertHeader("Vary", "HX-Request").
		AssertSee(`<div id="entries">`).
		AssertSee("<span>Courses</span>").
		AssertDontSee("<html")

	client.Get("/entries").AssertHeader("Vary", "HX-Request").
		AssertSee("<html").
		AssertSee(`<div class="mt-4 flex justify-center items-center" hx-boost="true" hx-target="#entries" hx-swap="outerHTML">`)
}
