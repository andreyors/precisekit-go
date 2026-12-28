// Package decimal is the exact decimal number of precisekit, built on math/big.
//
// A Decimal is a signed coefficient times a power of ten. Add, Sub, Mul and Rem are exact;
// only Quo, Round, Sqrt and a Pow with a precision round. Zero keeps its sign. Magnitudes
// reach about 1e300000: a larger result is an errs.ErrOverflow, and a non-zero result below
// 1e-300000 silently becomes a signed zero.
package decimal

import (
	"cmp"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"

	"github.com/andreyors/precisekit-go/errs"
)

const (
	// MaxExponent is the largest decimal exponent of the leading digit, in either direction.
	MaxExponent = 300_000
	// MaxPrecision is the most significant digits a rounding operation may be asked for.
	MaxPrecision = 10_000
	// DefaultPrecision is the number of significant digits precisekit divides with.
	DefaultPrecision = 40
	// MaxBigBits bounds a *big.Int argument or result: its magnitude is below 2^MaxBigBits,
	// which is about 7.4e299999.
	MaxBigBits = 996_578
	// MaxPowWidth is the most digits a rounded power is worked in. A power too close to a tie
	// between two results for the width it is allowed is refused.
	MaxPowWidth = 100_000
	// MaxPowWork bounds the width of a rounded power times the bit length of its exponent,
	// one squaring each: from an exponent of 32 on, the width falls below MaxPowWidth. The
	// first pass, a little over the precision, is made whatever the limit. At a high precision
	// and an exponent of about 50 bits or more there may be no second pass, so even a power
	// that is not very close to a tie can be refused.
	MaxPowWork = 500_000
)

// Decimal is an immutable exact decimal number. The zero value is 0. Compare values with
// [Decimal.Equal] or [Decimal.Cmp]; == does not compile.
type Decimal struct {
	_    [0]func() // equal values may hold different pointers, so forbid ==
	coef *big.Int  // magnitude, never changed once set; nil means 0
	exp  int       // power of ten applied to coef
	neg  bool      // sign, also of a zero
}

var zeroInt = new(big.Int)

// magnitude returns the coefficient, which callers must not change.
func (d Decimal) magnitude() *big.Int {
	if d.coef == nil {
		return zeroInt
	}
	return d.coef
}

func tooLarge() error {
	return fmt.Errorf("%w: result exceeds the supported magnitude of about 1e%d", errs.ErrOverflow, MaxExponent)
}

// digitCount returns the number of decimal digits of n >= 0; zero has one.
func digitCount(n *big.Int) int {
	if n.IsUint64() {
		// Setting the low bit keeps the count, and gives zero its one digit.
		u := n.Uint64() | 1
		// 1233/4096 is just above log10(2), so this is the count or one short of it.
		count := bits.Len64(u) * 1233 >> 12
		if count < len(uintPow10) && u >= uintPow10[count] {
			count++
		}
		return count
	}
	// The logarithm of the leading 64 bits settles the count unless n is next to a power of
	// ten, and spares building one. Below 330 bits pow10 is a table lookup.
	if length := n.BitLen(); length >= 330 {
		words := n.Bits()
		last := len(words) - 1
		var top uint64
		for i := range 64 / bits.UintSize {
			top |= uint64(words[last-i]) << (64 - (i+1)*bits.UintSize)
		}
		zeros := bits.LeadingZeros(uint(words[last]))
		top = top<<zeros | uint64(words[last-64/bits.UintSize])>>(bits.UintSize-zeros)
		lg := math.Log10(float64(top)) + float64(length-64)*(math.Ln2/math.Ln10)
		// The error of lg grows with it and stays far below this margin.
		margin := lg * 1e-14
		if whole, frac := math.Modf(lg); frac > margin && frac < 1-margin {
			return int(whole) + 1
		}
	}
	// 2^(bits-1) <= n, so this never exceeds the true count and is at most one short.
	count := int(float64(n.BitLen()-1)*0.30102999566398114) + 1
	if n.CmpAbs(pow10(count)) >= 0 {
		count++
	}
	return count
}

// settle applies the overflow and underflow limits and takes ownership of coef.
func settle(neg bool, coef *big.Int, exp int) (Decimal, error) {
	if coef.Sign() == 0 {
		return Decimal{neg: neg}, nil
	}
	d := Decimal{coef: coef, exp: exp, neg: neg}
	// The leading digit lies between exp and exp + bits/3: skip counting when that is safe.
	if exp >= -MaxExponent && exp+coef.BitLen()/3+1 <= MaxExponent {
		return d, nil
	}
	switch e := d.Exponent(); {
	case e > MaxExponent:
		return Decimal{}, tooLarge()
	case e < -MaxExponent:
		return Decimal{neg: neg}, nil
	}
	return d, nil
}

// New returns coefficient * 10^exponent.
func New(coefficient *big.Int, exponent int) (Decimal, error) {
	exponent = clampExponent(exponent, coefficient.BitLen())
	return settle(coefficient.Sign() < 0, newAbs(coefficient), exponent)
}

