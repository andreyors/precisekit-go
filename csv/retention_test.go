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
