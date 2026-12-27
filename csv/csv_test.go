package csv

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/data.jsonl"

type options struct {
	Delimiter       *string
	ProtectFormulas *bool
	Headers         *bool
	StripBom        *bool
	SkipEmptyLines  *bool
	MaxBytes        *int
	MaxRows         *int
}

// read decodes an options argument; ok is false when Go cannot express the delimiter.
func read(t *testing.T, args []json.RawMessage, at int) (o options, delimiter rune, ok bool) {
	if at >= len(args) {
		return o, 0, true
	}
	if err := json.Unmarshal(args[at], &o); err != nil {
		t.Fatal(err)
	}
	if o.Delimiter != nil {
		runes := []rune(*o.Delimiter)
		if len(runes) != 1 {
			return o, 0, false
		}
		delimiter = runes[0]
	}
	return o, delimiter, true
}

func cell(t *testing.T, raw json.RawMessage) any {
	v, err := paritytest.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func is(flag *bool) bool { return flag != nil && *flag }

func TestEscapeCellParity(t *testing.T) {
	paritytest.Run(t, recording, "escapeCsvCell", 721, func(args []json.RawMessage) (any, error, bool) {
		o, delimiter, ok := read(t, args, 1)
		if !ok {
			return nil, nil, false
		}
		got, err := EscapeCell(cell(t, args[0]), Options{Delimiter: delimiter, Unprotected: o.ProtectFormulas != nil && !*o.ProtectFormulas})
		return got, err, true
	})
}

func TestFormatRowParity(t *testing.T) {
	paritytest.Run(t, recording, "formatCsvRow", 403, func(args []json.RawMessage) (any, error, bool) {
		o, delimiter, ok := read(t, args, 1)
		values, isList := cell(t, args[0]).([]any)
		if !ok || !isList {
			return nil, nil, false
		}
		got, err := FormatRow(values, Options{Delimiter: delimiter, Unprotected: o.ProtectFormulas != nil && !*o.ProtectFormulas})
		return got, err, true
	})
}

func TestParseParity(t *testing.T) {
	paritytest.Run(t, recording, "parseCsv", 1592, func(args []json.RawMessage) (any, error, bool) {
		o, delimiter, ok := read(t, args, 1)
		input, isString := paritytest.StringArg(args[0])
		if !ok || !isString {
			return nil, nil, false
		}
		opts := ParseOptions{Delimiter: delimiter, KeepBOM: o.StripBom != nil && !*o.StripBom, SkipEmptyLines: is(o.SkipEmptyLines)}
		if o.MaxBytes != nil {
			opts.MaxBytes = *o.MaxBytes
		}
		if o.MaxRows != nil {
			opts.MaxRows = *o.MaxRows
		}
		if is(o.Headers) {
			got, err := ParseRecords(input, opts)
			return got, err, true
		}
		got, err := Parse(input, opts)
		return got, err, true
	})
}

func TestFormulaProtection(t *testing.T) {
	t.Run("given text a spreadsheet would run, when escaped, then it is quoted as text", func(t *testing.T) {
		for in, want := range map[string]string{"=1+1": "'=1+1", "  @x": "'  @x", "\ufeff-1": "'\ufeff-1", "a=1": "a=1"} {
			if got, err := EscapeCell(in, Options{}); err != nil || got != want {
				t.Errorf("EscapeCell(%q) = %q, %v; want %q", in, got, err, want)
			}
		}
	})
	t.Run("given a number, then the minus sign stays", func(t *testing.T) {
		if got, err := FormatRow([]any{-42.5, -1, "-1"}, Options{}); err != nil || got != "-42.5,-1,'-1" {
			t.Errorf("FormatRow = %q, %v", got, err)
		}
	})
	t.Run("given a date, then ISO 8601 with milliseconds", func(t *testing.T) {
		at := time.Date(2026, 1, 2, 3, 4, 5, 6_000_000, time.FixedZone("x", 3600))
		if got, err := EscapeCell(at, Options{}); err != nil || got != "2026-01-02T02:04:05.006Z" {
			t.Errorf("EscapeCell = %q, %v", got, err)
		}
	})
}

func TestLimitsAndErrors(t *testing.T) {
	t.Run("given a delimiter that is a quote or newline, then it is rejected", func(t *testing.T) {
		for _, d := range []rune{'"', '\r', '\n', '😀', 0xd800, -1} {
			if _, err := Parse("a", ParseOptions{Delimiter: d}); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("delimiter %q: %v", d, err)
			}
		}
	})
	t.Run("given a negative limit, then out of range", func(t *testing.T) {
		for _, o := range []ParseOptions{{MaxBytes: -1}, {MaxRows: -1}} {
			if _, err := Parse("a", o); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("%+v: %v", o, err)
			}
		}
	})
	t.Run("given input at the limits, then accepted, and one over is rejected", func(t *testing.T) {
		if got, err := Parse("a\nb", ParseOptions{MaxBytes: 3, MaxRows: 2}); err != nil || len(got) != 2 {
			t.Errorf("Parse = %q, %v", got, err)
		}
		for _, o := range []ParseOptions{{MaxBytes: 2}, {MaxRows: 1}} {
			if _, err := Parse("a\nb", o); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("%+v: %v", o, err)
			}
		}
		if got, err := Parse("ab\ncd", ParseOptions{}); err != nil || len(got) != 2 || !slices.Equal(got[1], []string{"cd"}) {
			t.Errorf("Parse = %q, %v", got, err)
		}
	})
}

