package locale

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

// scanCountryCurrencies is the plain reading of the table: every entry in turn.
func scanCountryCurrencies(region string) []string {
	for entry := range strings.FieldsSeq(data.CountryCurrencies) {
		if name, codes, _ := strings.Cut(entry, ":"); name == region {
			return strings.Split(codes, "|")
		}
	}
	return []string{}
}

func TestCountryCurrenciesMatchesTheTable(t *testing.T) {
	check := func(region string) {
		got, err := CountryCurrencies(region)
		upper := strings.ToUpper(region)
		if len(region) != 2 || len(upper) != 2 || upper[0] < 'A' || upper[0] > 'Z' || upper[1] < 'A' || upper[1] > 'Z' {
			text := fmt.Sprintf("locale: region must be a two-letter code, received %.40q: %v", region, errs.ErrInvalidArgValue)
			if got != nil || !errors.Is(err, errs.ErrInvalidArgValue) || err.Error() != text {
				t.Fatalf("CountryCurrencies(%q) = %#v, %v", region, got, err)
			}
			return
		}
		if want := scanCountryCurrencies(upper); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("CountryCurrencies(%q) = %#v, %v; want %#v", region, got, err, want)
		}
	}
	// Every string of two bytes: all regions in both cases, and all that are refused.
	for i := range 1 << 16 {
		check(string([]byte{byte(i >> 8), byte(i)}))
	}
	// Other lengths, among them pieces of the table itself.
	for _, region := range []string{"", "T", "THA", "TH:", ":TH", "TH ", " TH", "AD:EUR", "ſ", "ＴＨ", "\u212a", strings.Repeat("T", 100)} {
		check(region)
	}
}

// The regions are the first of the table, one near its end, the last one and one it lacks.
func BenchmarkCountryCurrencies(b *testing.B) {
	for _, region := range []string{"AD", "TH", "th", "ZW", "QQ"} {
		b.Run(region, func(b *testing.B) {
			bench(b, func() error { _, err := CountryCurrencies(region); return err })
		})
	}
}
