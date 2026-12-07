package actions

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/cqs"
	"app/models"
	"app/rules"
)

// FindPeriodicEntries lists the periodic entries by name, each with its account, its assignment and its budgets: the
// enabled or the disabled ones when Enabled is given, all of them otherwise; and, when given, only those whose name
// contains Name, whatever its case, and of the Type: a « Balance » has no budget and an amount, a provision budgets and
// no amount (pyxis's repository).
type FindPeriodicEntries struct {
	cqs.Returns[[]models.PeriodicEntry]

	Enabled *bool
	Name    string
	Type    models.EntryType
}

func findPeriodicEntries(ctx context.Context, query FindPeriodicEntries) ([]models.PeriodicEntry, error) {
	periodicEntries := model.Query[models.PeriodicEntry]().With("account").With("assignment").With("budgets").OrderBy("name")
	if query.Enabled != nil {
		periodicEntries = periodicEntries.WhereEq("enabled", *query.Enabled)
	}
	if query.Name != "" {
		periodicEntries = periodicEntries.WhereLike("name", contains(query.Name), false)
	}
	switch query.Type {
	case models.TypeSpent:
		periodicEntries = periodicEntries.DoesntHave("budgets").WhereNotNull("amount")
	case models.TypeForecast:
		periodicEntries = periodicEntries.Has("budgets").WhereNull("amount")
	}

	return periodicEntries.Get(ctx)
}

// GetPeriodicEntry reads the periodic entry ID with its budgets.
type GetPeriodicEntry struct {
	cqs.Returns[models.PeriodicEntry]

	ID int64
}

func getPeriodicEntry(ctx context.Context, query GetPeriodicEntry) (models.PeriodicEntry, error) {
	return model.Query[models.PeriodicEntry]().With("budgets").Find(ctx, query.ID)
}

// CreateOrUpdatePeriodicEntry creates a periodic entry when ID is 0, changes the periodic entry ID otherwise: a
// « Balance » of Amount, in euros as typed, which may feed the assignment AssignmentID, or a provision split over the
// budgets BudgetIDs, without amount. ID comes from the route, never from the form.
type CreateOrUpdatePeriodicEntry struct {
	ID                       int64            `json:"-"`
	AccountID                int64            `json:"account"`
	Name                     string           `json:"name"`
	Amount                   *numeric.Decimal `json:"amount"`
	AssignmentID             *int64           `json:"assignment"`
	DisableWhenTargetReached bool             `json:"disable_when_target_reached"`
	ExecutionDate            *date.Date       `json:"execution_date"`
	BudgetIDs                []int64          `json:"budgets"`
	Enabled                  bool             `json:"enabled"`
}

// isForecast tells a provision from a « Balance », as the periodic entry's IsForecast does.
func (c *CreateOrUpdatePeriodicEntry) isForecast() bool {
	return len(c.BudgetIDs) > 0 || c.Amount == nil
}

func (c *CreateOrUpdatePeriodicEntry) Rules() validation.Rules {
	return validation.For(c,
		// A blank account reads as 0, which Required lets through: ActiveAccount answers it.
		rule.Field(&c.AccountID, rules.ActiveAccount),
		rule.Field(&c.Name, rules.Required, rules.MaxLength(255)),
		rule.Field(&c.Amount, rule.Bail, rules.Money,
			rule.When(!c.isForecast(), rules.AboveZero),
			rule.When(c.isForecast(), rules.Null),
		),
		rule.Field(&c.AssignmentID, rule.Bail, rule.Func(c.isOfTheAccount),
			rule.When(c.isForecast(), rule.Prohibited.Message("Une affectation ne peut être utilisée que pour une entrée périodique sans budget.")),
		),
		rule.Field(&c.DisableWhenTargetReached, rule.Func(c.hasATarget)),
		rule.Field(&c.ExecutionDate, rules.Required),
		rule.Field(&c.BudgetIDs,
			rule.When(c.Amount == nil, rule.Required.Message("Renseignez un montant ou au moins un budget.")),
			rules.ActiveBudgets,
		),
	)
}

// isOfTheAccount offers the assignments of the periodic entry's account only (pyxis's choice list).
func (c *CreateOrUpdatePeriodicEntry) isOfTheAccount(ctx context.Context, field validation.Field) error {
	assignment, found, err := c.assignment(ctx)
	if err != nil {
		return err
	}
	if !found || assignment.AccountID != c.AccountID {
		return field.Fail("Le choix sélectionné est invalide.")
	}

	return nil
}

// hasATarget stops the periodic entry at its assignment's target only when there is one to reach.
func (c *CreateOrUpdatePeriodicEntry) hasATarget(ctx context.Context, field validation.Field) error {
	if !c.DisableWhenTargetReached {
		return nil
	}
	assignment, found, err := c.assignment(ctx)
	if err != nil {
		return err
	}
	if !found || assignment.Target == nil {
		return field.Fail("L'arrêt automatique nécessite une affectation avec un objectif.")
	}

	return nil
}

// assignment reads the assignment the periodic entry feeds; found is false without one, or for an unknown one.
func (c *CreateOrUpdatePeriodicEntry) assignment(ctx context.Context) (assignment models.Assignment, found bool, err error) {
	if c.AssignmentID == nil {
		return models.Assignment{}, false, nil
	}
	assignment, err = model.Find[models.Assignment](ctx, *c.AssignmentID)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return models.Assignment{}, false, nil
	}

	return assignment, err == nil, err
}

