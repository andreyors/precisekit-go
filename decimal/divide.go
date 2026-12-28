package decimal

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/dectext"
)

func checkPrecision(precision int) error {
	if precision < 1 || precision > MaxPrecision {
		return fmt.Errorf("%w: precision %d, want 1 to %d", errs.ErrOutOfRange, precision, MaxPrecision)
	}
	return nil
}

// Quo returns d / o rounded to precision significant digits, 1 to MaxPrecision. A quotient
// that fits is exact.
func (d Decimal) Quo(o Decimal, precision int, mode RoundingMode) (Decimal, error) {
	if err := checkPrecision(precision); err != nil {
		return Decimal{}, err
	}
	if err := checkMode(mode); err != nil {
		return Decimal{}, err
	}
	if o.IsZero() {
		return Decimal{}, fmt.Errorf("%w", errs.ErrDivisionByZero)
	}
	neg := d.neg != o.neg
	if d.IsZero() {
		return Decimal{neg: neg}, nil
	}
	return quo(d, o, neg, precision, mode)
}

// quo divides two non-zero values.
func quo(d, o Decimal, neg bool, precision int, mode RoundingMode) (Decimal, error) {
	// Scale so that the integer quotient has precision+1 or precision+2 digits.
	shift := precision + 1 + digitCount(o.coef) - digitCount(d.coef)
	numerator, denominator := d.coef, o.coef
	if shift > 0 {
		numerator = new(big.Int).Mul(numerator, pow10(shift))
	} else if shift < 0 {
		denominator = new(big.Int).Mul(denominator, pow10(-shift))
	}
	quotient, remainder := new(big.Int).QuoRem(numerator, denominator, new(big.Int))
	exact := remainder.Sign() == 0
	drop := digitCount(quotient) - precision
	unit := pow10(drop)
	kept, rest := quotient.QuoRem(quotient, unit, remainder)
	if rest.Sign() != 0 || !exact {
		half := rest.Lsh(rest, 1).Cmp(unit)
		if half == 0 && !exact {
			half = 1
		}
		if mode.roundsAway(neg, half, kept.Bit(0) == 1) {
			kept.Add(kept, pow10(0))
		}
	}
	return settle(neg, kept, d.exp-o.exp-shift+drop)
}

// Sqrt returns the square root of d rounded half-up to precision significant digits. A
// negative d is errs.ErrOutOfRange; a zero keeps its sign.
func (d Decimal) Sqrt(precision int) (Decimal, error) {
	if err := checkPrecision(precision); err != nil {
		return Decimal{}, err
	}
	switch d.Sign() {
	case -1:
		return Decimal{}, fmt.Errorf("%w: square root of a negative number", errs.ErrOutOfRange)
	case 0:
		return d, nil
	}
	trimmed := d.withoutZeros()
	c, exp := trimmed.coef, trimmed.exp
	if exp%2 != 0 {
		c, exp = new(big.Int).Mul(c, pow10(1)), exp-1
	}
	half := exp / 2
	var root Decimal
	var err error
	if rootDigits := (digitCount(c) + 1) / 2; rootDigits <= precision {
		shift := precision - rootDigits
		scaled := new(big.Int).Mul(c, pow10(2*shift))
		r := isqrt(scaled)
		if scaled.Sub(scaled, new(big.Int).Mul(r, r)).Cmp(r) > 0 {
			r.Add(r, pow10(0))
		}
		root, err = settle(false, r, half-shift)
	} else {
		// The root of c / 100^k is the root of c without its last k digits, and one digit
		// past the precision settles a half-up, so the rest of c is not worked on.
		if k := rootDigits - precision - 1; k > 0 {
			c, half = new(big.Int).Quo(c, pow10(2*k)), half+k
		}
		if root, err = settle(false, isqrt(c), half); err == nil {
			root, err = root.significant(precision)
		}
	}
	if err != nil {
		return Decimal{}, err
	}
	return root.withoutZeros(), nil
}

// isqrt returns floor(sqrt(n)) for n >= 0. It starts from the root of the leading 64 bits
// and doubles the bits of the root with each Newton step, which reads only as many leading
// bits of n as it needs, so that only the last step is as wide as n. big.Int.Sqrt runs every
// step at full width.
func isqrt(n *big.Int) *big.Int {
	if n.IsUint64() {
		return newUint(sqrtUint(n.Uint64()))
	}
	// The root has c+1 bits. After a step a is within one of the root of n >> 2(c-d), which
	// holds its leading d+1 bits; the first d is the largest one below 32.
	c := uint(n.BitLen()-1) / 2
	s := bits.Len(c / 32)
	d := c >> s
	t := new(big.Int).Rsh(n, 2*(c-d))
	a := newUint(sqrtUint(t.Uint64()))
	q, rem := new(big.Int), new(big.Int)
	for s > 0 {
		s--
		e := d
		d = c >> s
		q.QuoRem(t.Rsh(n, 2*c-e-d+1), a, rem)
		a.Lsh(a, d-e-1).Add(a, q)
	}
	if t.Mul(a, a).Cmp(n) > 0 {
		a.Sub(a, pow10(0))
	}
	return a
}

