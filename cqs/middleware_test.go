package cqs_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cqs"
)

type nameBudget struct {
	BudgetID int64  `json:"budget_id"`
	Name     string `json:"name"`
}

func (c *nameBudget) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Name, rule.Required, rule.Max(50)))
}

type searchEntries struct {
	cqs.Returns[[]string]
	Search string `json:"search"`
}

func (q *searchEntries) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Search, rule.Max(5)))
}

// archiveBudget's business rule reads the database: the budget's key must be remembered.
type archiveBudget struct {
	Key string `json:"key"`
}

func (c *archiveBudget) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Key, rule.Func(func(ctx context.Context, field validation.Field) error {
		if !remembered(ctx, field.String()) {
			return field.Fail("The :attribute is unknown.")
		}
		return nil
	})))
}

func remember(ctx context.Context, key string) error {
	return db.Table("cache").Insert(ctx, db.Values{"key": key, "value": "", "expiration": time.Now()})
}

func remembered(ctx context.Context, key string) bool {
	found, err := db.Table("cache").WhereEq("key", key).Exists(ctx)

	return err == nil && found
}

func TestAnInvalidCommandIsRefusedBeforeItsHandler(t *testing.T) {
	client, logged := newApp(t, cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
		t.Error("the handler ran")
		return nil
	}))

	err := cqs.Dispatch(client.Context(), nameBudget{BudgetID: 3})

	invalid, ok := errors.AsType[*web.InputError](err)
	if !ok || len(invalid.Fields.Messages("name")) == 0 {
		t.Fatalf("got %v, want an input error on name", err)
	}
	if lines := logged.of("cqs_test.nameBudget"); len(lines) > 0 {
		t.Errorf("logged %v, want nothing for an invalid message", lines)
	}
}

func TestAnInvalidQueryIsRefusedToo(t *testing.T) {
	client, _ := newApp(t, cqs.HandleQuery(func(ctx context.Context, query searchEntries) ([]string, error) {
		t.Error("the handler ran")
		return nil, nil
	}))

	_, err := cqs.Ask(client.Context(), searchEntries{Search: "too long"})

	if invalid, ok := errors.AsType[*web.InputError](err); !ok || len(invalid.Fields.Messages("search")) == 0 {
		t.Errorf("got %v, want an input error on search", err)
	}
}

func TestABusinessRuleSeesTheWritesOfTheCommandThatDispatchedIt(t *testing.T) {
	var archived []string
	client, _ := newApp(t,
		cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
			if err := remember(ctx, "budget-3"); err != nil {
				return err
			}
			return cqs.Dispatch(ctx, archiveBudget{Key: "budget-3"})
		}),
		cqs.HandleCommand(func(ctx context.Context, command archiveBudget) error {
			archived = append(archived, command.Key)
			return nil
		}),
	)

	if err := cqs.Dispatch(client.Context(), nameBudget{Name: "Vacances"}); err != nil {
		t.Fatal(err)
	}

	if len(archived) != 1 {
		t.Errorf("archived %v, want budget-3", archived)
	}
}

func TestAFailedCommandRollsBackItsWrites(t *testing.T) {
	client, _ := newApp(t, cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
		if err := remember(ctx, "budget-3"); err != nil {
			return err
		}
		return errors.New("the budget is closed")
	}))

	err := cqs.Dispatch(client.Context(), nameBudget{Name: "Vacances"})

	if err == nil || remembered(client.Context(), "budget-3") {
		t.Errorf("got %v and the write kept, want the error and the write rolled back", err)
	}
}

