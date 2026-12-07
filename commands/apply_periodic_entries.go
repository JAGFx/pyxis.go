package commands

import (
	"context"
	"flag"
	"fmt"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/actions"
	"app/cqs"
)

// ApplyPeriodicEntries applies the active periodic entries due on the day (pyxis's bugr:periodic-entry:apply), each in
// its own transaction: one failing stops none of the others.
type ApplyPeriodicEntries struct {
	targetDate string
}

func (*ApplyPeriodicEntries) Name() string { return "periodic-entries:apply" }
func (*ApplyPeriodicEntries) Description() string {
	return "Apply the periodic entries due today, or on the target date"
}

func (a *ApplyPeriodicEntries) Flags(flags *flag.FlagSet) {
	flags.StringVar(&a.targetDate, "target-date", "", "Apply the periodic entries due on this `date` (2006-01-02) rather than today, for a missed run")
}

func (a *ApplyPeriodicEntries) Run(ctx context.Context, c *console.Console) error {
	day := date.Now(ctx)
	if a.targetDate != "" {
		target, err := time.Parse(time.DateOnly, a.targetDate)
		if err != nil {
			return fmt.Errorf("--target-date: %w", err)
		}
		day = target
	}
	enabled := true
	periodicEntries, err := cqs.Ask(ctx, actions.FindPeriodicEntries{Enabled: &enabled})
	if err != nil {
		return err
	}

	failures := 0
	for _, periodic := range periodicEntries {
		err := cqs.Dispatch(ctx, actions.ApplyPeriodicEntry{ID: periodic.ID, Date: day})
		switch {
		case err == nil:
		case cqs.Skipped(err):
			c.Infof("Periodic entry #%d: %s.", periodic.ID, err)
		default:
			c.Errorf("Periodic entry #%d: %s.", periodic.ID, err)
			failures++
		}
	}
	if failures > 0 {
		c.Warnf("The job has been executed with %d failure(s).", failures)

		return console.Exit(1)
	}
	c.Success("The job has been executed successfully.")

	return nil
}
