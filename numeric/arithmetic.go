package numeric

import (
	"fmt"
	"math"
	"strconv"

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
	d, err := decimal.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func checkPrecision(precision int) error {
	if precision < 1 || precision > decimal.MaxPrecision {
		return fmt.Errorf("%w: precision %d, want 1 to %d", errs.ErrOutOfRange, precision, decimal.MaxPrecision)
	}
	return nil
}

// Multiply returns a * b. Unlike the method it reports errs.ErrUnderflow when two non-zero
// factors give a product too small to hold.
func Multiply(a, b decimal.Decimal) (decimal.Decimal, error) {
	product, err := a.Mul(b)
	if err == nil && product.IsZero() && !a.IsZero() && !b.IsZero() {
		return decimal.Decimal{}, errResultTooTiny
	}
	return product, err
}

// Divide returns a / b rounded half-up to precision significant digits. A quotient too small
// to hold is errs.ErrUnderflow.
func Divide(a, b decimal.Decimal, precision int) (decimal.Decimal, error) {
	quotient, err := a.Quo(b, precision, decimal.HalfUp)
	if err == nil && quotient.IsZero() && !a.IsZero() {
		return decimal.Decimal{}, errResultTooTiny
	}
	return quotient, err
}

// Power returns base raised to an integer exponent. An integer base with a non-negative
// exponent is exact whatever the precision; any other result is rounded half-up to
// precision significant digits.
func Power(base, exponent decimal.Decimal, precision int) (decimal.Decimal, error) {
	var none decimal.Decimal
	if err := checkPrecision(precision); err != nil {
		return none, err
	}
	if !exponent.IsInteger() {
		return none, fmt.Errorf("%w: exponent", errs.ErrNotInteger)
	}
	negative := exponent.Sign() < 0
	odd := !exponent.IsZero() && lastBit(exponent)
	one := decimal.FromInt(1)
	switch {
	case base.IsZero() && negative:
		return none, fmt.Errorf("%w: zero to a negative power", errs.ErrDivisionByZero)
	case base.IsZero() && exponent.IsZero():
		return one, nil
	case base.IsZero():
		return none, nil
	case base.Abs().Cmp(one) == 0:
		if base.Signbit() && odd {
			return one.Neg(), nil
		}
		return one, nil
	case exponent.IsZero():
		return one, nil
	}
	// Refuse results of about a million digits before doing any work.
	times, err := exponent.Float64()
	if err != nil {
		times = math.Inf(exponent.Sign())
	}
	size := log10Abs(base)
	if math.Abs(times)*math.Abs(size) > decimal.MaxExponent+1 {
		if (size > 0) == (times > 0) {
			return none, fmt.Errorf("%w: result exceeds 1e%d", errs.ErrOverflow, decimal.MaxExponent)
		}
		return none, errResultTooTiny
	}
	if base.IsInteger() && !negative {
		precision = 0
	}
	result, err := base.Pow(exponent, precision)
	if err == nil && result.IsZero() {
		return none, errResultTooTiny
	}
	return result, err
}

// lastBit reports whether the non-zero integer d is odd.
func lastBit(d decimal.Decimal) bool {
	s := d.String()
	return (s[len(s)-1]-'0')%2 == 1
}

// log10Abs approximates the base-10 logarithm of |d| from its first 17 digits.
func log10Abs(d decimal.Decimal) float64 {
	digits := make([]byte, 0, 19)
	for _, c := range []byte(d.Abs().String()) {
		if c == '.' || c == '0' && len(digits) == 0 {
			continue
		}
		digits = append(digits, c)
		if len(digits) == 1 {
			digits = append(digits, '.')
		}
		if len(digits) == 18 {
			break
		}
	}
	mantissa, _ := strconv.ParseFloat(string(digits), 64) // one digit, a point, digits
	return float64(d.Exponent()) + math.Log10(mantissa)
}

// Percentage returns value as a percentage of total; a total of zero gives zero.
func Percentage(value, total decimal.Decimal, precision int) (decimal.Decimal, error) {
	if err := checkPrecision(precision); err != nil {
		return decimal.Decimal{}, err
	}
	if total.IsZero() {
		return decimal.Decimal{}, nil
	}
	scaled, err := value.Mul(hundred)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return Divide(scaled, total, precision)
}

// PercentageChange returns how much to differs from from, in percent of |from|. A from of
// zero is errs.ErrDivisionByZero.
func PercentageChange(from, to decimal.Decimal, precision int) (decimal.Decimal, error) {
	var none decimal.Decimal
	if err := checkPrecision(precision); err != nil {
		return none, err
	}
	if from.IsZero() {
		return none, fmt.Errorf("%w: from must not be zero", errs.ErrDivisionByZero)
	}
	change, err := to.Sub(from)
	if err != nil {
		return none, err
	}
	if change, err = change.Mul(hundred); err != nil {
		return none, err
	}
	return change.Quo(from.Abs(), precision, decimal.HalfUp)
}

// Clamp returns value limited to the range from low to high. A low above high is
// errs.ErrOutOfRange.
func Clamp(value, low, high decimal.Decimal) (decimal.Decimal, error) {
	switch {
	case low.Cmp(high) > 0:
		return decimal.Decimal{}, fmt.Errorf("%w: min must not exceed max", errs.ErrOutOfRange)
	case value.Cmp(low) < 0:
		return low, nil
	case value.Cmp(high) > 0:
		return high, nil
	}
	return value, nil
}

// PercentToRate turns 7 (percent) into 0.07.
func PercentToRate(percent decimal.Decimal) (decimal.Decimal, error) { return percent.Mul(hundredth) }

// RateToPercent turns 0.07 into 7.
func RateToPercent(rate decimal.Decimal) (decimal.Decimal, error) { return rate.Mul(hundred) }

// BasisPointsToRate turns 25 (basis points) into 0.0025.
func BasisPointsToRate(points decimal.Decimal) (decimal.Decimal, error) {
	return points.Mul(tenThousandth)
}

// RateToBasisPoints turns 0.0025 into 25.
func RateToBasisPoints(rate decimal.Decimal) (decimal.Decimal, error) { return rate.Mul(tenThousand) }
