package locale

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func TestFormatNumber(t *testing.T) {
	t.Run("Given each supported locale, When a number is formatted, Then its separators are used", func(t *testing.T) {
		for tag, expected := range map[string]string{
			"en-US": "1,234,567.891", "vi-VN": "1.234.567,891", "th-TH": "1,234,567.891", "VI-vn": "1.234.567,891",
		} {
			got, err := FormatNumber(dec(t, "1234567.891"), tag, Options{})
			want(t, got, err, expected)
		}
	})
	t.Run("Given compact, percent and unit styles, When formatted, Then Intl's text results", func(t *testing.T) {
		got, err := FormatCompactNumber(dec(t, "1200"), "en-US", Options{})
		want(t, got, err, "1.2K")
		got, err = FormatCompactNumber(dec(t, "-54000000"), "vi-VN", Options{CompactDisplay: "long"})
		want(t, got, err, "-54 triệu")
		got, err = FormatPercent(dec(t, "0.125"), "en-US", Options{})
		want(t, got, err, "12.5%")
		got, err = FormatUnit(dec(t, "1"), "hectare", "en-US", Options{UnitDisplay: "long"})
		want(t, got, err, "1 hectare")
		got, err = FormatUnit(dec(t, "12"), "kilometer-per-hour", "en-US", Options{})
		want(t, got, err, "12 km/h")
	})
	t.Run("Given digit limits, When a value needs rounding, Then the rounding options apply", func(t *testing.T) {
		got, err := FormatNumber(dec(t, "2.5"), "en-US", Options{MaximumFractionDigits: new(0)})
		want(t, got, err, "3")
		got, err = FormatNumber(dec(t, "2.5"), "en-US", Options{MaximumFractionDigits: new(0), RoundingMode: "halfEven"})
		want(t, got, err, "2")
		got, err = FormatNumber(dec(t, "123456789012345678901234567890.123456789"), "en-US", Options{})
		want(t, got, err, "123,456,789,012,345,678,901,234,567,890.123")
	})
	t.Run("Given another locale, When formatting, Then it is rejected without a fallback", func(t *testing.T) {
		for _, tag := range []string{"", "xx-XX", "xx", "en-ZZ", "en_US"} {
			_, err := FormatNumber(dec(t, "1"), tag, Options{})
			wantErr(t, err, errs.ErrInvalidArgValue)
		}
		if !slices.Equal(Supported(), []string{"en-US", "vi-VN", "th-TH"}) {
			t.Errorf("Supported() = %v", Supported())
		}
	})
	t.Run("Given a bad option, When formatting, Then the matching error is returned", func(t *testing.T) {
		_, err := FormatNumber(dec(t, "1"), "en-US", Options{Notation: "x"})
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = FormatNumber(dec(t, "1"), "en-US", Options{MaximumFractionDigits: new(101)})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = FormatNumber(dec(t, "1"), "en-US", Options{Style: "currency"})
		wantErr(t, err, errs.ErrInvalidArgType)
		_, err = FormatNumber(dec(t, "1"), "en-US", Options{Style: "unit"})
		wantErr(t, err, errs.ErrInvalidArgType)
		_, err = FormatUnit(dec(t, "1"), "parsec", "en-US", Options{})
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

func TestCurrency(t *testing.T) {
	t.Run("Given an amount, When formatted as money, Then each locale places the currency", func(t *testing.T) {
		got, err := FormatCurrency(dec(t, "1234.5"), "usd", "en-US", Options{})
		want(t, got, err, "$1,234.50")
		got, err = FormatCurrency(dec(t, "1000"), "VND", "vi-VN", Options{})
		want(t, got, err, "1.000\u00a0₫")
		got, err = FormatCurrency(dec(t, "-5"), "THB", "en-US", Options{CurrencySign: "accounting"})
		want(t, got, err, "(THB\u00a05.00)")
	})
	t.Run("Given a code, When its names are asked, Then they are localized", func(t *testing.T) {
		got, err := CurrencyName("usd", "en-US")
		want(t, got, err, "US Dollar")
		got, err = CurrencySymbol("THB", "en-US", "")
		want(t, got, err, "THB")
		got, err = CurrencySymbol("THB", "en-US", "narrowSymbol")
		want(t, got, err, "฿")
		got, err = CurrencyName("XYZ", "th-TH")
		want(t, got, err, "XYZ")
	})
	t.Run("Given a region, When its currencies are listed, Then legal tender is returned", func(t *testing.T) {
		got, err := CountryCurrencies("th")
		if err != nil || !slices.Equal(got, []string{"THB"}) {
			t.Errorf("got %v, %v", got, err)
		}
		got, err = CountryCurrencies("ZZ")
		if err != nil || len(got) != 0 {
			t.Errorf("got %v, %v", got, err)
		}
	})
	t.Run("Given what a money formatter needs, When asked, Then digits and support are known", func(t *testing.T) {
		for code, digits := range map[string]int{"USD": 2, "VND": 0, "KWD": 3, "CLF": 4, "XYZ": 2} {
			got, err := CurrencyDigits(code)
			want(t, got, err, digits)
		}
		want(t, IsSupportedCurrency("USD"), nil, true)
		want(t, IsSupportedCurrency("XYZ"), nil, false)
		got, err := NormalizeCurrency("thb")
		want(t, got, err, "THB")
	})
	t.Run("Given a malformed code or region, When used, Then it is rejected", func(t *testing.T) {
		for _, code := range []string{"", "US", "USDD", "12A"} {
			_, err := NormalizeCurrency(code)
			wantErr(t, err, errs.ErrInvalidArgValue)
			_, err = CurrencyDigits(code)
			wantErr(t, err, errs.ErrInvalidArgValue)
			_, err = CurrencyName(code, "en-US")
			wantErr(t, err, errs.ErrInvalidArgValue)
			_, err = CurrencySymbol(code, "en-US", "")
			wantErr(t, err, errs.ErrInvalidArgValue)
			_, err = FormatCurrency(dec(t, "1"), code, "en-US", Options{})
			wantErr(t, err, errs.ErrInvalidArgValue)
		}
		_, err := CountryCurrencies("USA")
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = CurrencyName("USD", "xx-XX")
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = CurrencySymbol("USD", "en-US", "x")
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

func TestFormatParity(t *testing.T) {
	replay(t, []parityCall{
		{"formatNumber", 4436, leftOut(t, "infinity for an exact number", "formatNumber", 26, printsInfinity, finiteNumbers(formatter(t, 1, func(v decimal.Decimal, s []string, o Options) (string, error) {
			return FormatNumber(v, s[0], o)
		})))},
		{"formatCompactNumber", 1605, leftOut(t, "infinity for an exact number", "formatCompactNumber", 19, printsInfinity, formatter(t, 1, func(v decimal.Decimal, s []string, o Options) (string, error) {
			return FormatCompactNumber(v, s[0], o)
		}))},
		{"formatPercent", 1101, leftOut(t, "infinity for an exact number", "formatPercent", 9, printsInfinity, formatter(t, 1, func(v decimal.Decimal, s []string, o Options) (string, error) {
			return FormatPercent(v, s[0], o)
		}))},
		{"formatCurrency", 4979, leftOut(t, "infinity for an exact number", "formatCurrency", 31, printsInfinity, formatter(t, 2, func(v decimal.Decimal, s []string, o Options) (string, error) {
			return FormatCurrency(v, s[0], s[1], o)
		}))},
		{"formatUnit", 3078, leftOut(t, "infinity for an exact number", "formatUnit", 8, printsInfinity, formatter(t, 2, func(v decimal.Decimal, s []string, o Options) (string, error) {
			return FormatUnit(v, s[0], s[1], o)
		}))},
		{"getCurrencyName", 507, func(a []json.RawMessage) (any, error, bool) {
			got, err := CurrencyName(unmarshal[string](t, a[0]), unmarshal[string](t, a[1]))
			return got, err, true
		}},
		{"getCurrencySymbol", 1077, func(a []json.RawMessage) (any, error, bool) {
			display := ""
			if len(a) > 2 {
				display = unmarshal[string](t, a[2])
			}
			got, err := CurrencySymbol(unmarshal[string](t, a[0]), unmarshal[string](t, a[1]), display)
			return got, err, true
		}},
		{"getCountryCurrencies", 691, func(a []json.RawMessage) (any, error, bool) {
			got, err := CountryCurrencies(unmarshal[string](t, a[0]))
			return got, err, true
		}},
	})
}

// printsInfinity reports a result that shows an exact input as infinity.
func printsInfinity(_ []json.RawMessage, ok string) bool { return strings.Contains(ok, "∞") }
