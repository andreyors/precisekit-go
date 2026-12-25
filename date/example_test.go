package date_test

import (
	"fmt"
	"time"

	"github.com/andreyors/precisekit-go/date"
)

func ExampleCalendar_AddBusinessDays() {
	calendar := date.Calendar{Holidays: []string{"2026-01-01"}}
	due, err := calendar.AddBusinessDays("2025-12-31", 2)
	fmt.Println(due, err)
	// Output: 2026-01-05 <nil>
}

func ExampleDifferenceInDays() {
	start := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println(date.DifferenceInDays(start, end))
	// Output: 30
}

func ExampleParseISODuration() {
	d, err := date.ParseISODuration("P1Y2M3DT4H")
	fmt.Println(d.Years, d.Months, d.Days, d.Hours, err)
	// Output: 1 2 3 4 <nil>
}
