package timezone

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/dates.jsonl"

func unmarshal[T any](t *testing.T, raw json.RawMessage) (v T) {
	t.Helper()
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("argument %s: %v", raw, err)
	}
	return v
}

func instant(t *testing.T, raw json.RawMessage) time.Time {
	return time.UnixMilli(unmarshal[int64](t, raw))
}

func stamp(v time.Time, err error) (any, error, bool) {
	v = v.UTC()
	year := fmt.Sprintf("%04d", v.Year())
	if v.Year() < 0 || v.Year() > 9999 {
		year = fmt.Sprintf("%+07d", v.Year())
	}
	return map[string]any{"$date": year + v.Format("-01-02T15:04:05.000Z")}, err, true
}

// pastTheEnd reports an instant whose wall-clock time in the zone the original cannot hold.
// It answers NaN there, which the Go API reports as an error.
func pastTheEnd(at time.Time, zone string) bool {
	loc, err := Location(zone)
	if err != nil {
		return false
	}
	_, seconds := at.In(loc).Zone()
	ms := at.UnixMilli() + 1000*int64(seconds)
	return ms > 8_640_000_000_000_000 || ms < -8_640_000_000_000_000
}

func TestParity(t *testing.T) {
	paritytest.Run(t, recording, "isTimeZone", 947, func(a []json.RawMessage) (any, error, bool) {
		name, ok := paritytest.StringArg(a[0])
		return IsTimeZone(name), nil, ok && !legacy[name]
	})
	paritytest.Run(t, recording, "utcToZonedParts", 1601, func(a []json.RawMessage) (any, error, bool) {
		at, zone := instant(t, a[0]), unmarshal[string](t, a[1])
		p, err := UTCToZonedParts(at, zone)
		return map[string]any{
			"year": p.Year, "month": p.Month, "day": p.Day, "hour": p.Hour, "minute": p.Minute, "second": p.Second,
			"millisecond": p.Millisecond, "offsetSeconds": int(p.Offset / time.Second), "timeZone": p.TimeZone,
		}, err, !pastTheEnd(at, zone)
	})
	paritytest.Run(t, recording, "getTimeZoneOffset", 1598, func(a []json.RawMessage) (any, error, bool) {
		at, zone := instant(t, a[0]), unmarshal[string](t, a[1])
		options := struct{ Unit, Direction string }{"minutes", "utc"}
		if len(a) > 2 {
			options = unmarshal[struct{ Unit, Direction string }](t, a[2])
		}
		unit, ok := map[string]time.Duration{"": time.Minute, "seconds": time.Second, "minutes": time.Minute, "hours": time.Hour}[options.Unit]
		if !ok || options.Direction != "" && options.Direction != "utc" && options.Direction != "native" {
			return nil, nil, false // Offset returns a time.Duration, so there is nothing to choose
		}
		offset, err := Offset(at, zone)
		if options.Direction == "native" {
			offset = -offset
		}
		return float64(offset) / float64(unit), err, !pastTheEnd(at, zone)
	})
	for name, c := range map[string]struct {
		fn   func(time.Time, string) (time.Time, error)
		want int
	}{"startOfDayInTimeZone": {StartOfDay, 1601}, "endOfDayInTimeZone": {EndOfDay, 1601}} {
		paritytest.Run(t, recording, name, c.want, func(a []json.RawMessage) (any, error, bool) {
			at, zone := instant(t, a[0]), unmarshal[string](t, a[1])
			got, err := c.fn(at, zone)
			v, err, _ := stamp(got, err)
			return v, err, !pastTheEnd(at, zone)
		})
	}
	paritytest.Run(t, recording, "toCalendarDateInTimeZone", 1601, func(a []json.RawMessage) (any, error, bool) {
		at, zone := instant(t, a[0]), unmarshal[string](t, a[1])
		got, err := CalendarDate(at, zone)
		return got, err, !pastTheEnd(at, zone)
	})
	paritytest.Run(t, recording, "zonedTimeToUtc", 5197, func(a []json.RawMessage) (any, error, bool) {
		zone, ok := paritytest.StringArg(a[1])
		if !ok {
			return nil, nil, false
		}
		d := Compatible
		if len(a) > 2 {
			var o struct{ Disambiguation *string }
			if json.Unmarshal(a[2], &o) != nil {
				return nil, nil, false
			}
			if o.Disambiguation != nil {
				var known bool
				d, known = map[string]Disambiguation{"compatible": Compatible, "earlier": Earlier, "later": Later, "reject": Reject}[*o.Disambiguation]
				if !known {
					d = -1
				}
			}
		}
		var wall Wall
		if s, ok := paritytest.StringArg(a[0]); ok {
			var err error
			if wall, err = ParseWall(s); err != nil {
				// The zone and the choice are checked before the text.
				if _, first := ZonedTimeToUTC(Wall{Year: 2000, Month: 1, Day: 1}, zone, d); first != nil {
					err = first
				}
				return nil, err, true
			}
		} else if json.Unmarshal(a[0], &wall) != nil || string(a[0])[0] != '{' {
			return nil, nil, false
		}
		return stamp(ZonedTimeToUTC(wall, zone, d))
	})
}

// legacy lists names that the original's ICU knows and Go's zone database does not have.
var legacy = map[string]bool{}
