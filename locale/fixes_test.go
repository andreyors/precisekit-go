package locale

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func TestFormatDateLocalMeanTimeOffset(t *testing.T) {
	at := time.Date(1800, time.January, 1, 12, 0, 0, 0, time.UTC)
	for zone, want := range map[string]string{
		"Asia/Bangkok":     "18:42:04 +06:42 +06:42 +0642 GMT+6:42 GMT+06:42",
		"America/New_York": "07:03:58 -04:56 -04:56 -0456 GMT-4:56 GMT-04:56",
	} {
		got, err := FormatDate(at, "HH:mm:ss xxx XXX x O OOOO", DateOptions{TimeZone: zone})
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", zone, got, err, want)
		}
	}
}

func TestFormatDateThaiEraMatchesYear(t *testing.T) {
	got, err := FormatDate(sample, "yyyy G | GGGG", DateOptions{Locale: "th-TH"})
	want(t, got, err, "2026 ค.ศ. | คริสต์ศักราช")
	got, err = FormatDate(time.Date(-43, time.March, 15, 12, 0, 0, 0, time.UTC), "y G GGGG", DateOptions{Locale: "th-TH"})
	want(t, got, err, "44 ก่อน ค.ศ. ปีก่อนคริสตกาล")
}

func TestFormatDateKeepsLineBreaks(t *testing.T) {
	got, err := FormatDate(sample, "yyyy\nMM\r\ndd\u2028HH\u2029mm", DateOptions{})
	want(t, got, err, "2026\n05\r\n03\u202812\u202930")
}

func TestFormatBeyondFloat64(t *testing.T) {
	huge, err := decimal.Parse("1e400")
	if err != nil {
		t.Fatal(err)
	}
	digits := "10" + strings.Repeat(",000", 133)
	got, err := FormatNumber(huge, "en-US", Options{})
	want(t, got, err, digits)
	got, err = FormatNumber(huge.Neg(), "en-US", Options{Notation: "scientific"})
	want(t, got, err, "-1E400")
	got, err = FormatBytes(huge, BytesOptions{})
	want(t, got, err, "10"+strings.Repeat(",000", 123)+" QB")
}

func TestFormatCurrencyContradictoryOptions(t *testing.T) {
	t.Run("Given options that ask for something else, When money is formatted, Then they are refused", func(t *testing.T) {
		for name, options := range map[string]Options{
			"percent style":       {Style: "percent"},
			"decimal style":       {Style: "decimal"},
			"unit style":          {Style: "unit"},
			"unknown style":       {Style: "x"},
			"style in capitals":   {Style: "Currency"},
			"other currency":      {Currency: "THB"},
			"short currency":      {Currency: "US"},
			"long currency":       {Currency: "USDD"},
			"look-alike currency": {Currency: "U\u017fD"}, // Unicode folds the long s to S
			"unit":                {Unit: "meter"},
			"unknown unit":        {Unit: "x"},
		} {
			got, err := FormatCurrency(dec(t, "1"), "USD", "en-US", options)
			if got != "" || !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("%s: got %q, %v, want ErrInvalidArgValue", name, got, err)
			}
		}
	})
	t.Run("Given options that repeat the arguments, When money is formatted, Then they are accepted", func(t *testing.T) {
		for _, options := range []Options{{}, {Style: "currency"}, {Currency: "USD"}, {Currency: "Usd"}, {Style: "currency", Currency: "usd"}} {
			got, err := FormatCurrency(dec(t, "-1"), "uSd", "en-US", options)
			want(t, got, err, "-$1.00")
		}
	})
}
