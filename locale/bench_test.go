package locale

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

func bench(b *testing.B, call func() error) {
	b.Helper()
	if err := call(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = call()
	}
}

func benchValue(b *testing.B, s string) decimal.Decimal {
	b.Helper()
	d, err := decimal.Parse(s)
	if err != nil {
		b.Fatal(err)
	}
	return d
}

func BenchmarkFormatNumber(b *testing.B) {
	v := benchValue(b, "1234567.891")
	long := benchValue(b, "123456789012345678901234567890.1234567")
	for _, c := range []struct {
		name, locale string
		value        decimal.Decimal
		options      Options
	}{
		{"en-US", "en-US", v, Options{}},
		{"de-DE", "de-DE", v, Options{}},
		{"th-TH", "th-TH", v, Options{}},
		{"large", "en-US", long, Options{}},
		{"compact", "en-US", v, Options{Notation: "compact"}},
		{"scientific", "en-US", v, Options{Notation: "scientific"}},
		{"percent", "en-US", v, Options{Style: "percent"}},
		{"unit", "en-US", v, Options{Style: "unit", Unit: "kilometer-per-hour"}},
		{"name", "en-US", v, Options{Style: "currency", Currency: "USD", CurrencyDisplay: "name"}},
		{"accounting", "de-DE", v.Neg(), Options{Style: "currency", Currency: "EUR", CurrencySign: "accounting"}},
	} {
		b.Run(c.name, func(b *testing.B) {
			bench(b, func() error { _, err := FormatNumber(c.value, c.locale, c.options); return err })
		})
	}
}

func BenchmarkFormatCurrency(b *testing.B) {
	v := benchValue(b, "1234567.891")
	bench(b, func() error { _, err := FormatCurrency(v, "USD", "en-US", Options{}); return err })
}

func BenchmarkFormatBytes(b *testing.B) {
	v := benchValue(b, "123456789")
	b.Run("si", func(b *testing.B) {
		bench(b, func() error { _, err := FormatBytes(v, BytesOptions{}); return err })
	})
	b.Run("iec", func(b *testing.B) {
		bench(b, func() error { _, err := FormatBytes(v, BytesOptions{Base: 1024}); return err })
	})
}

func BenchmarkParse(b *testing.B) {
	b.Run("number", func(b *testing.B) {
		bench(b, func() error { _, err := ParseNumber("1,234,567.891", "en-US"); return err })
	})
	b.Run("percent", func(b *testing.B) {
		bench(b, func() error { _, err := ParsePercent("12.5%", "en-US"); return err })
	})
	b.Run("currency", func(b *testing.B) {
		bench(b, func() error {
			_, err := ParseCurrency("$1,234,567.89", "en-US", CurrencyInput{Currency: "USD"})
			return err
		})
	})
	b.Run("bytes", func(b *testing.B) {
		bench(b, func() error { _, err := ParseBytes("1.5 GiB", 0); return err })
	})
	b.Run("duration", func(b *testing.B) {
		bench(b, func() error { _, err := ParseDuration("2 days, 4 hours and 1.5 ms"); return err })
	})
}

func BenchmarkDuration(b *testing.B) {
	bench(b, func() error { _, err := FormatDuration(90061*time.Second+time.Millisecond, 0); return err })
}

func BenchmarkFormatDate(b *testing.B) {
	for _, c := range []struct {
		name, pattern string
		options       DateOptions
	}{
		{"iso", "yyyy-MM-dd HH:mm:ss.SSS xxx", DateOptions{}},
		{"words", "EEEE, MMMM do yyyy 'at' h:mm a", DateOptions{Locale: "de-DE"}},
		{"long", "PPPPpp", DateOptions{TimeZone: "Asia/Bangkok"}},
	} {
		b.Run(c.name, func(b *testing.B) {
			bench(b, func() error { _, err := FormatDate(sample, c.pattern, c.options); return err })
		})
	}
}

func BenchmarkFormatRelativeTime(b *testing.B) {
	then := sample.Add(-3 * time.Hour)
	b.Run("number", func(b *testing.B) {
		bench(b, func() error { _, err := FormatRelativeTime(then, sample, RelativeOptions{}); return err })
	})
	b.Run("phrase", func(b *testing.B) {
		then := sample.Add(-25 * time.Hour)
		bench(b, func() error { _, err := FormatRelativeTime(then, sample, RelativeOptions{}); return err })
	})
}

