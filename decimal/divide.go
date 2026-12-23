package decimal

import ()

func checkPrecision(precision int) error {
	return *new(error)
}

// Quo returns d / o rounded to precision significant digits, 1 to MaxPrecision. A quotient
// that fits is exact.
func (d Decimal) Quo(o Decimal, precision int, mode RoundingMode) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// quo divides two non-zero values.
func quo(d, o Decimal, neg bool, precision int, mode RoundingMode) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// Sqrt returns the square root of d rounded half-up to precision significant digits. A
// negative d is errs.ErrOutOfRange; a zero keeps its sign.
func (d Decimal) Sqrt(precision int) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// withoutZeros moves trailing zeros of the coefficient into the exponent, so that they do
// not pile up over repeated multiplications.
func (d Decimal) withoutZeros() Decimal {
	return *new(Decimal)
}

// significant rounds d half-up to precision significant digits.
func (d Decimal) significant(precision int) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// maxExactBits bounds the coefficient an exact power may build.
const maxExactBits = 1 << 22

// Pow returns d raised to an integer exponent. A precision of 0 asks for the exact value,
// which needs a non-negative exponent; otherwise a result with more digits than precision is
// rounded half-up to them. A fractional exponent, or one beyond the float64 range, is
// errs.ErrInvalidArgValue; 0 to a negative power is errs.ErrDivisionByZero.
func (d Decimal) Pow(exponent Decimal, precision int) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// times returns |exponent| as the original computes with it: the nearest float64.
func (exponent Decimal) times() (float64, error) {
	return *new(float64), *new(error)
}

// powRounded raises base > 0 to times > 0, or takes the reciprocal of that. Intermediate
// products are cut to a working width, so low never exceeds the true magnitude and high
// stays above it; when both round alike the answer is known, otherwise the width doubles.
// Results that are never cut are exact, so exact ties round exactly.
func powRounded(base Decimal, times float64, reciprocal, neg bool, precision int) (Decimal, error) {
	return *new(Decimal), *new(error)
}
