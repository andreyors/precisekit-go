package decimal

import ()

// maxStringLength is the longest text Parse reads.
const maxStringLength = 2*MaxExponent + 100

// Parse reads plain or exponent decimal notation: "12.5", "-.5", "1e-30". No spaces, digit
// separators or other bases. It returns errs.ErrInvalidNumber for other text,
// errs.ErrOverflow for a magnitude of 10^300001 or more, or for text of more than 600100
// bytes, and errs.ErrUnderflow for a non-zero magnitude below 1e-300000.
func Parse(s string) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// split checks the syntax of a number and returns its parts.
func split(s string) (neg bool, whole, fraction string, exponent int, ok bool) {
	return *new(bool), *new(string), *new(string), *new(int), *new(bool)
}

func leadingDigits(s string) (digits, rest string) {
	return *new(string), *new(string)
}

// FromFloat returns the shortest decimal that reads back as f, so FromFloat(0.1) is 0.1.
// NaN and infinities are errs.ErrInvalidNumber.
func FromFloat(f float64) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// String returns plain notation without exponent or trailing zeros. Zero is "0", whatever
// its sign.
func (d Decimal) String() string {
	return *new(string)
}

// Float64 returns the nearest float64; both zeros give +0. It returns errs.ErrOverflow
// instead of an infinity and errs.ErrUnderflow instead of rounding a non-zero value to 0.
func (d Decimal) Float64() (float64, error) {
	return *new(float64), *new(error)
}
