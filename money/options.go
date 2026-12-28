package money

import (
	"cmp"
	"fmt"
	"math/big"
	"math/bits"
	"strings"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale"
)

// Options names the currency of the amounts a function works on.
type Options struct {
	// Currency is the code of an active legal tender, in any case, or a custom three-letter
	// code together with FractionDigits.
	Currency string
	// Rounding says how to fit a value into the currency's decimals. Without it, an amount
	// with more decimals is an error and a computed value rounds half-even.
	Rounding *decimal.RoundingMode
	// FractionDigits is the number of decimals of a custom code, 0 to 18. For a legal tender
	// it may only repeat the standard number.
	FractionDigits *int
}

const (
	// MaxAmountDigits is the longest amount of AmortizeLoan, Allocate, Sum, Min and Max,
	// counted as the digits of its minor units: 998 digits before the point of a USD amount.
	MaxAmountDigits = 1000
	// MaxAmounts is the longest list of Sum, Min and Max.
	MaxAmounts = 10_000
)

// maxDigits bounds Options.FractionDigits.
const maxDigits = 18

// wordDecimals is the largest n for which 10^n fits a big.Word: 9 on 32-bit, 19 on 64-bit.
const wordDecimals = 9 + 10*(bits.UintSize/64)

func outOfRange(format string, args ...any) error {
	return fmt.Errorf("money: "+format+": %w", append(args, errs.ErrOutOfRange)...)
}

func overflow() error {
	return fmt.Errorf("money: result exceeds the supported size: %w", errs.ErrOverflow)
}

// checkAmount bounds an amount of a currency with digits decimals before it is turned
// into an integer.
func checkAmount(name string, amount decimal.Decimal, digits int) error {
	if !amount.IsZero() && amount.Exponent() >= MaxAmountDigits-digits {
		return outOfRange("%s has more than %d digits of minor units", name, MaxAmountDigits)
	}
	return nil
}

// code is the currency in upper case. A code with anything but ASCII stays as it is and so
// matches no currency: full Unicode upper-casing would turn "ßp" into SSP.
func (o Options) code() string {
	if strings.ContainsFunc(o.Currency, func(r rune) bool { return r >= utf8.RuneSelf }) {
		return o.Currency
	}
	return strings.ToUpper(o.Currency)
}

// scale validates the options and returns the currency's number of decimals.
func (o Options) scale() (int, error) {
	custom := o.FractionDigits
	if custom != nil && (*custom < 0 || *custom > maxDigits) {
		return 0, outOfRange("fractionDigits %d, want 0 to %d", *custom, maxDigits)
	}
	if o.Rounding != nil && *o.Rounding > decimal.Floor {
		return 0, outOfRange("invalid rounding mode %d", *o.Rounding)
	}
	code := o.code()
	if !locale.IsSupportedCurrency(code) {
		if custom == nil {
			return 0, outOfRange("unsupported currency %.40q", o.Currency)
		}
		if len(code) != 3 || strings.Trim(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return 0, fmt.Errorf("money: currency must be a three-letter code, received %.40q: %w", o.Currency, errs.ErrInvalidArgValue)
		}
		return *custom, nil
	}
	digits, err := locale.CurrencyDigits(code)
	if err != nil {
		return 0, err
	}
	if custom != nil && *custom != digits {
		return 0, fmt.Errorf("money: fractionDigits %d conflicts with the %d of %s: %w", *custom, digits, code, errs.ErrInvalidArgValue)
	}
	return digits, nil
}

// mode is the rounding of computed values.
func (o Options) mode() decimal.RoundingMode {
	if o.Rounding != nil {
		return *o.Rounding
	}
	return decimal.HalfEven
}

// units converts amounts, in order, to minor units of a currency with digits decimals.
func (o Options) units(digits int, amounts ...decimal.Decimal) ([]*big.Int, error) {
	out := make([]*big.Int, len(amounts))
	for i, amount := range amounts {
		var err error
		if out[i], err = o.unit(digits, amount); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// unit converts one amount to minor units.
func (o Options) unit(digits int, amount decimal.Decimal) (*big.Int, error) {
	// Below a tenth of a minor unit only the direction matters: stand in one tenth rather
	// than divide by a huge power of ten.
	if !amount.IsZero() && amount.Exponent()+digits < -1 {
		return rounded(big.NewInt(int64(amount.Sign())), pow10(1), o.Rounding)
	}
	value, exp := amount.Coefficient()
	switch shift := exp + digits; {
	case shift < 0:
		units, err := rounded(value, pow10(-shift), o.Rounding)
		// The amount's own power of ten below the line is what decides how an amount rounded
		// to zero is represented: beyond one word, it is new(big.Int).
		if err == nil && units.Sign() == 0 && value.Sign() != 0 && -exp > wordDecimals {
			return new(big.Int), nil
		}
		return units, err
	case shift > 0:
		value.Mul(value, pow10(shift))
	}
	return checked(value)
}

// amount validates the options and converts one amount.
func (o Options) amount(amount decimal.Decimal) (*big.Int, int, error) {
	digits, err := o.scale()
	if err != nil {
		return nil, 0, err
	}
	units, err := o.unit(digits, amount)
	if err != nil {
		return nil, 0, err
	}
	return units, digits, nil
}

// smallPow10 holds the powers of ten of everyday amounts. They are shared and read only.
var smallPow10 = func() (p [40]*big.Int) {
	for i := range p {
		p[i] = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(i)), nil)
	}
	return p
}()

