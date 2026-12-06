package resources_test

import (
	"testing"

	"app/resources"
)

func TestAnAmountInCentsIsWrittenAsPyxisDid(t *testing.T) {
	for _, tc := range []struct {
		cents  int64
		signed bool
		want   string
	}{
		{0, false, "0.00 €"},
		{0, true, "+0.00 €"},
		{5, false, "0.05 €"},
		{99999, false, "999.99 €"},
		{100000, true, "+1 000.00 €"},
		{123456789, false, "1 234 567.89 €"},
		{-50, false, "-0.50 €"},
		{-150000, false, "-1 500.00 €"},
		{-150000, true, "-1 500.00 €"},
	} {
		if got := resources.Currency(tc.cents, tc.signed); got != tc.want {
			t.Errorf("Currency(%d, %t) = %q, want %q", tc.cents, tc.signed, got, tc.want)
		}
	}
}
