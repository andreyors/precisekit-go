package date

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

var christmas = Calendar{Holidays: []string{"2026-12-25"}}

func TestCalendarDates(t *testing.T) {
	t.Run("given strings, when validated, then only real Gregorian YYYY-MM-DD dates pass", func(t *testing.T) {
		for s, want := range map[string]bool{
			"2024-02-29": true, "0000-02-29": true, "9999-12-31": true, "2026-02-29": false, "1900-02-29": false,
			"2000-02-29": true, "2026-13-01": false, "2026-00-01": false, "2026-01-00": false, "2026-04-31": false,
			"2026-04-30": true, "2026-1-01": false, "2026-01-01 ": false, "+026-01-01": false, "2026/01/01": false, "": false,
		} {
			if got := IsValidCalendarDate(s); got != want {
				t.Errorf("IsValidCalendarDate(%q) = %v", s, got)
			}
		}
	})
	t.Run("given two dates, when compared and subtracted, then order and distance come out", func(t *testing.T) {
		c, err := CompareCalendarDates("2026-01-01", "2026-01-02")
		if err != nil || c != -1 {
			t.Errorf("Compare = %d, %v", c, err)
		}
		d, err := DifferenceInCalendarDateDays("2026-02-28", "2026-03-01")
		if err != nil || d != 1 {
			t.Errorf("Difference = %d, %v", d, err)
		}
		if _, err := CompareCalendarDates("2026-01-01", "junk"); !errors.Is(err, errs.ErrInvalidFormat) {
			t.Errorf("Compare error = %v", err)
		}
	})
	t.Run("given a date, when moved by days, months or years, then month ends clamp", func(t *testing.T) {
		for _, c := range []struct {
			fn     func(string, int) (string, error)
			date   string
			amount int
			want   string
		}{
			{AddCalendarDays, "2026-02-28", 1, "2026-03-01"},
			{SubCalendarDays, "2026-03-01", 1, "2026-02-28"},
			{AddCalendarMonths, "2026-01-31", 1, "2026-02-28"},
			{SubCalendarMonths, "2026-03-31", 1, "2026-02-28"},
			{AddCalendarYears, "2024-02-29", 1, "2025-02-28"},
			{SubCalendarYears, "2024-02-29", 1, "2023-02-28"},
			{AddCalendarDays, "9999-12-30", 1, "9999-12-31"},
			{SubCalendarDays, "0000-01-02", 1, "0000-01-01"},
		} {
			got, err := c.fn(c.date, c.amount)
			if err != nil || got != c.want {
				t.Errorf("(%s, %d) = %q, %v; want %q", c.date, c.amount, got, err, c.want)
			}
		}
	})
	t.Run("given an amount at the safe integer limit, when moved, then one past it is refused", func(t *testing.T) {
		if strconv.IntSize < 64 {
			t.Skip("every int is a safe integer")
		}
		limit := int64(1)<<53 - 1
		for _, sign := range []int64{1, -1} {
			if _, err := AddCalendarDays("2026-01-01", int(sign*limit)); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("amount %d: error = %v", sign*limit, err)
			}
			if _, err := AddCalendarDays("2026-01-01", int(sign*(limit+1))); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("amount %d: error = %v", sign*(limit+1), err)
			}
		}
	})
	t.Run("given a result outside years 0000 to 9999, when moved, then it is out of range", func(t *testing.T) {
		for _, fn := range []func(string, int) (string, error){AddCalendarDays, AddCalendarMonths, AddCalendarYears} {
			if _, err := fn("9999-12-31", 400); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("error = %v", err)
			}
		}
		unsafe := int64(1) << 53
		if strconv.IntSize < 64 {
			return // every int is a safe integer
		}
		for _, fn := range []func(string, int) (string, error){AddCalendarDays, AddCalendarMonths, AddCalendarYears, SubCalendarDays, SubCalendarMonths, SubCalendarYears} {
			if _, err := fn("2026-01-01", int(unsafe)); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("unsafe amount: error = %v", err)
			}
		}
	})
}

