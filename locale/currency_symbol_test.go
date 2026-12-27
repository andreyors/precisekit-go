package locale

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// formattedSymbol is CurrencySymbol by way of the number format that writes amounts, which
// CurrencySymbol has to agree with.
func formattedSymbol(code, locale, display string) (string, error) {
	code, err := NormalizeCurrency(code)
	if err != nil {
		return "", err
	}
	found, err := localeData(locale)
	if err != nil {
		return "", err
	}
	f := &numberFormat{data: &found.Numbers}
	switch display {
	case "", "symbol":
		return f.symbol(code, "symbol"), nil
	case "narrowSymbol":
		return f.symbol(code, "narrowSymbol"), nil
	case "code":
		return code, nil
	case "name":
		return f.currencyName(code, f.plural(operands{i: 2}), false, false), nil
	}
	return "", badOption("currencyDisplay", display)
}

func sameSymbol(t *testing.T, code, locale, display string) {
	t.Helper()
	got, err := CurrencySymbol(code, locale, display)
	expected, expectedErr := formattedSymbol(code, locale, display)
	if got != expected || (err == nil) != (expectedErr == nil) || err != nil && err.Error() != expectedErr.Error() {
		t.Fatalf("CurrencySymbol(%q, %q, %q) = %q, %v; want %q, %v", code, locale, display, got, err, expected, expectedErr)
	}
}

var symbolDisplays = []string{"", "symbol", "narrowSymbol", "code", "name", "Symbol", "x"}

// The built-in locales and those committed for tests, with every currency each has text for.
func TestCurrencySymbolMatchesTheNumberFormat(t *testing.T) {
	tags := []string{"en-US", "de-DE", "th-TH"}
	files, err := filepath.Glob(filepath.Join("testdata", "localedata", "*.json.gz"))
	if err != nil || len(files) == 0 {
		t.Fatal("no test data", err)
	}
	for _, file := range files {
		tags = append(tags, strings.TrimSuffix(filepath.Base(file), ".json.gz"))
	}
	for _, tag := range tags {
		found, err := localeData(tag)
		if err != nil {
			t.Fatal(err)
		}
		codes := []string{"XYZ", "xyz", "usd", "eUr", "", "US", "USDD", "U1D", "U\u017fD", "\xff\xfe\xfd"}
		for _, currency := range found.Numbers.Currencies {
			codes = append(codes, currency.Key)
		}
		for _, code := range codes {
			for _, display := range symbolDisplays {
				sameSymbol(t, code, tag, display)
				sameSymbol(t, code, strings.ToLower(tag), display)
			}
		}
	}
}

func TestCurrencySymbolErrors(t *testing.T) {
	check := func(code, locale, display string, kind error, text string) {
		t.Helper()
		got, err := CurrencySymbol(code, locale, display)
		if got != "" || !errors.Is(err, kind) || !strings.HasPrefix(err.Error(), text) {
			t.Errorf("CurrencySymbol(%q, %q, %q) = %q, %v; want %q", code, locale, display, got, err, text)
		}
	}
	// The code is checked before the locale, and the locale before the display.
	check("US", "xx", "x", errs.ErrInvalidArgValue, `locale: currency must be a three-letter ISO 4217 code, received "US": `)
	check("\xffSD", "en-US", "", errs.ErrInvalidArgValue, `locale: currency must be a three-letter ISO 4217 code, received "\xffSD": `)
	check("USD", "xx", "x", errs.ErrInvalidArgValue, `locale: unsupported locale "xx": `)
	check("USD", "\xff", "", errs.ErrInvalidArgValue, `locale: unsupported locale "\xff": `)
	check("USD", "en-US", "x", errs.ErrInvalidArgValue, `locale: invalid currencyDisplay "x": `)
	check("USD", "en-US", strings.Repeat("y", 50), errs.ErrInvalidArgValue, `locale: invalid currencyDisplay "`+strings.Repeat("y", 40)+`": `)

	// The data is loaded before the display is checked.
	SetSource(func(context.Context, string) ([]byte, error) { return nil, errors.New("offline") })
	defer useTestData()
	check("USD", "fr", "x", ErrDataUnavailable, `locale: data of "fr": `)
}

func FuzzCurrencySymbol(f *testing.F) {
	for _, display := range symbolDisplays {
		f.Add("eur", "en-US", display)
	}
	f.Add("XYZ", "TH-th", "name")
	f.Add("U\u017fD", "ja", "")
	f.Add("USD", "xx", "\xff")
	f.Fuzz(sameSymbol)
}
