package money

import (
	"github.com/andreyors/precisekit-go/decimal"
)

type FormatOptions struct {
	Options
	Locale          string
	CurrencyDisplay string
	CurrencySign    string
	UseGrouping     string
}

func Format(amount decimal.Decimal, o FormatOptions) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}
