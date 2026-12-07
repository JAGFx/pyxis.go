package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

// Schedule runs the tasks at pyxis's times, in UTC: the scheduler container's schedule:work starts them.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("periodic-entries:apply").DailyAt("14:00")
	s.Command("budgets:historize").YearlyOn(time.January, 1, "01:00")
}
