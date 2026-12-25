package date

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func millis(t *testing.T, raw json.RawMessage, loc *time.Location) time.Time {
	return time.UnixMilli(unmarshal[int64](t, raw)).In(loc)
}

// stamp writes a time as the recorder writes a JavaScript Date.
func stamp(v time.Time) map[string]any {
	v = v.UTC()
	year := fmt.Sprintf("%04d", v.Year())
	if v.Year() < 0 || v.Year() > 9999 {
		year = fmt.Sprintf("%+07d", v.Year())
	}
	return map[string]any{"$date": year + v.Format("-01-02T15:04:05.000Z")}
}

func result(v time.Time, err error) (any, error, bool) { return stamp(v), err, true }

func intervalArg(t *testing.T, raw json.RawMessage, loc *time.Location) Interval {
	o := unmarshal[struct{ Start, End int64 }](t, raw)
	return Interval{time.UnixMilli(o.Start).In(loc), time.UnixMilli(o.End).In(loc)}
}

// replay runs a recording whose first argument names the zone of the call.
func replay(t *testing.T, fn string, want int, call func(loc *time.Location, a []json.RawMessage) (any, error, bool)) {
	paritytest.Run(t, recording, fn, want, func(a []json.RawMessage) (any, error, bool) {
		return call(zone(t, text(t, a[0])), a[1:])
	})
}

func TestShiftParity(t *testing.T) {
	for name, c := range map[string]struct {
		fn   func(time.Time, int) (time.Time, error)
		want int
	}{
		"addDays": {AddDays, 638}, "subDays": {SubDays, 638}, "addWeeks": {AddWeeks, 638}, "subWeeks": {SubWeeks, 638},
		"addMonths": {AddMonths, 638}, "subMonths": {SubMonths, 638}, "addYears": {AddYears, 638}, "subYears": {SubYears, 638},
	} {
		replay(t, name, c.want, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
			return result(c.fn(millis(t, a[0], loc), unmarshal[int](t, a[1])))
		})
	}
}

// firstPass reports a recorded end of a day that upstream put on the first pass of a repeated
// hour: EndOfDay shows the same wall-clock time later.
func firstPass(t *testing.T) func([]json.RawMessage, string) bool {
	return func(a []json.RawMessage, ok string) bool {
		var want struct {
			Date time.Time `json:"$date"`
		}
		if json.Unmarshal([]byte(ok), &want) != nil {
			return false // a date past what time.Time reads
		}
		loc := zone(t, text(t, a[0]))
		got := EndOfDay(millis(t, a[1], loc))
		return got.After(want.Date) && got.Format(time.DateTime) == want.Date.In(loc).Format(time.DateTime)
	}
}

// nextYear reports a recorded end of a year that upstream put into the year after it.
func nextYear(t *testing.T) func([]json.RawMessage, string) bool {
	return func(a []json.RawMessage, ok string) bool {
		var want struct {
			Date time.Time `json:"$date"`
		}
		if json.Unmarshal([]byte(ok), &want) != nil {
			return false
		}
		loc := zone(t, text(t, a[0]))
		return want.Date.In(loc).Year() > millis(t, a[1], loc).Year()
	}
}

// carriedGap reports a recorded start of a period that upstream put after the midnight of its
// date, keeping the first time of the given day, which began after a gap.
func carriedGap(t *testing.T) func([]json.RawMessage, string) bool {
	return func(a []json.RawMessage, ok string) bool {
		var want struct {
			Date time.Time `json:"$date"`
		}
		if json.Unmarshal([]byte(ok), &want) != nil {
			return false
		}
		loc := zone(t, text(t, a[0]))
		got, day := want.Date.In(loc), StartOfDay(millis(t, a[1], loc))
		first := StartOfDay(got)
		return got.After(first) && got.Hour() == day.Hour() && got.Minute() == day.Minute()
	}
}

func TestBoundaryParity(t *testing.T) {
	for name, fn := range map[string]func(time.Time) time.Time{
		"startOfDay": StartOfDay, "endOfISOWeek": EndOfISOWeek, "endOfMonth": EndOfMonth,
	} {
		replay(t, name, 424, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
			return result(fn(millis(t, a[0], loc)), nil)
		})
	}
	for name, c := range map[string]struct {
		fn      func(time.Time) time.Time
		carried int
	}{"startOfISOWeek": {StartOfISOWeek, 11}, "startOfMonth": {StartOfMonth, 8}, "startOfYear": {StartOfYear, 11}} {
		paritytest.Run(t, recording, name, 424-c.carried, leftOut(t, "a start after the midnight of its date", name, c.carried, carriedGap(t),
			func(a []json.RawMessage) (any, error, bool) {
				return result(c.fn(millis(t, a[1], zone(t, text(t, a[0])))), nil)
			}))
	}
	week := func(fn func(time.Time, time.Weekday) (time.Time, error)) paritytest.Call {
		return func(a []json.RawMessage) (any, error, bool) {
			first := time.Sunday
			if len(a) > 2 {
				first = unmarshal[struct{ WeekStartsOn time.Weekday }](t, a[2]).WeekStartsOn
			}
			return result(fn(millis(t, a[1], zone(t, text(t, a[0]))), first))
		}
	}
	paritytest.Run(t, recording, "startOfWeek", 401, leftOut(t, "a start after the midnight of its date", "startOfWeek", 3, carriedGap(t), week(StartOfWeek)))
	paritytest.Run(t, recording, "endOfWeek", 404, week(EndOfWeek))
	paritytest.Run(t, recording, "endOfYear", 414, leftOut(t, "an end in the next year", "endOfYear", 10, nextYear(t),
		func(a []json.RawMessage) (any, error, bool) {
			return result(EndOfYear(millis(t, a[1], zone(t, text(t, a[0])))), nil)
		}))
	paritytest.Run(t, recording, "endOfDay", 409, leftOut(t, "an end on the first pass of a repeated hour", "endOfDay", 15, firstPass(t),
		func(a []json.RawMessage) (any, error, bool) {
			return result(EndOfDay(millis(t, a[1], zone(t, text(t, a[0])))), nil)
		}))
	replay(t, "getDaysInMonth", 424, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		return DaysInMonth(millis(t, a[0], loc)), nil, true
	})
	replay(t, "getDayOfYear", 424, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		return millis(t, a[0], loc).YearDay(), nil, true // replaced by the standard library
	})
	replay(t, "isLeapYear", 424, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		return IsLeapYear(millis(t, a[0], loc)), nil, true
	})
}

