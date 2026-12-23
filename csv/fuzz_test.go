package csv

import (
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func FuzzRoundTrip(f *testing.F) {
	f.Add("a,b", "say \"hi\"", "line\r\nbreak", ',')
	f.Add("=1+1", " @x", "-", ';')
	f.Add("", "x", "", '\t')
	reached := fuzztest.RequireKinds(f, "formula", "plain", "quoted")
	f.Fuzz(func(t *testing.T, a, b, c string, delimiter rune) {
		cells := []string{a, b, c}
		row, err := FormatRow([]any{a, b, c}, Options{Delimiter: delimiter, Unprotected: true})
		if err != nil {
			return
		}
		rows, err := Parse(row, ParseOptions{Delimiter: delimiter, KeepBOM: true, MaxBytes: 1 << 30})
		if err != nil || len(rows) != 1 || !slices.Equal(rows[0], cells) {
			t.Fatalf("%q wrote %q and read %q, %v", cells, row, rows, err)
		}
		if strings.Contains(row, "\"") {
			reached("quoted")
		}
		d, _ := delimiterOf(delimiter)
		for _, cell := range cells {
			got, err := EscapeCell(cell, Options{Delimiter: delimiter})
			if err != nil {
				t.Fatal(err)
			}
			read, err := Parse(got+string(d), ParseOptions{Delimiter: delimiter, KeepBOM: true, MaxBytes: 1 << 30})
			if err != nil || len(read) != 1 {
				t.Fatalf("%q wrote %q: %q, %v", cell, got, read, err)
			}
			if first := read[0][0]; first == cell {
				reached("plain")
			} else if first != "'"+cell {
				t.Fatalf("%q read back as %q", cell, first)
			} else {
				reached("formula")
			}
			if first := read[0][0]; first != "" && strings.ContainsRune("=+-@\t\r", rune(first[0])) {
				t.Fatalf("%q still starts a formula: %q", cell, first)
			}
		}
	})
}
