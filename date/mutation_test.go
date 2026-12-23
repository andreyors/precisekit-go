package date

import (
	"errors"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// Cases that the other tests leave open: each one fails when a single operator or constant of
// the code changes.
func TestEdges(t *testing.T) {
	t.Run("given dates around 1970, when subtracted, then each is one day", func(t *testing.T) {
		if got, err := DifferenceInCalendarDateDays("1970-01-01", "1969-12-31"); got != 1 || err != nil {
			t.Error(got, err)
		}
	})
	t.Run("given one wrong separator, when checked, then the date is refused", func(t *testing.T) {
		if IsValidCalendarDate("2026-01x01") || IsValidCalendarDate("2026x01-01") {
			t.Error("accepted")
		}
	})
	t.Run("given December 9999, when a month is added, then it is out of range", func(t *testing.T) {
		if got, err := AddCalendarMonths("9999-12-01", 1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Error(got, err)
		}
	})
	t.Run("given the first date, when all business days are added, then the last date comes out", func(t *testing.T) {
		everyDay := Calendar{Weekend: []time.Weekday{}}
		if got, err := everyDay.AddBusinessDays("0000-01-01", maxDay-minDay); got != "9999-12-31" || err != nil {
			t.Error(got, err)
		}
	})
	t.Run("given an instant, when the day ends, then it is at 999 milliseconds exactly", func(t *testing.T) {
		if got := EndOfDay(time.Unix(0, 0).UTC()).Nanosecond(); got != 999_000_000 {
			t.Error(got)
		}
	})
	t.Run("given century years, when asked, then only every fourth one is a leap year", func(t *testing.T) {
		if IsLeapYear(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Error("1900 is not a leap year")
		}
	})
	t.Run("given the most days, when listed, then all of them come out", func(t *testing.T) {
		start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
		days, err := Interval{start, start.AddDate(0, 0, MaxDays-1)}.Days(1)
		if len(days) != MaxDays || err != nil {
			t.Error(len(days), err)
		}
	})
	t.Run("given day 366, when parsed, then only a leap year has it", func(t *testing.T) {
		for _, s := range []string{"2000-366", "2024-366", "2026-365"} {
			if _, err := ParseISO(s, time.UTC); err != nil {
				t.Error(err)
			}
		}
		for _, s := range []string{"1900-366", "2100-366", "2026-366", "2024-367"} {
			if got, err := ParseISO(s, time.UTC); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Error(s, got, err)
			}
		}
	})
	t.Run("given an offset of 59 minutes, when parsed, then it counts", func(t *testing.T) {
		got, err := ParseISO("2026-01-01T06:00+05:59", time.UTC)
		if err != nil || !got.Equal(time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC)) {
			t.Error(got, err)
		}
	})
}
