package resources_test

import (
	"testing"

	"app/resources"
)

func TestPercentRoundsAsPyxis(t *testing.T) {
	for value, want := range map[float64]string{
		15:      "15%",
		33.333:  "33%",
		12.5:    "13%",
		99.5:    "100%",
		-12.5:   "-13%",
		-0.4:    "0%",
		0:       "0%",
		1234.56: "1235%",
	} {
		if got := resources.Percent(value); got != want {
			t.Errorf("Percent(%v) = %q, want %q", value, got, want)
		}
	}
}
