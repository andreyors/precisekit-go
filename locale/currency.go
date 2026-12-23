package locale

import (
	"fmt"
	"slices"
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
	return len(code) == 3 && slices.Contains(strings.Fields(data.SupportedCurrencies), code)
}

// CountryCurrencies returns the legal-tender codes of a two-letter region, or none.
func CountryCurrencies(region string) ([]string, error) {
	if !letters(region, 2) {
		return nil, fmt.Errorf("locale: region must be a two-letter code, received %.40q: %w", region, errs.ErrInvalidArgValue)
	}
	region = strings.ToUpper(region)
	for _, entry := range strings.Fields(data.CountryCurrencies) {
		if name, codes, _ := strings.Cut(entry, ":"); name == region {
			return strings.Split(codes, "|"), nil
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

// The columns of data.CurrencyNames.
const (
	symbolColumn = iota
	narrowColumn
	singularColumn
	pluralColumn
	nameColumn
)

// currencyText returns one column of a currency's names, or the code itself.
func currencyText(locale, code string, column int) string {
	if text := data.CurrencyNames[locale][code][column]; text != "" {
		return text
	}
	return code
}

// CurrencySymbol returns the symbol of a currency in a locale. display is "symbol" (the
// default when empty) or "narrowSymbol". Symbols can be ambiguous.
func CurrencySymbol(code, locale, display string) (string, error) {
	code, err := NormalizeCurrency(code)
	if err != nil {
		return "", err
	}
	if locale, err = resolve(locale); err != nil {
		return "", err
	}
	switch display {
	case "", "symbol":
		return currencyText(locale, code, symbolColumn), nil
	case "narrowSymbol":
		return currencyText(locale, code, narrowColumn), nil
	case "code":
		return code, nil
	case "name":
		return currencyText(locale, code, pluralColumn), nil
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
	if locale, err = resolve(locale); err != nil {
		return "", err
	}
	return currencyText(locale, code, nameColumn), nil
}
