package object

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/data.jsonl"

func value(t *testing.T, raw json.RawMessage) any {
	v, err := paritytest.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func path(t *testing.T, raw json.RawMessage) []string {
	switch p := value(t, raw).(type) {
	case string:
		return ParsePath(p)
	case []any:
		out := []string{}
		for _, part := range p {
			if f, ok := part.(float64); ok {
				out = append(out, jsdata.Number(f))
			} else {
				out = append(out, part.(string))
			}
		}
		return out
	}
	t.Fatalf("path %s", raw)
	return nil
}

// namedOnList reports a write of a named property on a list, which a Go slice cannot hold.
func namedOnList(v any, path []string) bool {
	for _, key := range path {
		switch node := v.(type) {
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || strconv.Itoa(i) != key || i < 0 {
				return true
			}
			if i >= len(node) {
				return false
			}
			v = node[i]
		case map[string]any:
			v = node[key]
		default:
			return false
		}
	}
	return false
}

func run(t *testing.T, fn string, want int, call paritytest.Call) {
	t.Run(fn, func(t *testing.T) { paritytest.Run(t, recording, fn, want, call) })
}

// objects reads the first n arguments, which Go types as objects.
func objects(t *testing.T, args []json.RawMessage, n int) ([]map[string]any, bool) {
	out := make([]map[string]any, n)
	for i := range out {
		m, ok := value(t, args[i]).(map[string]any)
		if !ok {
			return nil, false
		}
		out[i] = m
	}
	return out, true
}

type options struct {
	Delimiter     string
	MaxDepth      *float64
	FlattenArrays bool
}

// read decodes an options argument; ok is false for a depth that is not an int.
func read(t *testing.T, args []json.RawMessage, at int) (delimiter string, maxDepth int, arrays, ok bool) {
	var o options
	if at < len(args) {
		if err := json.Unmarshal(args[at], &o); err != nil {
			t.Fatal(err)
		}
	}
	if o.MaxDepth != nil {
		if *o.MaxDepth != math.Trunc(*o.MaxDepth) {
			return "", 0, false, false
		}
		maxDepth = int(*o.MaxDepth)
	}
	return o.Delimiter, maxDepth, o.FlattenArrays, true
}

func TestParity(t *testing.T) {
	run(t, "getByPath", 910, func(a []json.RawMessage) (any, error, bool) {
		var fallback any
		if len(a) > 2 {
			fallback = value(t, a[2])
		}
		return Get(value(t, a[0]), path(t, a[1]), fallback), nil, true
	})
	run(t, "hasByPath", 900, func(a []json.RawMessage) (any, error, bool) {
		return Has(value(t, a[0]), path(t, a[1])), nil, true
	})
	run(t, "setByPath", 1187, func(a []json.RawMessage) (any, error, bool) {
		in, keys := value(t, a[0]), path(t, a[1])
		got, err := Set(in, keys, value(t, a[2]))
		return got, err, !namedOnList(in, keys) || errors.Is(err, errs.ErrUnsafeKey)
	})
	run(t, "deleteByPath", 1202, func(a []json.RawMessage) (any, error, bool) {
		got, err := Delete(value(t, a[0]), path(t, a[1]))
		return got, err, true
	})
	run(t, "deepMerge", 482, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 2)
		if !ok {
			return nil, nil, false
		}
		got, err := DeepMerge(m[0], m[1])
		return got, err, true
	})
	run(t, "deepEqual", 908, func(a []json.RawMessage) (any, error, bool) {
		return Equal(value(t, a[0]), value(t, a[1])), nil, true
	})
	run(t, "isEmpty", 12, func(a []json.RawMessage) (any, error, bool) {
		return IsEmpty(value(t, a[0])), nil, true
	})
	keys := func(raw json.RawMessage) []string {
		var k []string
		if err := json.Unmarshal(raw, &k); err != nil {
			t.Fatal(err)
		}
		return k
	}
	run(t, "pick", 300, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 1)
		return Pick(m[0], keys(a[1])...), nil, ok
	})
	run(t, "omit", 300, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 1)
		return Omit(m[0], keys(a[1])...), nil, ok
	})
	run(t, "mapValues", 300, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 1)
		return MapValues(m[0], func(v any, k string) []any { return []any{k, v} }), nil, ok
	})
	run(t, "flattenObject", 852, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 1)
		delimiter, depth, arrays, fits := read(t, a, 1)
		if !ok || !fits {
			return nil, nil, false
		}
		got, err := Flatten(m[0], FlattenOptions{Delimiter: delimiter, MaxDepth: depth, Arrays: arrays})
		return got, err, true
	})
	run(t, "unflattenObject", 843, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 1)
		delimiter, depth, _, fits := read(t, a, 1)
		if !ok || !fits {
			return nil, nil, false
		}
		got, err := Unflatten(m[0], UnflattenOptions{Delimiter: delimiter, MaxDepth: depth})
		return got, err, true
	})
	run(t, "diffObjects", 840, func(a []json.RawMessage) (any, error, bool) {
		m, ok := objects(t, a, 2)
		delimiter, depth, _, fits := read(t, a, 2)
		if !ok || !fits {
			return nil, nil, false
		}
		changes, err := Diff(m[0], m[1], DiffOptions{Delimiter: delimiter, MaxDepth: depth})
		got := []any{}
		for _, c := range changes {
			entry := map[string]any{"path": c.Path, "kind": string(c.Kind)}
			if c.Kind != Added {
				entry["before"] = c.Before
			}
			if c.Kind != Removed {
				entry["after"] = c.After
			}
			got = append(got, entry)
		}
		return got, err, true
	})
}

type object = map[string]any

