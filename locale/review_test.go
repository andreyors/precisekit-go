package locale

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// The expected texts were produced by precisekit 1.3.3 on Node 26.15.1.

func TestRoundingIncrementCarry(t *testing.T) {
	zero := 0
	increment := func(notation string, step int) Options {
		return Options{Notation: notation, MinimumFractionDigits: &zero, MaximumFractionDigits: &zero,
			RoundingIncrement: step, RoundingMode: "expand", UseGrouping: "false"}
	}
	t.Run("Given an increment that carries past the next power of ten, When formatted, Then the exponent moves one step", func(t *testing.T) {
		for _, c := range []struct {
			value, notation string
			step            int
			expected        string
		}{
			{"47566292", "engineering", 2500, "2500E6"},
			{"47566292", "scientific", 2500, "2500E8"},
			{"9999", "scientific", 10, "10E4"},
			{"999", "scientific", 500, "500E3"},
			{"999", "engineering", 500, "500E3"},
			{"99", "engineering", 2500, "2500E0"},
		} {
			got, err := FormatNumber(dec(t, c.value), "en-US", increment(c.notation, c.step))
			want(t, got, err, c.expected)
		}
	})
	t.Run("Given compact notation, When an increment carries, Then ICU's unit is used", func(t *testing.T) {
		one := 1
		got, err := FormatUnit(dec(t, "6024.03"), "nanosecond", "th-TH", Options{Notation: "compact", CompactDisplay: "long",
			RoundingMode: "ceil", MinimumFractionDigits: &one, MaximumFractionDigits: &one, RoundingIncrement: 500})
		want(t, got, err, "50.0 แสน นาโนวิ")
		long := increment("compact", 500)
		long.CompactDisplay = "long"
		got, err = FormatNumber(dec(t, "9999"), "th-TH", long)
		want(t, got, err, "500 ล้าน")
		got, err = FormatNumber(dec(t, "999"), "en-US", increment("compact", 2500))
		want(t, got, err, "2500M")
	})
}

func TestExponentOfZeroIsSingular(t *testing.T) {
	t.Run("Given one with a zero exponent, When a long unit or name follows, Then it is singular", func(t *testing.T) {
		got, err := FormatUnit(dec(t, "1"), "meter", "en-US", Options{UnitDisplay: "long", Notation: "scientific"})
		want(t, got, err, "1E0 meter")
		zero := 0
		got, err = FormatCurrency(dec(t, "1"), "USD", "en-US",
			Options{CurrencyDisplay: "name", Notation: "engineering", MaximumFractionDigits: &zero})
		want(t, got, err, "1E0 US dollar")
	})
}

func TestCompactAutoGrouping(t *testing.T) {
	t.Run("Given compact notation, When grouping is auto, Then four digits stay together", func(t *testing.T) {
		got, err := FormatNumber(dec(t, "1000000000000000"), "en-US", Options{Notation: "compact", UseGrouping: "auto"})
		want(t, got, err, "1000T")
		got, err = FormatCompactNumber(dec(t, "9502019882202148"), "vi-VN", Options{CompactDisplay: "long", UseGrouping: "auto"})
		want(t, got, err, "9502 nghìn tỷ")
	})
}

func TestLongFractionalSeconds(t *testing.T) {
	t.Run("Given a long run of S, When formatted, Then the power of ten is correctly rounded", func(t *testing.T) {
		got, err := FormatDate(time.UnixMilli(1), strings.Repeat("S", 36), DateOptions{TimeZone: "UTC"})
		want(t, got, err, "00000000000000000000000000000001e+33")
	})
}

func TestDurationCost(t *testing.T) {
	t.Run("Given a long fraction and many parts, When read, Then memory stays linear in the text", func(t *testing.T) {
		text := "0." + strings.Repeat("1", 20000) + "ms" + strings.Repeat("1ms", 2000)
		// The race detector makes regexp drop its pooled buffers, so the bound is loose: the
		// quadratic sum this guards against took 3800 bytes for each byte of text.
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		got, err := ParseDuration(text)
		runtime.ReadMemStats(&after)
		want(t, got, err, 2*time.Second)
		if used := after.TotalAlloc - before.TotalAlloc; used > 1500*uint64(len(text)) {
			t.Fatalf("allocated %d bytes for %d bytes of text", used, len(text))
		}
	})
	t.Run("Given more digits than a Decimal holds, When read, Then the value is kept exactly", func(t *testing.T) {
		got, err := ParseDuration(strings.Repeat("0", 600200) + "1ms")
		want(t, got, err, time.Millisecond)
		got, err = ParseDuration("0." + strings.Repeat("0", 600200) + "1ms")
		want(t, got, err, 0)
		got, err = ParseDuration("0.4" + strings.Repeat("9", 600200) + "ms")
		want(t, got, err, 0)
		got, err = ParseDuration("0.4" + strings.Repeat("9", 200000) + "ms 0." + strings.Repeat("0", 200000) + "1ms")
		want(t, got, err, time.Millisecond)
		// Upstream reads a part below 1e-300000 as zero.
		got, err = ParseDuration("0.4" + strings.Repeat("9", 600200) + "ms 0." + strings.Repeat("0", 600200) + "1ms")
		want(t, got, err, 0)
		_, err = ParseDuration("1" + strings.Repeat("0", 600200) + "ms")
		wantErr(t, err, errs.ErrOutOfRange)
	})
}

func TestCurrencyCodeCase(t *testing.T) {
	t.Run("Given a code JavaScript upper-cases to ASCII, When money is read, Then it is that code", func(t *testing.T) {
		got, err := ParseCurrency("SSP\u00a01.00", "en-US", CurrencyInput{Currency: "ßP", Display: "code"})
		want(t, got.String(), err, "1")
		got, err = ParseCurrency("FIM\u00a01", "en-US", CurrencyInput{Currency: "\ufb01M", Display: "code", AllowCustom: true})
		want(t, got.String(), err, "1")
	})
	t.Run("Given text over the limit and a bad code, When read, Then the length is reported", func(t *testing.T) {
		_, err := ParseCurrency(strings.Repeat("1", 700000), "en-US", CurrencyInput{Currency: "X", AllowCustom: true})
		wantErr(t, err, errs.ErrOutOfRange)
	})
}

func TestLocaleTagFolding(t *testing.T) {
	t.Run("Given a letter that only Unicode folds to ASCII, When used in a tag, Then it is unsupported", func(t *testing.T) {
		_, err := FormatNumber(dec(t, "1"), "en-U\u017f", Options{})
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

func TestLaterZoneNames(t *testing.T) {
	for _, c := range []struct {
		zone, style, expected string
		year                  int
	}{
		{"Asia/Gaza", "long", "Eastern European Summer Time", 2050},
		{"America/Vancouver", "longGeneric", "Pacific Time", 2050},
		{"America/Vancouver", "longGeneric", "Pacific Time", 2500},
	} {
		t.Run("Given a summer after 2037, When "+c.zone+" is named, Then Intl's name results", func(t *testing.T) {
			at := time.Date(c.year, time.July, 15, 0, 0, 0, 0, time.UTC)
			got, err := TimeZoneName(at, c.zone, "en-US", c.style)
			want(t, got, err, c.expected)
		})
	}
}
