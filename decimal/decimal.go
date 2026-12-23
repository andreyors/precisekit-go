// Package decimal is the exact decimal number of precisekit, built on math/big.
//
// A Decimal is a signed coefficient times a power of ten. Add, Sub, Mul and Rem are exact;
// only Quo, Round, Sqrt and a Pow with a precision round. Zero keeps its sign. Magnitudes
// reach about 1e300000: a larger result is an errs.ErrOverflow, and a non-zero result below
// 1e-300000 silently becomes a signed zero.
package decimal

import (
	"math/big"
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
)

// Decimal is an immutable exact decimal number. The zero value is 0.
type Decimal struct {
	coef *big.Int // magnitude, never changed once set; nil means 0
	exp  int      // power of ten applied to coef
	neg  bool     // sign, also of a zero
}

var zeroInt = new(big.Int)

// magnitude returns the coefficient, which callers must not change.
func (d Decimal) magnitude() *big.Int {
	return new(big.Int)
}

func tooLarge() error {
	return *new(error)
}

// pow10 returns 10^n for n >= 0.
func pow10(n int) *big.Int {
	return new(big.Int)
}

// digitCount returns the number of decimal digits of n >= 0; zero has one.
func digitCount(n *big.Int) int {
	return *new(int)
}

// settle applies the overflow and underflow limits and takes ownership of coef.
func settle(neg bool, coef *big.Int, exp int) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// New returns coefficient * 10^exponent.
func New(coefficient *big.Int, exponent int) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// FromInt returns n.
func FromInt(n int64) Decimal {
	return *new(Decimal)
}

// FromBig returns n, or errs.ErrOverflow when its magnitude reaches 2^MaxBigBits.
func FromBig(n *big.Int) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// trimmed returns the digits of the magnitude without trailing zeros and the exponent that
// goes with them. d must not be zero.
func (d Decimal) trimmed() (string, int) {
	return *new(string), *new(int)
}

// Sign returns -1, 0 or +1. A negative zero is 0.
func (d Decimal) Sign() int {
	return *new(int)
}

// Signbit reports whether d is negative or a negative zero.
func (d Decimal) Signbit() bool {
	return *new(bool)
}

// IsZero reports whether d is 0 or -0.
func (d Decimal) IsZero() bool {
	return *new(bool)
}

// Exponent returns the power of ten of the leading digit: 0 for 1, 3 for 1234, -2 for 0.012.
// Zero reports 0.
func (d Decimal) Exponent() int {
	return *new(int)
}

// DecimalPlaces returns the number of digits after the point, ignoring trailing zeros.
func (d Decimal) DecimalPlaces() int {
	return *new(int)
}

// IsInteger reports whether d has no fraction.
func (d Decimal) IsInteger() bool {
	return *new(bool)
}

// Abs returns |d|.
func (d Decimal) Abs() Decimal {
	return *new(Decimal)
}

// Neg returns -d.
func (d Decimal) Neg() Decimal {
	return *new(Decimal)
}

// align returns both magnitudes scaled to the smaller of the two exponents. The results
// may be the operands themselves and must not be changed.
func align(a, b Decimal) (x, y *big.Int, exp int) {
	return new(big.Int), new(big.Int), *new(int)
}

// Cmp returns -1, 0 or +1 as d is below, equal to or above o. -0 equals 0.
func (d Decimal) Cmp(o Decimal) int {
	return *new(int)
}

// BigInt returns d with its fraction dropped, toward zero.
func (d Decimal) BigInt() *big.Int {
	return new(big.Int)
}