func TestEqual(t *testing.T) {
	at := time.Unix(10, 0)
	cyclic := func() object {
		m := object{}
		m["self"] = m
		return m
	}
	for name, c := range map[string]struct {
		a, b any
		want bool
	}{
		"int and float":        {1, 1.0, true},
		"int and other int":    {int64(1) << 62, int64(1)<<62 + 1, false},
		"uint and int":         {uint(3), int32(3), true},
		"big ints":             {big.NewInt(5), big.NewInt(5), true},
		"big and number":       {big.NewInt(5), 5, false},
		"times":                {at, at.UTC(), true},
		"other times":          {at, at.Add(1), false},
		"regexps":              {regexp.MustCompile("a+"), regexp.MustCompile("a+"), true},
		"other regexps":        {regexp.MustCompile("a+"), regexp.MustCompile("b"), false},
		"typed slices":         {[]int{1}, []int{1}, true},
		"other types":          {[]int{1}, []any{1}, false},
		"cycles":               {cyclic(), cyclic(), true},
		"nil and empty object": {object(nil), object{}, true},
		"string and number":    {"1", 1, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Equal(c.a, c.b); got != c.want {
				t.Errorf("Equal = %v", got)
			}
		})
	}
}

func TestClone(t *testing.T) {
	t.Run("given a cyclic structure, then a detached copy with the same shape", func(t *testing.T) {
		list := []any{1, nil}
		in := object{"list": list, "n": nil}
		list[1] = in
		got := Clone(in)
		out, ok := got.(object)
		if !ok {
			t.Fatalf("Clone = %T", got)
		}
		copied := out["list"].([]any)
		if &copied[0] == &list[0] || reflect.ValueOf(copied[1]).Pointer() != reflect.ValueOf(out).Pointer() || copied[0] != 1 {
			t.Fatal("not a detached copy")
		}
		if Clone("x") != "x" {
			t.Fatal("scalar changed")
		}
	})
}

func TestPaths(t *testing.T) {
	t.Run("given a write, then untouched branches are shared and the input stays", func(t *testing.T) {
		shared := object{"k": 1}
		in := object{"a": object{"b": 1}, "s": shared}
		got, err := Set(in, ParsePath("a.c[1]"), 2)
		want := object{"a": object{"b": 1, "c": []any{nil, 2}}, "s": shared}
		if err != nil || !reflect.DeepEqual(got, want) || len(in["a"].(object)) != 1 {
			t.Fatalf("Set = %v, %v", got, err)
		}
	})
	t.Run("given an unsafe key, then rejected", func(t *testing.T) {
		for _, key := range []string{"__proto__", "constructor", "prototype"} {
			_, errSet := Set(object{}, []string{"a", key}, 1)
			_, errDelete := Delete(object{}, []string{key})
			if !errors.Is(errSet, errs.ErrUnsafeKey) || !errors.Is(errDelete, errs.ErrUnsafeKey) {
				t.Errorf("%s: %v, %v", key, errSet, errDelete)
			}
		}
	})
	t.Run("given a value that is not plain data on the way, then rejected", func(t *testing.T) {
		for _, in := range []any{1, nil, object{"a": time.Time{}}, object{"a": []string{}}} {
			if _, err := Set(in, []string{"a", "b"}, 1); !errors.Is(err, errs.ErrInvalidArgType) {
				t.Errorf("Set(%v) error = %v", in, err)
			}
		}
	})
	t.Run("given a huge index, then rejected before anything is allocated", func(t *testing.T) {
		if _, err := Set([]any{}, []string{"999999999"}, 1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Fatalf("error = %v", err)
		}
		got, err := Set([]any{}, []string{"65536"}, 1)
		if err != nil || len(got.([]any)) != 65537 {
			t.Fatalf("Set at the limit: %v", err)
		}
	})
	t.Run("given a list and a key that is no index, then rejected", func(t *testing.T) {
		for _, key := range []string{"x", "01", "-1", "length"} {
			if _, err := Set([]any{1}, []string{key}, 1); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("Set(%q) error = %v", key, err)
			}
		}
	})
}

func TestMergeFlattenDiff(t *testing.T) {
	loop := object{}
	loop["self"] = loop
	list := []any{nil}
	list[0] = list
	t.Run("given a cycle, then merge and flatten report it", func(t *testing.T) {
		if _, err := DeepMerge(loop, object{}); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("DeepMerge error = %v", err)
		}
		for _, in := range []object{loop, {"l": list}} {
			if _, err := Flatten(in, FlattenOptions{Arrays: true}); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("Flatten error = %v", err)
			}
		}
		changes, err := Diff(loop, object{"self": object{"self": loop}}, DiffOptions{})
		if err != nil || len(changes) != 0 {
			t.Errorf("Diff = %v, %v", changes, err)
		}
	})
	t.Run("given depth limits, then 1 and 100 work and 101 and -1 fail", func(t *testing.T) {
		for depth, ok := range map[int]bool{-1: false, 1: true, 100: true, 101: false} {
			_, e1 := Flatten(object{}, FlattenOptions{MaxDepth: depth})
			_, e2 := Unflatten(object{}, UnflattenOptions{MaxDepth: depth})
			_, e3 := Diff(object{}, object{}, DiffOptions{MaxDepth: depth})
			for _, err := range []error{e1, e2, e3} {
				if ok != (err == nil) || !ok && !errors.Is(err, errs.ErrOutOfRange) {
					t.Errorf("depth %d: %v", depth, err)
				}
			}
		}
	})
	t.Run("given a map inside the input, then unflatten leaves it as it was", func(t *testing.T) {
		inner, deeper := object{}, object{"x": 0}
		in := object{"a": inner, "a.b": 1, "c": object{"d": deeper}, "c.d.e": 2}
		got, err := Unflatten(in, UnflattenOptions{})
		want := object{"a": object{"b": 1}, "c": object{"d": object{"x": 0, "e": 2}}}
		if err != nil || !reflect.DeepEqual(got, want) || len(inner) != 0 || len(deeper) != 1 || len(in["c"].(object)) != 1 {
			t.Fatalf("Unflatten = %v, %v; input %v", got, err, in)
		}
	})
}

