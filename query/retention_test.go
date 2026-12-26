package query_test

import (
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
			// The value of "a=1" keeps the input, half a megabyte, as it always has.
			func() string { return "a=1" + strings.Repeat("&", parts) }, 1, parts + 64<<10},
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
