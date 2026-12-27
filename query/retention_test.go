package query_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/heaptest"
	"github.com/andreyors/precisekit-go/query"
)

func TestParseStorage(t *testing.T) {
	const parts = 1 << 19
	for _, c := range []struct {
		name  string
		input func() string
		names int
		limit int64
	}{
		{"given only separators, when parsed, then the empty result is small",
			func() string { return strings.Repeat("&", parts) }, 0, 64 << 10},
		{"given one pair among empty parts, when parsed, then the result is small",
			func() string { return "a=1" + strings.Repeat("&", parts) }, 1, 64 << 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			held := heaptest.Held(func() any {
				values, err := query.Parse(c.input())
				if err != nil || len(values) != c.names {
					t.Fatalf("%d names, %v", len(values), err)
				}
				return values
			})
			if held > c.limit {
				t.Errorf("the result keeps %d bytes", held)
			}
		})
	}
}

func TestOneNameStorage(t *testing.T) {
	const size = 1 << 19
	t.Run("given one value list kept, when parsed, then the other values are not kept", func(t *testing.T) {
		held := heaptest.Held(func() any {
			values, err := query.Parse("id=%31&blob=" + strings.Repeat("%41", size))
			if err != nil || len(values["id"]) != 1 {
				t.Fatal(len(values), err)
			}
			return values["id"]
		})
		if held > 64<<10 {
			t.Errorf("the result keeps %d bytes", held)
		}
	})
}

func TestDecodedStorage(t *testing.T) {
	const size = 1 << 19
	t.Run("given a heavily escaped name, when parsed, then no spare storage is kept", func(t *testing.T) {
		held := heaptest.Held(func() any {
			values, err := query.Parse(strings.Repeat("%41", size))
			if err != nil || len(values[strings.Repeat("A", size)]) != 1 {
				t.Fatal(len(values), err)
			}
			return values
		})
		if held > 2*size {
			t.Errorf("the result keeps %d bytes", held)
		}
	})
}

func TestShortPartStorage(t *testing.T) {
	const size = 1 << 19
	// justLarge is one byte past the longest input that Parse lets its result keep.
	const justLarge = 16<<10 + 1
	blob := func(head string, length int) string {
		return head + "&blob=" + strings.Repeat("x", length-len(head)-len("&blob="))
	}
	value := func(name string) func(map[string][]string) any {
		return func(values map[string][]string) any { return values[name] }
	}
	keys := func(values map[string][]string) any { return slices.Collect(maps.Keys(values)) }
	for _, c := range []struct {
		name   string
		head   string
		length int
		keep   func(map[string][]string) any
		want   []string
		limit  int64
	}{
		{"given a short value kept, when parsed, then the input is not", "id=1", size, value("id"), []string{"1"}, 64 << 10},
		{"given a repeated name, when its values are kept, then the input is not", "id=1&id=2", size, value("id"), []string{"1", "2"}, 64 << 10},
		{"given multi-byte text kept, when parsed, then the input is not", "né=Zürich €", size, value("né"), []string{"Zürich €"}, 64 << 10},
		{"given an empty value kept, when parsed, then the input is not", "id=", size, value("id"), []string{""}, 64 << 10},
		{"given only the names kept, when parsed, then the input is not", "id=1", size, keys, []string{"blob", "id"}, 64 << 10},
		{"given repeated names kept, when parsed, then the input is not", "blob=1&blob=2", size, keys, []string{"blob"}, 64 << 10},
		{"given an input just past the bound, when a short value is kept, then the input is not", "id=1", justLarge, value("id"), []string{"1"}, 8 << 10},
		{"given an input just past the bound, when the names are kept, then the input is not", "id=1", justLarge, keys, []string{"blob", "id"}, 8 << 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			var kept any
			held := heaptest.Held(func() any {
				values, err := query.Parse(blob(c.head, c.length))
				if err != nil {
					t.Fatal(err)
				}
				kept = c.keep(values)
				return kept
			})
			got := kept.([]string)
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Fatalf("kept %q, want %q", got, c.want)
			}
			if held > c.limit {
				t.Errorf("the result keeps %d bytes", held)
			}
		})
	}
}