func TestLimitBoundaries(t *testing.T) {
	t.Run("given array index keys at the last index, then they are walked first", func(t *testing.T) {
		// Maps are walked in random order, so one sort may not compare every pair both ways.
		for range 100 {
			var order []string
			PickBy(map[string]int{"a": 1, "-": 2, "4294967295": 3, "4294967294": 4}, func(_ int, k string) bool {
				order = append(order, k)
				return true
			})
			if want := []string{"4294967294", "-", "4294967295", "a"}; !slices.Equal(order, want) {
				t.Fatalf("order = %q", order)
			}
		}
	})
	t.Run("given two views of one slice with different lengths, then each is cloned", func(t *testing.T) {
		list := []any{1, 2}
		got := Clone([]any{list, list[:1]}).([]any)
		if len(got[0].([]any)) != 2 || len(got[1].([]any)) != 1 {
			t.Errorf("Clone = %v", got)
		}
	})
	t.Run("given pointers, then only a big integer is copied", func(t *testing.T) {
		n := 1
		if got := Clone(&n); got != &n {
			t.Errorf("Clone = %v", got)
		}
		if got := Clone((*big.Int)(nil)); got != (*big.Int)(nil) {
			t.Errorf("Clone = %v", got)
		}
	})
	t.Run("given nil as the object, then it is rejected", func(t *testing.T) {
		if _, err := Set(nil, []string{"a"}, 1); !errors.Is(err, errs.ErrInvalidArgType) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given a struct as the object, then the error names the root", func(t *testing.T) {
		if _, err := Set(struct{}{}, []string{"a"}, 1); err == nil || !strings.Contains(err.Error(), `"(root)"`) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given an index the gap limit past the end, then written, and one past is rejected", func(t *testing.T) {
		list := make([]any, 10)
		got, err := Set(list, []string{strconv.Itoa(10 + maxIndexGap)}, 1)
		if err != nil || len(got.([]any)) != 11+1<<16 {
			t.Errorf("error = %v", err)
		}
		if _, err := Set(list, []string{strconv.Itoa(11 + 1<<16)}, 1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given no MaxDepth, then flattening stops after 32 levels", func(t *testing.T) {
		var v any = 1
		for range 40 {
			v = object{"a": v}
		}
		got, err := Flatten(v.(object), FlattenOptions{})
		if err != nil || len(got) != 1 {
			t.Fatalf("Flatten = %v, %v", got, err)
		}
		for key := range got {
			if n := strings.Count(key, ".") + 1; n != 33 {
				t.Errorf("%d keys in the path, want 33", n)
			}
		}
	})
	t.Run("given MaxDepth, then Diff reports paths that deep", func(t *testing.T) {
		nest := func(leaf int) object { return object{"a": object{"b": object{"c": object{"d": object{"e": leaf}}}}} }
		for depth, want := range map[int]string{1: "a.b", 2: "a.b.c", 3: "a.b.c.d", 4: "a.b.c.d.e"} {
			got, err := Diff(nest(1), nest(2), DiffOptions{MaxDepth: depth})
			if err != nil || len(got) != 1 || got[0].Path != want {
				t.Errorf("depth %d: %v, %v", depth, got, err)
			}
		}
	})
	t.Run("given one pair of maps reached twice, then both paths are reported", func(t *testing.T) {
		old, now := object{"x": 1}, object{"x": 2}
		got, err := Diff(object{"a": old, "b": old}, object{"a": now, "b": now}, DiffOptions{})
		want := []Change{{Path: "a.x", Kind: Changed, Before: 1, After: 2}, {Path: "b.x", Kind: Changed, Before: 1, After: 2}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Diff = %v, %v", got, err)
		}
	})
	t.Run("given a shared pair inside a cycle, then the change shows on every path", func(t *testing.T) {
		graph := func(x int) object {
			a, b := object{"x": x}, object{}
			a["b"], b["a"] = b, a
			return object{"p": a, "q": b}
		}
		got, err := Diff(graph(1), graph(2), DiffOptions{})
		var paths []string
		for _, c := range got {
			paths = append(paths, c.Path)
		}
		if want := []string{"p.x", "q.a.x"}; err != nil || !slices.Equal(paths, want) {
			t.Errorf("Diff paths = %v, %v; want %v", paths, err, want)
		}
	})
}

// doubled is a chain of maps that each hold the next one twice.
func doubled(levels int, leaf any) object {
	m := object{"x": leaf}
	for range levels {
		m = object{"a": m, "b": m}
	}
	return m
}

func TestDiffRepeatedPairs(t *testing.T) {
	t.Run("given an unchanged shared graph, then it is compared without repeating", func(t *testing.T) {
		if got, err := Diff(doubled(100, 1), doubled(100, 1), DiffOptions{MaxDepth: 100}); err != nil || len(got) != 0 {
			t.Errorf("Diff = %v, %v", got, err)
		}
	})
	t.Run("given more paths than the limit, then out of range", func(t *testing.T) {
		if _, err := Diff(doubled(100, 1), doubled(100, 2), DiffOptions{MaxDepth: 100}); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given a few levels, then every path is reported", func(t *testing.T) {
		if got, err := Diff(doubled(10, 1), doubled(10, 2), DiffOptions{}); err != nil || len(got) != 1<<10 {
			t.Errorf("Diff = %d changes, %v", len(got), err)
		}
	})
}

func TestSetGapBudget(t *testing.T) {
	t.Run("given gaps on several levels, then together they stay within the limit", func(t *testing.T) {
		half := strconv.Itoa(maxIndexGap / 2)
		if _, err := Set(map[string]any{}, []string{"a", half, half}, 1); err != nil {
			t.Errorf("at the limit: %v", err)
		}
		over := strconv.Itoa(maxIndexGap/2 + 1)
		if _, err := Set(map[string]any{}, []string{"a", half, over}, 1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("one past: %v", err)
		}
		if _, err := Set(map[string]any{}, []string{"a", half, half, "1"}, 1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("a gap of one past the limit: %v", err)
		}
		deep := ParsePath("a." + strings.Repeat("65536.", 100) + "0")
		if _, err := Set(map[string]any{}, deep, 1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("100 levels: %v", err)
		}
	})
}

// allocated is how many bytes fn allocates.
func allocated(fn func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	fn()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// numbered is a map of n keys, each holding value.
func numbered(n int, value any) object {
	m := object{}
	for i := range n {
		m[strconv.Itoa(i)] = value
	}
	return m
}

func TestDiffWork(t *testing.T) {
	check := func(t *testing.T, before, after object, changes int) {
		t.Helper()
		var got []Change
		var err error
		bytes := allocated(func() { got, err = Diff(before, after, DiffOptions{}) })
		if err != nil || len(got) != changes {
			t.Fatalf("Diff = %d changes, %v; want %d", len(got), err, changes)
		}
		if bytes > 50<<20 {
			t.Errorf("Diff allocated %d MB", bytes>>20)
		}
	}
	t.Run("given an equal list beside a change in a shared pair, then it is compared once", func(t *testing.T) {
		list := func() []any { return slices.Repeat([]any{1}, 1000) }
		p, q := object{"l": list(), "x": 1}, object{"l": list(), "x": 2}
		check(t, numbered(3000, p), numbered(3000, q), 3000)
	})
	t.Run("given many shared pairs over one large map, then it is compared once", func(t *testing.T) {
		big, same := numbered(1000, 1), numbered(1000, 1)
		before, after := object{}, object{}
		for i := range 1000 {
			p, q := object{"b": big}, object{"b": same}
			for _, k := range []string{"a" + strconv.Itoa(i), "c" + strconv.Itoa(i)} {
				before[k], after[k] = p, q
			}
		}
		check(t, before, after, 0)
	})
	t.Run("given shared maps that differ under unsafe keys only, then there is no change and no limit", func(t *testing.T) {
		old, now := numbered(70000, 1), numbered(70000, 1)
		old["__proto__"], now["__proto__"] = 1, 2
		check(t, object{"a": old, "b": old}, object{"a": now, "b": now}, 0)
	})
}

func TestUnflattenCopies(t *testing.T) {
	// into returns keys that hold one map of size entries and write into each of them.
	into := func(maps, size int) object {
		big, in := numbered(size, 1), object{}
		for i := range maps {
			key := "p" + strconv.Itoa(i)
			in[key], in[key+".x"] = big, 1
		}
		return in
	}
	if got, err := Unflatten(into(65, 1024), UnflattenOptions{}); err != nil || len(got) != 65 {
		t.Errorf("at the limit: %d, %v", len(got), err)
	}
	if _, err := Unflatten(into(66, 1024), UnflattenOptions{}); !errors.Is(err, errs.ErrOutOfRange) {
		t.Errorf("past the limit: %v", err)
	}
	// A map is copied once, however many keys write into the copy.
	in := object{"p": numbered(1024, 1)}
	for i := range 100 {
		in["p.a"+strconv.Itoa(i)] = 1
	}
	if got, err := Unflatten(in, UnflattenOptions{}); err != nil || len(got) != 1 {
		t.Errorf("one map, many keys: %d, %v", len(got), err)
	}
}

func TestDiffAtDepthLimit(t *testing.T) {
	equal := func() object { return object{"a": object{"b": object{"c": 1}}} }
	if got, err := Diff(equal(), equal(), DiffOptions{MaxDepth: 1}); err != nil || len(got) != 0 {
		t.Errorf("Diff = %v, %v; want no change", got, err)
	}
}

// bounded runs fn, which may refuse as out of range, within 100 MB of allocations.
func bounded(t *testing.T, fn func() (int, error)) {
	t.Helper()
	var n int
	var err error
	if bytes := allocated(func() { n, err = fn() }); bytes > 100<<20 {
		t.Errorf("allocated %d MB", bytes>>20)
	}
	if !errors.Is(err, errs.ErrOutOfRange) && (err != nil || n != 0) {
		t.Errorf("%d results, %v; want none or out of range", n, err)
	}
}

// halves is two equal graphs; before shares maps by the first half of the path to them,
// after by the last half, so almost every pair of maps is met only once.
func halves(levels int) (before, after object) {
	build := func(keep func(level int) bool) object {
		made := map[string]object{}
		var node func(path string) object
		node = func(path string) object {
			key := []byte(path)
			for i := range key {
				if !keep(i) {
					key[i] = '-'
				}
			}
			if m, ok := made[string(key)]; ok {
				return m
			}
			m := object{"x": 1}
			if len(path) < levels {
				m = object{"0": node(path + "0"), "1": node(path + "1")}
			}
			made[string(key)] = m
			return m
		}
		return node("")
	}
	return build(func(i int) bool { return i < levels/2 }), build(func(i int) bool { return i >= levels/2 })
}

func TestDiffTotalWork(t *testing.T) {
	diff := func(t *testing.T, before, after object, o DiffOptions) {
		t.Helper()
		bounded(t, func() (int, error) {
			got, err := Diff(before, after, o)
			return len(got), err
		})
	}
	list := func() []any { return slices.Repeat([]any{1.5}, 3000) }
	t.Run("given one list under many keys, then bounded", func(t *testing.T) {
		diff(t, numbered(3000, list()), numbered(3000, list()), DiffOptions{})
	})
	t.Run("given one list inside many maps, then bounded", func(t *testing.T) {
		wrapped := func() object {
			m, shared := object{}, list()
			for i := range 3000 {
				m[strconv.Itoa(i)] = object{"l": shared}
			}
			return m
		}
		diff(t, wrapped(), wrapped(), DiffOptions{})
	})
	t.Run("given one map inside many maps at the depth limit, then bounded", func(t *testing.T) {
		wrapped := func() object {
			m, shared := object{}, numbered(3000, 1.5)
			for i := range 3000 {
				m[strconv.Itoa(i)] = object{"b": object{"g": shared}}
			}
			return m
		}
		diff(t, wrapped(), wrapped(), DiffOptions{MaxDepth: 1})
	})
	t.Run("given as many pairs as the product of the maps, then bounded", func(t *testing.T) {
		before, after := halves(20)
		diff(t, before, after, DiffOptions{})
	})
	t.Run("given a long key above many changes, then out of range", func(t *testing.T) {
		key := strings.Repeat("x", 100_000)
		before, after := object{key: numbered(10000, 1)}, object{key: numbered(10000, 2)}
		diff(t, before, after, DiffOptions{})
	})
}

func TestFlattenPathText(t *testing.T) {
	m := object{strings.Repeat("x", 100_000): numbered(10000, 1)}
	bounded(t, func() (int, error) {
		got, err := Flatten(m, FlattenOptions{})
		return len(got), err
	})
	bounded(t, func() (int, error) {
		got, err := Flatten(doubled(20, 1), FlattenOptions{})
		return min(len(got), 1<<20), err
	})
}

func TestUnflattenFirstCopy(t *testing.T) {
	in := object{"big": numbered(100_000, 1), "big.x": 1}
	if got, err := Unflatten(in, UnflattenOptions{}); err != nil || len(got) != 1 {
		t.Errorf("Unflatten = %d, %v", len(got), err)
	}
}

func TestDiffWalkOrder(t *testing.T) {
	old, now := object{"x": object{"constructor": 1}}, object{"x": object{"constructor": 2}}
	before := object{"a": old, "b": object{"c": old}}
	after := object{"a": now, "b": object{"c": now}}
	got, err := Diff(before, after, DiffOptions{MaxDepth: 2})
	if err != nil || len(got) != 1 || got[0].Path != "b.c.x" {
		t.Errorf("Diff = %v, %v; want b.c.x as without a", got, err)
	}
}

// The lengths here use up the work limit to the last unit.
func TestWorkBoundaries(t *testing.T) {
	for _, n := range []int{8323512, 8323513} {
		key := strings.Repeat("k", n)
		_, err := Diff(object{key: 1}, object{key: 2}, DiffOptions{})
		if n == 8323512 && err != nil || n != 8323512 && !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Diff, a key of %d bytes: %v", n, err)
		}
	}
	for _, n := range []int{16777198, 16777199} {
		_, err := Flatten(object{strings.Repeat("k", n): 1}, FlattenOptions{})
		if n == 16777198 && err != nil || n != 16777198 && !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Flatten, a key of %d bytes: %v", n, err)
		}
	}
}

