package date

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

const calendarDays = maxDay - minDay + 1

func dayText(n uint32) string {
	s, err := formatDay(minDay + int(n)%calendarDays)
	if err != nil {
		panic(err)
	}
	return s
}

// Adding and subtracting days are inverse, and moving by months clamps to the month end.
func FuzzCalendarDates(f *testing.F) {
	f.Add(uint32(740_000), int32(30), int16(1))
	f.Add(uint32(0), int32(-1), int16(-1))
	f.Add(uint32(dayOf(2026, 1, 31)-minDay), int32(1), int16(1))
	reached := fuzztest.RequireKinds(f, "inside", "outside", "clamped")
	f.Fuzz(func(t *testing.T, n uint32, days int32, months int16) {
		from := dayText(n)
		to, err := AddCalendarDays(from, int(days))
		if err != nil {
			reached("outside")
			if !errors.Is(err, errs.ErrOutOfRange) {
				t.Fatal(err)
			}
		} else {
			reached("inside")
			back, err := SubCalendarDays(to, int(days))
			diff, err2 := DifferenceInCalendarDateDays(to, from)
			if err != nil || err2 != nil || back != from || diff != int(days) {
				t.Fatalf("%s + %d = %s, back %s, difference %d", from, days, to, back, diff)
			}
			if order, _ := CompareCalendarDates(to, from); order != signOf(int(days)) {
				t.Fatalf("%s + %d compares %d", from, days, order)
			}
		}
		moved, err := AddCalendarMonths(from, int(months))
		if err != nil {
			return
		}
		y1, m1, d1, _ := fields(from)
		y2, m2, d2, ok := fields(moved)
		if !ok || (y2*12+m2)-(y1*12+m1) != int(months) || d2 != min(d1, daysInMonth(y2, m2)) {
			t.Fatalf("%s + %d months = %s", from, months, moved)
		}
		if d2 != d1 {
			reached("clamped")
		}
		if years := int(months) / 12; y1+years >= 0 && y1+years <= 9999 {
			byYear, _ := AddCalendarYears(from, years)
			byMonth, _ := AddCalendarMonths(from, 12*years)
			if byYear != byMonth {
				t.Fatalf("%s + %d years = %s, by months %s", from, years, byYear, byMonth)
			}
		}
	})
}

// The arithmetic on business days agrees with walking the calendar one day at a time.
func FuzzBusinessDays(f *testing.F) {
	f.Add(uint32(dayOf(2026, 12, 24)-minDay), int16(3), uint8(0b1000001), uint64(0b10))
	f.Add(uint32(dayOf(2026, 1, 5)-minDay), int16(-9), uint8(0), uint64(0))
	f.Add(uint32(0), int16(-1), uint8(0b1111111), uint64(1))
	f.Add(uint32(0), int16(-1), uint8(0), uint64(0))
	reached := fuzztest.RequireKinds(f, "forward", "backward", "no working day", "outside")
	f.Fuzz(func(t *testing.T, n uint32, amount int16, rest uint8, holidays uint64) {
		from := minDay + int(n)%calendarDays
		c := Calendar{Weekend: []time.Weekday{}}
		for d := range 7 {
			if rest&(1<<d) != 0 {
				c.Weekend = append(c.Weekend, time.Weekday(d))
			}
		}
		for i := range 64 {
			if day := from - 32 + i; holidays&(1<<i) != 0 && day >= minDay && day <= maxDay {
				c.Holidays = append(c.Holidays, dayText(uint32(day-minDay)))
			}
		}
		business := func(day int) bool {
			return !slices.Contains(c.Weekend, weekdayOf(day)) && !slices.Contains(c.Holidays, dayText(uint32(day-minDay)))
		}
		date := dayText(uint32(from - minDay))
		steps := int(amount) % 300
		got, err := c.AddBusinessDays(date, steps)
		if len(c.Weekend) == 7 {
			reached("no working day")
			if !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Fatal(err)
			}
			return
		}
		day, left := from, steps
		for left != 0 && day >= minDay && day <= maxDay {
			day += signOf(steps)
			if day >= minDay && day <= maxDay && business(day) {
				left -= signOf(steps)
			}
		}
		if left != 0 {
			reached("outside")
			if !errors.Is(err, errs.ErrOutOfRange) {
				t.Fatalf("%s + %d: %s, %v", date, steps, got, err)
			}
			return
		}
		if steps > 0 {
			reached("forward")
		} else if steps < 0 {
			reached("backward")
		}
		if want := dayText(uint32(day - minDay)); err != nil || got != want {
			t.Fatalf("%s + %d with %+v = %s %v, want %s", date, steps, c, got, err, want)
		}
		count := 0
		for d := min(from, day); d < max(from, day); d++ {
			if business(d) {
				count++
			}
		}
		if from > day {
			count = -count
		}
		diff, err := c.DifferenceInBusinessDays(date, got)
		if err != nil || diff != count {
			t.Fatalf("%s to %s = %d %v, want %d", date, got, diff, err, count)
		}
		list, err := c.ListBusinessDays(date, got)
		want := []string(nil)
		for d := from; d <= day; d++ {
			if business(d) {
				want = append(want, dayText(uint32(d-minDay)))
			}
		}
		if err != nil || !slices.Equal(list, want) {
			t.Fatalf("%s to %s lists %v %v, want %v", date, got, list, err, want)
		}
	})
}

var fuzzZones = [...]string{
	"UTC", "Asia/Bangkok", "Asia/Ho_Chi_Minh", "America/New_York", "Europe/London",
	"America/Havana", "America/Santiago", "Australia/Lord_Howe", "Pacific/Apia",
}

