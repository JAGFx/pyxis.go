package actions

import (
	"app/cqs"
)

// Handlers lists the handler of every command and query, installed with the bus in bootstrap/app.go.
var Handlers = []cqs.Handler{
	cqs.HandleQuery(findAccounts),
	cqs.HandleQuery(getAccount),
	cqs.HandleQuery(getAmountBalance),
	cqs.HandleCommand(createOrUpdateAccount),
	cqs.HandleCommand(disableAccount),
	cqs.HandleCommand(enableAccount),
	cqs.HandleQuery(findBudgets),
	cqs.HandleQuery(getBudget),
	cqs.HandleQuery(getBudgetCashFlowsByAccount),
	cqs.HandleCommand(createOrUpdateBudget),
	cqs.HandleCommand(disableBudget),
	cqs.HandleCommand(enableBudget),
	cqs.HandleCommand(applyBudgetAccountBalance),
	cqs.HandleQuery(findBudgetProgresses),
	cqs.HandleQuery(findHistoryBudgets),
	cqs.HandleCommand(generateHistoryBudgetsForYear),
	cqs.HandleQuery(getBudgetBalanceProgresses),
	cqs.HandleQuery(getHistoryAvailableYears),
	cqs.HandleQuery(findAssignments),
	cqs.HandleQuery(getAssignment),
	cqs.HandleCommand(createOrUpdateAssignment),
	cqs.HandleCommand(removeAssignment),
	cqs.HandleQuery(findEntries),
	cqs.HandleQuery(getEntry),
	cqs.HandleCommand(createOrUpdateEntry),
	cqs.HandleCommand(removeEntry),
	cqs.HandleQuery(findPeriodicEntries),
	cqs.HandleQuery(getPeriodicEntry),
	cqs.HandleCommand(createOrUpdatePeriodicEntry),
	cqs.HandleCommand(removePeriodicEntry),
	cqs.HandleCommand(applyPeriodicEntry),
	cqs.HandleCommand(transfer),
}
