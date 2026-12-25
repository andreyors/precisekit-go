package locale

// Properties that hold for every input. Each target builds valid values from the fuzz bytes,
// and its seed corpus must reach every kind of input it names.

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/date"
	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func choose[T any](list []T, n uint) T { return list[n%uint(len(list))] }

// anyDecimal builds a decimal of up to 60 digits with up to 40 of them after the point.
func anyDecimal(magnitude []byte, places uint, negative bool) decimal.Decimal {
	n := new(big.Int).SetBytes(magnitude[:min(len(magnitude), 24)])
	d, err := decimal.New(n, -int(places%41))
	if err != nil {
		panic(err)
	}
	if negative {
		d = d.Neg()
	}
	return d
}

func seedNumbers(add func(magnitude []byte, places uint, negative bool, choice uint)) {
	for i, magnitude := range [][]byte{nil, {1}, {5}, {0x03, 0xe8}, {0xff, 0xff, 0xff, 0xff, 0xff}, []byte("123456789012345678901234")} {
		for choice := range 12 {
			add(magnitude, uint(choice*i), (i+choice)%2 == 0, uint(choice))
		}
	}
}

func FuzzParseFormattedNumber(f *testing.F) {
	seedNumbers(func(m []byte, p uint, n bool, c uint) { f.Add(m, p, n, c) })
	reached := fuzztest.RequireKinds(f, "negative", "zero", "negative zero", "fraction", "grouped", "en-US", "vi-VN", "th-TH")
	f.Fuzz(func(t *testing.T, magnitude []byte, places uint, negative bool, choice uint) {
		value, tag := anyDecimal(magnitude, places, negative), choose(Supported(), choice)
		reached(tag)
		if value.Signbit() {
			reached("negative")
		}
		if value.IsZero() {
			reached("zero")
			if value.Signbit() {
				reached("negative zero")
			}
		}
		if !value.IsInteger() {
			reached("fraction")
		}
		if value.Exponent() >= 3 {
			reached("grouped")
		}
		exact := Options{MaximumFractionDigits: new(100)}
		for name, both := range map[string]struct {
			format func(decimal.Decimal, string, Options) (string, error)
			parse  func(string, string) (decimal.Decimal, error)
		}{"number": {FormatNumber, ParseNumber}, "percent": {FormatPercent, ParsePercent}} {
			text, err := both.format(value, tag, exact)
			if err != nil {
				t.Fatal(err)
			}
			got, err := both.parse(text, tag)
			if err != nil || got.String() != value.String() {
				t.Fatalf("%s: %q of %s parsed as %s, %v", name, text, value, got, err)
			}
		}
	})
}

func FuzzParseFormattedCurrency(f *testing.F) {
	codes := append(strings.Fields("USD VND THB EUR JPY KWD GBP CNY BHD CLF XYZ"), currencyCodes()...)
	seedNumbers(func(m []byte, p uint, n bool, c uint) { f.Add(m, p, n, c, c*17) })
	f.Add([]byte{1}, uint(0), false, uint(0), uint(10)) // XYZ
	reached := fuzztest.RequireKinds(f, "symbol", "code", "narrowSymbol", "accounting", "standard", "negative", "custom", "legal tender")
	f.Fuzz(func(t *testing.T, magnitude []byte, places uint, negative bool, choice, currency uint) {
		value, tag := anyDecimal(magnitude, places, negative), choose(Supported(), choice)
		input := CurrencyInput{
			Currency:    choose(codes, currency),
			Display:     choose([]string{"symbol", "code", "narrowSymbol"}, choice/3),
			Sign:        choose([]string{"standard", "accounting"}, choice/9),
			AllowCustom: true,
		}
		reached(input.Display)
		reached(input.Sign)
		if value.Signbit() {
			reached("negative")
		}
		if IsSupportedCurrency(input.Currency) {
			reached("legal tender")
		} else {
			reached("custom")
		}
		text, err := FormatCurrency(value, input.Currency, tag, Options{
			CurrencyDisplay: input.Display, CurrencySign: input.Sign,
			MinimumFractionDigits: new(0), MaximumFractionDigits: new(100),
		})
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseCurrency(text, tag, input)
		if err != nil || got.String() != value.String() {
			t.Fatalf("%+v %s: %q of %s parsed as %s, %v", input, tag, text, value, got, err)
		}
	})
}

