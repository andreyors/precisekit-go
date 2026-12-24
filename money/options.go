package money

import (
	"fmt"
	"math/big"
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
		var num, den *big.Int
		// Below a tenth of a minor unit only the direction matters: stand in one tenth
		// rather than divide by a huge power of ten.
		if !amount.IsZero() && amount.Exponent()+digits < -1 {
			num, den = big.NewInt(int64(amount.Sign())), big.NewInt(10)
		} else {
			num, den = ratio(amount)
			num.Mul(num, pow10(digits))
		}
		var err error
		if out[i], err = rounded(num, den, o.Rounding); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// amount validates the options and converts one amount.
func (o Options) amount(amount decimal.Decimal) (*big.Int, int, error) {
	digits, err := o.scale()
	if err != nil {
		return nil, 0, err
	}
	units, err := o.units(digits, amount)
	if err != nil {
		return nil, 0, err
	}
	return units[0], digits, nil
}

func pow10(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

// ratio returns d as a fraction with a positive power of ten below the line. Both integers
// are new and may be changed.
func ratio(d decimal.Decimal) (num, den *big.Int) {
	num, exp := d.Coefficient()
	if exp >= 0 {
		return num.Mul(num, pow10(exp)), big.NewInt(1)
	}
	return num, pow10(-exp)
}

// rounded returns n/d as a whole number, for a positive d. Without a mode the division has
// to be exact.
func rounded(n, d *big.Int, mode *decimal.RoundingMode) (*big.Int, error) {
	negative := n.Sign() < 0
	q, r := new(big.Int).QuoRem(new(big.Int).Abs(n), d, new(big.Int))
	if r.Sign() != 0 {
		if mode == nil {
			return nil, outOfRange("amount exceeds the currency's precision and no rounding mode is set")
		}
		if roundsAway(*mode, negative, r.Lsh(r, 1).Cmp(d), q.Bit(0) == 1) {
			q.Add(q, big.NewInt(1))
		}
	}
	if negative {
		q.Neg(q)
	}
	return checked(q)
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

// render prints minor units with exactly digits decimals.
func render(units *big.Int, digits int) (string, error) {
	if _, err := checked(units); err != nil {
		return "", err
	}
	text, sign := units.String(), ""
	if units.Sign() < 0 {
		text, sign = text[1:], "-"
	}
	if digits == 0 {
		return sign + text, nil
	}
	if missing := digits + 1 - len(text); missing > 0 {
		text = strings.Repeat("0", missing) + text
	}
	return sign + text[:len(text)-digits] + "." + text[len(text)-digits:], nil
}

// renderAll prints several values of one currency.
func renderAll(digits int, units ...*big.Int) ([]string, error) {
	out := make([]string, len(units))
	for i, u := range units {
		var err error
		if out[i], err = render(u, digits); err != nil {
			return nil, err
		}
	}
	return out, nil
}
