package cqs_test

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/laraveltest"

	"app/cqs"
	"app/database/migrations"
)

// newApp builds an application on the test database whose bus holds only the given handlers,
// and returns what it logs. The bus logs with slog's default logger, which App.Run sets to the
// application's in production: the test sets it to a recorder, so these tests do not run in parallel.
func newApp(t testing.TB, handlers ...cqs.Handler) (*laraveltest.Client, *logs) {
	t.Helper()
	logged := &logs{}
	previous := slog.Default()
	slog.SetDefault(slog.New(logged))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return laraveltest.New(t, options(handlers...), laraveltest.RefreshDatabase), logged
}

func options(handlers ...cqs.Handler) laravel.Options {
	return laravel.Options{
		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Packages:   []laravel.Package{cqs.New(handlers...)},
	}
}

// logs records the lines logged by the application under test.
type logs struct {
	mu    sync.Mutex
	lines []slog.Record
}

func (l *logs) Enabled(context.Context, slog.Level) bool { return true }

func (l *logs) Handle(_ context.Context, record slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, record.Clone())

	return nil
}

func (l *logs) WithAttrs([]slog.Attr) slog.Handler { return l }

func (l *logs) WithGroup(string) slog.Handler { return l }

// of returns the lines about a message as "LEVEL Message key=value...", in order.
func (l *logs) of(message string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var found []string
	for _, record := range l.lines {
		line, about := fmt.Sprintf("%s %s", record.Level, record.Message), false
		record.Attrs(func(attr slog.Attr) bool {
			switch attr.Key {
			case "message":
				about = attr.Value.String() == message
			case "duration_ms":
				line += " duration_ms"
			default:
				line += fmt.Sprintf(" %s=%s", attr.Key, attr.Value)
			}
			return true
		})
		if about {
			found = append(found, line)
		}
	}

	return found
}
