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
		if got, err := ParseDuration(text); err != nil || got != d {
			t.Errorf("%q reads as %+v, %v; want %+v", text, got, err, d)
		}
	}
}
