package collection

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/data.jsonl"

func list(t *testing.T, raw json.RawMessage) []any {
	v, err := paritytest.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return v.([]any)
}

// text is String(x) for the values the recorder used.
func text(x any) string {
	if f, ok := x.(float64); ok {
		return jsdata.Number(f)
	}
	return x.(string)
}

func first(x any) string {
	s := text(x)
	return s[:min(1, len(s))]
}

func positive(x any) bool {
	f, ok := x.(float64)
	return ok && f > 0
}

func run(t *testing.T, fn string, want int, call func(args []json.RawMessage) (any, error)) {
	t.Run(fn, func(t *testing.T) {
		paritytest.Run(t, recording, fn, want, func(args []json.RawMessage) (any, error, bool) {
			got, err := call(args)
			return got, err, true
		})
	})
}

func TestParity(t *testing.T) {
	run(t, "unique", 200, func(a []json.RawMessage) (any, error) { return Unique(list(t, a[0])), nil })
	run(t, "uniqueBy", 200, func(a []json.RawMessage) (any, error) { return UniqueBy(list(t, a[0]), first), nil })
	run(t, "difference", 200, func(a []json.RawMessage) (any, error) { return Difference(list(t, a[0]), list(t, a[1])), nil })
	run(t, "intersection", 200, func(a []json.RawMessage) (any, error) { return Intersection(list(t, a[0]), list(t, a[1])), nil })
	run(t, "union", 200, func(a []json.RawMessage) (any, error) {
		var all [][]any
		for _, one := range list(t, a[0]) {
			all = append(all, one.([]any))
		}
		return Union(all...), nil
	})
	run(t, "partition", 200, func(a []json.RawMessage) (any, error) {
		pass, fail := Partition(list(t, a[0]), func(x any, i int) bool { return positive(x) || i == 0 })
		return [][]any{pass, fail}, nil
	})
	run(t, "findIndexes", 200, func(a []json.RawMessage) (any, error) { return FindIndexes(list(t, a[0]), positive), nil })
	run(t, "countBy", 200, func(a []json.RawMessage) (any, error) { return CountBy(list(t, a[0]), text), nil })
	run(t, "keyBy", 200, func(a []json.RawMessage) (any, error) { return KeyBy(list(t, a[0]), first), nil })
	run(t, "groupBy", 200, func(a []json.RawMessage) (any, error) { return GroupBy(list(t, a[0]), first), nil })
	run(t, "zip", 200, func(a []json.RawMessage) (any, error) {
		got := [][]any{}
		for _, p := range Zip(list(t, a[0]), list(t, a[1])) {
			got = append(got, []any{p.First, p.Second})
		}
		return got, nil
	})
	run(t, "flattenDeep", 201, func(a []json.RawMessage) (any, error) {
		v, err := paritytest.Decode(a[0])
		if err != nil {
			t.Fatal(err)
		}
		items, ok := v.([]any)
		if !ok {
			return nil, errs.ErrInvalidArgType // Go types the argument
		}
		var depth []int
		if len(a) > 1 {
			d, _ := paritytest.IntArg(a[1])
			depth = []int{d}
		}
		return FlattenDeep(items, depth...)
	})
	run(t, "range", 876, func(a []json.RawMessage) (any, error) {
		var n []float64
		for _, raw := range a {
			f, ok := paritytest.NumberArg(raw)
			if !ok {
				t.Fatalf("range argument %s", raw)
			}
			n = append(n, f)
		}
		if len(n) == 1 {
			return Range(0, n[0])
		}
		return Range(n[0], n[1], n[2:]...)
	})
}

func TestSets(t *testing.T) {
	nan := math.NaN()
	t.Run("given NaN twice and both zeros, then one of each is kept", func(t *testing.T) {
		got := Unique([]float64{nan, 0, nan, math.Copysign(0, -1)})
		if len(got) != 2 || !math.IsNaN(got[0]) || got[1] != 0 {
			t.Fatalf("Unique = %v", got)
		}
		if got := Difference([]float64{nan, 1}, []float64{nan}); !slices.Equal(got, []float64{1}) {
			t.Fatalf("Difference = %v", got)
		}
		if got := Intersection([]float64{1, nan, nan}, []float64{nan}); len(got) != 1 || !math.IsNaN(got[0]) {
			t.Fatalf("Intersection = %v", got)
		}
	})
	t.Run("given typed values, then the key function sets identity", func(t *testing.T) {
		got := UniqueBy([]string{"a", "A", "b"}, strings.ToLower)
		if !slices.Equal(got, []string{"a", "b"}) {
			t.Fatalf("UniqueBy = %v", got)
		}
	})
}

func TestRangeAndDepth(t *testing.T) {
	t.Run("given decimal steps, then no rounding drift", func(t *testing.T) {
		got, err := Range(0, 0.4, 0.1)
		if err != nil || !slices.Equal(got, []float64{0, 0.1, 0.2, 0.3}) {
			t.Fatalf("Range = %v, %v", got, err)
		}
	})
	t.Run("given exactly the length limit, then accepted", func(t *testing.T) {
		got, err := Range(0, maxRangeLength)
		if err != nil || len(got) != maxRangeLength {
			t.Fatalf("len = %d, %v", len(got), err)
		}
		if _, err := Range(0, maxRangeLength+0.5); !errors.Is(err, errs.ErrOutOfRange) {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("given invalid numbers or a zero step, then rejected", func(t *testing.T) {
		for _, c := range []struct {
			start, end, step float64
			want             error
		}{{math.NaN(), 1, 1, errs.ErrInvalidNumber}, {0, math.Inf(1), 1, errs.ErrInvalidNumber}, {0, 1, math.NaN(), errs.ErrInvalidNumber}, {0, 1, 0, errs.ErrOutOfRange}, {0, 1 << 54, 1 << 50, errs.ErrOutOfRange}} {
			if _, err := Range(c.start, c.end, c.step); !errors.Is(err, c.want) {
				t.Errorf("Range(%v, %v, %v) error = %v", c.start, c.end, c.step, err)
			}
		}
	})
	t.Run("given a list that contains itself, then an error and not a stack overflow", func(t *testing.T) {
		loop := []any{nil}
		loop[0] = loop
		if _, err := FlattenDeep(loop); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Fatalf("error = %v", err)
		}
		if got, err := FlattenDeep(loop, 3); err != nil || len(got) != 1 {
			t.Fatalf("FlattenDeep = %d items, %v", len(got), err)
		}
	})
}