// The last comparison here uses up the work limit to the last unit.
func TestWorkLastComparison(t *testing.T) {
	m := func() object { return object{strings.Repeat("k", 8323476): object{"a": 1}} }
	if got, err := Diff(m(), m(), DiffOptions{}); err != nil || len(got) != 0 {
		t.Errorf("Diff = %d changes, %v", len(got), err)
	}
}

func TestEqualWork(t *testing.T) {
	long := strings.Repeat("s", 128)
	big2 := new(big.Int).Lsh(big.NewInt(1), 64)
	for name, c := range map[string]struct {
		value any
		units int
	}{
		"long text":   {long, 1 + 2},
		"list":        {[]any{1, 2}, 1 + diffCost + 2},
		"long key":    {object{long: 1}, 1 + diffCost + lookupCost + 2 + 1},
		"big integer": {big2, 1 + len(big2.Bits())},
	} {
		// A copy of the containers, so that they are compared.
		work := 1000
		if !equalWithin(c.value, Clone(c.value), &work) || 1000-work != c.units {
			t.Errorf("%s: %d units, want %d", name, 1000-work, c.units)
		}
	}
}

func TestEqualTypedContainers(t *testing.T) {
	for name, pair := range map[string][2]any{
		"slices":       {[]int{1}, []int{2}},
		"maps":         {map[string]int{"a": 1}, map[string]int{"a": 2}},
		"missing keys": {map[string]int{"a": 0}, map[string]int{"b": 0}},
	} {
		if Equal(pair[0], pair[1]) || !Equal(pair[0], Clone(pair[0])) {
			t.Errorf("%s compare wrongly", name)
		}
	}
}

