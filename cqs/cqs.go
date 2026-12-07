// Package cqs is the bus every business operation goes through, as pyxis's command and query buses:
// a command writes and returns only an error, a query reads and returns its result. On its way, a message
// is validated, a command runs in a transaction, and both are logged.
package cqs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Bus routes each message to its handler. Install it with laravel.Options.Packages.
type Bus struct {
	handlers []Handler
	byType   map[reflect.Type]Handler
}

// New returns the bus with its handlers, one per message type.
func New(handlers ...Handler) *Bus {
	return &Bus{handlers: handlers}
}

// Register installs the bus as the package's service, so Dispatch and Ask find it from any context.
func (b *Bus) Register(app *laravel.Registrar) error {
	byType := make(map[reflect.Type]Handler, len(b.handlers))
	for _, handler := range b.handlers {
		if _, taken := byType[handler.message]; taken {
			return fmt.Errorf("cqs: %s has two handlers", handler.message)
		}
		byType[handler.message] = handler
	}
	b.byType = byType
	app.Services(b)

	return nil
}

// Handler runs one type of message, built with HandleCommand or HandleQuery.
type Handler struct {
	message  reflect.Type
	query    bool
	validate func(ctx context.Context, message any) (any, error)
	handle   func(ctx context.Context, message any) (any, error)
}

// HandleCommand returns the handler of the command type C.
func HandleCommand[C any](handle func(ctx context.Context, command C) error) Handler {
	return Handler{
		message:  reflect.TypeFor[C](),
		validate: validator[C](),
		handle: func(ctx context.Context, message any) (any, error) {
			return nil, handle(ctx, message.(C))
		},
	}
}

// HandleQuery returns the handler of the query type Q, which answers an R.
func HandleQuery[Q Query[R], R any](handle func(ctx context.Context, query Q) (R, error)) Handler {
	return Handler{
		message:  reflect.TypeFor[Q](),
		query:    true,
		validate: validator[Q](),
		handle: func(ctx context.Context, message any) (any, error) {
			return handle(ctx, message.(Q))
		},
	}
}

// validator checks a message with its Rules, business rules reading the database included: a failure
// comes back as an *web.InputError, which web.Fail renders as a failed form.
func validator[M any]() func(ctx context.Context, message any) (any, error) {
	return func(ctx context.Context, message any) (any, error) {
		checked := message.(M)
		if _, ok := any(&checked).(interface{ Rules() validation.Rules }); !ok {
			return checked, nil
		}
		failed, err := validation.Validate(ctx, &checked)
		if err != nil {
			return nil, err
		}
		if len(failed) > 0 {
			return nil, &web.InputError{Fields: failed}
		}

		return checked, nil
	}
}

// Returns, embedded in a query, declares the type of its result: Ask returns an R.
type Returns[R any] struct{}

func (Returns[R]) returns(R) {}

// Query is a message embedding Returns[R].
type Query[R any] interface {
	returns(R)
}

// Dispatch runs a command through the bus.
func Dispatch(ctx context.Context, command any) error {
	_, err := laravel.ServicesOf[*Bus](ctx).run(ctx, command, false)

	return err
}

// Ask runs a query through the bus and returns its result.
func Ask[R any](ctx context.Context, query Query[R]) (R, error) {
	result, err := laravel.ServicesOf[*Bus](ctx).run(ctx, query, true)
	if err != nil {
		var zero R
		return zero, err
	}
	answer, _ := result.(R)

	return answer, nil
}

func (b *Bus) run(ctx context.Context, message any, query bool) (any, error) {
	handler, ok := b.byType[reflect.TypeOf(message)]
	switch {
	case !ok:
		return nil, fmt.Errorf("cqs: no handler for %T: list one in actions.Handlers", message)
	case handler.query && !query:
		return nil, fmt.Errorf("cqs: %T is a query: ask it with cqs.Ask", message)
	}

	message, err := handler.validate(ctx, message)
	if err != nil {
		return nil, err
	}
	if handler.query {
		return logged(ctx, message, handler.handle)
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (any, error) {
		return logged(ctx, message, handler.handle)
	})
}

// logged runs the handler between a « Started » and a « Completed », « Skipped » or « Failed » line;
// the context gives the correlation (request_id, or the task or command running).
func logged(ctx context.Context, message any, handle func(context.Context, any) (any, error)) (any, error) {
	name := fmt.Sprintf("%T", message)
	slog.InfoContext(ctx, "Started", "message", name)
	start := time.Now()

	result, err := handle(ctx, message)

	duration := slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000)
	switch {
	case err == nil:
		slog.InfoContext(ctx, "Completed", "message", name, duration)
	case expected(err):
		slog.InfoContext(ctx, "Skipped", "message", name, duration, "reason", err.Error())
	default:
		slog.ErrorContext(ctx, "Failed", "message", name, duration, "error", err.Error())
	}

	return result, err
}

// Skip marks an error as an expected failure (not due, already done...), as pyxis's ExpectedFailureInterface:
// the bus logs it as skipped rather than failed, and still returns it.
func Skip(err error) error {
	if err == nil {
		return nil
	}

	return skipped{err}
}

type skipped struct{ error }

func (s skipped) Unwrap() error { return s.error }

// Skipped reports whether err was marked as an expected failure with Skip, so a caller going through many messages
// tells what it skipped from what failed.
func Skipped(err error) bool {
	_, ok := errors.AsType[skipped](err)

	return ok
}

// expected tells a skipped failure, or an error carrying a 4xx status (404, 403...), which Laravel treats
// as an expected outcome rather than a fault.
func expected(err error) bool {
	if Skipped(err) {
		return true
	}
	coded, ok := errors.AsType[interface {
		error
		StatusCode() int
	}](err)

	return ok && coded.StatusCode() >= 400 && coded.StatusCode() < 500
}
