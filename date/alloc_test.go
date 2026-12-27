package date_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/date"
	"github.com/andreyors/precisekit-go/internal/alloctest"
)

func TestAllocsDate(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip(err)
	}
	holidays := make([]string, 0, 100)
	for i := range 100 {
		holidays = append(holidays, fmt.Sprintf("2024-%02d-%02d", i%12+1, i%28+1))
	}
	cal := date.Calendar{Holidays: holidays}
	d := date.Duration{Years: 1, Months: 2, Days: 3, Hours: 4, Minutes: 5, Seconds: 6.5}
	x := time.Date(2024, 3, 31, 12, 34, 56, 789e6, loc)
	u := time.Date(2025, 9, 14, 8, 0, 0, 0, loc)
	year := date.Interval{Start: x, End: u}
	alloctest.Check(t,
		alloctest.Case{Name: "ParseISO/date", Allocs: 0, Bytes: 0, Run: func() { date.ParseISO("2024-06-15", loc) }},
		alloctest.Case{Name: "ParseISO/utc", Allocs: 0, Bytes: 0, Run: func() { date.ParseISO("2024-06-15T12:34:56.789Z", loc) }},
		alloctest.Case{Name: "ParseISO/offset", Allocs: 0, Bytes: 0, Run: func() { date.ParseISO("2024-06-15T12:34:56+07:00", loc) }},
		alloctest.Case{Name: "ParseISO/local", Allocs: 0, Bytes: 0, Run: func() { date.ParseISO("2024-06-15 12:34:56", loc) }},
		alloctest.Case{Name: "ParseISO/week", Allocs: 0, Bytes: 0, Run: func() { date.ParseISO("2024-W24-6", loc) }},
		alloctest.Case{Name: "ParseISO/invalid", Allocs: 3, Bytes: 128, Run: func() { date.ParseISO("not a date", loc) }},
		alloctest.Case{Name: "Calendar/IsValid", Allocs: 0, Bytes: 0, Run: func() { date.IsValidCalendarDate("2024-06-15") }},
		alloctest.Case{Name: "Calendar/Compare", Allocs: 0, Bytes: 0, Run: func() { date.CompareCalendarDates("2024-06-15", "2024-07-01") }},
		alloctest.Case{Name: "Calendar/AddDays", Allocs: 1, Bytes: 16, Run: func() { date.AddCalendarDays("2024-06-15", 45) }},
		alloctest.Case{Name: "Calendar/SubDays", Allocs: 1, Bytes: 16, Run: func() { date.SubCalendarDays("2024-06-15", 45) }},
		alloctest.Case{Name: "Calendar/AddMonths", Allocs: 1, Bytes: 16, Run: func() { date.AddCalendarMonths("2024-01-31", 1) }},
		alloctest.Case{Name: "Calendar/AddYears", Allocs: 1, Bytes: 16, Run: func() { date.AddCalendarYears("2024-02-29", 1) }},
		alloctest.Case{Name: "Calendar/DifferenceDays", Allocs: 0, Bytes: 0, Run: func() { date.DifferenceInCalendarDateDays("2024-01-15", "2024-12-15") }},
		alloctest.Case{Name: "Calendar/IsBusiness", Allocs: 0, Bytes: 0, Run: func() { date.Calendar{}.IsBusinessDay("2024-06-15") }},
		alloctest.Case{Name: "Calendar/NextBusiness", Allocs: 1, Bytes: 16, Run: func() { date.Calendar{}.NextBusinessDay("2024-06-14") }},
		alloctest.Case{Name: "Calendar/PreviousBusiness", Allocs: 1, Bytes: 16, Run: func() { date.Calendar{}.PreviousBusinessDay("2024-06-17") }},
		alloctest.Case{Name: "Calendar/AddBusiness", Allocs: 1, Bytes: 16, Run: func() { date.Calendar{}.AddBusinessDays("2024-06-15", 250) }},
		alloctest.Case{Name: "Calendar/AddBusiness100Holidays", Allocs: 2, Bytes: 912, Run: func() { cal.AddBusinessDays("2024-01-15", 250) }},
		alloctest.Case{Name: "Calendar/Difference100Holidays", Allocs: 1, Bytes: 896, Run: func() { cal.DifferenceInBusinessDays("2024-01-15", "2024-12-15") }},
		alloctest.Case{Name: "Calendar/ListYear", Allocs: 204, Bytes: 7584, Run: func() { cal.ListBusinessDays("2024-01-01", "2024-12-31") }},
		alloctest.Case{Name: "Duration/Parse", Allocs: 0, Bytes: 0, Run: func() { date.ParseISODuration("-P1Y2M3DT4H5M6.5S") }},
		alloctest.Case{Name: "Duration/Format", Allocs: 1, Bytes: 16, Run: func() { d.Format() }},
		alloctest.Case{Name: "Local/StartOfDay", Allocs: 0, Bytes: 0, Run: func() { date.StartOfDay(x) }},
		alloctest.Case{Name: "Local/EndOfDay", Allocs: 0, Bytes: 0, Run: func() { date.EndOfDay(x) }},
		alloctest.Case{Name: "Local/StartOfWeek", Allocs: 0, Bytes: 0, Run: func() { date.StartOfWeek(x, time.Monday) }},
		alloctest.Case{Name: "Local/EndOfMonth", Allocs: 0, Bytes: 0, Run: func() { date.EndOfMonth(x) }},
		alloctest.Case{Name: "Local/EndOfYear", Allocs: 0, Bytes: 0, Run: func() { date.EndOfYear(x) }},
		alloctest.Case{Name: "Local/AddDays", Allocs: 0, Bytes: 0, Run: func() { date.AddDays(x, 45) }},
		alloctest.Case{Name: "Local/SubDays", Allocs: 0, Bytes: 0, Run: func() { date.SubDays(x, 45) }},
		alloctest.Case{Name: "Local/AddMonths", Allocs: 0, Bytes: 0, Run: func() { date.AddMonths(x, 5) }},
		alloctest.Case{Name: "Local/AddYears", Allocs: 0, Bytes: 0, Run: func() { date.AddYears(x, 3) }},
		alloctest.Case{Name: "Local/DifferenceInDays", Allocs: 0, Bytes: 0, Run: func() { date.DifferenceInDays(x, u) }},
		alloctest.Case{Name: "Local/DifferenceInMonths", Allocs: 0, Bytes: 0, Run: func() { date.DifferenceInMonths(x, u) }},
		alloctest.Case{Name: "Local/DifferenceInYears", Allocs: 0, Bytes: 0, Run: func() { date.DifferenceInYears(x, u) }},
		alloctest.Case{Name: "Local/IsSameDay", Allocs: 0, Bytes: 0, Run: func() { date.IsSameDay(x, u) }},
		alloctest.Case{Name: "Local/IsTomorrow", Allocs: 0, Bytes: 0, Run: func() { date.IsTomorrow(x, u) }},
		alloctest.Case{Name: "Local/IntervalDays", Allocs: 1, Bytes: 13568, Run: func() { year.Days(1) }},
		alloctest.Case{Name: "Local/IntervalContains", Allocs: 0, Bytes: 0, Run: func() { year.Contains(x) }},
		alloctest.Case{Name: "Local/IntervalClamp", Allocs: 0, Bytes: 0, Run: func() { year.Clamp(u) }},
		alloctest.Case{Name: "Local/IntervalOverlaps", Allocs: 0, Bytes: 0, Run: func() { year.Overlaps(year, true) }},
	)
}