func TestDiffPairMetInACycle(t *testing.T) {
	// a and b hold each other; b is first met below a, then again at the same depth.
	graph := func(x int) object {
		a, b := object{"x": x}, object{}
		a["b"], b["a"] = b, a
		return object{"a": a, "c": object{"b": b}}
	}
	got, err := Diff(graph(1), graph(2), DiffOptions{})
	if err != nil || len(got) != 2 || got[0].Path != "a.x" || got[1].Path != "c.b.a.x" {
		t.Errorf("Diff = %v, %v", got, err)
	}
}

func TestEqualNilPointers(t *testing.T) {
	equal := func(a, b any) (got bool, panicked any) {
		defer func() { panicked = recover() }()
		return Equal(a, b), nil
	}
	n, p := (*big.Int)(nil), (*regexp.Regexp)(nil)
	for _, c := range []struct {
		a, b any
		want bool
	}{
		{n, n, true}, {n, big.NewInt(0), false}, {big.NewInt(0), n, false},
		{p, p, true}, {p, regexp.MustCompile(""), false}, {regexp.MustCompile(""), p, false},
	} {
		if got, panicked := equal(c.a, c.b); panicked != nil || got != c.want {
			t.Errorf("Equal(%T, %T) = %v, panic %v; want %v", c.a, c.b, got, panicked, c.want)
		}
	}
}

