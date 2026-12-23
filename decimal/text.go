package decimal

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
)

// maxStringLength is the longest text Parse reads.
const maxStringLength = 2*MaxExponent + 100

// Parse reads plain or exponent decimal notation: "12.5", "-.5", "1e-30". No spaces, digit
// separators or other bases. It returns errs.ErrInvalidNumber for other text,
// errs.ErrOverflow for a magnitude of 10^300001 or more, or for text of more than 600100
// bytes, and errs.ErrUnderflow for a non-zero magnitude below 1e-300000.
func Parse(s string) (Decimal, error) {
	neg, whole, fraction, exponent, ok := split(s)
	if !ok {
		return Decimal{}, fmt.Errorf("%w: %.40q", errs.ErrInvalidNumber, s)
	}
	if len(s) > maxStringLength {
		return Decimal{}, fmt.Errorf("%w: number of %d characters", errs.ErrOverflow, len(s))
	}
	digits := whole + fraction
	significant := strings.TrimLeft(digits, "0")
	if significant == "" {
		return Decimal{neg: neg}, nil
	}
	short := strings.TrimRight(significant, "0")
	exp := exponent - len(fraction) + len(significant) - len(short)
	switch lead := len(short) - 1 + exp; {
	case lead > MaxExponent:
		return Decimal{}, fmt.Errorf("%w: %.40q is too large", errs.ErrOverflow, s)
	case lead < -MaxExponent:
		return Decimal{}, fmt.Errorf("%w: %.40q is too small", errs.ErrUnderflow, s)
	}
	coef, _ := new(big.Int).SetString(short, 10) // short holds only digits
	return Decimal{coef: coef, exp: exp, neg: neg}, nil
}

// split checks the syntax of a number and returns its parts.
func split(s string) (neg bool, whole, fraction string, exponent int, ok bool) {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg, s = s[0] == '-', s[1:]
	}
	whole, s = leadingDigits(s)
	if s != "" && s[0] == '.' {
		fraction, s = leadingDigits(s[1:])
	}
	if whole == "" && fraction == "" {
		return
	}
	if s != "" && (s[0] == 'e' || s[0] == 'E') {
		s = s[1:]
		down := false
		if s != "" && (s[0] == '+' || s[0] == '-') {
			down, s = s[0] == '-', s[1:]
		}
		var digits string
		if digits, s = leadingDigits(s); digits == "" {
			return
		}
		for _, c := range []byte(digits) {
			// Past this the number is out of range anyway.
			exponent = min(exponent*10+int(c-'0'), 1<<40)
		}
		if down {
			exponent = -exponent
		}
	}
	return neg, whole, fraction, exponent, s == ""
}

func leadingDigits(s string) (digits, rest string) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i], s[i:]
}

// FromFloat returns the shortest decimal that reads back as f, so FromFloat(0.1) is 0.1.
// NaN and infinities are errs.ErrInvalidNumber.
func FromFloat(f float64) (Decimal, error) {
	return Parse(strconv.FormatFloat(f, 'e', -1, 64))
}

// String returns plain notation without exponent or trailing zeros. Zero is "0", whatever
// its sign.
func (d Decimal) String() string {
	if d.IsZero() {
		return "0"
	}
	digits, exp := d.trimmed()
	sign := ""
	if d.neg {
		sign = "-"
	}
	point := len(digits) + exp
	switch {
	case exp >= 0:
		return sign + digits + strings.Repeat("0", exp)
	case point > 0:
		return sign + digits[:point] + "." + digits[point:]
	}
	return sign + "0." + strings.Repeat("0", -point) + digits
}

// Float64 returns the nearest float64; both zeros give +0. It returns errs.ErrOverflow
// instead of an infinity and errs.ErrUnderflow instead of rounding a non-zero value to 0.
func (d Decimal) Float64() (float64, error) {
	if d.IsZero() {
		return 0, nil
	}
	digits, exp := d.trimmed()
	// strconv misreads an exponent above 10000, so shorten long coefficients first. No two
	// float64 values need more than 800 digits to tell apart; a final 1 keeps the rest.
	const keep = 800
	if len(digits) > keep {
		exp += len(digits) - keep - 1
		digits = digits[:keep] + "1"
	}
	// Outside these bounds ParseFloat could only report the same.
	exp = max(-2000, min(2000, exp))
	f, err := strconv.ParseFloat(digits+"e"+strconv.Itoa(exp), 64)
	switch {
	case err != nil:
		return 0, fmt.Errorf("%w: result exceeds the largest float64", errs.ErrOverflow)
	case f == 0:
		return 0, fmt.Errorf("%w: result is below the smallest float64", errs.ErrUnderflow)
	case d.neg:
		return -f, nil
	}
	return f, nil
}
