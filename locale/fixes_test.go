package locale

import (
	"errors"
	"math"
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

func TestParseTimeDuration(t *testing.T) {
	const most = 9223372036854 * time.Millisecond // the last whole millisecond a time.Duration holds
	t.Run("Given duration text, When parsed, Then a time.Duration in whole milliseconds results", func(t *testing.T) {
		for text, expected := range map[string]time.Duration{
			"1.5h":            90 * time.Minute,
			"0":               0,
			"0w":              0,
			"0.4ms":           0,
			"0.5ms":           time.Millisecond, // a tie rounds up
			"0.0005s":         time.Millisecond,
			"1.4999999999ms":  time.Millisecond,
			"0.3ms 0.2ms":     time.Millisecond, // the sum is rounded, not each part
			"9223372036854":   most,
			"9223372036854ms": most,
			// Below half a millisecond more still rounds into the range.
			"9223372036854.4999ms": most,
			"15250w":               15250 * 7 * 24 * time.Hour,
		} {
			got, err := ParseDuration(text)
			if err != nil || any(got) != any(expected) {
				t.Errorf("%q: got %v, %v, want %v", text, got, err, expected)
			}
		}
	})
	t.Run("Given more than a time.Duration holds, When parsed, Then it is out of range", func(t *testing.T) {
		for _, text := range []string{
			"9223372036855ms",
			"9223372036854.5ms",
			"9223372036854ms 1ms",
			"15251w",
			"10000000000000ms",
			"9007199254740992ms",
			"1" + strings.Repeat("0", 400) + "d",
		} {
			got, err := ParseDuration(text)
			if got != 0 || !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("%.40q: got %v, %v, want ErrOutOfRange", text, got, err)
			}
		}
	})
	t.Run("Given text that is no duration, When parsed, Then the format is invalid", func(t *testing.T) {
		for _, text := range []string{"", " \t", "-0", "-1ms", "1.s", "1..5s", "h", "1y", "5 5", "1h,", "NaN"} {
			got, err := ParseDuration(text)
			if got != 0 || !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("%q: got %v, %v, want ErrInvalidFormat", text, got, err)
			}
		}
	})
}

func TestFormatTimeDuration(t *testing.T) {
	format, ok := any(FormatDuration).(func(time.Duration, int) (string, error))
	if !ok {
		t.Fatalf("FormatDuration is %T, want it to take a time.Duration", FormatDuration)
	}
	t.Run("Given a time.Duration, When formatted, Then its non-zero units are written", func(t *testing.T) {
		for _, c := range []struct {
			d        time.Duration
			maxUnits int
			want     string
		}{
			{0, 0, "0ms"},
			{time.Millisecond - 1, 0, "0ms"}, // fractions of a millisecond are dropped, not rounded
			{time.Second - 1, 1, "999ms"},
			{time.Second, 0, "1s"},
			{2*time.Second - 1, 0, "1s"},
			{90 * time.Minute, 0, "1h 30m"},
			{24*time.Hour + time.Second, 2, "1d 1s"}, // zero units do not count
			{25*time.Hour + time.Minute, 1, "1d"},
			{time.Hour, 9, "1h"},
			{time.Hour + time.Second, math.MaxInt, "1h 1s"},
			{math.MaxInt64, 0, "106751d 23h 47m 16s"},
		} {
			got, err := format(c.d, c.maxUnits)
			if err != nil || got != c.want {
				t.Errorf("%d, %d: got %q, %v, want %q", c.d, c.maxUnits, got, err, c.want)
			}
		}
	})
	t.Run("Given a negative duration or maxUnits, When formatted, Then it is out of range", func(t *testing.T) {
		for _, c := range []struct {
			d        time.Duration
			maxUnits int
		}{{-1, 0}, {math.MinInt64, 0}, {0, -1}, {time.Second, math.MinInt}} {
			got, err := format(c.d, c.maxUnits)
			if got != "" || !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("%d, %d: got %q, %v, want ErrOutOfRange", c.d, c.maxUnits, got, err)
			}
		}
	})
}