func TestCompareParity(t *testing.T) {
	two := func(loc *time.Location, a []json.RawMessage) (time.Time, time.Time) {
		return millis(t, a[0], loc), millis(t, a[1], loc)
	}
	for name, fn := range map[string]func(a, b time.Time) int{
		"differenceInCalendarDays": DifferenceInCalendarDays, "differenceInDays": DifferenceInDays,
		"differenceInCalendarMonths": DifferenceInCalendarMonths, "differenceInMonths": DifferenceInMonths,
		"differenceInYears": DifferenceInYears,
	} {
		replay(t, name, 650, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
			later, earlier := two(loc, a)
			return fn(earlier, later), nil, true // arguments swapped: upstream takes (later, earlier)
		})
	}
	for name, fn := range map[string]func(a, b time.Time) bool{"isSameDay": IsSameDay, "isSameMonth": IsSameMonth, "isSameYear": IsSameYear} {
		replay(t, name, 650, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
			x, y := two(loc, a)
			return fn(x, y), nil, true
		})
	}
	for name, fn := range map[string]func(a, b time.Time) bool{"isToday": IsToday, "isYesterday": IsYesterday, "isTomorrow": IsTomorrow} {
		replay(t, name, 400, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
			now := unmarshal[struct{ Now int64 }](t, a[1]).Now
			return fn(millis(t, a[0], loc), time.UnixMilli(now).In(loc)), nil, true
		})
	}
}

func TestIntervalParity(t *testing.T) {
	replay(t, "isWithinInterval", 500, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		got, err := intervalArg(t, a[1], loc).Contains(millis(t, a[0], loc))
		return got, err, true
	})
	replay(t, "clampDate", 500, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		return result(intervalArg(t, a[1], loc).Clamp(millis(t, a[0], loc)))
	})
	replay(t, "areIntervalsOverlapping", 501, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		inclusive := false
		if len(a) > 2 {
			inclusive = unmarshal[struct{ Inclusive bool }](t, a[2]).Inclusive
		}
		got, err := intervalArg(t, a[0], loc).Overlaps(intervalArg(t, a[1], loc), inclusive)
		return got, err, true
	})
	replay(t, "eachDayOfInterval", 403, func(loc *time.Location, a []json.RawMessage) (any, error, bool) {
		step := 1
		if len(a) > 1 {
			if o := unmarshal[struct{ Step *int }](t, a[1]); o.Step != nil {
				step = *o.Step
			}
		}
		days, err := intervalArg(t, a[0], loc).Days(step)
		out := make([]any, len(days))
		for i, d := range days {
			out[i] = stamp(d)
		}
		return out, err, true
	})
}

// floatRounding reports the recorded call of a year so far back that the original's float
// drops the digits below a millisecond, and with them the cut toward 1970.
func floatRounding(a []json.RawMessage, _ string) bool {
	return string(a[1]) == `"-007208T15:44:49.5340048+07"`
}

// impossible holds the recorded texts that upstream reads although what they name does not
// exist: week 53 of a year of 52, an offset of 99 hours, and a date ending in "-".
var impossible = []string{
	"+001912W53T08:43:19", "+002077W53T1424:51+07:00", "-006674-W53-6",
	"-007435W53T20,104", "2026-01-01T10:30+99:00",
	"2036W53T03:17.1-0930",
}

func namesNothing(a []json.RawMessage, _ string) bool {
	var s string
	return json.Unmarshal(a[1], &s) == nil && slices.Contains(impossible, s)
}

// zonePart finds what a text writes for its zone, after a time or from a stray Z, and
// readZone is what ParseISO accepts there.
var (
	zonePart = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`[T ][^Z+-]*([Z+-].*)$|(Z.*)$`) })
	readZone = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^(?:Z|[+-]\d{2}(?::?\d{2})?)$`) })
)

// unreadZone reports a recorded text whose zone upstream takes for UTC without reading it.
func unreadZone(a []json.RawMessage, ok string) bool {
	var s string
	if strings.Contains(ok, "Invalid") || json.Unmarshal(a[1], &s) != nil {
		return false
	}
	m := zonePart().FindStringSubmatch(s)
	return m != nil && !readZone().MatchString(m[1]+m[2])
}

func TestParseISOParity(t *testing.T) {
	call := func(a []json.RawMessage) (any, error, bool) {
		got, err := ParseISO(text(t, a[1]), zone(t, text(t, a[0])))
		if err != nil {
			return map[string]any{"$date": "Invalid"}, nil, true
		}
		return stamp(got), nil, true
	}
	paritytest.Run(t, recording, "parseISO", 2941,
		leftOut(t, "a millisecond lost to float rounding", "parseISO", 1, floatRounding,
			leftOut(t, "a text that names nothing", "parseISO", 8, namesNothing,
				leftOut(t, "a zone that is not read", "parseISO", 116, unreadZone, call))))
}