func TestAFailedNestedCommandRollsBackOnlyItsOwnWrites(t *testing.T) {
	client, _ := newApp(t,
		cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
			if err := remember(ctx, "outer"); err != nil {
				return err
			}
			if err := cqs.Dispatch(ctx, archiveBudget{Key: "outer"}); err == nil {
				t.Error("the nested command succeeded, want its failure")
			}
			return nil
		}),
		cqs.HandleCommand(func(ctx context.Context, command archiveBudget) error {
			if err := remember(ctx, "nested"); err != nil {
				return err
			}
			return errors.New("the archive is full")
		}),
	)

	if err := cqs.Dispatch(client.Context(), nameBudget{Name: "Vacances"}); err != nil {
		t.Fatal(err)
	}

	if !remembered(client.Context(), "outer") || remembered(client.Context(), "nested") {
		t.Error("want the outer write kept and the nested one rolled back")
	}
}

func TestAQueryRunsOutsideATransaction(t *testing.T) {
	client, _ := newApp(t, cqs.HandleQuery(func(ctx context.Context, query searchEntries) ([]string, error) {
		if err := remember(ctx, "read"); err != nil {
			return nil, err
		}
		return nil, errors.New("the search failed")
	}))

	_, err := cqs.Ask(client.Context(), searchEntries{})

	if err == nil || !remembered(client.Context(), "read") {
		t.Errorf("got %v and the write rolled back, want the error and no transaction to roll back", err)
	}
}

func TestACompletedMessageIsLoggedWithItsDuration(t *testing.T) {
	client, logged := newApp(t, cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
		return nil
	}))

	if err := cqs.Dispatch(client.Context(), nameBudget{Name: "Vacances"}); err != nil {
		t.Fatal(err)
	}

	want := []string{"INFO Started", "INFO Completed duration_ms"}
	if lines := logged.of("cqs_test.nameBudget"); !slices.Equal(lines, want) {
		t.Errorf("logged %q, want %q", lines, want)
	}
}

func TestAFailedMessageIsLoggedAsAnError(t *testing.T) {
	client, logged := newApp(t, cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
		return errors.New("the budget is closed")
	}))

	_ = cqs.Dispatch(client.Context(), nameBudget{Name: "Vacances"})

	want := []string{"INFO Started", "ERROR Failed duration_ms error=the budget is closed"}
	if lines := logged.of("cqs_test.nameBudget"); !slices.Equal(lines, want) {
		t.Errorf("logged %q, want %q", lines, want)
	}
}

func TestExpectedFailuresAreLoggedAsSkippedAndStillReturned(t *testing.T) {
	notDue := errors.New("the periodic entry is not due")
	failures := map[string]func(ctx context.Context) error{
		"skipped": func(ctx context.Context) error {
			return cqs.Skip(notDue)
		},
		"not found": func(ctx context.Context) error {
			_, err := db.Table("cache").WhereEq("key", "missing").Value[string](ctx, "value")
			return err
		},
		"forbidden": func(ctx context.Context) error {
			return web.Errorf(http.StatusForbidden, "The budget is closed.")
		},
	}
	for name, fail := range failures {
		t.Run(name, func(t *testing.T) {
			client, logged := newApp(t, cqs.HandleCommand(func(ctx context.Context, command nameBudget) error {
				return fail(ctx)
			}))

			err := cqs.Dispatch(client.Context(), nameBudget{Name: "Vacances"})

			lines := logged.of("cqs_test.nameBudget")
			if err == nil || len(lines) != 2 || !strings.HasPrefix(lines[1], "INFO Skipped duration_ms reason=") {
				t.Errorf("got %v and logged %q, want the error and a skipped line", err, lines)
			}
		})
	}

	t.Run("still matched", func(t *testing.T) {
		if err := cqs.Skip(notDue); !errors.Is(err, notDue) {
			t.Errorf("got %v, want the skipped error to match the original", err)
		}
	})

	t.Run("told from a failure", func(t *testing.T) {
		if !cqs.Skipped(fmt.Errorf("periodic entry 3: %w", cqs.Skip(notDue))) {
			t.Error("a skipped error, wrapped, is not told as skipped")
		}
		if cqs.Skipped(notDue) || cqs.Skipped(web.Errorf(http.StatusForbidden, "The budget is closed.")) || cqs.Skipped(nil) {
			t.Error("an error not marked with Skip is told as skipped")
		}
	})
}
