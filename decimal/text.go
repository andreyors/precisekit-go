package decimal

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"slices"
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
	// The significant digits are those of head followed by those of tail, without the zeros
	// before the first and after the last; zeros counts the latter.
	head, tail := strings.TrimLeft(whole, "0"), fraction
	if head == "" {
		tail = strings.TrimLeft(tail, "0")
	}
	short := strings.TrimRight(tail, "0")
	zeros := len(tail) - len(short)
	if tail = short; tail == "" {
		short = strings.TrimRight(head, "0")
		zeros += len(head) - len(short)
		head = short
	}
	length := len(head) + len(tail)
	if length == 0 {
		return Decimal{neg: neg}, nil
	}
	exp := exponent - len(fraction) + zeros
	switch lead := length - 1 + exp; {
	case lead > MaxExponent:
		return Decimal{}, fmt.Errorf("%w: %.40q is too large", errs.ErrOverflow, s)
	case lead < -MaxExponent:
		return Decimal{}, fmt.Errorf("%w: %.40q is too small", errs.ErrUnderflow, s)
	}
	return Decimal{coef: integer(head, tail), exp: exp, neg: neg}, nil
}

// integer reads the digits of head followed by those of tail.
func integer(head, tail string) *big.Int {
	if len(head)+len(tail) < len(uintPow10) {
		var u uint64
		for _, part := range [2]string{head, tail} {
			for i := range len(part) {
				u = u*10 + uint64(part[i]-'0')
			}
		}
		return newUint(u)
	}
	return dectext.Int(head, tail)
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
	var buf [64]byte
	return string(d.appendText(buf[:0]))
}

// appendText appends the text of String to dst.
func (d Decimal) appendText(dst []byte) []byte {
	if d.IsZero() {
		return append(dst, '0')
	}
	if d.coef.BitLen() > maxBufferedBits {
		return d.appendLong(dst)
	}
	var buf [48]byte
	digits, exp := d.trimmed(buf[:0])
	point := len(digits) + exp
	// The sign, the digits, and either the zeros after them or "0." and the zeros before.
	dst = slices.Grow(dst, len(digits)+max(exp, -point, 0)+3)
	if d.neg {
		dst = append(dst, '-')
	}
	switch {
	case exp >= 0:
		return appendZeros(append(dst, digits...), exp)
	case point > 0:
		return append(append(append(dst, digits[:point]...), '.'), digits[point:]...)
	}
	return append(appendZeros(append(dst, '0', '.'), -point), digits...)
}

// maxBufferedBits is the longest coefficient, of 46 digits at most, whose digits appendText
// copies from a buffer of its own.
const maxBufferedBits = 150

// appendLong is appendText for a longer coefficient: it writes the digits straight into dst
// and puts the point in afterwards, which saves a buffer and a copy.
func (d Decimal) appendLong(dst []byte) []byte {
	// 1233/4096 is just above log10(2), so this is the count of digits or one more.
	count := d.coef.BitLen()*1233>>12 + 1
	// The sign, the digits, and either the zeros after them or "0." and the zeros before.
	dst = slices.Grow(dst, count+max(d.exp, 1-count-d.exp, 0)+3)
	if d.neg {
		dst = append(dst, '-')
	}
	start := len(dst)
	dst = d.coef.Append(dst, 10)
	end := len(dst)
	for dst[end-1] == '0' {
		end--
	}
	exp := d.exp + len(dst) - end
	dst = dst[:end]
	point := end - start + exp
	switch {
	case exp >= 0:
		return appendZeros(dst, exp)
	case point > 0:
		return slices.Insert(dst, start+point, '.')
	}
	// Move the digits up to make room for "0." and the zeros.
	lead := 2 - point
	dst = slices.Grow(dst, lead)[:end+lead]
	copy(dst[start+lead:], dst[start:end])
	for i := range lead {
		dst[start+i] = '0'
	}
	dst[start+1] = '.'
	return dst
}

func appendZeros(dst []byte, n int) []byte {
	const zeros = "0000000000000000000000000000000000000000000000000000000000000000"
	for ; n > len(zeros); n -= len(zeros) {
		dst = append(dst, zeros...)
	}
	return append(dst, zeros[:n]...)
}

// StringFixed writes d with exactly places digits after the point, rounding half to even, as
// money amounts are written: 19.9 is "19.90". places is held between 0 and [MaxExponent].
// A value that rounding carries past the magnitude limit is written all the same, where
// [Decimal.Round] reports errs.ErrOverflow.
func (d Decimal) StringFixed(places int) string {
	places = min(max(places, 0), MaxExponent)
	rounded, _ := d.dropPlaces(places, HalfEven)
	var buf [64]byte
	out := rounded.appendText(buf[:0])
	if places == 0 {
		return string(out) // rounded has no fraction
	}
	fraction := 0
	if point := bytes.IndexByte(out, '.'); point >= 0 {
		fraction = len(out) - point - 1
	} else {
		out = append(out, '.')
	}
	return string(appendZeros(out, places-fraction))
}

// maxExactFloat10 is the largest power of ten a float64 holds exactly.
const maxExactFloat10 = 22

var floatPow10 = [maxExactFloat10 + 1]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10,
	1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22}

// Float64 returns the nearest float64; both zeros give +0. It returns errs.ErrOverflow
// instead of an infinity and errs.ErrUnderflow instead of rounding a non-zero value to 0.
func (d Decimal) Float64() (float64, error) {
	if d.IsZero() {
		return 0, nil
	}
	// Both operands are exact, so the one operation rounds correctly.
	if u, ok := d.small(); ok && u < 1<<53 && d.exp >= -maxExactFloat10 && d.exp <= maxExactFloat10 {
		f := float64(u)
		if d.exp < 0 {
			f /= floatPow10[-d.exp]
		} else {
			f *= floatPow10[d.exp]
		}
		if d.neg {
			f = -f
		}
		return f, nil
	}
	var buf [48]byte
	digits, exp := d.trimmed(buf[:0])
	f, err := dectext.Float(string(digits), exp)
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
