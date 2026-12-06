package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_134909_create_accounts_table", Run: createAccountsTable},
	{Name: "2026_12_06_134911_create_budgets_table", Run: createBudgetsTable},
	{Name: "2026_12_06_134914_create_history_budgets_table", Run: createHistoryBudgetsTable},
	{Name: "2026_12_06_134916_create_assignments_table", Run: createAssignmentsTable},
	{Name: "2026_12_06_135145_create_entries_table", Run: createEntriesTable},
	{Name: "2026_12_06_135147_create_periodic_entries_table", Run: createPeriodicEntriesTable},
	{Name: "2026_12_06_135150_create_budget_periodic_entry_table", Run: createBudgetPeriodicEntryTable},
}
