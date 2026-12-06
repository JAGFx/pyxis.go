package cqs_test

import (
	"context"
	"strings"
	"testing"

	laravel "go.laravel.com"

	"app/cqs"
)

type renameAccount struct {
	AccountID int64
	Name      string
}

type closeAccount struct {
	AccountID int64
}

type countAccounts struct {
	cqs.Returns[int]
	Search string
}

func TestACommandReachesItsHandler(t *testing.T) {
	var renamed []renameAccount
	client, _ := newApp(t, cqs.HandleCommand(func(ctx context.Context, command renameAccount) error {
		renamed = append(renamed, command)
		return nil
	}))

	if err := cqs.Dispatch(client.Context(), renameAccount{AccountID: 7, Name: "Livret A"}); err != nil {
		t.Fatal(err)
	}

	if len(renamed) != 1 || renamed[0].AccountID != 7 || renamed[0].Name != "Livret A" {
		t.Errorf("handled %v, want the one command dispatched", renamed)
	}
}

func TestAQueryReturnsItsHandlersAnswer(t *testing.T) {
	client, _ := newApp(t, cqs.HandleQuery(func(ctx context.Context, query countAccounts) (int, error) {
		return len(query.Search), nil
	}))

	count, err := cqs.Ask(client.Context(), countAccounts{Search: "livret"})
	if err != nil {
		t.Fatal(err)
	}

	if count != 6 {
		t.Errorf("got %d, want 6", count)
	}
}

func TestAHandlerDispatchesAnotherCommandThroughTheBus(t *testing.T) {
	var closed []int64
	client, _ := newApp(t,
		cqs.HandleCommand(func(ctx context.Context, command renameAccount) error {
			return cqs.Dispatch(ctx, closeAccount{AccountID: command.AccountID})
		}),
		cqs.HandleCommand(func(ctx context.Context, command closeAccount) error {
			closed = append(closed, command.AccountID)
			return nil
		}),
	)

	if err := cqs.Dispatch(client.Context(), renameAccount{AccountID: 7}); err != nil {
		t.Fatal(err)
	}

	if len(closed) != 1 || closed[0] != 7 {
		t.Errorf("closed %v, want account 7", closed)
	}
}

func TestAQueryCannotBeDispatched(t *testing.T) {
	client, _ := newApp(t, cqs.HandleQuery(func(ctx context.Context, query countAccounts) (int, error) {
		t.Error("the query ran")
		return 0, nil
	}))

	err := cqs.Dispatch(client.Context(), countAccounts{})

	if err == nil || !strings.Contains(err.Error(), "cqs_test.countAccounts is a query") {
		t.Errorf("got %v, want an error saying countAccounts is a query", err)
	}
}

func TestAMessageWithoutHandlerFails(t *testing.T) {
	client, _ := newApp(t)

	err := cqs.Dispatch(client.Context(), closeAccount{AccountID: 7})

	if err == nil || !strings.Contains(err.Error(), "no handler for cqs_test.closeAccount") {
		t.Errorf("got %v, want an error naming closeAccount", err)
	}
}

func TestAMessageWithTwoHandlersStopsTheApp(t *testing.T) {
	handle := func(ctx context.Context, command closeAccount) error { return nil }

	_, err := laravel.New(options(cqs.HandleCommand(handle), cqs.HandleCommand(handle)))

	if err == nil || !strings.Contains(err.Error(), "cqs_test.closeAccount has two handlers") {
		t.Errorf("got %v, want an error naming closeAccount", err)
	}
}