func TestBusinessDays(t *testing.T) {
	t.Run("given a holiday, when asked, then it is skipped with the weekend", func(t *testing.T) {
		if ok, err := christmas.IsBusinessDay("2026-12-25"); ok || err != nil {
			t.Errorf("IsBusinessDay = %v, %v", ok, err)
		}
		if got, err := christmas.AddBusinessDays("2026-12-24", 1); got != "2026-12-28" || err != nil {
			t.Errorf("AddBusinessDays = %q, %v", got, err)
		}
		if got, err := christmas.NextBusinessDay("2026-12-24"); got != "2026-12-28" || err != nil {
			t.Errorf("Next = %q, %v", got, err)
		}
		if got, err := christmas.PreviousBusinessDay("2026-12-28"); got != "2026-12-24" || err != nil {
			t.Errorf("Previous = %q, %v", got, err)
		}
		if got, err := christmas.DifferenceInBusinessDays("2026-12-24", "2026-12-29"); got != 2 || err != nil {
			t.Errorf("Difference = %d, %v", got, err)
		}
		got, err := christmas.ListBusinessDays("2026-12-24", "2026-12-28")
		if err != nil || !slices.Equal(got, []string{"2026-12-24", "2026-12-28"}) {
			t.Errorf("List = %v, %v", got, err)
		}
		if got, err := christmas.ListBusinessDays("2026-12-28", "2026-12-24"); len(got) != 0 || err != nil {
			t.Errorf("reversed List = %v, %v", got, err)
		}
	})
	t.Run("given an empty weekend, when a Saturday is asked, then it works", func(t *testing.T) {
		if ok, err := (Calendar{Weekend: []time.Weekday{}}).IsBusinessDay("2026-12-26"); !ok || err != nil {
			t.Errorf("IsBusinessDay = %v, %v", ok, err)
		}
		if ok, err := (Calendar{}).IsBusinessDay("2026-12-26"); ok || err != nil {
			t.Errorf("default IsBusinessDay = %v, %v", ok, err)
		}
	})
	t.Run("given an impossible calendar, when used, then it is refused", func(t *testing.T) {
		week := []time.Weekday{0, 1, 2, 3, 4, 5, 6}
		for _, c := range []Calendar{{Weekend: week}, {Weekend: []time.Weekday{7}}, {Weekend: []time.Weekday{-1}}} {
			if _, err := c.IsBusinessDay("2026-01-01"); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("%v: error = %v", c, err)
			}
		}
	})
	t.Run("given the ends of int32, when a date is moved by that much, then it is out of range", func(t *testing.T) {
		// Where int is 32 bits, the most negative amount cannot be negated.
		c := Calendar{}
		for name, move := range map[string]func(string, int) (string, error){
			"AddBusinessDays":   c.AddBusinessDays,
			"AddCalendarDays":   AddCalendarDays,
			"SubCalendarDays":   SubCalendarDays,
			"AddCalendarMonths": AddCalendarMonths,
			"SubCalendarMonths": SubCalendarMonths,
			"AddCalendarYears":  AddCalendarYears,
			"SubCalendarYears":  SubCalendarYears,
		} {
			for _, date := range []string{"1969-01-07", "2026-01-07"} {
				for _, amount := range []int{math.MinInt32, math.MinInt32 + 1, math.MaxInt32} {
					if got, err := move(date, amount); !errors.Is(err, errs.ErrOutOfRange) {
						t.Errorf("%s(%s, %d) = %q, %v", name, date, amount, got, err)
					}
				}
			}
		}
	})
}

func TestUnreadableDates(t *testing.T) {
	t.Run("given text that names no date, when any function reads it, then it is an invalid format", func(t *testing.T) {
		const good = "2026-01-01"
		var c Calendar
		for name, read := range map[string]func(bad string) error{
			"compare":        func(s string) error { _, err := CompareCalendarDates(s, good); return err },
			"difference":     func(s string) error { _, err := DifferenceInCalendarDateDays(good, s); return err },
			"add days":       func(s string) error { _, err := AddCalendarDays(s, 1); return err },
			"sub days":       func(s string) error { _, err := SubCalendarDays(s, 1); return err },
			"add months":     func(s string) error { _, err := AddCalendarMonths(s, 1); return err },
			"sub months":     func(s string) error { _, err := SubCalendarMonths(s, 1); return err },
			"add years":      func(s string) error { _, err := AddCalendarYears(s, 1); return err },
			"sub years":      func(s string) error { _, err := SubCalendarYears(s, 1); return err },
			"is business":    func(s string) error { _, err := c.IsBusinessDay(s); return err },
			"add business":   func(s string) error { _, err := c.AddBusinessDays(s, 1); return err },
			"next business":  func(s string) error { _, err := c.NextBusinessDay(s); return err },
			"prior business": func(s string) error { _, err := c.PreviousBusinessDay(s); return err },
			"business from":  func(s string) error { _, err := c.DifferenceInBusinessDays(s, good); return err },
			"business to":    func(s string) error { _, err := c.DifferenceInBusinessDays(good, s); return err },
			"list":           func(s string) error { _, err := c.ListBusinessDays(good, s); return err },
			"holiday":        func(s string) error { _, err := Calendar{Holidays: []string{s}}.IsBusinessDay(good); return err },
		} {
			for _, bad := range []string{"", "junk", "2026-1-01", "2026-02-30", "2026-13-01", "-026-01-01", "2026-01-01 "} {
				if err := read(bad); !errors.Is(err, errs.ErrInvalidFormat) {
					t.Errorf("%s of %q: error = %v", name, bad, err)
				}
			}
		}
	})
}
