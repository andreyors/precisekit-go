package locale_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/heaptest"
	"github.com/andreyors/precisekit-go/locale"
)

func TestShortNumbersOfLongDecimals(t *testing.T) {
	const size, results = 100_000, 8
	zero, one := 0, 1
	for _, c := range []struct {
		name, value, want string
		options           locale.Options
	}{
		{"given a long fraction, when rounded to an integer, then the text does not keep the digits",
			"1.4" + strings.Repeat("3", size), "1", locale.Options{MaximumFractionDigits: &zero}},
		{"given a long fraction, when rounded to its default places, then the text does not keep the digits",
			"1.0001" + strings.Repeat("3", size), "1", locale.Options{}},
		{"given a tiny number, when written in scientific notation, then the text does not keep the zeros",
			"0." + strings.Repeat("0", size) + "1", "1E-100001", locale.Options{Notation: "scientific", MaximumSignificantDigits: &one}},
	} {
		t.Run(c.name, func(t *testing.T) {
			value, err := decimal.Parse(c.value)
			if err != nil {
				t.Fatal(err)
			}
			format := func() string {
				got, err := locale.FormatNumber(value, "en-US", c.options)
				if err != nil || got != c.want {
					t.Fatalf("%.40q, %v, want %q", got, err, c.want)
				}
				return got
			}
			// The first use loads the data of the locale, which stays.
			format()
			held := heaptest.Held(func() any {
				kept := make([]string, results)
				for i := range kept {
					kept[i] = format()
				}
				return kept
			})
			if held > size {
				t.Errorf("%d results keep %d bytes", results, held)
			}
		})
	}
}
