package locale

import (
	"errors"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

func dec(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func want[T comparable](t *testing.T, got T, err error, expected T) {
	t.Helper()
	if err != nil || got != expected {
		t.Errorf("got %v, %v; want %v", got, err, expected)
	}
}

func wantErr(t *testing.T, err, sentinel error) {
	t.Helper()
	if !errors.Is(err, sentinel) {
		t.Errorf("got error %v, want %v", err, sentinel)
	}
}

// currencyCodes are the legal-tender codes.
func currencyCodes() []string { return strings.Fields(data.SupportedCurrencies) }

// tabled are the locales the property tests draw from: built in, or in testdata.
var tabled = []string{"en-US", "vi-VN", "th-TH"}