// FuzzParseAcceptsOnlyWhatIsWritten damages text: whatever is still accepted must be the
// way the locale writes the value that was read, with or without grouping. Like the original,
// the parser also takes leading zeros ("007", "0,007") and a signed zero.
func FuzzParseAcceptsOnlyWhatIsWritten(f *testing.F) {
	for _, text := range []string{"1", "-1", "0", "1,234.5", "1.234,5", "1,23", "1.2.3", "12,34,567", "1234", "0.50", "-0", "+1", "1,", "007", "x"} {
		for choice := range uint(3) {
			f.Add(text, choice)
		}
	}
	reached := fuzztest.RequireKinds(f, "accepted", "rejected", "accepted grouped")
	f.Fuzz(func(t *testing.T, text string, choice uint) {
		tag := choose(Supported(), choice)
		group := ","
		point := "."
		if tag == "vi-VN" {
			group, point = point, group
		}
		value, err := ParseNumber(text, tag)
		if err != nil {
			reached("rejected")
			if !errors.Is(err, errs.ErrInvalidFormat) && !errors.Is(err, errs.ErrOutOfRange) && !errors.Is(err, errs.ErrOverflow) && !errors.Is(err, errs.ErrUnderflow) {
				t.Fatalf("%q: %v", text, err)
			}
			return
		}
		reached("accepted")
		grouping := "false"
		if strings.Contains(text, group) {
			reached("accepted grouped")
			grouping = "auto"
		}
		_, fraction, _ := strings.Cut(text, point)
		if len(fraction) > 100 {
			return
		}
		written, err := FormatNumber(value, tag, Options{MinimumFractionDigits: new(len(fraction)), MaximumFractionDigits: new(100), UseGrouping: grouping})
		if err != nil {
			t.Fatal(err)
		}
		// The original writes what a float64 cannot hold as infinity, yet reads it.
		if strings.Contains(written, "∞") {
			if f, err := value.Float64(); err == nil && !math.IsInf(f, 0) {
				t.Fatalf("%s is written as %q", value, written)
			}
			return
		}
		// plain drops what the parser ignores.
		plain := func(s string) string {
			negative := strings.HasPrefix(s, "-")
			digits := strings.TrimLeft(strings.TrimPrefix(s, "-"), "0"+group)
			if digits == "" || strings.HasPrefix(digits, point) {
				digits = "0" + digits
			}
			if negative && !value.IsZero() {
				return "-" + digits
			}
			return digits
		}
		if plain(written) != plain(text) {
			t.Fatalf("%s accepts %q, but writes %s as %q", tag, text, value, written)
		}
	})
}

