package date

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/dates.jsonl"

func text(t *testing.T, raw json.RawMessage) string {
	s, ok := paritytest.StringArg(raw)
	if !ok {
		t.Fatalf("not a string: %s", raw)
	}
	return s
}

func unmarshal[T any](t *testing.T, raw json.RawMessage) (v T) {
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func calendarArg(t *testing.T, raw json.RawMessage) Calendar {
	o := unmarshal[struct {
		Weekend  []time.Weekday `json:"weekend"`
		Holidays []string       `json:"holidays"`
	}](t, raw)
	return Calendar{Weekend: o.Weekend, Holidays: o.Holidays}
}

func TestCalendarParity(t *testing.T) {
	paritytest.Run(t, recording, "isValidCalendarDate", 700, func(a []json.RawMessage) (any, error, bool) {
		return IsValidCalendarDate(text(t, a[0])), nil, true
	})
	paritytest.Run(t, recording, "compareCalendarDates", 702, unreadable(t, "compareCalendarDates", 71, func(a []json.RawMessage) (any, error, bool) {
		got, err := CompareCalendarDates(text(t, a[0]), text(t, a[1]))
		return got, err, true
	}))
	paritytest.Run(t, recording, "differenceInCalendarDateDays", 700, unreadable(t, "differenceInCalendarDateDays", 60, func(a []json.RawMessage) (any, error, bool) {
		// Arguments swapped: upstream takes (later, earlier).
		got, err := DifferenceInCalendarDateDays(text(t, a[1]), text(t, a[0]))
		return got, err, true
	}))
	refused := map[string]int{"addCalendarDays": 27, "subCalendarDays": 40, "addCalendarMonths": 41, "subCalendarMonths": 34, "addCalendarYears": 30, "subCalendarYears": 28}
	for name, fn := range map[string]func(string, int) (string, error){
		"addCalendarDays": AddCalendarDays, "subCalendarDays": SubCalendarDays,
		"addCalendarMonths": AddCalendarMonths, "subCalendarMonths": SubCalendarMonths,
		"addCalendarYears": AddCalendarYears, "subCalendarYears": SubCalendarYears,
	} {
		paritytest.Run(t, recording, name, 700, unreadable(t, name, refused[name], func(a []json.RawMessage) (any, error, bool) {
			amount := unmarshal[int](t, a[1])
			got, err := fn(text(t, a[0]), amount)
			return got, err, true
		}))
	}
}

func TestBusinessParity(t *testing.T) {
	paritytest.Run(t, recording, "isBusinessDay", 701, unreadable(t, "isBusinessDay", 43, func(a []json.RawMessage) (any, error, bool) {
		got, err := calendarArg(t, a[1]).IsBusinessDay(text(t, a[0]))
		return got, err, true
	}))
	paritytest.Run(t, recording, "addBusinessDays", 725, unreadable(t, "addBusinessDays", 57, func(a []json.RawMessage) (any, error, bool) {
		got, err := calendarArg(t, a[2]).AddBusinessDays(text(t, a[0]), unmarshal[int](t, a[1]))
		return got, err, true
	}))
	paritytest.Run(t, recording, "nextBusinessDay", 700, unreadable(t, "nextBusinessDay", 52, func(a []json.RawMessage) (any, error, bool) {
		got, err := calendarArg(t, a[1]).NextBusinessDay(text(t, a[0]))
		return got, err, true
	}))
	paritytest.Run(t, recording, "previousBusinessDay", 700, unreadable(t, "previousBusinessDay", 55, func(a []json.RawMessage) (any, error, bool) {
		got, err := calendarArg(t, a[1]).PreviousBusinessDay(text(t, a[0]))
		return got, err, true
	}))
	paritytest.Run(t, recording, "differenceInBusinessDays", 701, unreadable(t, "differenceInBusinessDays", 49, func(a []json.RawMessage) (any, error, bool) {
		got, err := calendarArg(t, a[2]).DifferenceInBusinessDays(text(t, a[0]), text(t, a[1]))
		return got, err, true
	}))
	paritytest.Run(t, recording, "listBusinessDays", 700, unreadable(t, "listBusinessDays", 37, func(a []json.RawMessage) (any, error, bool) {
		got, err := calendarArg(t, a[2]).ListBusinessDays(text(t, a[0]), text(t, a[1]))
		return got, err, true
	}))
}

func durationArg(t *testing.T, raw json.RawMessage) Duration {
	v, err := paritytest.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	o := v.(map[string]any)
	n := func(k string) float64 { f, _ := o[k].(float64); return f }
	return Duration{int(n("sign")), n("years"), n("months"), n("weeks"), n("days"), n("hours"), n("minutes"), n("seconds")}
}

func TestDurationParity(t *testing.T) {
	paritytest.Run(t, recording, "parseIsoDuration", 2044, func(a []json.RawMessage) (any, error, bool) {
		d, err := ParseISODuration(text(t, a[0]))
		return map[string]any{
			"sign": d.Sign, "years": d.Years, "months": d.Months, "weeks": d.Weeks,
			"days": d.Days, "hours": d.Hours, "minutes": d.Minutes, "seconds": d.Seconds,
		}, err, true
	})
	paritytest.Run(t, recording, "formatIsoDuration", 1404, leftOut(t, "a number written with an exponent", "formatIsoDuration", 165,
		func(_ []json.RawMessage, ok string) bool {
			return strings.Contains(ok, "e+") || strings.Contains(ok, "e-")
		},
		func(a []json.RawMessage) (any, error, bool) {
			got, err := durationArg(t, a[0]).Format()
			return got, err, true
		}))
}

// leftOut names a bug of upstream that this port does not have. It leaves out the recorded
// calls of fn that show it, those whose arguments and result match, and there must be want.
func leftOut(t *testing.T, bug, fn string, want int, match func(args []json.RawMessage, ok string) bool, call paritytest.Call) paritytest.Call {
	t.Helper()
	f, err := os.Open(recording)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	key := func(args []json.RawMessage) string {
		raw, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	out, count := map[string]bool{}, 0
	for lines.Scan() {
		var r struct {
			Fn   string            `json:"fn"`
			Args []json.RawMessage `json:"args"`
			OK   json.RawMessage   `json:"ok"`
		}
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r.Fn == fn && len(r.OK) > 0 && match(r.Args, string(r.OK)) {
			out[key(r.Args)] = true
			count++
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("%s: %d recorded calls show %q, want %d", fn, count, bug, want)
	}
	return func(a []json.RawMessage) (any, error, bool) {
		if out[key(a)] {
			return nil, nil, false
		}
		return call(a)
	}
}

// unreadable converts an intended difference: upstream calls text that names no date an invalid
// value, this port an invalid format. want recorded calls of fn show it.
func unreadable(t *testing.T, fn string, want int, call paritytest.Call) paritytest.Call {
	t.Helper()
	raw, err := os.ReadFile(recording)
	if err != nil {
		t.Fatal(err)
	}
	bad, count := map[string]bool{}, 0
	for line := range bytes.Lines(raw) {
		var r struct {
			Fn    string            `json:"fn"`
			Args  []json.RawMessage `json:"args"`
			Error string            `json:"error"`
		}
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatal(err)
		}
		if r.Fn == fn && (strings.HasPrefix(r.Error, "Expected YYYY-MM-DD") || strings.HasPrefix(r.Error, "Invalid Gregorian calendar date")) {
			bad[fmt.Sprintf("%s", r.Args)] = true
			count++
		}
	}
	if count != want {
		t.Fatalf("%s: %d recorded calls refuse a date, want %d", fn, count, want)
	}
	return func(a []json.RawMessage) (any, error, bool) {
		got, err, applies := call(a)
		if !bad[fmt.Sprintf("%s", a)] {
			return got, err, applies
		}
		if !errors.Is(err, errs.ErrInvalidFormat) {
			t.Fatalf("%s(%s): %v, want an invalid format", fn, a, err)
		}
		return got, errs.ErrInvalidArgValue, applies
	}
}