func BenchmarkZone(b *testing.B) {
	b.Run("name", func(b *testing.B) {
		bench(b, func() error { _, err := TimeZoneName(sample, "Europe/Berlin", "en-US", "long"); return err })
	})
	b.Run("offset", func(b *testing.B) {
		bench(b, func() error { _, err := TimeZoneName(sample, "Asia/Bangkok", "en-US", "longOffset"); return err })
	})
	b.Run("inZone", func(b *testing.B) {
		bench(b, func() error {
			_, err := FormatInTimeZone(sample, "Asia/Bangkok", "th-TH", InZoneOptions{"full", "full"})
			return err
		})
	})
}

func BenchmarkCurrencies(b *testing.B) {
	b.Run("supported", func(b *testing.B) {
		bench(b, func() error { IsSupportedCurrency("ZWG"); return nil })
	})
	b.Run("country", func(b *testing.B) {
		bench(b, func() error { _, err := CountryCurrencies("ZW"); return err })
	})
	b.Run("symbol", func(b *testing.B) {
		bench(b, func() error { _, err := CurrencySymbol("EUR", "en-US", ""); return err })
	})
}

func BenchmarkStyles(b *testing.B) {
	ratio, v := benchValue(b, "0.12345"), benchValue(b, "1234567.891")
	for name, f := range map[string]func() error{
		"percent": func() error { _, err := FormatPercent(ratio, "en-US", Options{}); return err },
		"unit": func() error {
			_, err := FormatUnit(v, "kilometer-per-hour", "en-US", Options{})
			return err
		},
		"compact":        func() error { _, err := FormatCompactNumber(v, "en-US", Options{}); return err },
		"currencyName":   func() error { _, err := CurrencyName("EUR", "en-US"); return err },
		"currencyDigits": func() error { _, err := CurrencyDigits("JPY"); return err },
		"normalize":      func() error { _, err := NormalizeCurrency("eur"); return err },
		"bytesBig":       func() error { _, err := ParseBytesBig("1.5 YiB", 0); return err },
		"validDate":      func() error { IsValidDate(sample); return nil },
	} {
		b.Run(name, func(b *testing.B) { bench(b, f) })
	}
}

// BenchmarkFirstUse reads and decodes the data of a locale.
func BenchmarkFirstUse(b *testing.B) {
	defer useTestData()
	for _, tag := range []string{"en-US", "th-TH", "fr-FR", "ar-EG"} {
		b.Run(tag, func(b *testing.B) {
			bench(b, func() error {
				useTestData()
				_, err := localeData(tag)
				return err
			})
		})
	}
}

func heap() (bytes, objects uint64) {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc, m.HeapObjects
}

// BenchmarkRetained reports the heap the data of one locale and of all of them keeps, and
// the time of a garbage collection with all of them loaded.
func BenchmarkRetained(b *testing.B) {
	defer useTestData()
	for _, c := range []struct {
		name string
		tags []string
	}{{"en-US", []string{"en-US"}}, {"all", store.Tags()}} {
		b.Run(c.name, func(b *testing.B) {
			var bytes, objects uint64
			for b.Loop() {
				useTestData()
				beforeBytes, beforeObjects := heap()
				for _, tag := range c.tags {
					if _, err := localeData(tag); err != nil {
						b.Skip(err)
					}
				}
				afterBytes, afterObjects := heap()
				bytes, objects = afterBytes-beforeBytes, afterObjects-beforeObjects
			}
			start := time.Now()
			for range 5 {
				runtime.GC()
			}
			b.ReportMetric(float64(time.Since(start).Microseconds())/5, "gc-µs")
			b.ReportMetric(float64(bytes), "retained-B")
			b.ReportMetric(float64(objects), "retained-objects")
		})
	}
}

// BenchmarkCheckText covers input longer than maxInput bytes, the only kind that is counted.
func BenchmarkCheckText(b *testing.B) {
	for _, c := range []struct{ name, text string }{
		{"accepted three-byte", strings.Repeat("๑", maxInput)},
		{"refused 700k", strings.Repeat("1", 700_000)},
		{"refused three-byte", strings.Repeat("๑", maxInput+1)},
		{"refused 10M", strings.Repeat("1", 10_000_000)},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = checkText(c.text, "en-US")
			}
		})
	}
}
