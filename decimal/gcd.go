package decimal

import (
	"fmt"
	"math/big"

	"github.com/andreyors/precisekit-go/errs"
)

// maxScale is the most decimal places GCD and LCM scale to integers.
const maxScale = 1_000

// GCD returns the greatest common divisor of a and b, which may have fractions: the GCD of
// 0.5 and 0.25 is 0.25. Signs are ignored. More than 1000 decimal places is
// errs.ErrOutOfRange.
func GCD(a, b Decimal) (Decimal, error) {
	x, y, places, err := toIntegers(a, b)
	if err != nil {
		return Decimal{}, err
	}
	return New(x.GCD(nil, nil, x, y), -places)
}

// LCM returns the least common multiple of a and b, or 0 when either is 0. Fractions are
// allowed, as in GCD.
func LCM(a, b Decimal) (Decimal, error) {
	x, y, places, err := toIntegers(a, b)
	if err != nil {
		return Decimal{}, err
	}
	// The GCD is 0 only when both are, and one zero makes the product 0.
	multiple := new(big.Int).GCD(nil, nil, x, y)
	if multiple.Sign() != 0 {
		multiple.Mul(multiple.Quo(x, multiple), y)
	}
	return New(multiple, -places)
}

// toIntegers scales |a| and |b| by the same power of ten so that both are integers.
func toIntegers(a, b Decimal) (x, y *big.Int, places int, err error) {
	places = max(a.DecimalPlaces(), b.DecimalPlaces())
	if places > maxScale {
		return nil, nil, 0, fmt.Errorf("%w: %d decimal places, at most %d", errs.ErrOutOfRange, places, maxScale)
	}
	for _, d := range []Decimal{a, b} {
		// The original reports this case as a bad argument value, not as an overflow.
		if !d.IsZero() && d.Exponent()+places > MaxExponent {
			return nil, nil, 0, fmt.Errorf("%w: argument too large for %d decimal places", errs.ErrInvalidArgValue, places)
		}
	}
	return scaled(a, places), scaled(b, places), places, nil
}

// scaled returns |d| * 10^places.
func scaled(d Decimal, places int) *big.Int {
	d.exp += places
	return d.Abs().BigInt()
}
