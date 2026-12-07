package commands

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// pyxisLastMigration is pyxis master's last migration: the import reads that schema only, pyxis's own migrations
// bringing an older database up to it (amounts in cents, assignments' targets, periodic entries' state).
const pyxisLastMigration = `DoctrineMigrations\Version20261018090000`

// pyxisTables are pyxis's tables in the order of their foreign keys, with the columns both schemas share.
var pyxisTables = []struct {
	from, to string
	columns  []string
}{
	{"account", "accounts", []string{"id", "name", "enabled", "created_at", "updated_at"}},
	{"budget", "budgets", []string{"id", "name", "amount", "enabled", "read_only", "created_at", "updated_at"}},
	{"assignment", "assignments", []string{"id", "account_id", "name", "amount", "target", "created_at", "updated_at"}},
	{"entry", "entries", []string{"id", "account_id", "budget_id", "assignment_id", "name", "amount", "flags", "created_at", "updated_at"}},
	{"history_budget", "history_budgets", []string{"id", "budget_id", "date", "relative_progress", "amount", "spent"}},
	{"periodic_entry", "periodic_entries", []string{"id", "account_id", "assignment_id", "name", "amount", "execution_date", "last_execution_date", "enabled", "disable_when_target_reached", "created_at", "updated_at"}},
	{"periodic_entry_budget", "budget_periodic_entry", []string{"periodic_entry_id", "budget_id"}},
}

// ImportPyxis copies the data of a pyxis database (the pyxis connection, PYXIS_DATABASE_URL) into this one, as it is,
// in one transaction: rows already there fail on their keys and nothing is written.
type ImportPyxis struct{}

func (*ImportPyxis) Name() string { return "pyxis:import" }
func (*ImportPyxis) Description() string {
	return "Copy the data of a pyxis database (PYXIS_DATABASE_URL) into this one"
}

func (*ImportPyxis) Run(ctx context.Context, c *console.Console) error {
	pyxis := db.Connection(ctx, "pyxis")
	upToDate, err := db.Table("doctrine_migration_versions").WhereEq("version", pyxisLastMigration).Exists(pyxis)
	if err != nil {
		return err
	}
	if !upToDate {
		return errors.New("the pyxis database misses its last migration (master 74014e3): bring pyxis up to date first")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range pyxisTables {
			rows, err := readRows(pyxis, table.from, table.columns)
			if err != nil {
				return err
			}
			for batch := range slices.Chunk(rows, 1000) {
				if err := db.Table(table.to).Insert(ctx, batch...); err != nil {
					return err
				}
			}
			c.Infof("%s: %d", table.to, len(rows))
		}

		return nil
	})
	if err != nil {
		return err
	}
	c.Success("The pyxis data has been imported.")

	return nil
}

// readRows reads a table's columns as the driver gives them, to write back as they are.
func readRows(ctx context.Context, table string, columns []string) ([]db.Values, error) {
	rows, err := db.From(ctx).QueryContext(ctx, "select "+strings.Join(columns, ", ")+" from "+table)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var read []db.Values
	for rows.Next() {
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		row := make(db.Values, len(columns))
		for i, column := range columns {
			row[column] = values[i]
		}
		read = append(read, row)
	}

	return read, rows.Err()
}
