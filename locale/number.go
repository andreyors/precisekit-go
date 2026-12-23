package locale

import (
	"github.com/andreyors/precisekit-go/decimal"
)

// Options mirrors the options of Intl.NumberFormat, with the same names and string values.
// The zero value of a field is its default.
type Options struct {
	Style           string // "decimal", "percent", "currency" or "unit"
	Currency        string // required by the style "currency"
	CurrencyDisplay string // "symbol", "narrowSymbol", "code" or "name"
	CurrencySign    string // "standard" or "accounting"
	Unit            string // required by the style "unit", e.g. "kilometer-per-hour"
	UnitDisplay     string // "short", "narrow" or "long"
	Notation        string // "standard", "scientific", "engineering" or "compact"
	CompactDisplay  string // "short" or "long"
	SignDisplay     string // "auto", "never", "always", "exceptZero" or "negative"
	UseGrouping     string // "auto", "always", "min2" or "false"

	RoundingMode        string // "halfExpand", "halfEven", "ceil", "floor", "expand", "trunc", "halfCeil", "halfFloor", "halfTrunc"
	RoundingPriority    string // "auto", "morePrecision" or "lessPrecision"
	RoundingIncrement   int    // 1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500 or 5000
	TrailingZeroDisplay string // "auto" or "stripIfInteger"

	// The digit counts are unset when nil, e.g. Options{MaximumFractionDigits: new(0)}.
	MinimumIntegerDigits     *int // 1 to 21
	MinimumFractionDigits    *int // 0 to 100
	MaximumFractionDigits    *int // 0 to 100
	MinimumSignificantDigits *int // 1 to 21
	MaximumSignificantDigits *int // 1 to 21
}

// FormatNumber formats value as Intl.NumberFormat does.
func FormatNumber(value decimal.Decimal, locale string, options Options) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// FormatCompactNumber abbreviates magnitudes, 1200 giving "1.2K", with at most one decimal
// unless the options say otherwise.
func FormatCompactNumber(value decimal.Decimal, locale string, options Options) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// FormatPercent formats a ratio, 0.125 giving "12.5%", with at most two decimals unless the
// options say otherwise.
func FormatPercent(value decimal.Decimal, locale string, options Options) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// FormatCurrency formats an amount of a three-letter currency code, keeping every digit the
// currency shows.
func FormatCurrency(value decimal.Decimal, currency, locale string, options Options) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// FormatUnit formats a value with a unit such as "kilometer-per-hour".
func FormatUnit(value decimal.Decimal, unit, locale string, options Options) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}