func TestDiffOtherTypes(t *testing.T) {
	type record struct{ values []float64 }
	const size = 5000
	for name, shared := range map[string]func() any{
		"int64 in a list":     func() any { return slices.Repeat([]any{int64(1000)}, size) },
		"int32 slice":         func() any { return slices.Repeat([]int32{1000}, size) },
		"string slice":        func() any { return slices.Repeat([]string{"a"}, size) },
		"pointer to a struct": func() any { return &record{slices.Repeat([]float64{1}, size)} },
		"struct":              func() any { return record{slices.Repeat([]float64{1}, size)} },
	} {
		t.Run(name, func(t *testing.T) {
			var err error
			bytes := allocated(func() { _, err = Diff(numbered(size, shared()), numbered(size, shared()), DiffOptions{}) })
			if bytes > 100<<20 || !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("allocated %d MB, error %v; want out of range", bytes>>20, err)
			}
		})
	}
	t.Run("int beside float64", func(t *testing.T) {
		const n = 3000
		before, after := slices.Repeat([]any{1000}, n), slices.Repeat([]any{1000.0}, n)
		bounded(t, func() (int, error) {
			got, err := Diff(numbered(n, before), numbered(n, after), DiffOptions{})
			return len(got), err
		})
	})
}

// Types outside plain data compare as reflect.DeepEqual compares them.
func TestEqualOtherTypes(t *testing.T) {
	type node struct {
		Next *node
		V    any
		l    []int
	}
	cycle := func(v any) *node {
		n := &node{V: v}
		n.Next = n
		return n
	}
	f := func() {}
	shared := []float64{math.NaN()}
	values := []any{
		node{}, node{V: 1}, node{V: "1"}, node{l: []int{}}, node{l: []int{1}}, node{l: []int{2}}, node{l: []int{1, 2}},
		&node{}, &node{V: 1}, (*node)(nil), cycle(1), cycle(2), &node{Next: cycle(1), V: 1},
		[2]int{1, 2}, [2]int{1, 3}, [1]string{"a"}, [1]string{"b"},
		struct{ F func() }{}, struct{ F func() }{f},
		struct{ M map[string]int }{}, struct{ M map[string]int }{map[string]int{}},
		struct{ M map[string]int }{map[string]int{"a": 1}}, struct{ M map[string]int }{map[string]int{"a": 2}},
		struct{ M map[string]int }{map[string]int{"b": 1}}, struct{ M map[any]int }{map[any]int{"a": 1, 2: 3}},
		struct{ L []float64 }{shared}, struct{ L []float64 }{[]float64{math.NaN()}},
		struct{ B bool }{}, struct{ B bool }{true},
	}
	for i, a := range values {
		for j, b := range values {
			if got, want := Equal(a, b), reflect.DeepEqual(a, b); got != want {
				t.Errorf("Equal(%d, %d) = %v, want %v", i, j, got, want)
			}
		}
	}
}

func TestEqualNumberTypes(t *testing.T) {
	// Each row holds one number in several types; no two rows are equal.
	rows := [][]any{
		{0, uint(0), 0.0, math.Copysign(0, -1), float32(0)},
		{1, int8(1), uint64(1), 1.0},
		{-1, int64(-1), -1.0},
		{0.5, float32(0.5)},
		{-0.5},
		{int64(math.MinInt64), -float64(1 << 63)},
		{uint64(1 << 63), float64(1 << 63)},
		{int64(math.MaxInt64)},
		{uint64(math.MaxUint64)},
		{float64(1 << 64)},
		{-float64(1 << 64)},
		{math.Inf(1)},
		{math.Inf(-1)},
		{math.NaN(), float32(math.NaN())},
	}
	for i, row := range rows {
		for j, other := range rows {
			for _, a := range row {
				for _, b := range other {
					if got := Equal(a, b); got != (i == j) {
						t.Errorf("Equal(%T %v, %T %v) = %v", a, a, b, b, got)
					}
				}
			}
		}
	}
}

// Each value is compared with a copy of itself, which takes exactly these units of
// work: one unit less is not enough.
func TestEqualWorkUnits(t *testing.T) {
	long := strings.Repeat("a", 640)
	type text struct{ S string }
	type index struct{ M map[string]int }
	const word = int(unsafe.Sizeof(uintptr(0))) // copied values cost their size
	for name, c := range map[string]struct {
		make  func() any
		units int
	}{
		"numbers in a typed list":   {func() any { return []int{1, 2} }, 67},
		"text in a typed list":      {func() any { return []string{strings.Clone(long)} }, 92 + 2*word},
		"a pattern":                 {func() any { return regexp.MustCompile(long) }, 11},
		"a long key in a typed map": {func() any { return map[string]int{long: 1} }, 140 + 3*word},
		"a number key":              {func() any { return map[int]int{1: 1} }, 130 + 2*word},
		"a long key of any type":    {func() any { return map[any]int{long: 1} }, 140 + 3*word},
		"a pointer to text":         {func() any { return &text{strings.Clone(long)} }, 142},
		"a map in a struct":         {func() any { return index{map[string]int{long: 1}} }, 206 + 3*word},
		"text in an array key":      {func() any { return map[[2]string]int{{long, long}: 1} }, 152 + 5*word},
		"text in a struct key":      {func() any { return map[struct{ A, B string }]int{{long, long}: 1} }, 152 + 5*word},
	} {
		t.Run(name, func(t *testing.T) {
			a, b := c.make(), c.make()
			work := c.units
			if !equalWithin(a, b, &work) || work != 0 {
				t.Errorf("with %d units: %d left", c.units, work)
			}
			work = c.units - 1
			if equalWithin(a, b, &work); work >= 0 {
				t.Errorf("%d units do not run out", c.units-1)
			}
		})
	}
}

