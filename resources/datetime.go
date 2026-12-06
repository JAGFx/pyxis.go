package resources

import (
	"fmt"
	"time"
	_ "time/tzdata" // The production image, on Alpine, has no time zone database.
)

var paris = mustLoadLocation("Europe/Paris")

// months are French's abbreviated month names, as ICU writes them in a medium date.
var months = [12]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."}

// DateTime writes a moment as pyxis's format_datetime, medium date and short time, in French at Paris time:
// « 9 sept. 2025, 20:39 ». Go's layouts know English month names only.
func DateTime(moment time.Time) string {
	moment = moment.In(paris)

	return fmt.Sprintf("%d %s %d, %s", moment.Day(), months[moment.Month()-1], moment.Year(), moment.Format("15:04"))
}

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}
