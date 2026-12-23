package money

import (
	"github.com/andreyors/precisekit-go/decimal"
)

type Options struct {
	Currency string

	Rounding *decimal.RoundingMode

	FractionDigits *int
}

const maxDigits = 18
