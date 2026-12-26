package decimal

import (
	"cmp"
	"fmt"
	"math/big"
	"math/bits"

	"github.com/andreyors/precisekit-go/errs"
)

// RoundingMode says what happens to the digits a rounding drops. The zero value is HalfUp,
// precisekit's default.
type RoundingMode uint8

const (
	HalfUp   RoundingMode = iota // to the nearest; a tie goes away from zero
	HalfDown                     // to the nearest; a tie goes toward zero
	HalfEven                     // to the nearest; a tie goes to the even digit
	Up                           // away from zero
	Down                         // toward zero
	Ceil                         // toward +infinity
	Floor                        // toward -infinity
)

var modeNames = [...]string{"half-up", "half-down", "half-even", "up", "down", "ceil", "floor"}

// ParseRoundingMode reads precisekit's mode names: "half-up", "half-down", "half-even",
// "up", "down", "ceil" and "floor".
func ParseRoundingMode(name string) (RoundingMode, error) {
	for mode, known := range modeNames {
		if name == known {
			return RoundingMode(mode), nil
		}
	}
	return 0, fmt.Errorf("%w: rounding mode %.40q", errs.ErrOutOfRange, name)
}

func checkMode(mode RoundingMode) error {
	if int(mode) >= len(modeNames) {
		return fmt.Errorf("%w: rounding mode %d", errs.ErrOutOfRange, mode)
	}
	return nil
}

// roundsAway reports whether a magnitude with something dropped grows by one. half compares
// the dropped part with half a unit; odd is the parity of what is kept.
func (mode RoundingMode) roundsAway(neg bool, half int, odd bool) bool {
	switch mode {
	case Up:
		return true
	case Down:
		return false
	case Ceil:
		return !neg
	case Floor:
		return neg
	}
	return half > 0 || half == 0 && (mode == HalfUp || mode == HalfEven && odd)
}

// Add returns d + o.
func (d Decimal) Add(o Decimal) (Decimal, error) {
	switch {
	case o.IsZero() && !d.IsZero():
		return d, nil
	case o.IsZero():
		return Decimal{neg: d.neg && o.neg}, nil
	case d.IsZero():
		return o, nil
	}
	if x, y, exp, ok := alignSmall(d, o); ok {
		switch {
		case d.neg == o.neg:
			sum, carry := bits.Add64(x, y, 0)
			return settle(d.neg, newUint128(carry, sum), exp)
		case x > y:
			return settle(d.neg, newUint(x-y), exp)
		case x < y:
			return settle(o.neg, newUint(y-x), exp)
		}
		return Decimal{}, nil
	}
	x, y, exp := align(d, o)
	if d.neg == o.neg {
		return settle(d.neg, new(big.Int).Add(x, y), exp)
	}
	switch x.CmpAbs(y) {
	case 1:
		return settle(d.neg, new(big.Int).Sub(x, y), exp)
	case -1:
		return settle(o.neg, new(big.Int).Sub(y, x), exp)
	}
	return Decimal{}, nil
}

// Sub returns d - o.
func (d Decimal) Sub(o Decimal) (Decimal, error) { return d.Add(o.Neg()) }

// Mul returns d * o.
func (d Decimal) Mul(o Decimal) (Decimal, error) {
	if x, ok := d.small(); ok {
		if y, ok := o.small(); ok {
			hi, lo := bits.Mul64(x, y)
			return settle(d.neg != o.neg, newUint128(hi, lo), d.exp+o.exp)
		}
	}
	return settle(d.neg != o.neg, new(big.Int).Mul(d.magnitude(), o.magnitude()), d.exp+o.exp)
}

// Rem returns the exact remainder of d / o truncated toward zero, with the sign of d.
func (d Decimal) Rem(o Decimal) (Decimal, error) {
	if o.IsZero() {
		return Decimal{}, fmt.Errorf("%w: modulo by zero", errs.ErrDivisionByZero)
	}
	if d.IsZero() {
		return d, nil
	}
	if x, y, exp, ok := alignSmall(d, o); ok {
		return settle(d.neg, newUint(x%y), exp)
	}
	x, y, exp := align(d, o)
	return settle(d.neg, new(big.Int).Rem(x, y), exp)
}

// Round returns d rounded to at most places digits after the point, 0 to MaxExponent.
func (d Decimal) Round(places int, mode RoundingMode) (Decimal, error) {
	if places < 0 || places > MaxExponent {
		return Decimal{}, fmt.Errorf("%w: %d decimal places, want 0 to %d", errs.ErrOutOfRange, places, MaxExponent)
	}
	if err := checkMode(mode); err != nil {
		return Decimal{}, err
	}
	r, dropped := d.dropPlaces(places, mode)
	if !dropped {
		return d, nil
	}
	return settle(r.neg, r.magnitude(), r.exp)
}

// dropPlaces rounds d to places digits after the point for a valid mode, without applying
// the magnitude limit: the carry may pass it. It reports false, and returns d, when there is
// no digit to drop.
func (d Decimal) dropPlaces(places int, mode RoundingMode) (Decimal, bool) {
	drop := -places - d.exp
	if d.IsZero() || drop <= 0 {
		return d, false
	}
	if u, ok := d.small(); ok {
		// A longer drop than a uint64 has digits leaves less than half a unit.
		var kept uint64
		half, exact := -1, false
		if drop < len(uintPow10) {
			unit := uintPow10[drop]
			rest := u % unit
			kept, exact = u/unit, rest == 0
			half = cmp.Compare(rest, unit-rest)
		}
		if !exact && mode.roundsAway(d.neg, half, kept&1 == 1) {
			kept++
		}
		r := Decimal{exp: d.exp + drop, neg: d.neg}
		if kept != 0 {
			r.coef = newUint(kept)
		}
		return r, true
	}
	kept := new(big.Int)
	half, exact := -1, false
	// A longer drop leaves less than a tenth of a unit: below half, and not worth a power of ten.
	if drop <= digitCount(d.coef)+1 {
		unit := pow10(drop)
		rest := new(big.Int)
		kept.QuoRem(d.coef, unit, rest)
		exact = rest.Sign() == 0
		half = rest.Lsh(rest, 1).Cmp(unit)
	}
	if !exact && mode.roundsAway(d.neg, half, kept.Bit(0) == 1) {
		kept.Add(kept, pow10(0))
	}
	return Decimal{coef: kept, exp: d.exp + drop, neg: d.neg}, true
}
