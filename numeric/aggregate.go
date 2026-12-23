package numeric

import (
	"github.com/andreyors/precisekit-go/decimal"
)

// Sum returns the exact sum of values; none give zero.
func Sum(values []decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// Average returns the mean of values rounded half-up to precision significant digits; none
// give zero.
func Average(values []decimal.Decimal, precision int) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// Median returns the middle value of values, or the mean of the two middle ones; none give
// zero. The argument keeps its order.
func Median(values []decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}
