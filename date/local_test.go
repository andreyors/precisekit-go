package date

import (
	"errors"
	"math"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/andreyors/precisekit-go/errs"
)

// zones keeps loaded zones, because the recordings name the same ones thousands of times.
var zones = map[string]*time.Location{}

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	if loc, ok := zones[name]; ok {
		return loc
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	zones[name] = loc
	return loc
}

// read parses an RFC 3339 instant and shows it in loc.
func read(t *testing.T, loc *time.Location, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return v.In(loc)
}

func expect(t *testing.T, got time.Time, want string) {
	t.Helper()
	if s := got.UTC().Format("2006-01-02T15:04:05.999Z"); s != want {
		t.Errorf("got %s, want %s", s, want)
	}
}

func TestShift(t *testing.T) {
	ny := zone(t, "America/New_York")
	t.Run("given a wall time, when days cross into a skipped hour, then it moves forward", func(t *testing.T) {
		got, err := AddDays(read(t, ny, "2026-03-07T02:30:00-05:00"), 1)
		if err != nil {
			t.Fatal(err)
		}
		expect(t, got, "2026-03-08T07:30:00Z")
	})
	t.Run("given a repeated hour, when zero days are added to its second pass, then the first pass comes out", func(t *testing.T) {
		got, err := AddDays(read(t, ny, "2026-11-01T01:30:00-05:00"), 0)
		if err != nil {
			t.Fatal(err)
		}
		expect(t, got, "2026-11-01T05:30:00Z")
	})
	t.Run("given month ends, when shifted, then the day clamps", func(t *testing.T) {
		start := read(t, time.UTC, "2024-02-29T12:00:00Z")
		for _, c := range []struct {
			fn     func(time.Time, int) (time.Time, error)
			amount int
			want   string
		}{
			{AddDays, 1, "2024-03-01T12:00:00Z"}, {SubDays, 1, "2024-02-28T12:00:00Z"},
			{AddWeeks, 1, "2024-03-07T12:00:00Z"}, {SubWeeks, 1, "2024-02-22T12:00:00Z"},
			{AddMonths, 12, "2025-02-28T12:00:00Z"}, {SubMonths, 2, "2023-12-29T12:00:00Z"},
			{AddYears, 1, "2025-02-28T12:00:00Z"}, {SubYears, 4, "2020-02-29T12:00:00Z"},
		} {
			got, err := c.fn(start, c.amount)
			if err != nil {
				t.Fatal(err)
			}
			expect(t, got, c.want)
		}
	})
	t.Run("given an amount past the calendar of the original, when shifted, then it is out of range", func(t *testing.T) {
		for _, fn := range []func(time.Time, int) (time.Time, error){AddDays, SubDays, AddWeeks, SubWeeks, AddMonths, SubMonths, AddYears, SubYears} {
			for _, amount := range []int{1e9, -1e9, math.MaxInt, math.MinInt} {
				if _, err := fn(time.Unix(0, 0).UTC(), amount); !errors.Is(err, errs.ErrOutOfRange) {
					t.Errorf("amount %d: error = %v", amount, err)
				}
			}
		}
	})
}

