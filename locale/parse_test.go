package locale

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func TestParse(t *testing.T) {
	t.Run("Given localized text, When parsed, Then canonical decimal text results", func(t *testing.T) {
		got, err := ParseNumber("1.234,50", "vi-VN")
		want(t, got.String(), err, "1234.5")
		got, err = ParsePercent("12%", "en-US")
		want(t, got.String(), err, "0.12")
		got, err = ParseCurrency("($1.00)", "en-US", CurrencyInput{Currency: "USD", Sign: "accounting"})
		want(t, got.String(), err, "-1")
		got, err = ParseCurrency("XYZ\u00a01", "en-US", CurrencyInput{Currency: "XYZ", Display: "code", AllowCustom: true})
		want(t, got.String(), err, "1")
	})
	t.Run("Given text that is not exactly the locale's form, When parsed, Then it is rejected", func(t *testing.T) {
		for _, text := range []string{"", "1,2345", "12,34", "1.000.000,25", "1e5", "+5", "5."} {
			_, err := ParseNumber(text, "en-US")
			wantErr(t, err, errs.ErrInvalidFormat)
		}
		_, err := ParsePercent("12", "en-US")
		wantErr(t, err, errs.ErrInvalidFormat)
		_, err = ParseCurrency("1", "en-US", CurrencyInput{Currency: "USD"})
		wantErr(t, err, errs.ErrInvalidFormat)
	})
	t.Run("Given bad arguments, When parsed, Then the matching error is returned", func(t *testing.T) {
		_, err := ParseNumber("1", "")
		wantErr(t, err, errs.ErrInvalidArgType)
		_, err = ParseNumber("1", "xx-XX")
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = ParseCurrency("1", "en-US", CurrencyInput{Currency: "XYZ"})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = ParseCurrency("1", "en-US", CurrencyInput{Currency: "USD", Display: "name"})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = ParseCurrency("1", "en-US", CurrencyInput{Currency: "USD", Sign: "x"})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = ParseNumber(strings.Repeat("1", 600_101), "en-US")
		if err == nil {
			t.Error("over-long text was accepted")
		}
	})
}

func TestParseParity(t *testing.T) {
	replay(t, []parityCall{
		{"parseLocalizedNumber", 1608, paritytest.Unreadable(t, "ERR_OUT_OF_RANGE", 476, func(a []json.RawMessage) (any, error, bool) {
			return parsed(ParseNumber(unmarshal[string](t, a[0]), options[struct{ Locale string }](t, a, 1).Locale))
		})},
		{"parseLocalizedPercent", 1605, paritytest.Unreadable(t, "ERR_OUT_OF_RANGE", 538, func(a []json.RawMessage) (any, error, bool) {
			return parsed(ParsePercent(unmarshal[string](t, a[0]), options[struct{ Locale string }](t, a, 1).Locale))
		})},
		{"parseLocalizedCurrency", 4710, paritytest.Unreadable(t, "ERR_OUT_OF_RANGE", 1095, func(a []json.RawMessage) (any, error, bool) {
			o := options[struct {
				Locale, Currency, CurrencyDisplay, CurrencySign string
				AllowCustomCurrency                             bool
			}](t, a, 1)
			return parsed(ParseCurrency(unmarshal[string](t, a[0]), o.Locale,
				CurrencyInput{o.Currency, o.CurrencyDisplay, o.CurrencySign, o.AllowCustomCurrency}))
		})},
	})
}
