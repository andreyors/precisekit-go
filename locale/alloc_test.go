package locale_test

import (
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/locale"
)

func TestAllocsLocale(t *testing.T) {
	parse := func(s string) decimal.Decimal {
		d, err := decimal.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	v, ratio, size := parse("1234567.891"), parse("0.12345"), parse("123456789")
	tooLong := strings.Repeat("1", 700_000)
	long := parse("123456789012345678901234567890.1234567")
	at := time.Date(2026, time.May, 3, 12, 30, 5, 7e6, time.UTC)
	alloctest.Check(t,
		alloctest.Case{Name: "FormatNumber/en-US", Allocs: 3, Bytes: 48, Run: func() { _, _ = locale.FormatNumber(v, "en-US", locale.Options{}) }},
		alloctest.Case{Name: "FormatNumber/de-DE", Allocs: 3, Bytes: 48, Run: func() { _, _ = locale.FormatNumber(v, "de-DE", locale.Options{}) }},
		alloctest.Case{Name: "FormatNumber/th-TH", Allocs: 3, Bytes: 48, Run: func() { _, _ = locale.FormatNumber(v, "th-TH", locale.Options{}) }},
		alloctest.Case{Name: "FormatNumber/large", Allocs: 5, Bytes: 240, Run: func() { _, _ = locale.FormatNumber(long, "en-US", locale.Options{}) }},
		alloctest.Case{Name: "FormatNumber/compact", Allocs: 4, Bytes: 48, Run: func() { _, _ = locale.FormatNumber(v, "en-US", locale.Options{Notation: "compact"}) }},
		alloctest.Case{Name: "FormatNumber/scientific", Allocs: 5, Bytes: 48, Run: func() { _, _ = locale.FormatNumber(v, "en-US", locale.Options{Notation: "scientific"}) }},
		alloctest.Case{Name: "FormatNumber/percent", Allocs: 4, Bytes: 64, Run: func() { _, _ = locale.FormatNumber(v, "en-US", locale.Options{Style: "percent"}) }},
		alloctest.Case{Name: "FormatNumber/unit", Allocs: 5, Bytes: 88, Run: func() {
			_, _ = locale.FormatNumber(v, "en-US", locale.Options{Style: "unit", Unit: "kilometer-per-hour"})
		}},
		alloctest.Case{Name: "FormatNumber/name", Allocs: 5, Bytes: 88, Run: func() {
			_, _ = locale.FormatNumber(v, "en-US", locale.Options{Style: "currency", Currency: "USD", CurrencyDisplay: "name"})
		}},
		alloctest.Case{Name: "FormatNumber/accounting", Allocs: 5, Bytes: 88, Run: func() {
			_, _ = locale.FormatNumber(v.Neg(), "de-DE", locale.Options{Style: "currency", Currency: "EUR", CurrencySign: "accounting"})
		}},
		alloctest.Case{Name: "FormatCurrency", Allocs: 4, Bytes: 64, Run: func() { _, _ = locale.FormatCurrency(v, "USD", "en-US", locale.Options{}) }},
		alloctest.Case{Name: "FormatPercent", Allocs: 5, Bytes: 40, Run: func() { _, _ = locale.FormatPercent(ratio, "en-US", locale.Options{}) }},
		alloctest.Case{Name: "FormatUnit", Allocs: 5, Bytes: 88, Run: func() { _, _ = locale.FormatUnit(v, "kilometer-per-hour", "en-US", locale.Options{}) }},
		alloctest.Case{Name: "FormatCompactNumber", Allocs: 5, Bytes: 56, Run: func() { _, _ = locale.FormatCompactNumber(v, "en-US", locale.Options{}) }},
		alloctest.Case{Name: "FormatBytes/si", Allocs: 5, Bytes: 48, Run: func() { _, _ = locale.FormatBytes(size, locale.BytesOptions{}) }},
		alloctest.Case{Name: "FormatBytes/iec", Allocs: 18, Bytes: 480, Run: func() { _, _ = locale.FormatBytes(size, locale.BytesOptions{Base: 1024}) }},
		alloctest.Case{Name: "ParseNumber", Allocs: 2, Bytes: 64, Run: func() { _, _ = locale.ParseNumber("1,234,567.891", "en-US") }},
		alloctest.Case{Name: "ParseNumber/too-long", Allocs: 3, Bytes: 144, Run: func() { _, _ = locale.ParseNumber(tooLong, "en-US") }},
		alloctest.Case{Name: "ParsePercent", Allocs: 5, Bytes: 120, Run: func() { _, _ = locale.ParsePercent("12.5%", "en-US") }},
		alloctest.Case{Name: "ParseCurrency", Allocs: 3, Bytes: 64, Run: func() { _, _ = locale.ParseCurrency("$1,234,567.89", "en-US", locale.CurrencyInput{Currency: "USD"}) }},
		alloctest.Case{Name: "ParseBytes", Allocs: 6, Bytes: 232, Run: func() { _, _ = locale.ParseBytes("1.5 GiB", 0) }},
		alloctest.Case{Name: "ParseBytesBig", Allocs: 8, Bytes: 328, Run: func() { _, _ = locale.ParseBytesBig("1.5 YiB", 0) }},
		alloctest.Case{Name: "ParseDuration", Allocs: 2, Bytes: 384, Run: func() { _, _ = locale.ParseDuration("2 days, 4 hours and 1.5 ms") }},
		alloctest.Case{Name: "FormatDuration", Allocs: 1, Bytes: 16, Run: func() { _, _ = locale.FormatDuration(90061*time.Second+time.Millisecond, 0) }},
		alloctest.Case{Name: "FormatDate/iso", Allocs: 5, Bytes: 96, Run: func() { _, _ = locale.FormatDate(at, "yyyy-MM-dd HH:mm:ss.SSS xxx", locale.DateOptions{}) }},
		alloctest.Case{Name: "FormatDate/words", Allocs: 1, Bytes: 64, Run: func() {
			_, _ = locale.FormatDate(at, "EEEE, MMMM do yyyy 'at' h:mm a", locale.DateOptions{Locale: "de-DE"})
		}},
		alloctest.Case{Name: "FormatDate/long", Allocs: 5, Bytes: 211, Run: func() { _, _ = locale.FormatDate(at, "PPPPpp", locale.DateOptions{TimeZone: "Asia/Bangkok"}) }},
		alloctest.Case{Name: "FormatRelativeTime/number", Allocs: 2, Bytes: 18, Run: func() { _, _ = locale.FormatRelativeTime(at.Add(-3*time.Hour), at, locale.RelativeOptions{}) }},
		alloctest.Case{Name: "FormatRelativeTime/phrase", Allocs: 1, Bytes: 2, Run: func() { _, _ = locale.FormatRelativeTime(at.Add(-25*time.Hour), at, locale.RelativeOptions{}) }},
		alloctest.Case{Name: "TimeZoneName/name", Allocs: 0, Bytes: 0, Run: func() { _, _ = locale.TimeZoneName(at, "Europe/Berlin", "en-US", "long") }},
		alloctest.Case{Name: "TimeZoneName/offset", Allocs: 4, Bytes: 40, Run: func() { _, _ = locale.TimeZoneName(at, "Asia/Bangkok", "en-US", "longOffset") }},
		alloctest.Case{Name: "FormatInTimeZone", Allocs: 4, Bytes: 480, Run: func() {
			_, _ = locale.FormatInTimeZone(at, "Asia/Bangkok", "th-TH", locale.InZoneOptions{DateStyle: "full", TimeStyle: "full"})
		}},
		alloctest.Case{Name: "CountryCurrencies", Allocs: 1, Bytes: 32, Run: func() { _, _ = locale.CountryCurrencies("ZW") }},
		alloctest.Case{Name: "CurrencySymbol", Allocs: 0, Bytes: 0, Run: func() { _, _ = locale.CurrencySymbol("EUR", "en-US", "") }},
		alloctest.Case{Name: "CurrencyName", Allocs: 0, Bytes: 0, Run: func() { _, _ = locale.CurrencyName("EUR", "en-US") }},
		alloctest.Case{Name: "CurrencyDigits", Allocs: 0, Bytes: 0, Run: func() { _, _ = locale.CurrencyDigits("JPY") }},
		alloctest.Case{Name: "NormalizeCurrency", Allocs: 1, Bytes: 8, Run: func() { _, _ = locale.NormalizeCurrency("eur") }},
		alloctest.Case{Name: "IsSupportedCurrency", Allocs: 0, Bytes: 0, Run: func() { locale.IsSupportedCurrency("ZWG") }},
		alloctest.Case{Name: "IsValidDate", Allocs: 0, Bytes: 0, Run: func() { locale.IsValidDate(at) }},
	)
}
