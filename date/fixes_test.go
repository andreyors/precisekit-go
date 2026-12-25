package date

import (
	"errors"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

func TestParseISOKeepsMilliseconds(t *testing.T) {
	for s, want := range map[string]string{
		"1970-01-01T00:00:08.024+00:00": "1970-01-01T00:00:08.024Z",
		"1970-01-01T00:00:08.024":       "1970-01-01T00:00:08.024Z",
		"1970-01-01T00:00:16,048999Z":   "1970-01-01T00:00:16.048Z",
		"1969-12-31T23:59:59.9995Z":     "1970-01-01T00:00:00Z",
	} {
		got, err := ParseISO(s, time.UTC)
		if err != nil {
			t.Errorf("ParseISO(%q): %v", s, err)
			continue
		}
		expect(t, got, want)
	}
}

func TestParseISORefusesImpossibleText(t *testing.T) {
	for _, s := range []string{
		"2026-10-03T10:00+99:00", "2026-10-03T10:00-24", "2026-10-03T24.5Z", "2026-10-03T24:00:00.1Z",
		"2025-W53-1", "2027W537", "2026-", "2026-T10:00", "20-",
	} {
		if got, err := ParseISO(s, time.UTC); !errors.Is(err, errs.ErrInvalidFormat) {
			t.Errorf("ParseISO(%q) = %v, %v", s, got, err)
		}
	}
	for _, s := range []string{"2026-W53-7", "2020-W53-1", "2026-10-03T24:00:00.000Z", "2026-10-03T10:00+23:59", "2026", "-000385-W53-1"} {
		if _, err := ParseISO(s, time.UTC); err != nil {
			t.Errorf("ParseISO(%q): %v", s, err)
		}
	}
}

// Santiago shows 23:00 to 24:00 of 4 April 2026 twice; Goose Bay went back from 00:01 to 23:01.
func TestEndOfDayOfARepeatedHour(t *testing.T) {
	for zone, c := range map[string]struct{ at, want string }{
		"America/Santiago":  {"2026-04-04T12:00:00Z", "2026-04-05T03:59:59.999Z"},
		"America/Goose_Bay": {"2010-11-06T12:00:00Z", "2010-11-07T03:59:59.999Z"},
	} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		at, err := time.Parse(time.RFC3339, c.at)
		if err != nil {
			t.Fatal(err)
		}
		if got := EndOfDay(at.In(loc)).UTC().Format(time.RFC3339Nano); got != c.want {
			t.Errorf("%s: got %s, want %s", zone, got, c.want)
		}
	}
}

func TestDurationFormatReadsBack(t *testing.T) {
	for _, d := range []Duration{{Sign: 1, Days: 1e21}, {Sign: 1, Seconds: 1e-7}, {Sign: -1, Years: 1.5e300}} {
		text, err := d.Format()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := ParseISODuration(text); err != nil || got != d {
			t.Errorf("%q reads as %+v, %v; want %+v", text, got, err, d)
		}
	}
}

// Parts of a millisecond in several fields add up, and what is left below one is cut toward
// 1970 by the sign of the instant, not of the wall clock.
func TestParseISOCutsBelowAMillisecond(t *testing.T) {
	for s, want := range map[string]string{
		"2026-01-01T00.000000125:00:00.00055Z":        "2026-01-01T00:00:00.001Z",
		"1969-01-01T00.000000125:00:00.00055Z":        "1969-01-01T00:00:00.001Z",
		"1970-01-01T00:00:00.0005+01:00":              "1969-12-31T23:00:00.001Z",
		"1970-01-01T00:00:00.0005Z":                   "1970-01-01T00:00:00Z",
		"2026-01-01T24:00:00.0000000000000000000000Z": "2026-01-02T00:00:00Z",
	} {
		got, err := ParseISO(s, time.UTC)
		if err != nil || got.UTC().Format(time.RFC3339Nano) != want {
			t.Errorf("ParseISO(%q) = %v, %v; want %s", s, got, err, want)
		}
	}
	if got, err := ParseISO("2026-01-01T24:00:00.0000000000000000001Z", time.UTC); !errors.Is(err, errs.ErrInvalidFormat) {
		t.Errorf("past 24:00: %v, %v", got, err)
	}
}

func TestParseISORefusesUnreadOffsets(t *testing.T) {
	for _, s := range []string{
		"2026-10-03T10:00+5", "2026-10-03T10:00+05:0", "2026-10-03T10:00-", "2026-10-03T10:00+07:00Z",
		"2026-10-03T10:00Zjunk", "2026-10-03T10:00Z+07:00", "2026-10-03T10:00ZZ", "2026-10-03Z10:00",
	} {
		if got, err := ParseISO(s, time.UTC); !errors.Is(err, errs.ErrInvalidFormat) {
			t.Errorf("ParseISO(%q) = %v, %v", s, got, err)
		}
	}
	for _, s := range []string{"2026-10-03T10:00Z", "2026-10-03T10:00+05", "2026-10-03T10:00-0530", "2026-10-03Z"} {
		if _, err := ParseISO(s, time.UTC); err != nil {
			t.Errorf("ParseISO(%q): %v", s, err)
		}
	}
}

// Nuuk skipped 23:00 to 24:00 of 28 March 2026, Madrid of 12 April 1975, and Kathmandu the
// first quarter of an hour of 1986.
func TestEndOfAPeriodBeforeAGapOverMidnight(t *testing.T) {
	check := func(name string, got time.Time, want string) {
		if s := got.UTC().Format(time.RFC3339Nano); s != want {
			t.Errorf("%s = %s, want %s", name, s, want)
		}
	}
	nuuk := time.Date(2026, 3, 28, 12, 0, 0, 0, zone(t, "America/Nuuk"))
	check("EndOfDay", EndOfDay(nuuk), "2026-03-29T00:59:59.999Z")
	week, err := EndOfWeek(nuuk, time.Sunday)
	if err != nil {
		t.Fatal(err)
	}
	check("EndOfWeek", week, "2026-03-29T00:59:59.999Z")
	check("EndOfDay in Madrid", EndOfDay(time.Date(1975, 4, 12, 12, 0, 0, 0, zone(t, "Europe/Madrid"))), "1975-04-12T21:59:59.999Z")
	check("EndOfYear", EndOfYear(time.Date(1985, 6, 1, 0, 0, 0, 0, zone(t, "Asia/Kathmandu"))), "1985-12-31T18:29:59.999Z")
}

// Havana skips 00:00 to 01:00 of 8 March 2026.
func TestStartOfAPeriodFromADayThatStartsAfterAGap(t *testing.T) {
	at := time.Date(2026, 3, 8, 12, 0, 0, 0, zone(t, "America/Havana"))
	expect(t, StartOfMonth(at), "2026-03-01T05:00:00Z")
	expect(t, StartOfYear(at), "2026-01-01T05:00:00Z")
	week, err := StartOfWeek(at, time.Monday)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, week, "2026-03-02T05:00:00Z")
}

// Kiritimati went from the end of 30 December 1994 to the start of 1 January 1995.
func TestEndOfAPeriodWhoseLastDayWasSkipped(t *testing.T) {
	at := time.Date(1994, 12, 30, 12, 0, 0, 0, zone(t, "Pacific/Kiritimati"))
	const last = "1994-12-31T09:59:59.999Z"
	expect(t, EndOfMonth(at), last)
	expect(t, EndOfYear(at), last)
	week, err := EndOfWeek(at, time.Sunday)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, week, last)
}
