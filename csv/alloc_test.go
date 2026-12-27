package csv_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/csv"
	"github.com/andreyors/precisekit-go/internal/alloctest"
)

func TestAllocsCSV(t *testing.T) {
	row := []any{1001, "Somchai Jaidee", 1500.25, "THB", "=HYPERLINK(1)", `a "quoted", cell`, nil, true}
	alloctest.Check(t,
		alloctest.Case{Name: "Parse/plain", Allocs: 1014, Bytes: 139584, Run: func() { _, _ = csv.Parse(plain, csv.ParseOptions{}) }},
		alloctest.Case{Name: "Parse/quoted", Allocs: 4013, Bytes: 163456, Run: func() { _, _ = csv.Parse(quoted, csv.ParseOptions{}) }},
		alloctest.Case{Name: "ParseRecords", Allocs: 3016, Bytes: 483904, Run: func() { _, _ = csv.ParseRecords(plain, csv.ParseOptions{}) }},
		alloctest.Case{Name: "FormatRow", Allocs: 4, Bytes: 128, Run: func() { _, _ = csv.FormatRow(row, csv.Options{}) }},
		alloctest.Case{Name: "EscapeCell/plain", Run: func() { _, _ = csv.EscapeCell("Somchai Jaidee", csv.Options{}) }},
		alloctest.Case{Name: "EscapeCell/quoted", Allocs: 1, Bytes: 24, Run: func() { _, _ = csv.EscapeCell(`a "quoted", cell`, csv.Options{}) }},
		alloctest.Case{Name: "EscapeCell/formula", Allocs: 1, Bytes: 16, Run: func() { _, _ = csv.EscapeCell("=HYPERLINK(1)", csv.Options{}) }},
		alloctest.Case{Name: "EscapeCell/number", Allocs: 1, Bytes: 8, Run: func() { _, _ = csv.EscapeCell(1500.25, csv.Options{}) }},
	)
}
