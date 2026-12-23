package decimal

import (
	"math/big"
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
	return *new(RoundingMode), *new(error)
}

func checkMode(mode RoundingMode) error {
	return *new(error)
}

// roundsAway reports whether a magnitude with something dropped grows by one. half compares
// the dropped part with half a unit; odd is the parity of what is kept.
func (mode RoundingMode) roundsAway(neg bool, half int, odd bool) bool {
	return *new(bool)
}

// Add returns d + o.
func (d Decimal) Add(o Decimal) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// signed returns a new integer with the given magnitude and sign.
func signed(magnitude *big.Int, neg bool) *big.Int {
	return new(big.Int)
}

// Sub returns d - o.
func (d Decimal) Sub(o Decimal) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// Mul returns d * o.
func (d Decimal) Mul(o Decimal) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// Rem returns the exact remainder of d / o truncated toward zero, with the sign of d.
func (d Decimal) Rem(o Decimal) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// Round returns d rounded to at most places digits after the point, 0 to MaxExponent.
func (d Decimal) Round(places int, mode RoundingMode) (Decimal, error) {
	return *new(Decimal), *new(error)
}