// sqrtUint returns floor(sqrt(u)). The float64 root is never below it, and at most one above.
func sqrtUint(u uint64) uint64 {
	r := min(uint64(math.Sqrt(float64(u))), math.MaxUint32)
	if r*r > u {
		r--
	}
	return r
}

// withoutZeros moves trailing zeros of the coefficient into the exponent, so that they do
// not pile up over repeated multiplications.
func (d Decimal) withoutZeros() Decimal {
	if d.IsZero() || d.coef.Bit(0) == 1 {
		return d
	}
	if u, ok := d.small(); ok {
		n := trailingZeros(u)
		if n > 0 {
			d.coef, d.exp = newUint(u/uintPow10[n]), d.exp+n
		}
		return d
	}
	digits := d.coef.String()
	short := strings.TrimRight(digits, "0")
	if len(short) == len(digits) {
		return d
	}
	return Decimal{coef: dectext.Int(short, ""), exp: d.exp + len(digits) - len(short), neg: d.neg}
}

// significant rounds d half-up to precision significant digits.
func (d Decimal) significant(precision int) (Decimal, error) {
	if d.IsZero() {
		return d, nil
	}
	drop := digitCount(d.coef) - precision
	if drop <= 0 {
		return d, nil
	}
	unit := pow10(drop)
	kept, rest := new(big.Int).QuoRem(d.coef, unit, new(big.Int))
	if rest.Lsh(rest, 1).Cmp(unit) >= 0 {
		kept.Add(kept, pow10(0))
	}
	return settle(d.neg, kept, d.exp+drop)
}

// maxExactBits bounds the coefficient an exact power may build.
const maxExactBits = 1 << 22

// Pow returns d raised to an integer exponent. A precision of 0 asks for the exact value,
// which needs a non-negative exponent; otherwise a result with more digits than precision is
// rounded half-up to them. A fractional exponent, or one beyond the float64 range, is
// errs.ErrInvalidArgValue; 0 to a negative power is errs.ErrDivisionByZero. A negative power
// whose positive power is below 1e-300000 is errs.ErrOverflow. A power too close to a tie to
// be rounded within the width limit (MaxPowWidth, MaxPowWork) is errs.ErrPrecisionLoss.
func (d Decimal) Pow(exponent Decimal, precision int) (Decimal, error) {
	// times sizes the result; whole is the exponent itself, which a float64 may not hold.
	times, err := exponent.times()
	if err != nil {
		return Decimal{}, err
	}
	reciprocal := exponent.Sign() < 0
	if precision == 0 && reciprocal {
		return Decimal{}, fmt.Errorf("%w: a negative exponent needs a precision", errs.ErrInvalidArgValue)
	}
	if precision != 0 {
		if err := checkPrecision(precision); err != nil {
			return Decimal{}, err
		}
	}
	whole := exponent.Abs().BigInt()
	neg := d.neg && whole.Bit(0) == 1
	switch {
	case times == 0:
		return FromInt(1), nil
	case d.IsZero() && reciprocal:
		return Decimal{}, fmt.Errorf("%w: zero to a negative power", errs.ErrDivisionByZero)
	case d.IsZero():
		return Decimal{neg: neg}, nil
	}
	base := d.Abs().withoutZeros()
	if precision != 0 {
		return powRounded(base, whole, reciprocal, neg, precision)
	}
	if times*float64(base.coef.BitLen()-1) > maxExactBits || math.Abs(times*float64(base.exp)) > 4*MaxExponent {
		switch size := times * base.log10(); {
		case size < -MaxExponent-sizeMargin:
			return Decimal{neg: neg}, nil
		case size >= MaxExponent+1+sizeMargin:
			return Decimal{}, tooLarge()
		}
		return Decimal{}, fmt.Errorf("%w: an exact power may not need more than %d coefficient bits or %d decimal places; pass a precision", errs.ErrOverflow, maxExactBits, 4*MaxExponent)
	}
	n := int64(times)
	return settle(neg, new(big.Int).Exp(base.coef, big.NewInt(n), nil), base.exp*int(n))
}

// sizeMargin is far above the float64 error of a size estimate near the magnitude limits, so
// that an estimate alone never turns a power inside them into zero or "too large".
const sizeMargin = 1e-6