// Local arithmetic keeps the calendar date and the wall-clock time unless a clock change makes
// that time impossible, and the boundaries of a period lie around the instant.
func FuzzLocal(f *testing.F) {
	var locations []*time.Location
	for _, name := range fuzzZones {
		loc, err := time.LoadLocation(name)
		if err != nil {
			f.Fatal(err)
		}
		locations = append(locations, loc)
	}
	f.Add(uint8(3), int64(1_772_955_000), int16(1)) // 2026-03-08 in New York, after 02:30 the day before
	f.Add(uint8(3), int64(1_772_868_600), int16(1)) // moves into the skipped hour
	f.Add(uint8(0), int64(0), int16(-400))
	reached := fuzztest.RequireKinds(f, "same clock", "skipped time")
	f.Fuzz(func(t *testing.T, zone uint8, seconds int64, amount int16) {
		loc := locations[int(zone)%len(locations)]
		at := time.Unix(seconds%4_102_444_800, 0).In(loc) // 1838 to 2100
		moved, err := AddDays(at, int(amount))
		if err != nil {
			t.Fatal(err)
		}
		year, month, day := at.Date()
		hour, minute, second := at.Clock()
		wall := time.Date(year, month, day+int(amount), hour, minute, second, 0, time.UTC)
		y, m, d := moved.Date()
		h, mi, s := moved.Clock()
		shown := time.Date(y, m, d, h, mi, s, 0, time.UTC)
		switch {
		case shown.Equal(wall):
			reached("same clock")
			if got := DifferenceInCalendarDays(moved, at); got != int(amount) {
				t.Fatalf("%v + %d = %v: %d calendar days apart", at, amount, moved, got)
			}
		case shown.After(wall):
			reached("skipped time")
		default:
			t.Fatalf("%v + %d = %v is before the wall-clock time asked for", at, amount, moved)
		}
		if start := StartOfDay(at); start.After(at) || !IsSameDay(start, at) {
			t.Fatalf("day of %v starts at %v", at, start)
		}
		for name, start := range map[string]time.Time{"week": StartOfISOWeek(at), "month": StartOfMonth(at), "year": StartOfYear(at)} {
			if start.After(at) {
				t.Fatalf("%s of %v starts at %v", name, at, start)
			}
		}
		if month, err := AddMonths(at.UTC(), int(amount)); err == nil {
			want, err := AddCalendarMonths(at.UTC().Format(time.DateOnly), int(amount))
			if err == nil && month.Format(time.DateOnly) != want {
				t.Fatalf("%v + %d months = %v, want %s", at.UTC(), amount, month, want)
			}
		}
	})
}

// An instant written with its offset reads back as itself. The original adds the seconds as a
// binary fraction and cuts towards 1970, so it can lose one millisecond on the way; so does this.
func FuzzParseISO(f *testing.F) {
	f.Add(int64(0), int32(0), int16(0))
	f.Add(int64(-30_000_000_000), int32(999), int16(-330))
	f.Add(int64(100_000_000_000), int32(1), int16(420))
	f.Add(int64(8), int32(24), int16(0))
	reached := fuzztest.RequireKinds(f, "east", "west", "millisecond lost")
	f.Fuzz(func(t *testing.T, seconds int64, millis int32, offset int16) {
		zone := time.FixedZone("", int(offset%1440)*60)
		at := time.Unix(seconds%60_000_000_000, int64(millis%1000)*1e6).In(zone)
		if at.Year() < 0 || at.Year() > 9999 {
			return
		}
		if offset > 0 {
			reached("east")
		} else if offset < 0 {
			reached("west")
		}
		text := at.Format("2006-01-02T15:04:05.000-07:00")
		got, err := ParseISO(text, time.UTC)
		if err != nil {
			t.Fatal(text, err)
		}
		lost := at.Sub(got)
		if at.UnixMilli() < 0 {
			lost = -lost
		}
		switch lost {
		case 0:
		case time.Millisecond:
			reached("millisecond lost")
		default:
			t.Fatalf("%s: got %v %v, want %v", text, got, err, at)
		}
	})
}

// A duration that can be written reads back unchanged.
func FuzzDuration(f *testing.F) {
	f.Add(true, uint32(1), uint32(2), uint32(0), uint32(3), uint32(4), uint32(5), uint32(6), uint16(500))
	f.Add(false, uint32(0), uint32(0), uint32(0), uint32(0), uint32(0), uint32(0), uint32(0), uint16(0))
	f.Add(false, uint32(0), uint32(0), uint32(2), uint32(0), uint32(0), uint32(0), uint32(0), uint16(0))
	reached := fuzztest.RequireKinds(f, "zero", "fraction", "whole")
	f.Fuzz(func(t *testing.T, negative bool, years, months, weeks, days, hours, minutes, seconds uint32, thousandths uint16) {
		d := Duration{Sign: 1, Years: float64(years), Months: float64(months), Weeks: float64(weeks),
			Days: float64(days), Hours: float64(hours), Minutes: float64(minutes), Seconds: float64(seconds)}
		if negative {
			d.Sign = -1
		}
		fraction := float64(thousandths%1000) / 1000
		d.Seconds += fraction
		text, err := d.Format()
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseDuration(text)
		if err != nil {
			t.Fatal(text, err)
		}
		switch {
		case text == "PT0S":
			reached("zero")
			d.Sign = 1 // nothing to negate
		case fraction != 0:
			reached("fraction")
		default:
			reached("whole")
		}
		if got != d {
			t.Fatalf("%s reads back as %+v, want %+v", text, got, d)
		}
	})
}
