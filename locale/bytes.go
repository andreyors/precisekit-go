package locale

import (
	"cmp"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// BytesOptions configures FormatBytes. The zero value means SI units, two decimals, en-US.
type BytesOptions struct {
	Base     int  // 1000 (SI, default) or 1024 (IEC)
	Decimals *int // 0 to 20, default 2; trailing zeros are left out
	Locale   string
}

var (
	siUnits  = []string{"B", "kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB", "RB", "QB"}
	iecUnits = []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB", "ZiB", "YiB"}
)

// maxSafeInteger is the largest integer a JavaScript number holds exactly.
const maxSafeInteger = 1<<53 - 1

// resolveBase returns the byte base, 0 meaning 1000.
func resolveBase(value int) (int, error) {
	switch value {
	case 0:
		return 1000, nil
	case 1000, 1024:
		return value, nil
	}
	return 0, outOfRange("base must be 1000 or 1024")
}

// FormatBytes writes a number of bytes as a size from B up to QB or YiB, scaled exactly.
func FormatBytes(value decimal.Decimal, options BytesOptions) (string, error) {
	if value.Sign() < 0 {
		return "", outOfRange("value must be non-negative")
	}
	step, err := resolveBase(options.Base)
	if err != nil {
		return "", err
	}
	decimals := 2
	if options.Decimals != nil {
		decimals = *options.Decimals
	}
	if decimals < 0 || decimals > 20 {
		return "", outOfRange("decimals must be between 0 and 20")
	}
	locale := options.Locale
	if locale == "" {
		locale = "en-US"
	}
	f, err := newNumberFormat(locale, Options{MaximumFractionDigits: &decimals})
	if err != nil {
		return "", err
	}

	units := siUnits
	if step == 1024 {
		units = iecUnits
	}
	s, err := newScaled(value)
	if err != nil {
		return "", err
	}
	// in returns the value in units[i], rounded half-up to the decimals.
	in := func(i int) scaled {
		unit := s.shift(3 * i)
		if step == 1024 && i > 0 {
			// 1/1024^i is 5^10i / 10^10i.
			product := wholeNumber(new(big.Int), s.digits)
			product.Mul(product, new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(10*i)), nil))
			unit = scaled{product.String(), s.places + 10*i}
		}
		return scaled{unit.round(-decimals, 1, "halfExpand", false), decimals}
	}
	index := 0
	if step == 1000 {
		// The unit follows from the number of integer digits.
		index = min(max(s.magnitude(), 0)/3, len(units)-1)
	} else {
		next := big.NewInt(int64(step))
		whole := value.BigInt()
		for index < len(units)-1 && whole.Cmp(next) >= 0 {
			index++
			next.Mul(next, big.NewInt(int64(step)))
		}
	}
	amount := in(index)
	// A value that rounds up to the next unit moves there: 999999 is "1 MB".
	if index < len(units)-1 && amount.magnitude() >= 3 {
		full := strconv.Itoa(step) + strings.Repeat("0", decimals)
		if cmp.Or(cmp.Compare(len(amount.digits), len(full)), strings.Compare(amount.digits, full)) >= 0 {
			index++
			amount = in(index)
		}
	}
	return f.numberOf(amount, false).text + " " + units[index], nil
}

// wholeNumber reads the digits of a scaled, into z when they are few. SetString allocates
// quadratically on a long text and decimal.Parse does not, but Parse costs more on a short one.
func wholeNumber(z *big.Int, digits string) *big.Int {
	if len(digits) <= 1000 {
		z.SetString(digits, 10)
		return z
	}
	// newScaled keeps the digits, which have no leading zeros, within the limits of Parse.
	d, _ := decimal.Parse(digits)
	return d.BigInt()
}

// splitSize separates the number of a size from its unit.
func splitSize(text string) (number, unit string, ok bool) {
	input := strings.TrimFunc(text, uni.IsSpace)
	at := 0
	digits := func() int {
		start := at
		for at < len(input) && input[at] >= '0' && input[at] <= '9' {
			at++
		}
		return at - start
	}
	next := func(set string) bool {
		if at < len(input) && strings.IndexByte(set, input[at]) >= 0 {
			at++
			return true
		}
		return false
	}
	next("+")
	count := digits()
	if next(".") {
		count += digits()
	}
	if count == 0 {
		return "", "", false
	}
	end := at
	if next("eE") {
		next("+-")
		// An E without exponent digits can instead begin an EB or EiB unit.
		if digits() > 0 {
			end = at
		}
	}
	unit = strings.TrimLeftFunc(input[end:], uni.IsSpace)
	return input[:end], unit, !strings.ContainsFunc(unit, func(r rune) bool { return r|0x20 < 'a' || r|0x20 > 'z' })
}

// ParseBytes is the inverse of FormatBytes: "1.5 GB", "512 KiB" or "1024" to whole bytes,
// rounded half-up. base is what "KB" means, 1000 (also 0) or 1024. A size above 2^53-1
// gives errs.ErrOverflow; use ParseBytesBig for those.
func ParseBytes(text string, base int) (int64, error) {
	n, err := ParseBytesBig(text, base)
	if err != nil {
		return 0, err
	}
	if !n.IsInt64() || n.Int64() > maxSafeInteger {
		return 0, fmt.Errorf("locale: size exceeds 2^53-1, use ParseBytesBig: %w", errs.ErrOverflow)
	}
	return n.Int64(), nil
}

// siFactors and iecFactors are the bytes in one of each unit, from B up to QB.
var siFactors, iecFactors = unitFactors(1000), unitFactors(1024)

func unitFactors(step int64) (factors [11]decimal.Decimal) {
	for power := range factors {
		// The largest is 34 digits, far inside the limits of a Decimal.
		factors[power], _ = decimal.FromBig(new(big.Int).Exp(big.NewInt(step), big.NewInt(int64(power)), nil))
	}
	return factors
}

// ParseBytesBig is ParseBytes for any size up to "QB" or "YiB".
func ParseBytesBig(text string, base int) (*big.Int, error) {
	step, err := resolveBase(base)
	if err != nil {
		return nil, err
	}
	invalid := func() (*big.Int, error) {
		return nil, fmt.Errorf(`locale: cannot read %.60q as a size such as "1.5 GB": %w`, text, errs.ErrInvalidFormat)
	}
	number, unit, ok := splitSize(text)
	if !ok {
		return invalid()
	}
	power := 0
	if unit = strings.ToLower(unit); unit != "" && unit != "b" {
		prefix, ok := strings.CutSuffix(unit, "b")
		prefix, iec := strings.CutSuffix(prefix, "i")
		if len(prefix) == 1 {
			power = strings.IndexByte("kmgtpezyrq", prefix[0]) + 1
		}
		if !ok || power == 0 || iec && (prefix == "r" || prefix == "q") {
			return invalid()
		}
		if iec {
			step = 1024
		}
	}
	value, err := decimal.Parse(number)
	if errors.Is(err, errs.ErrUnderflow) {
		return new(big.Int), nil
	}
	if err != nil {
		return nil, err
	}
	factors := &siFactors
	if step == 1024 {
		factors = &iecFactors
	}
	total, err := value.Mul(factors[power])
	if err != nil {
		return nil, err
	}
	// Below one half rounds to zero; Round takes no more places than a Decimal has.
	whole, err := total.Round(0, decimal.HalfUp)
	if err != nil {
		return nil, err
	}
	return whole.BigInt(), nil
}