func TestBoundaries(t *testing.T) {
	havana := zone(t, "America/Havana")
	t.Run("given a skipped midnight, when the day starts, then it starts at one", func(t *testing.T) {
		expect(t, StartOfDay(read(t, havana, "2026-03-08T12:00:00-04:00")), "2026-03-08T05:00:00Z")
	})
	t.Run("given a Thursday, when its periods are asked, then their first and last milliseconds come out", func(t *testing.T) {
		at := read(t, time.UTC, "2026-12-24T10:11:12Z")
		expect(t, EndOfDay(at), "2026-12-24T23:59:59.999Z")
		expect(t, StartOfISOWeek(at), "2026-12-21T00:00:00Z")
		expect(t, EndOfISOWeek(at), "2026-12-27T23:59:59.999Z")
		expect(t, StartOfMonth(at), "2026-12-01T00:00:00Z")
		expect(t, EndOfMonth(at), "2026-12-31T23:59:59.999Z")
		expect(t, StartOfYear(at), "2026-01-01T00:00:00Z")
		expect(t, EndOfYear(at), "2026-12-31T23:59:59.999Z")
		start, err := StartOfWeek(at, time.Sunday)
		if err != nil {
			t.Fatal(err)
		}
		expect(t, start, "2026-12-20T00:00:00Z")
		end, err := EndOfWeek(at, time.Friday)
		if err != nil {
			t.Fatal(err)
		}
		expect(t, end, "2026-12-24T23:59:59.999Z")
		if DaysInMonth(at) != 31 || IsLeapYear(at) || !IsLeapYear(read(t, time.UTC, "2000-01-01T00:00:00Z")) {
			t.Error("month length or leap year")
		}
	})
	t.Run("given no such weekday, when a week is asked, then it is refused", func(t *testing.T) {
		for _, first := range []time.Weekday{-1, 7} {
			for _, fn := range []func(time.Time, time.Weekday) (time.Time, error){StartOfWeek, EndOfWeek} {
				if _, err := fn(time.Unix(0, 0), first); !errors.Is(err, errs.ErrInvalidArgValue) {
					t.Errorf("error = %v", err)
				}
			}
		}
	})
}

func TestCompare(t *testing.T) {
	hcm := zone(t, "Asia/Ho_Chi_Minh")
	// 2026-01-02 00:30 in Ho Chi Minh City and 2026-01-01 in UTC.
	late := read(t, hcm, "2026-01-01T17:30:00Z")
	noon := read(t, time.UTC, "2026-01-01T12:00:00Z")
	t.Run("given two zones, when days are compared, then the first argument's zone decides", func(t *testing.T) {
		if IsSameDay(late, noon) || !IsSameDay(noon, late) {
			t.Error("IsSameDay")
		}
		if !IsSameMonth(late, noon) || !IsSameYear(late, noon) {
			t.Error("IsSameMonth or IsSameYear")
		}
		if DifferenceInCalendarDays(late, noon) != -1 || DifferenceInCalendarDays(noon, late) != 0 {
			t.Error("DifferenceInCalendarDays")
		}
	})
	t.Run("given an injected now, when days around it are asked, then only that day matches", func(t *testing.T) {
		now := read(t, time.UTC, "2026-03-01T00:00:00Z")
		before := read(t, time.UTC, "2026-02-28T23:00:00Z")
		if !IsToday(now, now) || !IsYesterday(before, now) || IsToday(before, now) || !IsTomorrow(now, before) || IsTomorrow(before, now) {
			t.Error("relative day")
		}
	})
	t.Run("given a partial period, when differences are taken, then it is dropped toward zero", func(t *testing.T) {
		a := read(t, time.UTC, "2024-02-29T12:00:00Z")
		b := read(t, time.UTC, "2026-02-28T11:00:00Z")
		for _, c := range []struct {
			name      string
			got, want int
		}{
			{"days", DifferenceInDays(a, b), 729}, {"days back", DifferenceInDays(b, a), -729}, {"same", DifferenceInDays(a, a), 0},
			{"calendar months", DifferenceInCalendarMonths(a, b), 24}, {"months", DifferenceInMonths(a, b), 23},
			{"months back", DifferenceInMonths(b, a), -23}, {"same month", DifferenceInMonths(a, a), 0},
			{"years", DifferenceInYears(a, b), 1}, {"years back", DifferenceInYears(b, a), -1}, {"same year", DifferenceInYears(a, a), 0},
		} {
			if c.got != c.want {
				t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
			}
		}
	})
}