func TestNestingAndKeyText(t *testing.T) {
	type box struct{ V any }
	refused := func(t *testing.T, value func() any, keys int) {
		t.Helper()
		a, b := value(), value()
		_, err := Diff(numbered(keys, a), numbered(keys, b), DiffOptions{})
		if !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Diff: %v, want out of range", err)
		}
	}
	nested := func(levels int, wrap func(any) any) func() any {
		return func() any {
			var v any = 1
			for range levels {
				v = wrap(v)
			}
			return v
		}
	}
	long := strings.Repeat("a", 1<<20)
	t.Run("given lists nested too deep, then out of range", func(t *testing.T) {
		refused(t, nested(30_000, func(v any) any { return []any{v} }), 1)
	})
	t.Run("given maps nested too deep in a list, then out of range", func(t *testing.T) {
		refused(t, nested(30_000, func(v any) any { return []any{map[string]any{"a": v}} }), 1)
	})
	t.Run("given structs nested too deep, then out of range", func(t *testing.T) {
		refused(t, nested(30_000, func(v any) any { return box{v} }), 1)
	})
	t.Run("given long text in a struct key, then it is charged", func(t *testing.T) {
		refused(t, func() any { return map[box]int{{long}: 1} }, 2000)
	})
	t.Run("given long text in an array key, then it is charged", func(t *testing.T) {
		refused(t, func() any { return map[[2]string]int{{"", long}: 1} }, 2000)
	})
	t.Run("given a key nested too deep, then out of range", func(t *testing.T) {
		key := nested(30_000, func(v any) any { return box{v} })()
		refused(t, func() any { return map[any]int{key: 1} }, 1)
	})
}

// The deepest level here is exactly MaxNesting; one more is refused. Width is not depth.
func TestNestingLimit(t *testing.T) {
	type box struct{ V any }
	lists := func(levels int) any {
		var v any = 1
		for range levels {
			v = []any{v}
		}
		return v
	}
	boxes := func(levels int) box {
		var v any = 1
		for range levels - 1 {
			v = box{v}
		}
		return box{v}
	}
	wide := func() any {
		return struct{ L []int }{make([]int, 3*MaxNesting)}
	}
	for name, c := range map[string]struct {
		value func() any
		equal bool
	}{
		"lists at the limit":            {func() any { return lists(19_999) }, true},
		"lists past the limit":          {func() any { return lists(20_000) }, false},
		"structs at the limit":          {func() any { return boxes(9_999) }, true},
		"structs past the limit":        {func() any { return boxes(10_000) }, false},
		"a struct key at the limit":     {func() any { return map[box]int{boxes(10_000): 1} }, true},
		"a struct key past the limit":   {func() any { return map[box]int{boxes(10_001): 1} }, false},
		"an any key past the limit":     {func() any { return map[any]int{boxes(10_000): 1} }, false},
		"an array key at the limit":     {func() any { return map[[1]any]int{{boxes(9_999)}: 1} }, true},
		"an array key past the limit":   {func() any { return map[[1]any]int{{boxes(10_000)}: 1} }, false},
		"many values side by side":      {func() any { return make([]any, 3*MaxNesting) }, true},
		"many values inside one struct": {wide, true},
	} {
		t.Run(name, func(t *testing.T) {
			// Keys that hold boxes are equal by ==, so each side builds the same key.
			if got := Equal(c.value(), c.value()); got != c.equal {
				t.Errorf("Equal = %v, want %v", got, c.equal)
			}
		})
	}
}

func TestDeleteCrossings(t *testing.T) {
	type leaf struct{ a int }
	t.Run("given a root or a child that is no map or slice, then it is an argument type error", func(t *testing.T) {
		for _, c := range []struct {
			v    any
			path []string
		}{
			{leaf{1}, []string{"a"}},
			{[]string{"x"}, []string{"0"}},
			{object{"a": object{"b": leaf{1}}}, []string{"a", "b", "a"}},
			{[]any{leaf{1}}, []string{"0", "a"}},
		} {
			if got, err := Delete(c.v, c.path); !errors.Is(err, errs.ErrInvalidArgType) || got != nil {
				t.Errorf("Delete(%#v, %q) = %v, %v", c.v, c.path, got, err)
			}
		}
	})
	t.Run("given a path through a slice, then only the containers on it are copied", func(t *testing.T) {
		in := []any{object{"a": 1, "b": 2}, "keep"}
		got, err := Delete(in, []string{"0", "a"})
		if err != nil || !reflect.DeepEqual(got, []any{object{"b": 2}, "keep"}) {
			t.Errorf("Delete = %v, %v", got, err)
		}
		if !reflect.DeepEqual(in, []any{object{"a": 1, "b": 2}, "keep"}) {
			t.Errorf("Delete changed its input to %v", in)
		}
	})
}

func TestParsePathOfNoKeys(t *testing.T) {
	for _, path := range []string{"", ".", "[]", "..[.]"} {
		if got := ParsePath(path); got == nil || len(got) != 0 {
			t.Errorf("ParsePath(%q) = %#v, want an empty slice", path, got)
		}
	}
}

func TestCloneNilEmptyAndTyped(t *testing.T) {
	t.Run("given nil and empty containers, then each keeps its kind and nilness", func(t *testing.T) {
		for _, in := range []any{object(nil), []any(nil), []any{}, []string(nil), map[string]int(nil), []error{nil}} {
			if got := Clone(in); !reflect.DeepEqual(got, in) {
				t.Errorf("Clone(%#v) = %#v", in, got)
			}
		}
	})
	t.Run("given a slice held twice, then its copy is held twice", func(t *testing.T) {
		shared := []any{1}
		got := Clone([]any{shared, shared}).([]any)
		first, second := got[0].([]any), got[1].([]any)
		if &first[0] != &second[0] || &first[0] == &shared[0] {
			t.Errorf("Clone = %v", got)
		}
		typed := []int{1}
		copies := Clone([][]int{typed, typed}).([][]int)
		if &copies[0][0] != &copies[1][0] || &copies[0][0] == &typed[0] {
			t.Errorf("Clone = %v", copies)
		}
	})
	t.Run("given decoded containers and interfaces inside typed ones, then they are copied", func(t *testing.T) {
		inner := object{"a": 1}
		maps := Clone([]object{inner}).([]object)
		values := Clone([]fmt.Stringer{nil, big.NewInt(3)}).([]fmt.Stringer)
		lists := Clone(map[string][]any{"l": {inner}}).(map[string][]any)
		inner["a"] = 2
		if maps[0]["a"] != 1 || lists["l"][0].(object)["a"] != 1 {
			t.Errorf("Clone shares a map: %v, %v", maps, lists)
		}
		if values[0] != nil || values[1].String() != "3" {
			t.Errorf("Clone = %v", values)
		}
	})
}

