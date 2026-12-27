package collection

import (
	"encoding/json"
	"errors"
	"maps"
	"math"
	"reflect"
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
		// The recorded predicate also takes the first item by its index; it is called once
		// per item, in order.
		i := -1
		pass, fail := Partition(list(t, a[0]), func(x any) bool { i++; return positive(x) || i == 0 })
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
	t.Run("flattenDeep", func(t *testing.T) {
		paritytest.Run(t, recording, "flattenDeep", 201, func(a []json.RawMessage) (any, error, bool) {
			v, err := paritytest.Decode(a[0])
			if err != nil {
				t.Fatal(err)
			}
			items, ok := v.([]any)
			if !ok {
				return nil, nil, false // Go types the argument
			}
			var depth []int
			if len(a) > 1 {
				d, _ := paritytest.IntArg(a[1])
				depth = []int{d}
			}
			got, err := FlattenDeep(items, depth...)
			return got, err, true
		})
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

func TestBoundaries(t *testing.T) {
	const safe = 1<<53 - 1
	t.Run("given float32 NaN twice, then one is kept", func(t *testing.T) {
		nan := float32(math.NaN())
		if got := Unique([]float32{nan, nan}); len(got) != 1 {
			t.Errorf("Unique = %v", got)
		}
	})
	t.Run("given a list holding its own prefix or a shorter view twice, then it is no cycle", func(t *testing.T) {
		list := []any{"x", nil, nil}
		list[1], list[2] = list[:1], list[:1]
		got, err := FlattenDeep([]any{list})
		if err != nil || !slices.Equal(got, []any{"x", "x", "x"}) {
			t.Errorf("FlattenDeep = %v, %v", got, err)
		}
	})
	t.Run("given bounds at 2^53 - 1, then accepted, and one past is rejected", func(t *testing.T) {
		if _, err := Range(safe, safe); err != nil {
			t.Error(err)
		}
		if _, err := Range(1<<53, 1<<53); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given an infinity below zero, then it is no number", func(t *testing.T) {
		if _, err := Range(math.Inf(-1), 0); !errors.Is(err, errs.ErrInvalidNumber) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given a fraction around half a unit of the 40th digit, then counted as upstream does", func(t *testing.T) {
		for start, want := range map[float64]int{-2e-40: 1, -3e-40: 1, -5e-40: 2} {
			if got, err := Range(start, 1, 1); err != nil || len(got) != want {
				t.Errorf("Range(%g, 1, 1) = %v, %v; want %d items", start, got, err, want)
			}
		}
		if got, err := Range(0, 1e-300, 1); err != nil || len(got) != 1 {
			t.Errorf("Range(0, 1e-300, 1) = %v, %v", got, err)
		}
	})
	t.Run("given integers whose steps pass 2^53, then added in floating point as upstream does", func(t *testing.T) {
		got, err := Range(-safe, safe, 3002399751580331)
		if err != nil || len(got) != 6 || got[3] != 1 {
			t.Errorf("Range = %v, %v", got, err)
		}
	})
	t.Run("given a start of -0 and a fraction, then the sign follows the step", func(t *testing.T) {
		for _, c := range []struct {
			end      float64
			negative bool
		}{{0.5, false}, {-0.5, true}} {
			got, err := Range(math.Copysign(0, -1), c.end)
			if err != nil || len(got) != 1 || math.Signbit(got[0]) != c.negative {
				t.Errorf("Range(-0, %g) = %v, %v", c.end, got, err)
			}
		}
	})
}

func TestDepth(t *testing.T) {
	t.Run("given a shorter view of a list inside it, then it is not a cycle", func(t *testing.T) {
		list := []any{1, nil, nil}
		list[1], list[2] = list[:1], list[:1]
		got, err := FlattenDeep([]any{list})
		if want := []any{1, 1, 1}; err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FlattenDeep = %v, %v", got, err)
		}
	})
	t.Run("given a list that holds itself after a shorter view, then rejected", func(t *testing.T) {
		list := []any{1, nil, nil}
		list[1], list[2] = list[:1], list
		if _, err := FlattenDeep([]any{list}); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given depth 2, then exactly two levels are spliced", func(t *testing.T) {
		got, err := FlattenDeep([]any{[]any{[]any{[]any{1}}}}, 2)
		if want := []any{[]any{1}}; err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FlattenDeep = %v, %v", got, err)
		}
	})
}

// noPanic reports a panic as a failed assertion.
func noPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("the call did not return: %v", r)
		}
	}()
	f()
}