func createOrUpdatePeriodicEntry(ctx context.Context, command CreateOrUpdatePeriodicEntry) error {
	periodic := models.PeriodicEntry{}
	if command.ID != 0 {
		var err error
		if periodic, err = model.Find[models.PeriodicEntry](ctx, command.ID); err != nil {
			return err
		}
	}
	periodic.AccountID, periodic.AssignmentID, periodic.Name = command.AccountID, command.AssignmentID, command.Name
	periodic.ExecutionDate = command.ExecutionDate.In(time.UTC)
	periodic.Enabled, periodic.DisableWhenTargetReached = command.Enabled, command.DisableWhenTargetReached
	periodic.Amount = nil
	if command.Amount != nil {
		amount, err := cents(*command.Amount)
		if err != nil {
			return err
		}
		periodic.Amount = &amount
	}
	var err error
	if periodic.ID == 0 {
		err = model.Create(ctx, &periodic)
	} else {
		err = model.Save(ctx, &periodic)
	}
	if err != nil {
		return err
	}
	_, err = model.Sync(ctx, &periodic, "budgets", command.BudgetIDs)

	return err
}

// RemovePeriodicEntry removes the periodic entry ID and its links to budgets; the entries it made stay.
type RemovePeriodicEntry struct {
	ID int64
}

func removePeriodicEntry(ctx context.Context, command RemovePeriodicEntry) error {
	periodic, err := model.Find[models.PeriodicEntry](ctx, command.ID)
	if err != nil {
		return err
	}

	return model.Delete(ctx, &periodic)
}

// The periodic entries ApplyPeriodicEntry skips, pyxis's expected failures.
var (
	errPeriodicEntryDisabled = errors.New("the periodic entry is disabled")
	errPeriodicEntryNotDue   = errors.New("the periodic entry is not scheduled for today")
	errPeriodicEntryApplied  = errors.New("the periodic entry has already been applied this month")
)

// ApplyPeriodicEntry applies the periodic entry ID on Date, a day: a « Balance », one entry of its amount feeding its
// assignment; a provision, one entry per active budget of the month's share; each flagged « Entrée périodique ». A
// periodic entry disabled, not due that day or already applied that month is skipped. One stopping at its assignment's
// target is disabled once the target is reached, without being applied when it already was.
type ApplyPeriodicEntry struct {
	ID   int64
	Date time.Time
}

func applyPeriodicEntry(ctx context.Context, command ApplyPeriodicEntry) error {
	periodic, err := cqs.Ask(ctx, GetPeriodicEntry{ID: command.ID})
	if err != nil {
		return err
	}
	switch {
	case !periodic.Enabled:
		return cqs.Skip(errPeriodicEntryDisabled)
	case !periodic.AppliesOn(command.Date):
		return cqs.Skip(errPeriodicEntryNotDue)
	case periodic.AppliedIn(command.Date):
		return cqs.Skip(errPeriodicEntryApplied)
	}
	// Enabled again while its target is still reached: disabled without feeding the assignment, and without an error,
	// which would roll the disabling back.
	if reached, err := reachedItsTarget(ctx, periodic); err != nil || reached {
		if err != nil {
			return err
		}

		return disableAtTarget(ctx, periodic, false)
	}

	for _, entry := range periodicEntries(periodic, command.Date.UTC().Month()) {
		if err := cqs.Dispatch(ctx, entry); err != nil {
			return err
		}
	}
	if err := model.Update(ctx, &periodic, db.Values{"last_execution_date": command.Date}); err != nil {
		return err
	}
	// The entry just made counts in the assignment's balance.
	if reached, err := reachedItsTarget(ctx, periodic); err != nil || !reached {
		return err
	}

	return disableAtTarget(ctx, periodic, true)
}

// periodicEntries are the entries the periodic entry makes in the month: its amount for a « Balance », the month's
// share of each of its active budgets for a provision.
func periodicEntries(periodic models.PeriodicEntry, month time.Month) []CreateOrUpdateEntry {
	flags := models.EntryFlags{models.FlagPeriodicEntry}
	if !periodic.IsForecast() {
		return []CreateOrUpdateEntry{{
			AccountID: periodic.AccountID, Name: periodic.Name, Amount: numeric.New(*periodic.Amount, 2),
			AssignmentID: periodic.AssignmentID, Flags: flags,
		}}
	}
	var entries []CreateOrUpdateEntry
	for _, budget := range periodic.Budgets {
		share := periodic.ShareOf(budget, month)
		if share <= 0 {
			continue
		}
		entries = append(entries, CreateOrUpdateEntry{
			AccountID: periodic.AccountID, Name: truncated(periodic.Name+" - "+budget.Name, 255), Amount: numeric.New(share, 2),
			BudgetID: &budget.ID, Flags: flags,
		})
	}

	return entries
}

// truncated cuts the text to n characters at most.
func truncated(text string, n int) string {
	if runes := []rune(text); len(runes) > n {
		return string(runes[:n])
	}

	return text
}

// reachedItsTarget reports whether the periodic entry stops at its assignment's target, and the assignment reached it.
func reachedItsTarget(ctx context.Context, periodic models.PeriodicEntry) (bool, error) {
	if !periodic.DisableWhenTargetReached || periodic.AssignmentID == nil {
		return false, nil
	}
	assignment, err := cqs.Ask(ctx, GetAssignment{ID: *periodic.AssignmentID})

	return err == nil && assignment.TargetCompleted(), err
}

func disableAtTarget(ctx context.Context, periodic models.PeriodicEntry, applied bool) error {
	if err := model.Update(ctx, &periodic, db.Values{"enabled": false}); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Periodic entry disabled: assignment target reached",
		"periodic_entry_id", periodic.ID, "assignment_id", *periodic.AssignmentID, "applied", applied)

	return nil
}
