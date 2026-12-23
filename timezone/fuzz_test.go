package timezone

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// The years 1900 to 2100 hold almost every clock change.
const (
	firstSecond = -2_208_988_800
	spanSeconds = 6_311_433_600
)

// Every instant comes back from its wall-clock time, as the first or the second occurrence.
func FuzzZonedRoundTrip(f *testing.F) {
	// zone, seconds after 1900, milliseconds
	f.Add(uint16(zoneIndex("America/New_York")), uint64(1_793_511_000-firstSecond), uint16(5)) // second 01:30
	f.Add(uint16(zoneIndex("Asia/Bangkok")), uint64(-firstSecond), uint16(0))
	reached := fuzztest.RequireKinds(f, "once", "repeated")
	f.Fuzz(func(t *testing.T, zone uint16, seconds uint64, millis uint16) {
		name := names[int(zone)%len(names)]
		at := time.Unix(firstSecond+int64(seconds%spanSeconds), int64(millis%1000)*1e6)
		parts, err := UTCToZonedParts(at, name)
		if err != nil {
			t.Fatal(err)
		}
		if parts.Offset%time.Second != 0 {
			t.Fatalf("%s %v: offset %v", name, at, parts.Offset)
		}
		first, err1 := ZonedTimeToUTC(parts.Wall, name, Earlier)
		second, err2 := ZonedTimeToUTC(parts.Wall, name, Later)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		if !at.Equal(first) && !at.Equal(second) {
			t.Fatalf("%s %v: wall %v gave %v and %v", name, at, parts.Wall, first, second)
		}
		_, err = ZonedTimeToUTC(parts.Wall, name, Reject)
		switch {
		case first.Equal(second):
			reached("once")
			if err != nil {
				t.Fatalf("%s %v: %v", name, parts.Wall, err)
			}
		default:
			reached("repeated")
			if !errors.Is(err, errs.ErrAmbiguousTime) {
				t.Fatalf("%s %v: %v", name, parts.Wall, err)
			}
		}
		date, err := CalendarDate(at, name)
		if err != nil {
			t.Fatal(err)
		}
		start, err1 := StartOfDay(at, name)
		end, err2 := EndOfDay(at, name)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		if got, _ := CalendarDate(start, name); got != date && at.Sub(start) >= 0 {
			t.Fatalf("%s %v: day starts on %s, not %s", name, at, got, date)
		}
		if !start.Before(end) {
			t.Fatalf("%s %v: day runs from %v to %v", name, at, start, end)
		}
	})
}

// Every wall-clock time is shown once, twice or never, and the four choices agree with that.
func FuzzWallTime(f *testing.F) {
	newYork := uint16(zoneIndex("America/New_York"))
	for _, wall := range []string{"2026-03-08T02:30", "2026-11-01T01:30", "2026-06-01T12:00"} {
		w, err := time.Parse("2006-01-02T15:04", wall)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(newYork, uint64(w.Unix()-firstSecond))
	}
	reached := fuzztest.RequireKinds(f, "once", "repeated", "skipped")
	f.Fuzz(func(t *testing.T, zone uint16, seconds uint64) {
		name := names[int(zone)%len(names)]
		u := time.Unix(firstSecond+int64(seconds%spanSeconds), 0).UTC()
		wall := Wall{Year: u.Year(), Month: int(u.Month()), Day: u.Day(), Hour: u.Hour(), Minute: u.Minute(), Second: u.Second()}
		var got [3]time.Time
		for i, d := range [...]Disambiguation{Compatible, Earlier, Later} {
			at, err := ZonedTimeToUTC(wall, name, d)
			if err != nil {
				t.Fatal(err)
			}
			got[i] = at
		}
		compatible, earlier, later := got[0], got[1], got[2]
		if later.Before(earlier) {
			t.Fatalf("%s %v: earlier %v is after later %v", name, wall, earlier, later)
		}
		shows := func(at time.Time) bool {
			p, err := UTCToZonedParts(at, name)
			if err != nil {
				t.Fatal(err)
			}
			return p.Wall == wall
		}
		_, err := ZonedTimeToUTC(wall, name, Reject)
		switch {
		case errors.Is(err, errs.ErrNonexistentTime):
			reached("skipped")
			if shows(earlier) || shows(later) || !compatible.Equal(later) {
				t.Fatalf("%s skipped %v: %v", name, wall, got)
			}
		case errors.Is(err, errs.ErrAmbiguousTime):
			reached("repeated")
			if !shows(earlier) || !shows(later) || !compatible.Equal(earlier) || earlier.Equal(later) {
				t.Fatalf("%s repeated %v: %v", name, wall, got)
			}
		default:
			reached("once")
			if err != nil || !shows(compatible) || !compatible.Equal(earlier) || !compatible.Equal(later) {
				t.Fatalf("%s %v: %v, %v", name, wall, got, err)
			}
		}
	})
}

func zoneIndex(name string) int { return slices.Index(names[:], name) }