// A named slice type is compared element by element through reflection: the unnamed
// types with direct loops must give the same answer and take the same work.
func TestEqualPlainSlicesMatchReflection(t *testing.T) {
	type (
		byteList []byte
		intList  []int
		textList []string
	)
	long := strings.Repeat("a", 640)
	other := long[:639] + "b"
	// nested puts v below that many lists.
	nested := func(levels int, v any) any {
		for range levels {
			v = []any{v}
		}
		return v
	}
	same := []byte("shared")
	pairs := []struct {
		name         string
		plain, named [2]any
	}{}
	add := func(name string, a, b, namedA, namedB any) {
		pairs = append(pairs, struct {
			name         string
			plain, named [2]any
		}{name, [2]any{a, b}, [2]any{namedA, namedB}})
	}
	for _, c := range [][2][]byte{
		{nil, nil}, {nil, {}}, {{}, {}}, {{1}, {1, 2}}, {{1, 2, 3}, {1, 2, 3}},
		{{9, 2, 3}, {1, 2, 3}}, {{1, 2, 9}, {1, 2, 3}}, {same, same}, {same[:3], same},
	} {
		add(fmt.Sprintf("bytes %v %v", c[0], c[1]), c[0], c[1], byteList(c[0]), byteList(c[1]))
	}
	for _, c := range [][2][]int{
		{nil, {}}, {{1}, {1, 2}}, {{1, -2, 3}, {1, -2, 3}}, {{9, 2, 3}, {1, 2, 3}}, {{1, 2, 9}, {1, 2, 3}},
	} {
		add(fmt.Sprintf("ints %v %v", c[0], c[1]), c[0], c[1], intList(c[0]), intList(c[1]))
	}
	for i, c := range [][2][]string{
		{nil, {}}, {{"a"}, {"a", "b"}}, {{"a", "b"}, {"a", "b"}}, {{"x", "b"}, {"a", "b"}},
		{{long, long}, {strings.Clone(long), strings.Clone(long)}}, {{long, "a"}, {other, "a"}}, {{"a", long}, {"a", other}},
	} {
		add(fmt.Sprintf("strings %d", i), c[0], c[1], textList(c[0]), textList(c[1]))
	}
	// A pair met twice is compared once.
	twice := []string{"a", "b"}
	add("met twice", []any{twice, twice}, []any{slices.Clone(twice), slices.Clone(twice)},
		[]any{textList(twice), textList(twice)}, []any{textList{"a", "b"}, textList{"a", "b"}})
	// The two lists here are never equal to each other: plain and named differ in type.
	if Equal([]byte{1}, byteList{1}) || Equal([]int{1}, intList{1}) || Equal([]string{"a"}, textList{"a"}) {
		t.Error("a named slice equals an unnamed one")
	}

	compare := func(t *testing.T, plain, named [2]any, budget int) {
		t.Helper()
		got, gotLeft := false, budget
		got = equalWithin(plain[0], plain[1], &gotLeft)
		want, wantLeft := false, budget
		want = equalWithin(named[0], named[1], &wantLeft)
		if got != want || gotLeft != wantLeft {
			t.Fatalf("budget %d: %v with %d left, want %v with %d left", budget, got, gotLeft, want, wantLeft)
		}
	}
	for _, c := range pairs {
		t.Run(c.name, func(t *testing.T) {
			for budget := -1; budget <= 400; budget++ {
				compare(t, c.plain, c.named, budget)
			}
			compare(t, c.plain, c.named, math.MaxInt)
		})
	}
	// The elements of a []string are one level deeper than the list; numbers are not.
	a, b := []string{"a", "b"}, []string{"a", "c"}
	for _, c := range [][2][2]any{
		{{a, slices.Clone(a)}, {textList(a), textList(slices.Clone(a))}},
		{{a, b}, {textList(a), textList(b)}},
		{{[]string{}, []string{}}, {textList{}, textList{}}},
		{{[]int{1}, []int{1}}, {intList{1}, intList{1}}},
		{{[]byte{1}, []byte{1}}, {byteList{1}, byteList{1}}},
	} {
		for _, levels := range []int{MaxNesting - 2, MaxNesting - 1, MaxNesting} {
			plain := [2]any{nested(levels, c[0][0]), nested(levels, c[0][1])}
			named := [2]any{nested(levels, c[1][0]), nested(levels, c[1][1])}
			compare(t, plain, named, math.MaxInt)
		}
	}
}

func BenchmarkEqualPlainSlices(b *testing.B) {
	for _, n := range []int{1, 100, 10_000, 1_000_000} {
		text := make([]string, n)
		for i := range text {
			text[i] = strconv.Itoa(i)
		}
		for _, c := range []struct {
			name string
			a, b any
		}{
			{"bytes", make([]byte, n), make([]byte, n)},
			{"ints", make([]int, n), make([]int, n)},
			{"strings", text, slices.Clone(text)},
		} {
			b.Run(fmt.Sprintf("%s/%d", c.name, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					Equal(c.a, c.b)
				}
			})
		}
	}
}