func TestInterval(t *testing.T) {
	at := func(day int) time.Time { return time.Date(2026, 1, day, 12, 0, 0, 0, time.UTC) }
	i := Interval{at(2), at(4)}
	t.Run("given an interval, when asked about instants, then both ends belong", func(t *testing.T) {
		for day, want := range map[int]bool{1: false, 2: true, 3: true, 4: true, 5: false} {
			if got, err := i.Contains(at(day)); err != nil || got != want {
				t.Errorf("Contains(%d) = %v, %v", day, got, err)
			}
		}
		for day, want := range map[int]int{1: 2, 3: 3, 5: 4} {
			if got, err := i.Clamp(at(day)); err != nil || !got.Equal(at(want)) {
				t.Errorf("Clamp(%d) = %v, %v", day, got, err)
			}
		}
	})
	t.Run("given touching intervals, when overlap is asked, then inclusive decides", func(t *testing.T) {
		for _, inclusive := range []bool{false, true} {
			for _, other := range []Interval{{at(4), at(6)}, {at(1), at(2)}} {
				if got, err := i.Overlaps(other, inclusive); err != nil || got != inclusive {
					t.Errorf("Overlaps = %v, %v", got, err)
				}
			}
		}
		if got, err := i.Overlaps(Interval{at(3), at(9)}, false); err != nil || !got {
			t.Errorf("Overlaps = %v, %v", got, err)
		}
	})
	t.Run("given a step, when days are listed, then each starts its day", func(t *testing.T) {
		days, err := i.Days(2)
		if err != nil || len(days) != 2 {
			t.Fatalf("Days = %v, %v", days, err)
		}
		expect(t, days[0], "2026-01-02T00:00:00Z")
		expect(t, days[1], "2026-01-04T00:00:00Z")
	})
	t.Run("given a reversed interval, a bad step or too many days, when used, then it is refused", func(t *testing.T) {
		back := Interval{at(4), at(2)}
		_, contains := back.Contains(at(1))
		_, clamp := back.Clamp(at(1))
		_, left := back.Overlaps(i, false)
		_, right := i.Overlaps(back, false)
		_, days := back.Days(1)
		for _, err := range []error{contains, clamp, left, right, days} {
			if !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("reversed: error = %v", err)
			}
		}
		if _, err := i.Days(0); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("step 0: error = %v", err)
		}
		long := Interval{at(1), at(1_000_001)}
		if _, err := long.Days(1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("too long: error = %v", err)
		}
		if days, err := long.Days(2); err != nil || len(days) != 500_001 {
			t.Errorf("long with step 2: %d, %v", len(days), err)
		}
	})
}

func TestParseISO(t *testing.T) {
	hcm := zone(t, "Asia/Ho_Chi_Minh")
	t.Run("given calendar, week and ordinal forms, when parsed, then offset-free text is read in the zone", func(t *testing.T) {
		for s, want := range map[string]string{
			"2026-10-03":                  "2026-10-02T17:00:00Z",
			"20261003T103015":             "2026-10-03T03:30:15Z",
			"2026-W40-6T00:00Z":           "2026-10-03T00:00:00Z",
			"2026-276T00:00Z":             "2026-10-03T00:00:00Z",
			"2026-10-03 10:30:15,25+0730": "2026-10-03T03:00:15.25Z",
			"2026-10-03T24:00Z":           "2026-10-04T00:00:00Z",
			"2026-10-03T10.5-01:00":       "2026-10-03T11:30:00Z",
			"20":                          "2000-01-01T00:00:00Z",
		} {
			loc := hcm
			if s == "20" {
				loc = time.UTC
			}
			got, err := ParseISO(s, loc)
			if err != nil {
				t.Errorf("ParseISO(%q): %v", s, err)
				continue
			}
			expect(t, got, want)
		}
	})
	t.Run("given malformed text, when parsed, then the format is refused", func(t *testing.T) {
		for _, s := range []string{"", "10:30", "2026-13-01", "2026-02-29", "2026-366", "2026-W54-1", "2026-01-01T24:01", "2026-01-01T10:30+07:60", "2026-01-01 10 00", "2026-10-03T10:30+7", "2026-01-01T10:30Zjunk", "+999999-01-01", "+275760-09-14T00:00Z"} {
			if got, err := ParseISO(s, time.UTC); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("ParseISO(%q) = %v, %v", s, got, err)
			}
		}
	})
}

