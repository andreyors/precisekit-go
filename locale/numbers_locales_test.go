package locale

import (
	"errors"
	"sync"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// Each case is what Intl of Node 26.15.1 writes.
var localeNumbers = []struct {
	name, tag, value string
	options          Options
	want             string
}{
	{"built-in German grouping", "de-DE", "1234567.891", Options{}, "1.234.567,891"},
	{"built-in German percent", "de-DE", "0.5", Options{Style: "percent"}, "50\u00a0%"},
	{"negative French money", "fr-FR", "-1234.5", Options{Style: "currency", Currency: "EUR"}, "-1\u202f234,50\u00a0€"},
	{"lakh grouping", "hi-IN", "12345678", Options{}, "1,23,45,678"},
	{"native digits and marks", "ar-EG", "-1234.5", Options{}, "\u061c-١٬٢٣٤٫٥"},
	{"grouping from five digits", "es-ES", "1234", Options{}, "1234"},
	{"singular compact word", "fr-FR", "1000", Options{Notation: "compact", CompactDisplay: "long"}, "mille"},
	{"plural compact word", "fr-FR", "2000000", Options{Notation: "compact", CompactDisplay: "long"}, "2 millions"},
	{"fraction of a Russian unit", "ru", "15500", compactLong, "15,5 тысячи"},
	{"fraction of a Polish unit", "pl", "15500", compactLong, "15,5 tysiąca"},
	{"fraction of a Ukrainian unit", "uk", "15500", compactLong, "15,5 тисячі"},
	{"fraction of a Slovenian unit", "sl", "12500000", compactLong, "12,5 milijona"},
	{"negative Arabic fraction of money", "ar", "-15500", Options{Style: "currency", Currency: "USD", Notation: "compact", MaximumFractionDigits: new(1)}, "\u200e-\u200f15.5\u00a0ألف\u00a0US$"},
	{"short percent unit", "te", "1234567", Options{Style: "unit", Unit: "percent"}, "1,234,567%"},
	{"narrow percent unit", "blo", "1234567", Options{Style: "unit", Unit: "percent", UnitDisplay: "narrow"}, "%\u00a01\u00a023\u00a045\u00a067"},
	{"short percent per unit", "te", "1234567", Options{Style: "unit", Unit: "percent-per-hour"}, "1,234,567%"},
	{"compact percent per unit", "en-US", "5", Options{Style: "unit", Unit: "percent-per-hour", Notation: "compact"}, "5%/h"},
	{"plus sign before a Basque percent unit", "eu", "102", Options{Style: "unit", Unit: "percent", SignDisplay: "always"}, "+%\u00a0102"},
}

var compactLong = Options{Notation: "compact", CompactDisplay: "long", MaximumFractionDigits: new(1)}

func TestNumbersOfOtherLocales(t *testing.T) {
	for _, c := range localeNumbers {
		t.Run("Given "+c.name+", When formatted, Then it is what Intl writes", func(t *testing.T) {
			got, err := FormatNumber(dec(t, c.value), c.tag, c.options)
			want(t, got, err, c.want)
		})
	}
	t.Run("Given a downloaded locale, When used from many goroutines, Then each gets the same text", func(t *testing.T) {
		var group sync.WaitGroup
		for range 16 {
			group.Go(func() {
				got, err := FormatNumber(dec(t, "1234.5"), "fr-FR", Options{})
				if err != nil || got != "1\u202f234,5" {
					t.Errorf("got %q, %v", got, err)
				}
			})
		}
		group.Wait()
	})
	t.Run("Given unknown or malformed tags, When formatted, Then they are refused", func(t *testing.T) {
		for _, tag := range []string{"", "xx-XX", "../de-DE", "de_DE", "de-DE\x00"} {
			if _, err := FormatNumber(dec(t, "1"), tag, Options{}); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("%q: %v", tag, err)
			}
		}
	})
}
