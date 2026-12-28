package numeric

import (
	"slices"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/decsum"
)

var sum = decsum.Sum.(func([]decimal.Decimal) (decimal.Decimal, error))

// Sum returns the exact sum of values; none give zero.
func Sum(values []decimal.Decimal) (decimal.Decimal, error) { return sum(values) }

// Average returns the mean of values rounded half-up to precision significant digits; none
// give zero.
func Average(values []decimal.Decimal, precision int) (decimal.Decimal, error) {
	if err := checkPrecision(precision); err != nil {
		return decimal.Decimal{}, err
	}
	if len(values) == 0 {
		return decimal.Decimal{}, nil
	}
	total, err := Sum(values)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return Divide(total, decimal.FromInt(int64(len(values))), precision)
}

// Median returns the middle value of values, or the mean of the two middle ones; none give
// zero. The argument keeps its order.
func Median(values []decimal.Decimal) (decimal.Decimal, error) {
	if len(values) == 0 {
		return decimal.Decimal{}, nil
	}
	sorted := slices.Clone(values)
	slices.SortStableFunc(sorted, decimal.Decimal.Cmp)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle], nil
	}
	sum, err := sorted[middle-1].Add(sorted[middle])
	if err != nil {
		return decimal.Decimal{}, err
	}
	return sum.Mul(half)
}
