package home

import (
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/cqs"
	"app/models"
)

type page struct {
	Progresses []models.BudgetBalanceProgress
	Search     search
}

// search is the year picked, from the query string, among the years offered: this one, then those with histories.
type search struct {
	Year  int   `json:"year"`
	Years []int `json:"-"`
}

type option struct {
	Value string
	Label string
}

// YearOptions are the years offered, as the select lists them.
func (s search) YearOptions() []option {
	options := make([]option, len(s.Years))
	for i, year := range s.Years {
		options[i] = option{Value: strconv.Itoa(year), Label: strconv.Itoa(year)}
	}

	return options
}

func (s *search) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Year, rule.In(s.Years...)),
	)
}

func Show(r *web.Request) *web.Response {
	years, err := cqs.Ask(r, actions.GetHistoryAvailableYears{})
	if err != nil {
		return web.Fail(err)
	}
	thisYear := date.Now(r).UTC().Year()
	search := search{Year: thisYear, Years: append([]int{thisYear}, slices.DeleteFunc(years, func(year int) bool { return year == thisYear })...)}
	if err := r.QueryInto(&search); err != nil {
		return web.Fail(err)
	}
	progresses, err := cqs.Ask(r, actions.GetBudgetBalanceProgresses{Year: search.Year})
	if err != nil {
		return web.Fail(err)
	}

	res := web.View("home", page{Progresses: progresses, Search: search}).WithHeader("Vary", "HX-Request")
	if r.Header.Get("HX-Request") != "" {
		res = res.Fragment("progresses")
	}

	return res
}
