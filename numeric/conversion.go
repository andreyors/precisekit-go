package numeric

import (
	"math/big"
)

func unsafeInteger(f float64) bool {
	return *new(bool)
}

// ToNumber reads decimal text, with no spaces around it, as the nearest float64. Text that
// is not a number is errs.ErrInvalidArgType, a value beyond the float64 range is
// errs.ErrInvalidArgValue and an integer beyond 2^53-1 is errs.ErrOutOfRange. A value too
// small for a float64 silently becomes zero.
func ToNumber(s string) (float64, error) {
	return *new(float64), *new(error)
}

// toFloat returns the float64 nearest to the decimal text s, keeping the sign of a zero.
func toFloat(s string) (float64, error) {
	return *new(float64), *new(error)
}

// trim removes the white space JavaScript trims.
func trim(s string) string {
	return *new(string)
}

// SafeToNumber reads decimal text, ignoring white space around it, and reports whether a
// float64 can stand for it: not for an integer beyond 2^53-1, a value beyond the range, or
// a non-zero value that would become zero.
func SafeToNumber(s string) (float64, bool) {
	return *new(float64), *new(bool)
}

// SafeToInteger reads an optionally signed run of digits, ignoring white space around it,
// and reports whether it is within ±(2^53-1).
func SafeToInteger(s string) (int64, bool) {
	return *new(int64), *new(bool)
}

// SafeToBigInt reads an optionally signed run of digits of any length, ignoring white space
// around it.
func SafeToBigInt(s string) (*big.Int, bool) {
	return new(big.Int), *new(bool)
}

// SafeToDecimalString normalizes a number to plain decimal notation, ignoring white space
// around it. It reports false for text decimal.Parse rejects.
func SafeToDecimalString(s string) (string, bool) {
	return *new(string), *new(bool)
}
