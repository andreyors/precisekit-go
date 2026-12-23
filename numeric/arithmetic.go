package numeric

import (
	"fmt"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

// The functions here are the parts of precisekit's math module that do more than the method
// of the same name on decimal.Decimal. A precision is the number of significant digits of a
// quotient that does not terminate, 1 to decimal.MaxPrecision; precisekit's default is
// decimal.DefaultPrecision.

var (
	hundred          = decimal.FromInt(100)
	tenThousand      = decimal.FromInt(10_000)
	hundredth        = mustParse("0.01")
	tenThousandth    = mustParse("0.0001")
	half             = mustParse("0.5")
	errResultTooTiny = fmt.Errorf("%w: result is below 1e-%d", errs.ErrUnderflow, decimal.MaxExponent)
)

func mustParse(s string) decimal.Decimal {
	return *new(decimal.Decimal)
}

func checkPrecision(precision int) error {
	return *new(error)
}

// Multiply returns a * b. Unlike the method it reports errs.ErrUnderflow when two non-zero
// factors give a product too small to hold.
func Multiply(a, b decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// Divide returns a / b rounded half-up to precision significant digits. A quotient too small
// to hold is errs.ErrUnderflow.
func Divide(a, b decimal.Decimal, precision int) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// Power returns base raised to an integer exponent. An integer base with a non-negative
// exponent is exact whatever the precision; any other result is rounded half-up to
// precision significant digits.
func Power(base, exponent decimal.Decimal, precision int) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// lastBit reports whether the non-zero integer d is odd.
func lastBit(d decimal.Decimal) bool {
	return *new(bool)
}

// log10Abs approximates the base-10 logarithm of |d| from its first 17 digits.
func log10Abs(d decimal.Decimal) float64 {
	return *new(float64)
}

// Percentage returns value as a percentage of total; a total of zero gives zero.
func Percentage(value, total decimal.Decimal, precision int) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// PercentageChange returns how much to differs from from, in percent of |from|. A from of
// zero is errs.ErrDivisionByZero.
func PercentageChange(from, to decimal.Decimal, precision int) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// Clamp returns value limited to the range from low to high. A low above high is
// errs.ErrOutOfRange.
func Clamp(value, low, high decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// PercentToRate turns 7 (percent) into 0.07.
func PercentToRate(percent decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// RateToPercent turns 0.07 into 7.
func RateToPercent(rate decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// BasisPointsToRate turns 25 (basis points) into 0.0025.
func BasisPointsToRate(points decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}

// RateToBasisPoints turns 0.0025 into 25.
func RateToBasisPoints(rate decimal.Decimal) (decimal.Decimal, error) {
	return *new(decimal.Decimal), *new(error)
}
