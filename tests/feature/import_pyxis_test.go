package feature_test

import (
	"net/url"
	"os"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// importing builds a pyxis database from testdata/pyxis.sql, each change applied to its SQL first, and returns a client
// whose pyxis connection reads it; the database is dropped when the test ends.
func importing(t *testing.T, change ...func(sql string) string) *laraveltest.Client {
	t.Helper()
	statements, err := os.ReadFile("testdata/pyxis.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(statements)
	for _, apply := range change {
		sql = apply(sql)
	}

	var server, source string
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		configure := options.Configure
		options.Configure = func(cfg *config.Config, env *config.Env) {
			configure(cfg, env)
			u, err := url.Parse(cfg.Database.URL)
			if err != nil {
				t.Fatal(err)
			}
			server = u.String()
			u.Path = "/pyxis_source_test"
			source = u.String()
			cfg.Database.Connections["pyxis"] = config.Connection{URL: source}
		}
	}))

	admin := open(t, server)
	for _, statement := range []string{"drop database if exists pyxis_source_test", "create database pyxis_source_test"} {
		if _, err := admin.Exec(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _, _ = admin.Exec(t.Context(), "drop database if exists pyxis_source_test") })
	pyxis := open(t, source)
	for statement := range strings.SplitSeq(sql, ";\n") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := pyxis.Exec(t.Context(), statement); err != nil {
			t.Fatalf("%v in %s", err, statement)
		}
	}

	return client
}

func open(t *testing.T, url string) *db.DB {
	t.Helper()
	conn, err := db.Open(db.Config{URL: url}, mysql.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func flags(json string) db.Expr { return db.Raw("cast(? as json)", json) }

func TestTheImportCopiesAPyxisDatabaseAsItIs(t *testing.T) {
	client := importing(t)

	client.Command("pyxis:import").AssertSuccessful().
		AssertErrorOutputContains("accounts: 2").
		AssertErrorOutputContains("budgets: 3").
		AssertErrorOutputContains("assignments: 2").
		AssertErrorOutputContains("entries: 5").
		AssertErrorOutputContains("history_budgets: 2").
		AssertErrorOutputContains("periodic_entries: 2").
		AssertErrorOutputContains("budget_periodic_entry: 2").
		AssertErrorOutputContains("The pyxis data has been imported.")

	for table, rows := range map[string][]db.Values{
		"accounts": {
			{"id": 1, "name": "Livret A", "enabled": true, "created_at": "2019-09-17 20:03:52", "updated_at": "2025-03-01 08:02:33"},
			{"id": 3, "name": "Compte clos", "enabled": false, "created_at": "2020-01-04 10:00:00", "updated_at": nil},
		},
		"budgets": {
			{"id": 2, "name": "Vacances", "amount": 120000, "enabled": true, "read_only": false, "created_at": "2019-09-17 20:03:52", "updated_at": "2025-03-01 08:02:33"},
			{"id": 5, "name": "Ancien budget", "amount": 30000, "enabled": false, "read_only": false, "updated_at": nil},
			{"id": 7, "name": "Budget initial", "amount": 0, "enabled": true, "read_only": true},
		},
		"assignments": {
			{"id": 4, "account_id": 1, "name": "Épargne de précaution", "amount": 160000, "target": nil, "created_at": "2025-09-17 16:13:07", "updated_at": nil},
			{"id": 6, "account_id": 3, "name": "Enveloppe Noël", "amount": 0, "target": 50000, "updated_at": "2025-11-02 10:00:00"},
		},
		"entries": {
			{"id": 10, "account_id": 1, "budget_id": nil, "assignment_id": nil, "name": "Import des dépenses", "amount": 1847699, "flags": flags(`["hidden"]`), "created_at": "2025-09-17 15:51:39", "updated_at": "2025-09-17 15:51:39"},
			{"id": 11, "account_id": 1, "budget_id": 2, "name": "Train", "amount": -8990, "flags": flags(`[]`), "created_at": "2025-07-14 09:30:00", "updated_at": nil},
			{"id": 12, "account_id": 3, "budget_id": 7, "name": "Équilibrage", "amount": -2500, "flags": flags(`["balance"]`), "created_at": "2026-01-03 18:00:00"},
			{"id": 13, "account_id": 3, "budget_id": nil, "assignment_id": 6, "name": "Versement Noël", "amount": 15000, "flags": flags(`["periodic_entry"]`), "created_at": "2026-11-05 14:00:04"},
			{"id": 14, "account_id": 1, "budget_id": 5, "name": "Transfert", "amount": 1200, "flags": flags(`["transfert", "hidden"]`), "created_at": "2026-02-01 12:00:00"},
		},
		"history_budgets": {
			{"id": 1, "budget_id": 2, "date": "2025-01-01", "relative_progress": 33.333333333333336, "amount": 120000, "spent": 40000},
			{"id": 2, "budget_id": nil, "date": "2024-01-01", "relative_progress": 0, "amount": 30000, "spent": nil},
		},
		"periodic_entries": {
			{"id": 2, "account_id": 1, "assignment_id": nil, "name": "Provision charges annuelles", "amount": nil, "execution_date": "2018-01-05 00:00:00", "last_execution_date": "2026-11-05 14:00:04", "enabled": true, "disable_when_target_reached": false, "created_at": "2019-09-17 20:03:52", "updated_at": "2026-11-05 14:00:04"},
			{"id": 3, "account_id": 3, "assignment_id": 6, "name": "Épargne Noël", "amount": 15000, "execution_date": "2025-10-05 00:00:00", "last_execution_date": nil, "enabled": false, "disable_when_target_reached": true, "updated_at": nil},
		},
		"budget_periodic_entry": {
			{"periodic_entry_id": 2, "budget_id": 2},
			{"periodic_entry_id": 2, "budget_id": 5},
		},
	} {
		client.AssertDatabaseCount(table, len(rows))
		for _, row := range rows {
			client.AssertDatabaseHas(table, row)
		}
	}
}

func TestTheImportRefusesAPyxisDatabaseNotAtMaster(t *testing.T) {
	client := importing(t, func(sql string) string {
		return strings.Replace(sql, `Version20261018090000`, `Version20261017170000`, 1)
	})

	client.Command("pyxis:import").AssertFailed().
		AssertErrorOutputContains("the pyxis database misses its last migration (master 74014e3): bring pyxis up to date first")
	client.AssertDatabaseCount("accounts", 0)
}

func TestTheImportWritesNothingWhenARowIsAlreadyThere(t *testing.T) {
	client := importing(t)
	client.Create(factories.Budget, func(budget *models.Budget) { budget.ID = 5 })

	client.Command("pyxis:import").AssertFailed()
	client.AssertDatabaseCount("accounts", 0)
	client.AssertDatabaseCount("budgets", 1)
}