// log10 approximates the base-10 logarithm of |d|, for d != 0.
func (d Decimal) log10() float64 {
	// Next to 1 the two terms below cancel to rounding noise; take the logarithm of the
	// exact difference from 1 instead.
	if lead := d.Exponent(); lead == 0 || lead == -1 {
		// The difference of two values this small cannot overflow, and one below the
		// smallest float64 counts as zero.
		difference, _ := d.Abs().Sub(FromInt(1))
		if x, _ := difference.Float64(); math.Abs(x) < 0.5 {
			return math.Log1p(x) / math.Ln10
		}
	}
	digits := d.coef.String()
	lead := digits[:min(len(digits), 17)]
	n, _ := strconv.ParseFloat(lead, 64) // only digits
	return math.Log10(n) + float64(len(digits)-len(lead)+d.exp)
}

// times returns |exponent| as the nearest float64.
func (exponent Decimal) times() (float64, error) {
	if !exponent.IsInteger() {
		return 0, fmt.Errorf("%w: pow exponent must be an integer", errs.ErrInvalidArgValue)
	}
	if exponent.IsZero() {
		return 0, nil
	}
	f, err := exponent.Abs().Float64()
	if err != nil {
		return 0, fmt.Errorf("%w: pow exponent is too large", errs.ErrInvalidArgValue)
	}
	return f, nil
}

// powRounded raises base > 0 to times > 0, or takes the reciprocal of that. Intermediate
// products are cut to a working width, so low never exceeds the true magnitude and high
// stays above it; when both round alike the answer is known, otherwise the width doubles up
// to MaxPowWidth, or less for a long exponent (MaxPowWork). A power whose result or
// reciprocal is exactly a tie is never cut once the width is a few times the precision, so
// exact ties round exactly.
func powRounded(base Decimal, times *big.Int, reciprocal, neg bool, precision int) (Decimal, error) {
	one := FromInt(1)
	guard := digitCount(times)
	errorFactor := new(big.Int).Lsh(times, 2)
	errorFactor.Add(errorFactor, newUint(4))
	finish := func(value Decimal) (Decimal, error) {
		value.neg = neg
		return value, nil
	}
	limit := min(MaxPowWidth, MaxPowWork/times.BitLen())
	for width := precision + guard + 4; ; width = min(width*2, limit) {
		truncated := false
		shrink := func(a, b Decimal) (Decimal, error) {
			product, err := a.Mul(b)
			if err != nil {
				return Decimal{}, err
			}
			if product = product.withoutZeros(); product.IsZero() {
				return product, nil
			}
			drop := digitCount(product.coef) - width
			if drop <= 0 {
				return product, nil
			}
			truncated = true
			return settle(false, new(big.Int).Quo(product.coef, pow10(drop)), product.exp+drop)
		}
		// A base longer than the width is cut once, not multiplied out in full.
		low := one
		square, err := shrink(base, one)
		if err != nil {
			return Decimal{}, err
		}
		for i, bits := 0, times.BitLen(); i < bits; i++ {
			if times.Bit(i) == 1 {
				if low, err = shrink(low, square); err != nil {
					return Decimal{}, err
				}
			}
			if i < bits-1 {
				if square, err = shrink(square, square); err != nil {
					return Decimal{}, err
				}
			}
		}
		// bounded rounds value, or its reciprocal. The reciprocal of an underflowed value
		// is out of range.
		bounded := func(value, divisor Decimal) (Decimal, error) {
			if !reciprocal {
				return value.significant(precision)
			}
			if divisor.IsZero() {
				return Decimal{}, tooLarge()
			}
			return quo(one, divisor, false, precision, HalfUp)
		}
		if !truncated {
			result, err := bounded(low, low)
			if err != nil {
				return Decimal{}, err
			}
			return finish(result)
		}
		if low.IsZero() {
			if reciprocal {
				return Decimal{}, tooLarge()
			}
			return finish(low)
		}
		// The error is counted in units of the last of width digits, so restore the trailing
		// zeros that were dropped; on a shorter coefficient one unit is far too wide.
		coef, exp := low.coef, low.exp
		if short := width - digitCount(coef); short > 0 {
			coef, exp = new(big.Int).Mul(coef, pow10(short)), exp-short
		}
		spread := new(big.Int).Mul(coef, errorFactor)
		spread.Quo(spread, pow10(width-1)).Add(spread, pow10(0)).Add(spread, pow10(0))
		high, err := settle(false, spread.Add(spread, coef), exp)
		if err != nil {
			return Decimal{}, err
		}
		lower, err := bounded(low, high)
		if err != nil {
			return Decimal{}, err
		}
		upper, err := bounded(high, low)
		if err != nil {
			return Decimal{}, err
		}
		if lower.Cmp(upper) == 0 {
			return finish(lower)
		}
		if width >= limit {
			return Decimal{}, fmt.Errorf("%w: the power is too close to a tie to be rounded in %d digits", errs.ErrPrecisionLoss, width)
		}
	}
}
