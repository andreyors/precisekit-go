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
	"github.com/andreyors/precisekit-go/internal/dectext"
)

func unsafeInteger(f float64) bool { return f == math.Trunc(f) && math.Abs(f) > maxSafeInteger }

// ToNumber reads decimal text, with no spaces around it, as the nearest float64. Text that
// is not a number is errs.ErrInvalidArgType, a value beyond the float64 range is
// errs.ErrInvalidArgValue, an integer beyond 2^53-1 is errs.ErrOutOfRange and a non-zero
// value too small for a float64 is errs.ErrUnderflow.
func ToNumber(s string) (float64, error) {
	f, err := toFloat(s)
	switch {
	case errors.Is(err, errs.ErrInvalidNumber):
		return 0, fmt.Errorf("%w: not a decimal number: %.40q", errs.ErrInvalidArgType, s)
	case errors.Is(err, errs.ErrUnderflow):
		return 0, fmt.Errorf("%w: too small for a float64: %.40q", errs.ErrUnderflow, s)
	case err != nil:
		return 0, fmt.Errorf("%w: beyond the float64 range: %.40q", errs.ErrInvalidArgValue, s)
	case unsafeInteger(f):
		return 0, fmt.Errorf("%w: integer beyond 2^53-1: %.40q", errs.ErrOutOfRange, s)
	}
	return f, nil
}

// toFloat returns the float64 nearest to the decimal text s, keeping the sign of a zero.
// A non-zero value that would become zero is errs.ErrUnderflow. Unlike decimal.Parse it reads text of any length.
func toFloat(s string) (float64, error) {
	neg, whole, fraction, exponent, ok := dectext.Split(s)
	if !ok {
		return 0, errs.ErrInvalidNumber
	}
	significant := strings.TrimLeft(whole+fraction, "0")
	var f float64
	if significant != "" {
		short := strings.TrimRight(significant, "0")
		var err error
		f, err = dectext.Float(short, exponent-len(fraction)+len(significant)-len(short))
		if err != nil {
			return 0, errs.ErrOverflow
		}
		if f == 0 {
			return 0, errs.ErrUnderflow
		}
	}
	if neg {
		f = -f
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
	text := trim(s)
	digits := text
	if digits != "" && (digits[0] == '+' || digits[0] == '-') {
		digits = digits[1:]
	}
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return nil, false
	}
	n := parseDigits(digits)
	if text[0] == '-' {
		n.Neg(n)
	}
	return n, true
}

// parseDigits reads a run of decimal digits. SetString alone takes quadratic time, so a
// long run is read in halves, which costs as much as multiplying them.
func parseDigits(digits string) *big.Int {
	if len(digits) <= 2000 {
		n, _ := new(big.Int).SetString(digits, 10) // only digits
		return n
	}
	low := len(digits) / 2
	n := parseDigits(digits[:len(digits)-low])
	n.Mul(n, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(low)), nil))
	return n.Add(n, parseDigits(digits[len(digits)-low:]))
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
