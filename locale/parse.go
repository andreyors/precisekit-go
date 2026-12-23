package locale

import (
	"github.com/andreyors/precisekit-go/decimal"
)

// CurrencyInput says how the money text given to ParseCurrency was written.
type CurrencyInput struct {
	Currency    string
	Display     string // "symbol" (default), "code" or "narrowSymbol"
	Sign        string // "standard" (default) or "accounting"
	AllowCustom bool   // accept three-letter codes that are not legal tender
}

// ParseNumber reads locale decimal text such as "1.234,5". The separators and the grouping
// must be exactly those of the locale; nothing is rounded.
func ParseNumber(text, locale string) (decimal.Decimal, error) {
	var z0 decimal.Decimal
	var z1 error
	return z0, z1
}

// ParsePercent reads a percentage with its sign and returns the ratio: "12%" gives 0.12.
func ParsePercent(text, locale string) (decimal.Decimal, error) {
	var z0 decimal.Decimal
	var z1 error
	return z0, z1
}

// ParseCurrency reads money text written for a known currency; it never guesses one.
func ParseCurrency(text, locale string, input CurrencyInput) (decimal.Decimal, error) {
	var z0 decimal.Decimal
	var z1 error
	return z0, z1
}