// pow10 returns 10^n for n >= 0, which callers must not change.
func pow10(n int) *big.Int {
	if n < len(smallPow10) {
		return smallPow10[n]
	}
	return new(big.Int).Exp(smallPow10[1], big.NewInt(int64(n)), nil)
}

// fraction returns d as a fraction with a positive power of ten below the line. Both integers
// are new and may be changed.
func fraction(d decimal.Decimal) (num, den *big.Int) {
	num, exp := d.Coefficient()
	if exp >= 0 {
		return num.Mul(num, pow10(exp)), big.NewInt(1)
	}
	return num, new(big.Int).Set(pow10(-exp))
}

// rounded returns n/d as a whole number, for a positive d. Without a mode the division has
// to be exact.
func rounded(n, d *big.Int, mode *decimal.RoundingMode) (*big.Int, error) {
	if n.IsInt64() && d.IsInt64() {
		return roundedInt(n.Int64(), d.Int64(), mode)
	}
	return roundedTo(new(big.Int), new(big.Int), n, d, mode)
}

// roundedTo is rounded into q, with r to work in, for callers that reuse both.
func roundedTo(q, r, n, d *big.Int, mode *decimal.RoundingMode) (*big.Int, error) {
	if n.IsInt64() && d.IsInt64() {
		whole, err := quoInt(n.Int64(), d.Int64(), mode)
		if err != nil {
			return nil, err
		}
		return q.SetInt64(whole), nil
	}
	negative := n.Sign() < 0
	q.QuoRem(n, d, r)
	if r.Sign() != 0 {
		if mode == nil {
			return nil, inexact()
		}
		// q is cut toward zero and r has the sign of n. Parity is the same for -q.
		r.Abs(r)
		if roundsAway(*mode, negative, r.Lsh(r, 1).Cmp(d), q.Bit(0) == 1) {
			if negative {
				q.Sub(q, pow10(0))
			} else {
				q.Add(q, pow10(0))
			}
		}
	}
	return checked(q)
}

func inexact() error {
	return outOfRange("amount exceeds the currency's precision and no rounding mode is set")
}

// roundedInt is rounded for integers of 64 bits.
func roundedInt(n, d int64, mode *decimal.RoundingMode) (*big.Int, error) {
	q, err := quoInt(n, d, mode)
	if err != nil {
		return nil, err
	}
	if q == 0 && n != 0 && uint64(d) <= uint64(^big.Word(0)) {
		// Long division by one word leaves empty storage, not none, and ToMinorUnits hands
		// it out.
		return new(big.Int).SetBits([]big.Word{}), nil
	}
	return big.NewInt(q), nil
}

// quoInt is the rounded quotient of two integers of 64 bits, for a positive d.
func quoInt(n, d int64, mode *decimal.RoundingMode) (int64, error) {
	q, r := n/d, n%d
	if r != 0 {
		if mode == nil {
			return 0, inexact()
		}
		r = max(r, -r)
		if roundsAway(*mode, n < 0, cmp.Compare(r, d-r), q&1 != 0) {
			if n < 0 {
				q--
			} else {
				q++
			}
		}
	}
	return q, nil
}

// roundsAway reports whether a magnitude with a remainder grows by one. half compares the
// remainder with one half.
func roundsAway(mode decimal.RoundingMode, negative bool, half int, odd bool) bool {
	switch mode {
	case decimal.Up:
		return true
	case decimal.Down:
		return false
	case decimal.Ceil:
		return !negative
	case decimal.Floor:
		return negative
	case decimal.HalfDown:
		return half > 0
	case decimal.HalfEven:
		return half > 0 || half == 0 && odd
	}
	return half >= 0 // HalfUp
}

// checked rejects an integer beyond the supported size.
func checked(n *big.Int) (*big.Int, error) {
	if n.BitLen() > decimal.MaxBigBits {
		return nil, overflow()
	}
	return n, nil
}

// fromUnits returns minor units as an amount of a currency with digits decimals.
func fromUnits(units *big.Int, digits int) (decimal.Decimal, error) {
	if _, err := checked(units); err != nil {
		return decimal.Decimal{}, err
	}
	return decimal.New(units, -digits)
}

// allFromUnits is fromUnits for several values of one currency.
func allFromUnits(digits int, units ...*big.Int) ([]decimal.Decimal, error) {
	out := make([]decimal.Decimal, len(units))
	for i, u := range units {
		var err error
		if out[i], err = fromUnits(u, digits); err != nil {
			return nil, err
		}
	}
	return out, nil
}
