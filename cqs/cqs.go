// Package cqs is the bus every business operation goes through, as pyxis's command and query buses:
// a command writes and returns only an error, a query reads and returns its result.
package cqs

import (
	"context"
	"fmt"
	"reflect"

	laravel "go.laravel.com"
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
	message reflect.Type
	query   bool
	handle  func(ctx context.Context, message any) (any, error)
}

// HandleCommand returns the handler of the command type C.
func HandleCommand[C any](handle func(ctx context.Context, command C) error) Handler {
	return Handler{
		message: reflect.TypeFor[C](),
		handle: func(ctx context.Context, message any) (any, error) {
			return nil, handle(ctx, message.(C))
		},
	}
}

// HandleQuery returns the handler of the query type Q, which answers an R.
func HandleQuery[Q Query[R], R any](handle func(ctx context.Context, query Q) (R, error)) Handler {
	return Handler{
		message: reflect.TypeFor[Q](),
		query:   true,
		handle: func(ctx context.Context, message any) (any, error) {
			return handle(ctx, message.(Q))
		},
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

	return handler.handle(ctx, message)
}
