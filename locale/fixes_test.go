package locale

import (
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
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
