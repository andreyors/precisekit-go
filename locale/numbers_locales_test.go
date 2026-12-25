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
}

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
