package numeric

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func unsafeInteger(f float64) bool { return f == math.Trunc(f) && math.Abs(f) > maxSafeInteger }

// ToNumber reads decimal text, with no spaces around it, as the nearest float64. Text that
// is not a number is errs.ErrInvalidArgType, a value beyond the float64 range is
// errs.ErrInvalidArgValue and an integer beyond 2^53-1 is errs.ErrOutOfRange. A value too
// small for a float64 silently becomes zero.
func ToNumber(s string) (float64, error) {
	f, err := toFloat(s)
	switch {
	case errors.Is(err, errs.ErrInvalidNumber):
		return 0, fmt.Errorf("%w: not a decimal number: %.40q", errs.ErrInvalidArgType, s)
	case err != nil:
		return 0, fmt.Errorf("%w: beyond the float64 range: %.40q", errs.ErrInvalidArgValue, s)
	case unsafeInteger(f):
		return 0, fmt.Errorf("%w: integer beyond 2^53-1: %.40q", errs.ErrOutOfRange, s)
	}
	return f, nil
}

// toFloat returns the float64 nearest to the decimal text s, keeping the sign of a zero.
func toFloat(s string) (float64, error) {
	d, err := decimal.Parse(s)
	var f float64
	if err == nil {
		f, err = d.Float64()
	}
	switch {
	case errors.Is(err, errs.ErrUnderflow):
		f = 0
	case err != nil:
		return 0, err
	}
	if f == 0 && strings.HasPrefix(s, "-") {
		f = math.Copysign(0, -1)
	}
	return f, nil
}

// trim removes the white space JavaScript trims.
func trim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return r == '\ufeff' || r != '\u0085' && unicode.IsSpace(r) })
}

// SafeToNumber reads decimal text, ignoring white space around it, and reports whether a
// float64 can stand for it: not for an integer beyond 2^53-1, a value beyond the range, or
// a non-zero value that would become zero.
func SafeToNumber(s string) (float64, bool) {
	text := trim(s)
	f, err := toFloat(text)
	if err != nil || unsafeInteger(f) {
		return 0, false
	}
	mantissa := text
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		mantissa = text[:i]
	}
	if f == 0 && strings.ContainsAny(mantissa, "123456789") {
		return 0, false
	}
	return f, true
}

// SafeToInteger reads an optionally signed run of digits, ignoring white space around it,
// and reports whether it is within ±(2^53-1).
func SafeToInteger(s string) (int64, bool) {
	n, err := strconv.ParseInt(trim(s), 10, 64)
	if err != nil || n > maxSafeInteger || n < -maxSafeInteger {
		return 0, false
	}
	return n, true
}

// SafeToBigInt reads an optionally signed run of digits of any length, ignoring white space
// around it.
func SafeToBigInt(s string) (*big.Int, bool) {
	// Base 10 takes no prefix and no underscores.
	return new(big.Int).SetString(trim(s), 10)
}

// SafeToDecimalString normalizes a number to plain decimal notation, ignoring white space
// around it. It reports false for text decimal.Parse rejects.
func SafeToDecimalString(s string) (string, bool) {
	d, err := decimal.Parse(trim(s))
	if err != nil {
		return "", false
	}
	return d.String(), true
}