func FuzzBytes(f *testing.F) {
	seedNumbers(func(m []byte, p uint, n bool, c uint) { f.Add(m, c, c%2 == 0) })
	f.Add([]byte{0x0f, 0x42, 0x3f}, uint(0), false)
	reached := fuzztest.RequireKinds(f, "bytes", "scaled", "iec", "si", "safe", "beyond 2^53")
	f.Fuzz(func(t *testing.T, magnitude []byte, choice uint, binary bool) {
		n := new(big.Int).SetBytes(magnitude[:min(len(magnitude), 16)])
		value, err := decimal.FromBig(n)
		if err != nil {
			t.Fatal(err)
		}
		base, decimals := 1000, int(choice%21)
		if binary {
			base = 1024
			reached("iec")
		} else {
			reached("si")
		}
		text, err := FormatBytes(value, BytesOptions{Base: base, Decimals: &decimals, Locale: "en-US"})
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseBytesBig(strings.ReplaceAll(text, ",", ""), base)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		_, unit, _ := strings.Cut(text, " ")
		list := siUnits
		if binary {
			list = iecUnits
		}
		power := int64(0)
		for i, u := range list {
			if u == unit {
				power = int64(i)
			}
		}
		if power == 0 {
			reached("bytes")
		} else {
			reached("scaled")
		}
		// Rounding moves at most half of the last decimal of the unit, and parsing half a byte.
		step := new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(power), nil)
		difference := new(big.Int).Abs(new(big.Int).Sub(got, n))
		twice := new(big.Int).Mul(difference, big.NewInt(2))
		twice.Mul(twice, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
		limit := new(big.Int).Add(step, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
		if twice.Cmp(limit) > 0 {
			t.Fatalf("%s written as %q reads back as %s", n, text, got)
		}
		exact, err := ParseBytes(strings.ReplaceAll(text, ",", ""), base)
		if got.Cmp(big.NewInt(maxSafeInteger)) > 0 {
			reached("beyond 2^53")
			if !errors.Is(err, errs.ErrOverflow) {
				t.Fatalf("%q: %d, %v", text, exact, err)
			}
		} else {
			reached("safe")
			if err != nil || exact != got.Int64() {
				t.Fatalf("%q: %d, %v, want %s", text, exact, err, got)
			}
		}
	})
}

func FuzzDuration(f *testing.F) {
	for _, ms := range []uint64{0, 1, 999, 1000, 61_000, 3_723_000, 90_061_001, maxSafeInteger} {
		for units := range uint(4) {
			f.Add(ms, units)
		}
	}
	reached := fuzztest.RequireKinds(f, "all units", "limited", "under a second", "several units")
	f.Fuzz(func(t *testing.T, ms uint64, units uint) {
		ms %= maxSafeInteger + 1
		keep := int(units % 6)
		value, err := decimal.FromBig(new(big.Int).SetUint64(ms))
		if err != nil {
			t.Fatal(err)
		}
		text, err := FormatDuration(value, keep)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseDuration(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if ms < 1000 {
			reached("under a second")
		}
		if strings.Contains(text, " ") {
			reached("several units")
		}
		if keep == 0 {
			reached("all units")
			want := ms
			if ms >= 1000 {
				want -= ms % 1000
			}
			if uint64(got) != want {
				t.Fatalf("%d written as %q reads back as %d", ms, text, got)
			}
			return
		}
		reached("limited")
		if uint64(got) > ms || len(strings.Fields(text)) > keep {
			t.Fatalf("%d with %d units written as %q", ms, keep, text)
		}
	})
}

// FuzzDate formats an instant with its offset and reads it back with date.ParseISO.
func FuzzDate(f *testing.F) {
	zones := []string{"UTC", "Asia/Bangkok", "America/New_York", "Australia/Lord_Howe", "Asia/Kathmandu", "Europe/London", "+05:45", "-03:30"}
	for i := range int64(16) {
		f.Add(i*97_654_321_987, uint(i), "yyyy MMMM EEEE do 'x' a B QQQ w I")
	}
	f.Add(int64(0), uint(0), "PPPPpppp")
	f.Add(int64(0), uint(0), "n")
	reached := fuzztest.RequireKinds(f, "pattern accepted", "pattern rejected", "offset", "UTC")
	f.Fuzz(func(t *testing.T, millis int64, choice uint, pattern string) {
		// 1973 to 9999: before it, some zones have offsets with seconds, which ISO 8601 text
		// written with "xxx" drops.
		const from, to = 100_000_000_000, 253_000_000_000_000
		millis = from + (millis%(to-from)+(to-from))%(to-from)
		at, zone := time.UnixMilli(millis), choose(zones, choice)
		options := DateOptions{Locale: choose(Supported(), choice/8), TimeZone: zone}
		text, err := FormatDate(at, "yyyy-MM-dd'T'HH:mm:ss.SSSxxx", options)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(text, "+00:00") {
			reached("UTC")
		} else {
			reached("offset")
		}
		got, err := date.ParseISO(text, time.UTC)
		if err != nil || !got.Equal(at) {
			t.Fatalf("%s in %s written as %q reads back as %s, %v", at.UTC(), zone, text, got, err)
		}
		if len(pattern) > 100 {
			return
		}
		if _, err := FormatDate(at, pattern, options); err != nil {
			reached("pattern rejected")
			if !errors.Is(err, errs.ErrInvalidArgValue) && !errors.Is(err, errs.ErrOutOfRange) {
				t.Fatalf("%q: %v", pattern, err)
			}
		} else {
			reached("pattern accepted")
		}
		style := choose([]string{"", "full", "long", "medium", "short"}, choice/3)
		if _, err := FormatInTimeZone(at, zone, options.Locale, InZoneOptions{style, style}); err != nil {
			t.Fatal(err)
		}
		name := choose([]string{"short", "long", "shortOffset", "longOffset", "shortGeneric", "longGeneric"}, choice/5)
		if got, err := TimeZoneName(at, zone, options.Locale, name); err != nil || got == "" {
			t.Fatalf("name of %s: %q, %v", zone, got, err)
		}
	})
}

// FuzzRelativeTime checks that only the distance between the instants matters and that the
// past and the future read differently.
func FuzzRelativeTime(f *testing.F) {
	for _, d := range []int64{0, 1, 999, 1000, 90_000, 3_600_000, 86_400_000, 700_000_000, 3_000_000_000, 40_000_000_000} {
		f.Add(d, int64(1_700_000_000_000), uint(d%7))
		f.Add(-d, int64(0), uint(d%5))
	}
	reached := fuzztest.RequireKinds(f, "past", "future", "now")
	f.Fuzz(func(t *testing.T, diff, now int64, choice uint) {
		diff %= 4_000_000_000_000_000
		now %= 4_000_000_000_000_000
		options := RelativeOptions{Locale: choose(Supported(), choice), Numeric: "always"}
		text := func(diff, now int64) string {
			got, err := FormatRelativeTime(time.UnixMilli(now+diff), time.UnixMilli(now), options)
			if err != nil {
				t.Fatal(err)
			}
			return got
		}
		got := text(diff, now)
		if other := text(diff, 0); got != other {
			t.Fatalf("%d: %q from %d, %q from 0", diff, got, now, other)
		}
		switch {
		case diff == 0:
			reached("now")
			return
		case diff > 0:
			reached("future")
		default:
			reached("past")
		}
		if opposite := text(-diff, now); got == opposite {
			t.Fatalf("%d and %d both read %q", diff, -diff, got)
		}
	})
}

// FuzzOptions gives every option any value: the result is text or a wrapped sentinel.
func FuzzOptions(f *testing.F) {
	words := []string{"", "x", "decimal", "percent", "currency", "unit", "compact", "scientific", "engineering", "long", "narrow", "name", "accounting", "always", "exceptZero", "halfEven", "morePrecision", "stripIfInteger", "min2", "USD", "hectare", "meter-per-second"}
	for i := range uint(40) {
		f.Add([]byte{byte(i), byte(i + 1), byte(i * 3), byte(i * 5), byte(i * 7), byte(i * 11), byte(i * 13), byte(i)}, int(i)%25-1, []byte{byte(i * 9)}, i)
	}
	f.Add([]byte{}, -1, []byte{1}, uint(0))
	reached := fuzztest.RequireKinds(f, "text", "error")
	f.Fuzz(func(t *testing.T, choices []byte, digits int, magnitude []byte, places uint) {
		at := 0
		next := func() string {
			if at >= len(choices) {
				return ""
			}
			at++
			return choose(words, uint(choices[at-1]))
		}
		options := Options{
			Style: next(), Notation: next(), CompactDisplay: next(), SignDisplay: next(),
			RoundingMode: next(), RoundingPriority: next(), TrailingZeroDisplay: next(), UseGrouping: next(),
			Currency: next(), CurrencyDisplay: next(), CurrencySign: next(), Unit: next(), UnitDisplay: next(),
		}
		if digits >= 0 {
			options.MinimumSignificantDigits = &digits
		}
		text, err := FormatNumber(anyDecimal(magnitude, places, places%2 == 0), choose(Supported(), places), options)
		if err == nil {
			reached("text")
			if text == "" {
				t.Fatal("empty text")
			}
			return
		}
		reached("error")
		if !errors.Is(err, errs.ErrInvalidArgValue) && !errors.Is(err, errs.ErrInvalidArgType) && !errors.Is(err, errs.ErrOutOfRange) {
			t.Fatal(err)
		}
	})
}
