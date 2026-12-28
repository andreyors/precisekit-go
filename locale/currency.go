package locale

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

// NormalizeCurrency returns code upper-cased. Any three ASCII letters are accepted, so
// custom and unassigned codes such as "XYZ" pass.
func NormalizeCurrency(code string) (string, error) {
	if !letters(code, 3) {
		return "", fmt.Errorf("locale: currency must be a three-letter ISO 4217 code, received %.40q: %w", code, errs.ErrInvalidArgValue)
	}
	return strings.ToUpper(code), nil
}

// letters reports whether s is exactly n ASCII letters.
func letters(s string, n int) bool {
	return len(s) == n && !strings.ContainsFunc(s, func(r rune) bool { return r|0x20 < 'a' || r|0x20 > 'z' })
}

// IsSupportedCurrency reports whether code, in upper case, is an active legal-tender code.
func IsSupportedCurrency(code string) bool {
	// The list is of three letters and a space each, so a code starts at a multiple of four.
	return len(code) == 3 && strings.Index(data.SupportedCurrencies, code)%4 == 0
}

// CountryCurrencies returns the legal-tender codes of a two-letter region, or none.
func CountryCurrencies(region string) ([]string, error) {
	if !letters(region, 2) {
		return nil, fmt.Errorf("locale: region must be a two-letter code, received %.40q: %w", region, errs.ErrInvalidArgValue)
	}
	region = strings.ToUpper(region)
	// The table is "region:code|code" entries in the order of their regions, so it is halved
	// until the entry is met. lo and hi are always where entries start.
	table := data.CountryCurrencies
	for lo, hi := 0, len(table); lo < hi; {
		at := strings.LastIndexByte(table[:lo+(hi-lo)/2], ' ') + 1
		entry, _, _ := strings.Cut(table[at:], " ")
		switch name := entry[:2]; {
		case name < region:
			lo = at + len(entry) + 1
		case name > region:
			hi = at
		default:
			return strings.Split(entry[3:], "|"), nil
		}
	}
	return []string{}, nil
}

// CurrencyDigits returns the number of decimals a currency is shown with.
func CurrencyDigits(code string) (int, error) {
	code, err := NormalizeCurrency(code)
	if err != nil {
		return 0, err
	}
	return currencyDigits(code), nil
}

func currencyDigits(code string) int {
	if digits, ok := data.CurrencyDigits[code]; ok {
		return digits
	}
	return 2
}

// localeCurrencies formats by the currency data of a locale.
func localeCurrencies(locale string) (numberFormat, error) {
	found, err := localeData(locale)
	if err != nil {
		return numberFormat{}, err
	}
	return numberFormat{data: &found.Numbers}, nil
}

// CurrencySymbol returns the symbol of a currency in a locale. display is "symbol" (the
// default when empty) or "narrowSymbol". Symbols can be ambiguous.
func CurrencySymbol(code, locale, display string) (string, error) {
	code, err := NormalizeCurrency(code)
	if err != nil {
		return "", err
	}
	// Not by localeCurrencies: clearing and copying a whole number format takes longer than
	// finding the symbol.
	found, err := localeData(locale)
	if err != nil {
		return "", err
	}
	switch display {
	case "", "symbol":
		return currencySymbol(&found.Numbers, code, "symbol"), nil
	case "narrowSymbol":
		return currencySymbol(&found.Numbers, code, "narrowSymbol"), nil
	case "code":
		return code, nil
	case "name":
		// The name as it follows a two.
		f := numberFormat{data: &found.Numbers}
		return f.currencyName(code, f.plural(operands{i: 2}), false, false), nil
	}
	return "", badOption("currencyDisplay", display)
}

// CurrencyName returns the display name of a currency, such as "US Dollar", or the code when
// there is no name for it.
func CurrencyName(code, locale string) (string, error) {
	code, err := NormalizeCurrency(code)
	if err != nil {
		return "", err
	}
	f, err := localeCurrencies(locale)
	if err != nil {
		return "", err
	}
	return cmp.Or(f.data.Currencies.Of(code).Name, code), nil
}
