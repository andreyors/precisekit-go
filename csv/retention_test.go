package csv_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/csv"
	"github.com/andreyors/precisekit-go/internal/heaptest"
)

func TestQuotedCellStorage(t *testing.T) {
	const size = 1 << 19
	t.Run("given a short quoted cell beside a long one, when only the short one is kept, then the input is not", func(t *testing.T) {
		held := heaptest.Held(func() any {
			rows, err := csv.Parse(`"id","`+strings.Repeat("c", size)+`"`, csv.ParseOptions{})
			if err != nil || rows[0][0] != "id" {
				t.Fatal(err)
			}
			return rows[0][0]
		})
		if held > 64<<10 {
			t.Errorf("the cell keeps %d bytes", held)
		}
	})
}

func TestRowSlotStorage(t *testing.T) {
	// parseAfter parses a row of wide empty cells and then second.
	parseAfter := func(t *testing.T, wide int, second string) []string {
		t.Helper()
		rows, err := csv.Parse(strings.Repeat(",", wide-1)+"\n"+second, csv.ParseOptions{})
		if err != nil || len(rows) != 2 || len(rows[0]) != wide {
			t.Fatal(len(rows), err)
		}
		return rows[1]
	}

	for name, cell := range map[string]string{"a one-byte": "x", "a multi-byte": "ไทย€", "an empty": ""} {
		t.Run("given a very wide row before "+name+" cell, when only the second row is kept, then its slots are its own", func(t *testing.T) {
			var row []string
			held := heaptest.Held(func() any {
				// A quoted cell is a copy, so that only the slots of the row could keep much.
				row = parseAfter(t, 1<<19, `"`+cell+`"`)
				return row
			})
			if len(row) != 1 || row[0] != cell {
				t.Fatalf("row = %q", row)
			}
			if held > 64<<10 {
				t.Errorf("the row keeps %d bytes", held)
			}
		})
	}

	for _, c := range []struct {
		name            string
		wide, cells     int
		wantPreallocate bool
	}{
		{"64 spare slots", 65, 1, true},
		{"65 spare slots", 66, 1, false},
		{"half of the slots used", 200, 100, true},
		{"less than half of the slots used", 200, 99, false},
	} {
		t.Run("given a row with "+c.name+", when it is parsed, then only far too many spare slots are dropped", func(t *testing.T) {
			row := parseAfter(t, c.wide, strings.Repeat("y,", c.cells-1)+"y")
			want := c.cells
			if c.wantPreallocate {
				want = c.wide
			}
			if len(row) != c.cells || cap(row) != want {
				t.Errorf("len %d cap %d, want %d and %d", len(row), cap(row), c.cells, want)
			}
		})
	}
}
