package money

import (
	"cmp"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/locale"
)

// FormatOptions adds how to write an amount for readers. The strings take the values of the
// same options of locale.Options.
type FormatOptions struct {
	Options
	Locale          string // a tag of locale.Supported, default "en-US"
	CurrencyDisplay string
	CurrencySign    string
	UseGrouping     string
}

// Format writes an amount as the locale's currency text, with exactly the currency's
// decimals. It never rounds unless o.Rounding says how.
func Format(amount decimal.Decimal, o FormatOptions) (string, error) {
	units, digits, err := o.amount(amount)
	if err != nil {
		return "", err
	}
	value, err := decimal.New(units, -digits)
	if err != nil {
		return "", err
	}
	return locale.FormatNumber(value, cmp.Or(o.Locale, "en-US"), locale.Options{
		Style:                 "currency",
		Currency:              o.code(),
		CurrencyDisplay:       o.CurrencyDisplay,
		CurrencySign:          o.CurrencySign,
		UseGrouping:           o.UseGrouping,
		MinimumFractionDigits: &digits,
		MaximumFractionDigits: &digits,
	})
}
