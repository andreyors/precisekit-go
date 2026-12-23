package object

import (
	"errors"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// build makes nested maps from bytes.
func build(data *[]byte, depth int) map[string]any {
	next := func() int {
		if len(*data) == 0 {
			return 0
		}
		b := (*data)[0]
		*data = (*data)[1:]
		return int(b)
	}
	out := map[string]any{}
	for range next() % 4 {
		key := []string{"a", "b", "c", "0", "length", "é"}[next()%6]
		switch next() % 5 {
		case 0:
			out[key] = next()
		case 1:
			out[key] = "x"
		case 2:
			out[key] = []any{next(), nil}
		case 3:
			out[key] = nil
		default:
			if depth < 4 {
				out[key] = build(data, depth+1)
			}
		}
	}
	return out
}

func FuzzFlatten(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{2, 0, 4, 1, 1, 0, 7, 2, 2, 5})
	reached := fuzztest.RequireKinds(f, "empty", "nested")
	f.Fuzz(func(t *testing.T, data []byte) {
		m := build(&data, 0)
		flat, err := Flatten(m, FlattenOptions{})
		if err != nil {
			t.Fatal(err)
		}
		back, err := Unflatten(flat, UnflattenOptions{})
		if err != nil || !Equal(back, m) {
			t.Fatalf("%v flattened to %v and back to %v, %v", m, flat, back, err)
		}
		if len(flat) == 0 {
			reached("empty")
		}
		for key, value := range flat {
			if strings.Contains(key, ".") {
				reached("nested")
			}
			if got := Get(m, ParsePath(key), "none"); !Equal(got, value) && value != nil {
				t.Fatalf("Get(%q) = %v, want %v", key, got, value)
			}
		}
	})
}

func FuzzPath(f *testing.F) {
	f.Add([]byte{1, 0, 4}, "a.b.c")
	f.Add([]byte{}, "__proto__.x")
	f.Add([]byte{1, 0, 1}, "a.b")
	f.Add([]byte{}, "")
	reached := fuzztest.RequireKinds(f, "set", "unsafe", "refused")
	f.Fuzz(func(t *testing.T, data []byte, text string) {
		m := build(&data, 0)
		before, path := Clone(m), ParsePath(text)
		out, err := Set(m, path, "new")
		if !Equal(m, before) {
			t.Fatalf("Set(%q) changed its input", path)
		}
		if err != nil {
			if errors.Is(err, errs.ErrUnsafeKey) {
				reached("unsafe")
			} else {
				reached("refused")
			}
			return
		}
		reached("set")
		if !Has(out, path) || Get(out, path, nil) != "new" {
			t.Fatalf("Set(%q) gave %v", path, out)
		}
		removed, err := Delete(out, path)
		if err != nil {
			t.Fatal(err)
		}
		if changes, err := Diff(m, m, DiffOptions{}); err != nil || len(changes) != 0 {
			t.Fatalf("a map differs from itself: %v, %v", changes, err)
		}
		if _, isMap := Get(out, path[:len(path)-1], nil).(map[string]any); isMap && Has(removed, path) {
			t.Fatalf("Delete(%q) left %v", path, removed)
		}
	})
}

func FuzzMerge(f *testing.F) {
	f.Add([]byte{2, 0, 4, 1, 1, 0, 7}, []byte{1, 0, 0, 9})
	f.Add([]byte{}, []byte{})
	reached := fuzztest.RequireKinds(f, "empty", "merged")
	f.Fuzz(func(t *testing.T, x, y []byte) {
		a, b := build(&x, 0), build(&y, 0)
		merged, err := DeepMerge(a, b)
		if err != nil {
			t.Fatal(err)
		}
		again, err := DeepMerge(merged, b)
		if err != nil || !Equal(again, merged) {
			t.Fatalf("merging %v twice: %v then %v", b, merged, again)
		}
		if len(merged) == 0 {
			reached("empty")
		} else {
			reached("merged")
		}
		for key, value := range b {
			if _, isMap := value.(map[string]any); !isMap && !Equal(merged[key], value) {
				t.Fatalf("the source lost at %q: %v", key, merged)
			}
		}
	})
}
