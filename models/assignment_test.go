package models_test

import (
	"testing"

	"app/models"
)

func TestTheTargetProgressCountsTheStartingAmountAndTheLinkedEntries(t *testing.T) {
	target := func(cents int64) *int64 { return &cents }
	for name, c := range map[string]struct {
		amount, linked int64
		target         *int64
		want           *float64
		completed      bool
	}{
		"Without target":          {0, 30000, nil, nil, false},
		"With a target of 0":      {0, 30000, target(0), nil, false},
		"In progress":             {0, 30000, target(200000), new(15.0), false},
		"Starting amount counted": {50000, 50000, target(200000), new(50.0), false},
		"Target reached":          {200000, 0, target(200000), new(100.0), true},
		"Target exceeded":         {0, 250000, target(200000), new(125.0), true},
		"Below zero":              {10000, -30000, target(200000), new(-10.0), false},
	} {
		t.Run(name, func(t *testing.T) {
			assignment := models.Assignment{Amount: c.amount, EntriesAmount: &c.linked, Target: c.target}

			got := assignment.TargetProgress()
			if (got == nil) != (c.want == nil) || got != nil && *got != *c.want {
				t.Errorf("TargetProgress() = %v, want %v", deref(got), deref(c.want))
			}
			if assignment.TargetCompleted() != c.completed {
				t.Errorf("TargetCompleted() = %v, want %v", !c.completed, c.completed)
			}
		})
	}
}

func TestTheBalanceIsTheStartingAmountUntilTheEntriesAreSummed(t *testing.T) {
	linked := int64(-2500)

	if got := (models.Assignment{Amount: 10000}).Balance(); got != 10000 {
		t.Errorf("Balance() without the sum = %d, want 10000", got)
	}
	if got := (models.Assignment{Amount: 10000, EntriesAmount: &linked}).Balance(); got != 7500 {
		t.Errorf("Balance() = %d, want 7500", got)
	}
}

func deref(progress *float64) any {
	if progress == nil {
		return nil
	}

	return *progress
}
