package resources_test

import (
	"testing"
	"time"

	"app/resources"
)

func TestDateTimeWritesFrenchAtParisTime(t *testing.T) {
	for moment, want := range map[time.Time]string{
		time.Date(2025, time.September, 9, 18, 39, 0, 0, time.UTC):          "9 sept. 2025, 20:39",
		time.Date(2025, time.January, 31, 23, 5, 0, 0, time.UTC):            "1 févr. 2025, 00:05",
		time.Date(2025, time.August, 15, 7, 0, 0, 0, time.UTC):              "15 août 2025, 09:00",
		time.Date(2025, time.December, 31, 23, 30, 0, 0, time.UTC):          "1 janv. 2026, 00:30",
		time.Date(2025, time.March, 30, 0, 59, 0, 0, time.UTC):              "30 mars 2025, 01:59",
		time.Date(2025, time.March, 30, 1, 0, 0, 0, time.UTC):               "30 mars 2025, 03:00",
		time.Date(2025, time.May, 2, 12, 0, 0, 0, time.FixedZone("", 3600)): "2 mai 2025, 13:00",
	} {
		if got := resources.DateTime(moment); got != want {
			t.Errorf("DateTime(%v) = %q, want %q", moment, got, want)
		}
	}
}