func TestReferences(t *testing.T) {
	list, object := []any{1}, map[string]any{}
	t.Run("given maps and lists as values, then they compare by reference", func(t *testing.T) {
		noPanic(t, func() {
			got := Unique([]any{list, object, list, []any{1}, object, map[string]any{}, list[:0]})
			if len(got) != 5 {
				t.Errorf("Unique = %v", got)
			}
			if got := Difference([]any{1, list, object}, []any{list, map[string]any{}}); !reflect.DeepEqual(got, []any{1, object}) {
				t.Errorf("Difference = %v", got)
			}
			if got := Intersection([]any{list, list, []any{1}}, []any{list}); len(got) != 1 {
				t.Errorf("Intersection = %v", got)
			}
			if got := Union([]any{object}, []any{object, list}); len(got) != 2 {
				t.Errorf("Union = %v", got)
			}
		})
	})
	t.Run("given two views of one array with different lengths, then they differ", func(t *testing.T) {
		noPanic(t, func() {
			two := []any{1, 2}
			if got := Unique([]any{two, two[:1], two}); len(got) != 2 {
				t.Errorf("Unique = %v", got)
			}
		})
	})
	t.Run("given separate empty lists, then each is its own value", func(t *testing.T) {
		noPanic(t, func() {
			if got := Unique([]any{[]any{}, []any{}}); len(got) != 2 {
				t.Errorf("Unique = %v", got)
			}
		})
	})
	t.Run("given values without a reference that cannot be compared, then never equal", func(t *testing.T) {
		noPanic(t, func() {
			held := struct{ s []int }{[]int{1}}
			if got := Unique([]any{held, held}); len(got) != 2 {
				t.Errorf("Unique = %v", got)
			}
		})
	})
	t.Run("given a key function returning lists, then each new list is a new key", func(t *testing.T) {
		noPanic(t, func() {
			if got := UniqueBy([]int{1, 1, 1}, func(n int) any { return []int{n} }); len(got) != 3 {
				t.Errorf("UniqueBy = %v", got)
			}
		})
	})
}

type celsius float64

func TestNumberKeys(t *testing.T) {
	nan, negative := math.NaN(), math.Copysign(0, -1)
	self := func(f float64) float64 { return f }
	only := func(t *testing.T, keys []float64) {
		t.Helper()
		if len(keys) != 2 {
			t.Fatalf("keys = %v", keys)
		}
		for _, k := range keys {
			if math.Signbit(k) && k == 0 {
				t.Errorf("-0 is a key of %v", keys)
			}
		}
	}
	in := []float64{nan, negative, nan}
	t.Run("given NaN twice and -0, then CountBy counts one NaN key and 0", func(t *testing.T) {
		got := CountBy(in, self)
		only(t, slices.Collect(maps.Keys(got)))
		for k, n := range got {
			if math.IsNaN(k) && n != 2 || k == 0 && n != 1 {
				t.Errorf("CountBy = %v", got)
			}
		}
	})
	t.Run("given NaN twice and -0, then KeyBy keeps one NaN key with its last item", func(t *testing.T) {
		got := KeyBy([]int{1, 2, 3}, func(i int) float64 { return in[i-1] })
		only(t, slices.Collect(maps.Keys(got)))
		for k, item := range got {
			if math.IsNaN(k) && item != 3 || k == 0 && item != 2 {
				t.Errorf("KeyBy = %v", got)
			}
		}
	})
	t.Run("given NaN twice and -0, then GroupBy keeps one NaN group", func(t *testing.T) {
		got := GroupBy([]int{1, 2, 3}, func(i int) float64 { return in[i-1] })
		only(t, slices.Collect(maps.Keys(got)))
		for k, group := range got {
			if math.IsNaN(k) && !slices.Equal(group, []int{1, 3}) {
				t.Errorf("GroupBy = %v", got)
			}
		}
	})
	t.Run("given named and 32-bit float types, then NaN and -0 follow the same rule", func(t *testing.T) {
		if got := Unique([]celsius{celsius(nan), celsius(nan)}); len(got) != 1 {
			t.Errorf("Unique = %v", got)
		}
		if got := Unique([]float32{float32(negative)}); math.Signbit(float64(got[0])) {
			t.Errorf("Unique = %v", got)
		}
		if got := Unique([]any{celsius(negative)}); math.Signbit(float64(got[0].(celsius))) {
			t.Errorf("Unique = %v", got)
		}
	})
}

