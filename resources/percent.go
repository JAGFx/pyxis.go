package resources

import (
	"math"
	"strconv"
)

// Percent writes a percentage rounded to the unit as pyxis's number_format: halves away from zero, never « -0 ».
func Percent(value float64) string {
	// Adding zero turns a rounded -0 into 0.
	return strconv.FormatFloat(math.Round(value)+0, 'f', 0, 64) + "%"
}
