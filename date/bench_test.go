package date_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/date"
)

func benchZone(b *testing.B, name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		b.Skip(err)
	}
	return loc
}

func BenchmarkParseISO(b *testing.B) {
	loc := benchZone(b, "Europe/Berlin")
	for name, s := range map[string]string{
		"date": "2024-06-15", "utc": "2024-06-15T12:34:56.789Z", "offset": "2024-06-15T12:34:56+07:00",
		"local": "2024-06-15 12:34:56", "week": "2024-W24-6", "invalid": "not a date",
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				date.ParseISO(s, loc)
			}
		})
	}
}

func BenchmarkCalendar(b *testing.B) {
	holidays := make([]string, 0, 100)
	for i := range 100 {
		holidays = append(holidays, fmt.Sprintf("2024-%02d-%02d", i%12+1, i%28+1))
	}
	cal := date.Calendar{Holidays: holidays}
	for name, f := range map[string]func(){
		"IsValid":    func() { date.IsValidCalendarDate("2024-06-15") },
		"Compare":    func() { date.CompareCalendarDates("2024-06-15", "2024-07-01") },
		"AddDays":    func() { date.AddCalendarDays("2024-06-15", 45) },
		"AddMonths":  func() { date.AddCalendarMonths("2024-01-31", 1) },
		"AddYears":   func() { date.AddCalendarYears("2024-02-29", 1) },
		"IsBusiness": func() { date.Calendar{}.IsBusinessDay("2024-06-15") },
		"AddBusiness": func() {
			date.Calendar{}.AddBusinessDays("2024-06-15", 250)
		},
		"AddBusiness100Holidays": func() { cal.AddBusinessDays("2024-01-15", 250) },
		"Difference100Holidays":  func() { cal.DifferenceInBusinessDays("2024-01-15", "2024-12-15") },
		"ListYear":               func() { cal.ListBusinessDays("2024-01-01", "2024-12-31") },
		"NextBusiness":           func() { date.Calendar{}.NextBusinessDay("2024-06-14") },
		"PreviousBusiness":       func() { date.Calendar{}.PreviousBusinessDay("2024-06-17") },
		"DifferenceDays":         func() { date.DifferenceInCalendarDateDays("2024-01-15", "2024-12-15") },
		"SubDays":                func() { date.SubCalendarDays("2024-06-15", 45) },
		"SubMonths":              func() { date.SubCalendarMonths("2024-03-31", 1) },
		"SubYears":               func() { date.SubCalendarYears("2024-02-29", 1) },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f()
			}
		})
	}
}

func BenchmarkDuration(b *testing.B) {
	d := date.Duration{Years: 1, Months: 2, Days: 3, Hours: 4, Minutes: 5, Seconds: 6.5}
	for name, f := range map[string]func(){
		"Parse":  func() { date.ParseISODuration("-P1Y2M3DT4H5M6.5S") },
		"Format": func() { d.Format() },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f()
			}
		})
	}
}

func BenchmarkLocal(b *testing.B) {
	loc := benchZone(b, "Europe/Berlin")
	t := time.Date(2024, 3, 31, 12, 34, 56, 789e6, loc)
	u := time.Date(2025, 9, 14, 8, 0, 0, 0, loc)
	year := date.Interval{Start: t, End: u}
	for name, f := range map[string]func(){
		"StartOfDay":                 func() { date.StartOfDay(t) },
		"EndOfDay":                   func() { date.EndOfDay(t) },
		"AddDays":                    func() { date.AddDays(t, 45) },
		"AddMonths":                  func() { date.AddMonths(t, 5) },
		"DifferenceInDays":           func() { date.DifferenceInDays(t, u) },
		"DifferenceInMonths":         func() { date.DifferenceInMonths(t, u) },
		"IntervalDays":               func() { year.Days(1) },
		"SubDays":                    func() { date.SubDays(t, 45) },
		"AddWeeks":                   func() { date.AddWeeks(t, 6) },
		"SubWeeks":                   func() { date.SubWeeks(t, 6) },
		"SubMonths":                  func() { date.SubMonths(t, 5) },
		"AddYears":                   func() { date.AddYears(t, 3) },
		"SubYears":                   func() { date.SubYears(t, 3) },
		"DifferenceInCalendarDays":   func() { date.DifferenceInCalendarDays(t, u) },
		"DifferenceInCalendarMonths": func() { date.DifferenceInCalendarMonths(t, u) },
		"DifferenceInYears":          func() { date.DifferenceInYears(t, u) },
		"StartOfWeek":                func() { date.StartOfWeek(t, time.Monday) },
		"EndOfWeek":                  func() { date.EndOfWeek(t, time.Monday) },
		"StartOfISOWeek":             func() { date.StartOfISOWeek(t) },
		"EndOfISOWeek":               func() { date.EndOfISOWeek(t) },
		"StartOfMonth":               func() { date.StartOfMonth(t) },
		"EndOfMonth":                 func() { date.EndOfMonth(t) },
		"StartOfYear":                func() { date.StartOfYear(t) },
		"EndOfYear":                  func() { date.EndOfYear(t) },
		"DaysInMonth":                func() { date.DaysInMonth(t) },
		"IsLeapYear":                 func() { date.IsLeapYear(t) },
		"IsSameDay":                  func() { date.IsSameDay(t, u) },
		"IsSameMonth":                func() { date.IsSameMonth(t, u) },
		"IsSameYear":                 func() { date.IsSameYear(t, u) },
		"IsToday":                    func() { date.IsToday(t, u) },
		"IsYesterday":                func() { date.IsYesterday(t, u) },
		"IsTomorrow":                 func() { date.IsTomorrow(t, u) },
		"IntervalContains":           func() { year.Contains(t) },
		"IntervalClamp":              func() { year.Clamp(u) },
		"IntervalOverlaps":           func() { year.Overlaps(year, true) },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f()
			}
		})
	}
}
