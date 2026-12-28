package object

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// copyingMerge is DeepMerge as it first was: it copies an already merged map again at
// every level. It is the oracle for the results, the errors and what stays shared.
func copyingMerge(target, source map[string]any) (map[string]any, error) {
	open := map[uintptr]bool{}
	var merge func(target, source map[string]any) (map[string]any, error)
	merge = func(target, source map[string]any) (map[string]any, error) {
		out := make(map[string]any, max(len(target), len(source)))
		for _, from := range [...]map[string]any{target, source} {
			if len(from) == 0 {
				continue
			}
			id := reflect.ValueOf(from).Pointer()
			if open[id] {
				return nil, fmt.Errorf("%w: deepMerge inputs must not contain circular references", errs.ErrInvalidArgValue)
			}
			open[id] = true
			for k, value := range from {
				if unsafeKey(k) {
					continue
				}
				if child, ok := value.(map[string]any); ok {
					existing, _ := out[k].(map[string]any)
					merged, err := merge(existing, child)
					if err != nil {
						return nil, err
					}
					value = merged
				}
				out[k] = value
			}
			delete(open, id)
		}
		return out, nil
	}
	return merge(target, source)
}

// randomMaps makes nested maps that may appear in several places, in one input or both.
func randomMaps(r *rand.Rand) (target, source map[string]any) {
	var made []map[string]any
	list := []any{1}
	typed := map[string]int{"a": 1}
	var build func(depth int) map[string]any
	build = func(depth int) map[string]any {
		if len(made) > 0 && r.IntN(8) == 0 {
			return made[r.IntN(len(made))]
		}
		m := map[string]any{}
		for range r.IntN(5) {
			key := []string{"a", "b", "c", "d", "e", "__proto__", "constructor"}[r.IntN(7)]
			switch r.IntN(8) {
			case 0:
				m[key] = r.IntN(3)
			case 1:
				m[key] = list
			case 2:
				m[key] = typed
			case 3:
				m[key] = nil
			case 4:
				m[key] = map[string]any(nil)
			default:
				if depth < 4 {
					m[key] = build(depth + 1)
				}
			}
		}
		made = append(made, m)
		return m
	}
	target, source = build(0), build(0)
	// Now and then a map that holds itself, or one above it.
	if r.IntN(10) == 0 {
		made[r.IntN(len(made))]["a"] = made[r.IntN(len(made))]
	}
	return target, source
}

// shape describes v: equal descriptions mean equal values, the same maps of the inputs
// and the same maps standing in several places.
func shape(v any, inputs, seen map[uintptr]int) string {
	m, ok := v.(map[string]any)
	if !ok {
		if v != nil && (reflect.TypeOf(v).Kind() == reflect.Map || reflect.TypeOf(v).Kind() == reflect.Slice) {
			return fmt.Sprintf("%T %v input %d", v, v, inputs[reflect.ValueOf(v).Pointer()])
		}
		return fmt.Sprintf("%#v", v)
	}
	if m == nil {
		return "nil map"
	}
	id := reflect.ValueOf(m).Pointer()
	if n, ok := inputs[id]; ok {
		return fmt.Sprintf("input %d", n)
	}
	if n, ok := seen[id]; ok {
		return fmt.Sprintf("again %d", n)
	}
	seen[id] = len(seen)
	out := "{"
	for _, k := range []string{"a", "b", "c", "d", "e", "__proto__", "constructor"} {
		if child, ok := m[k]; ok {
			out += k + ":" + shape(child, inputs, seen) + ","
		}
	}
	return out + "}"
}

// identify numbers the maps, lists and typed maps of v.
func identify(v any, ids map[uintptr]int) {
	if v == nil || reflect.TypeOf(v).Kind() != reflect.Map && reflect.TypeOf(v).Kind() != reflect.Slice {
		return
	}
	id := reflect.ValueOf(v).Pointer()
	if _, ok := ids[id]; ok || id == 0 {
		return
	}
	ids[id] = len(ids)
	if m, ok := v.(map[string]any); ok {
		for _, k := range []string{"a", "b", "c", "d", "e", "__proto__", "constructor"} {
			identify(m[k], ids)
		}
	}
}

func compareMerge(t *testing.T, target, source map[string]any) {
	t.Helper()
	inputs := map[uintptr]int{}
	identify(target, inputs)
	identify(source, inputs)
	contents := func() string {
		out := ""
		seen := map[uintptr]bool{}
		var walk func(v any)
		walk = func(v any) {
			m, ok := v.(map[string]any)
			if !ok || seen[reflect.ValueOf(m).Pointer()] {
				return
			}
			id := reflect.ValueOf(m).Pointer()
			seen[id] = true
			keys := maps.Clone(m)
			for k, child := range keys {
				if _, isMap := child.(map[string]any); isMap {
					keys[k] = reflect.ValueOf(child).Pointer()
				}
			}
			out += fmt.Sprint(inputs[id], keys, ";")
			for _, k := range []string{"a", "b", "c", "d", "e", "__proto__", "constructor"} {
				walk(m[k])
			}
		}
		walk(target)
		walk(source)
		return out
	}
	before := contents()
	want, wantErr := copyingMerge(target, source)
	got, err := DeepMerge(target, source)
	if contents() != before {
		t.Fatalf("an input changed: %s then %s", before, contents())
	}
	if wantErr != nil || err != nil {
		if wantErr == nil || err == nil || err.Error() != wantErr.Error() || !errors.Is(err, errs.ErrInvalidArgValue) || got != nil {
			t.Fatalf("got %v, %v, want %v", got, err, wantErr)
		}
		return
	}
	if g, w := shape(got, inputs, map[uintptr]int{}), shape(want, inputs, map[uintptr]int{}); g != w {
		t.Fatalf("got %s, want %s", g, w)
	}
}

func TestDeepMergeAsCopying(t *testing.T) {
	list := []any{1}
	shared := map[string]any{"a": map[string]any{"b": list}}
	big := map[string]any{}
	for i := range 100 {
		big[fmt.Sprint(i)] = i
	}
	loop := map[string]any{}
	loop["a"] = loop
	for name, m := range map[string][2]map[string]any{
		"nil":                  {nil, nil},
		"the same map twice":   {shared, shared},
		"one map in two keys":  {{"a": shared, "b": shared}, {"a": shared}},
		"a larger source":      {{"a": map[string]any{"x": 1}}, {"a": big}},
		"a larger target":      {{"a": big}, {"a": map[string]any{"x": 1}}},
		"empty and nil maps":   {{"a": map[string]any{}, "b": map[string]any(nil)}, {"a": map[string]any(nil), "c": map[string]any{}}},
		"a scalar over a map":  {shared, {"a": 1}},
		"a map over a scalar":  {{"a": 1}, shared},
		"a cycle in target":    {loop, {"a": 1}},
		"a cycle in source":    {shared, loop},
		"a cycle at both ends": {loop, loop},
	} {
		t.Run(name, func(t *testing.T) { compareMerge(t, m[0], m[1]) })
	}
	t.Run("random", func(t *testing.T) {
		r := rand.New(rand.NewPCG(1, 2))
		for range 5_000 {
			target, source := randomMaps(r)
			compareMerge(t, target, source)
		}
	})
}
