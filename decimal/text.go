package decimal

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/dectext"
)

// maxStringLength is the longest text Parse reads.
const maxStringLength = 2*MaxExponent + 100

// Parse reads plain or exponent decimal notation: "12.5", "-.5", "1e-30". No spaces, digit
// separators or other bases. It returns errs.ErrInvalidFormat for other text,
// errs.ErrOverflow for a magnitude of 10^300001 or more, or for text of more than 600100
// bytes, and errs.ErrUnderflow for a non-zero magnitude below 1e-300000.
func Parse(s string) (Decimal, error) {
	neg, whole, fraction, exponent, ok := dectext.Split(s)
	if !ok {
		return Decimal{}, fmt.Errorf("%w: %.40q", errs.ErrInvalidFormat, s)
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

// FromFloat returns the shortest decimal that reads back as f, so FromFloat(0.1) is 0.1.
// NaN and infinities are errs.ErrInvalidNumber.
func FromFloat(f float64) (Decimal, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Decimal{}, fmt.Errorf("%w: %v", errs.ErrInvalidNumber, f)
	}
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

// StringFixed writes d with exactly places digits after the point, rounding half to even, as
// money amounts are written: 19.9 is "19.90". places is held between 0 and [MaxExponent].
// A value that rounding carries past the magnitude limit is written all the same, where
// [Decimal.Round] reports errs.ErrOverflow.
func (d Decimal) StringFixed(places int) string {
	places = min(max(places, 0), MaxExponent)
	rounded, _ := d.dropPlaces(places, HalfEven)
	whole, fraction, _ := strings.Cut(rounded.String(), ".")
	if places == 0 {
		return whole
	}
	return whole + "." + fraction + strings.Repeat("0", places-len(fraction))
}

// Float64 returns the nearest float64; both zeros give +0. It returns errs.ErrOverflow
// instead of an infinity and errs.ErrUnderflow instead of rounding a non-zero value to 0.
func (d Decimal) Float64() (float64, error) {
	if d.IsZero() {
		return 0, nil
	}
	f, err := dectext.Float(d.trimmed())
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
