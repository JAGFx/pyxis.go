package resources

import (
	"strings"

	"go.laravel.com/numeric"
)

// Currency writes an amount in cents as pyxis's currency filter: « 1 200.00 € », and « +1 200.00 € » when signed.
// The number package writes English formats (« €1,200.00 »).
func Currency(cents int64, signed bool) string {
	text := numeric.New(cents, 2).String()
	sign := ""
	if after, negative := strings.CutPrefix(text, "-"); negative {
		sign, text = "-", after
	} else if signed {
		sign = "+"
	}
	units, decimals, _ := strings.Cut(text, ".")

	return sign + grouped(units) + "." + decimals + " €"
}

// grouped writes digits by thousands, separated by a space.
func grouped(digits string) string {
	var b strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(digit)
	}

	return b.String()
}