func TestDifferenceEdges(t *testing.T) {
	zoned := func(t *testing.T, name, text string) time.Time { return read(t, zone(t, name), text) }
	utc := func(t *testing.T, text string) time.Time { return read(t, time.UTC, text) }
	differences := func(start, end time.Time) [5]int {
		return [5]int{
			DifferenceInCalendarDays(start, end), DifferenceInDays(start, end),
			DifferenceInCalendarMonths(start, end), DifferenceInMonths(start, end), DifferenceInYears(start, end),
		}
	}
	check := func(t *testing.T, start, end time.Time, want [5]int) {
		t.Helper()
		if got := differences(start, end); got != want {
			t.Errorf("calendar days, days, calendar months, months, years from %v to %v = %v, want %v", start, end, got, want)
		}
	}
	t.Run("given a day that clocks shorten, when it passes, then it counts as one day either way", func(t *testing.T) {
		before := zoned(t, "America/New_York", "2026-03-07T12:00:00-05:00")
		after := zoned(t, "America/New_York", "2026-03-08T12:00:00-04:00")
		check(t, before, after, [5]int{1, 1, 0, 0, 0})
		check(t, after, before, [5]int{-1, -1, 0, 0, 0})
	})
	t.Run("given both passes of a repeated hour, when subtracted, then no whole day lies between", func(t *testing.T) {
		first := zoned(t, "America/New_York", "2026-11-01T01:30:00-04:00")
		second := zoned(t, "America/New_York", "2026-11-01T01:30:00-05:00")
		check(t, first, second, [5]int{})
		check(t, second, first, [5]int{})
	})
	t.Run("given two zones, when months are counted, then the zone of start decides", func(t *testing.T) {
		london := utc(t, "2026-01-31T12:00:00Z")
		bangkok := zoned(t, "Asia/Bangkok", "2026-02-01T01:00:00+07:00") // 31 January 18:00 in UTC
		check(t, london, bangkok, [5]int{0, 0, 0, 0, 0})
		check(t, bangkok, london, [5]int{-1, 0, -1, 0, 0})
	})
	t.Run("given a month end, when the next is shorter, then whole months are counted from start", func(t *testing.T) {
		january := utc(t, "2026-01-31T12:00:00Z")
		february := utc(t, "2026-02-28T12:00:00Z")
		check(t, january, february, [5]int{28, 28, 1, 1, 0})
		check(t, february, january, [5]int{-28, -28, -1, 0, 0})
	})
	t.Run("given the zero time, when subtracted from a date, then the count is from year 1", func(t *testing.T) {
		check(t, time.Time{}, utc(t, "2026-01-01T00:00:00Z"), [5]int{739616, 739616, 24300, 24300, 2025})
		check(t, utc(t, "2026-01-01T00:00:00Z"), time.Time{}, [5]int{-739616, -739616, -24300, -24300, -2025})
		check(t, time.Time{}, time.Time{}, [5]int{})
	})
	t.Run("given the first and the last calendar date, when subtracted, then the whole range comes out", func(t *testing.T) {
		for _, c := range []struct {
			start, end string
			want       int
		}{
			{"0000-01-01", "9999-12-31", 3_652_424},
			{"9999-12-31", "0000-01-01", -3_652_424},
			{"2026-01-01", "2026-01-01", 0},
		} {
			if got, err := DifferenceInCalendarDateDays(c.start, c.end); got != c.want || err != nil {
				t.Errorf("%s to %s = %d, %v; want %d", c.start, c.end, got, err, c.want)
			}
		}
	})
	t.Run("given an empty or malformed date on either side, when subtracted, then it is refused", func(t *testing.T) {
		for _, c := range [][2]string{{"", "2026-01-01"}, {"2026-01-01", ""}, {"2026-02-30", "2026-01-01"}, {"2026-01-01", "junk"}} {
			if got, err := DifferenceInCalendarDateDays(c[0], c[1]); got != 0 || !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("%q to %q = %d, %v", c[0], c[1], got, err)
			}
		}
	})
}