func TestLookupsDoNotStore(t *testing.T) {
	t.Run("given a repeated item absent from the other list, then lookups do not remember it", func(t *testing.T) {
		if got := Difference([]float64{2, 2}, []float64{1}); !slices.Equal(got, []float64{2, 2}) {
			t.Errorf("Difference = %v", got)
		}
		if got := Intersection([]float64{2, 2}, []float64{1}); len(got) != 0 {
			t.Errorf("Intersection = %v", got)
		}
	})
	t.Run("given a repeated reference absent from the other list, then lookups do not remember it", func(t *testing.T) {
		list := []any{1}
		items := []any{list, list}
		if got := Difference(items, []any{[]any{2}}); len(got) != 2 {
			t.Errorf("Difference = %v", got)
		}
		if got := Intersection(items, []any{[]any{2}}); len(got) != 0 {
			t.Errorf("Intersection = %v", got)
		}
	})
	t.Run("given a single NaN key, then it is counted", func(t *testing.T) {
		if got := CountBy([]float64{math.NaN()}, func(v float64) float64 { return v }); len(got) != 1 {
			t.Errorf("CountBy = %v", got)
		}
	})
}

func TestPartition(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	for name, tc := range map[string]struct{ items, pass, fail []int }{
		"given a nil slice, when split, then both parts are empty, not nil":   {nil, []int{}, []int{}},
		"given no items, when split, then both parts are empty, not nil":      {[]int{}, []int{}, []int{}},
		"given only matches, when split, then nothing fails":                  {[]int{2, 4}, []int{2, 4}, []int{}},
		"given no match, when split, then nothing passes":                     {[]int{1, 3}, []int{}, []int{1, 3}},
		"given both kinds and repeats, when split, then each keeps its order": {[]int{3, 2, 1, 2}, []int{2, 2}, []int{3, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			pass, fail := Partition(tc.items, even)
			if pass == nil || fail == nil || !slices.Equal(pass, tc.pass) || !slices.Equal(fail, tc.fail) {
				t.Errorf("Partition(%v) = %#v, %#v, want %v, %v", tc.items, pass, fail, tc.pass, tc.fail)
			}
		})
	}
}

func TestNaNKeysOfAnyType(t *testing.T) {
	// NaN of every float type is one entry; the other keys of the same map stay themselves.
	keys := []any{float32(math.NaN()), "a", celsius(math.NaN()), 1, celsius(2)}
	for _, nan := range []any{float32(math.NaN()), celsius(math.NaN())} {
		keys[0], keys[2] = nan, nan
		got := CountBy(keys, func(v any) any { return v })
		if len(got) != 4 || got["a"] != 1 || got[1] != 1 || got[celsius(2)] != 1 {
			t.Errorf("CountBy(%T NaN) = %v", nan, got)
		}
		for k, n := range got {
			if k != k && n != 2 {
				t.Errorf("CountBy(%T NaN) counted %d NaN keys, want 2", nan, n)
			}
		}
	}
}

func TestRangeBeyondScaledIntegers(t *testing.T) {
	t.Run("given a remainder below the 40th digit, then it adds no item", func(t *testing.T) {
		got, err := Range(-1e-300, 2, 1)
		if err != nil || !slices.Equal(got, []float64{-1e-300, 1}) {
			t.Errorf("Range = %v, %v", got, err)
		}
	})
	t.Run("given more items than a range holds, then it is out of range", func(t *testing.T) {
		if got, err := Range(0, 1, 1e-300); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Range = %d items, %v", len(got), err)
		}
	})
	t.Run("given -0 and a negative step, then the first item stays -0", func(t *testing.T) {
		got, err := Range(math.Copysign(0, -1), -3e-23, -1e-23)
		if err != nil || !slices.Equal(got, []float64{0, -1e-23, -2e-23}) || !math.Signbit(got[0]) {
			t.Errorf("Range = %v, %v", got, err)
		}
	})
}