func TestDefaultsAndDelimiterBounds(t *testing.T) {
	t.Run("given input at the default limits, then accepted, and one over is rejected", func(t *testing.T) {
		bytes, rows := strings.Repeat("a", 1<<20), strings.Repeat("a\n", 100_000)
		for _, in := range []string{bytes, rows} {
			if _, err := Parse(in, ParseOptions{}); err != nil {
				t.Error(err)
			}
		}
		for _, in := range []string{bytes + "a", rows + "a"} {
			if _, err := Parse(in, ParseOptions{}); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("error = %v", err)
			}
		}
	})
	t.Run("given a delimiter at the end of the first plane, then accepted, and one past is rejected", func(t *testing.T) {
		got, err := Parse("a\uffffb", ParseOptions{Delimiter: 0xffff})
		if err != nil || !slices.Equal(got[0], []string{"a", "b"}) {
			t.Errorf("Parse = %q, %v", got, err)
		}
		if _, err := Parse("a", ParseOptions{Delimiter: 0x10000}); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("error = %v", err)
		}
	})
}

func TestHostileShapes(t *testing.T) {
	t.Run("given a wide header of one name, then a record costs its distinct names only", func(t *testing.T) {
		input := strings.Repeat(",", 50_000) + strings.Repeat("\n", 100)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		records, err := ParseRecords(input, ParseOptions{})
		runtime.ReadMemStats(&after)
		if err != nil || len(records) != 99 || len(records[0]) != 1 {
			t.Fatalf("%d records, %v", len(records), err)
		}
		if used := after.TotalAlloc - before.TotalAlloc; used > 20<<20 {
			t.Fatalf("allocated %d MB", used>>20)
		}
	})
	t.Run("given a repeated name, then its last column decides, present or not", func(t *testing.T) {
		got, err := ParseRecords("a,b,a\n1,2,3\n4,5", ParseOptions{})
		want := []map[string]string{{"a": "3", "b": "2"}, {"a": "", "b": "5"}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%v, %v", got, err)
		}
	})
	t.Run("given a list that contains itself, then the repeat is empty as Array.join writes it", func(t *testing.T) {
		x := []any{nil}
		x[0] = x
		twice := []any{1}
		for in, want := range map[*[]any]string{
			&x:                         "",
			{1, x, nil, []any{2, x}}:   `"1,,,2,"`,
			{twice, twice}:             `"1,1"`,
			{[]any{}, x[:0], []any{x}}: `",,"`,
		} {
			if got, err := EscapeCell(*in, Options{}); err != nil || got != want {
				t.Errorf("EscapeCell = %q, %v; want %q", got, err, want)
			}
		}
		if got, err := FormatRow([]any{x, 1}, Options{}); err != nil || got != ",1" {
			t.Errorf("FormatRow = %q, %v", got, err)
		}
	})
}

// wideRecords is CSV with 1000 distinct names and the given number of one-cell rows.
func wideRecords(rows int) string {
	var header strings.Builder
	for i := range 1000 {
		if i > 0 {
			header.WriteByte(',')
		}
		header.WriteString(strconv.Itoa(i))
	}
	return header.String() + "\n" + strings.Repeat("x\n", rows)
}

func TestRecordCells(t *testing.T) {
	t.Run("given more cells than the default allows, then out of range", func(t *testing.T) {
		if got, err := ParseRecords(wideRecords(500), ParseOptions{}); err != nil || len(got) != 500 {
			t.Fatalf("at the limit: %d records, %v", len(got), err)
		}
		if _, err := ParseRecords(wideRecords(501), ParseOptions{}); !errors.Is(err, errs.ErrOutOfRange) {
			t.Fatalf("past the limit: %v", err)
		}
		if got := DefaultMaxCells; got != 500*1000 {
			t.Fatalf("DefaultMaxCells = %d", got)
		}
	})
	t.Run("given MaxCells, then it replaces the default", func(t *testing.T) {
		const input = "a,b\n1,2\n3,4"
		if got, err := ParseRecords(input, ParseOptions{MaxCells: 4}); err != nil || len(got) != 2 {
			t.Fatalf("at the limit: %v, %v", got, err)
		}
		if _, err := ParseRecords(input, ParseOptions{MaxCells: 3}); err == nil || !strings.Contains(err.Error(), "2 rows of 2 names") {
			t.Errorf("the error does not name the size: %v", err)
		}
		for _, max := range []int{3, -1} {
			if _, err := ParseRecords(input, ParseOptions{MaxCells: max}); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("MaxCells %d: %v", max, err)
			}
		}
		if got, err := ParseRecords("a,b", ParseOptions{MaxCells: 1}); err != nil || len(got) != 0 {
			t.Errorf("a header alone has no cells: %v, %v", got, err)
		}
	})
}

func TestCellTypesOutsideTheRecording(t *testing.T) {
	type pair struct{ a, b int }
	for _, c := range []struct {
		value any
		want  string
	}{
		{float32(-0.5), "-0.5"},
		{int64(math.MinInt64), "-9223372036854775808"},
		{map[string]any{"a": 1}, "[object Object]"},
		{[]any{map[string]any{}, int64(2)}, `"[object Object],2"`},
		{uint8(200), "200"},
		{pair{1, 2}, "{1 2}"},
	} {
		if got, err := EscapeCell(c.value, Options{}); err != nil || got != c.want {
			t.Errorf("EscapeCell(%T %v) = %q, %v; want %q", c.value, c.value, got, err, c.want)
		}
	}
}