// clampExponent keeps the exponent given to New, whose coefficient has bits bits, from
// wrapping around.
func clampExponent(exponent, bits int) int {
	// The coefficient has fewer digits than bits, so an exponent beyond this is out of range
	// whatever they are.
	far := bits + 1_000_000
	return max(-far, min(far, exponent))
}

// FromInt returns n.
func FromInt(n int64) Decimal {
	u := uint64(n)
	if n < 0 {
		u = -u
	}
	return Decimal{coef: newUint(u), neg: n < 0}
}

// FromBig returns n, or errs.ErrOverflow when its magnitude reaches 2^MaxBigBits.
func FromBig(n *big.Int) (Decimal, error) {
	if n.BitLen() > MaxBigBits {
		return Decimal{}, fmt.Errorf("%w: integer of %d bits", errs.ErrOverflow, n.BitLen())
	}
	return Decimal{coef: newAbs(n), neg: n.Sign() < 0}, nil
}

// trimmed appends to buf the digits of the magnitude without trailing zeros, and returns
// them with the exponent that goes with them. d must not be zero.
func (d Decimal) trimmed(buf []byte) ([]byte, int) {
	if u, ok := d.small(); ok {
		buf = strconv.AppendUint(buf, u, 10)
	} else {
		buf = d.coef.Append(buf, 10)
	}
	short := len(buf)
	for buf[short-1] == '0' {
		short--
	}
	return buf[:short], d.exp + len(buf) - short
}

// Sign returns -1, 0 or +1. A negative zero is 0.
func (d Decimal) Sign() int {
	switch {
	case d.magnitude().Sign() == 0:
		return 0
	case d.neg:
		return -1
	}
	return 1
}

// Signbit reports whether d is negative or a negative zero.
func (d Decimal) Signbit() bool { return d.neg }

// IsZero reports whether d is 0 or -0.
func (d Decimal) IsZero() bool { return d.magnitude().Sign() == 0 }

// Exponent returns the power of ten of the leading digit: 0 for 1, 3 for 1234, -2 for 0.012.
// Zero reports 0.
func (d Decimal) Exponent() int {
	if d.IsZero() {
		return 0
	}
	return digitCount(d.coef) - 1 + d.exp
}

// DecimalPlaces returns the number of digits after the point, ignoring trailing zeros.
func (d Decimal) DecimalPlaces() int {
	switch {
	case d.IsZero() || d.exp >= 0:
		return 0
	case d.coef.Bit(0) == 1: // an odd coefficient ends in no zero
		return -d.exp
	}
	if u, ok := d.small(); ok {
		return max(0, -d.exp-trailingZeros(u))
	}
	var buf [48]byte
	_, exp := d.trimmed(buf[:0])
	return max(0, -exp)
}

// IsInteger reports whether d has no fraction.
func (d Decimal) IsInteger() bool { return d.DecimalPlaces() == 0 }

// Abs returns |d|.
func (d Decimal) Abs() Decimal {
	d.neg = false
	return d
}

// Neg returns -d.
func (d Decimal) Neg() Decimal {
	d.neg = !d.neg
	return d
}

// align returns both magnitudes scaled to the smaller of the two exponents. The results
// may be the operands themselves and must not be changed.
func align(a, b Decimal) (x, y *big.Int, exp int) {
	x, y, exp = a.magnitude(), b.magnitude(), a.exp
	switch {
	case a.exp > b.exp:
		x, exp = new(big.Int).Mul(x, pow10(a.exp-b.exp)), b.exp
	case b.exp > a.exp:
		y = new(big.Int).Mul(y, pow10(b.exp-a.exp))
	}
	return x, y, exp
}

// Cmp returns -1, 0 or +1 as d is below, equal to or above o. -0 equals 0.
func (d Decimal) Cmp(o Decimal) int {
	sign := d.Sign()
	if other := o.Sign(); sign != other {
		if sign < other {
			return -1
		}
		return 1
	}
	if sign == 0 {
		return 0
	}
	if d.exp == o.exp {
		return sign * d.coef.Cmp(o.coef)
	}
	if a, b := d.Exponent(), o.Exponent(); a != b {
		if a < b {
			return -sign
		}
		return sign
	}
	if x, y, _, ok := alignSmall(d, o); ok {
		return sign * cmp.Compare(x, y)
	}
	x, y, _ := align(d, o)
	return sign * x.Cmp(y)
}

// Equal reports whether d and o are the same number. The sign of a zero is ignored.
func (d Decimal) Equal(o Decimal) bool { return d.Cmp(o) == 0 }

// BigInt returns d with its fraction dropped, toward zero.
func (d Decimal) BigInt() *big.Int {
	n := new(big.Int)
	switch {
	case d.IsZero():
		return n
	case d.exp >= 0:
		n.Mul(d.coef, pow10(d.exp))
	case -d.exp <= d.Exponent()-d.exp:
		n.Quo(d.coef, pow10(-d.exp))
	}
	if d.neg {
		n.Neg(n)
	}
	return n
}
