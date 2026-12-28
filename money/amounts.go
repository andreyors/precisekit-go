package money

import (
	"math/big"

	"fmt"
	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

// ToMinorUnits returns amount as a whole number of the currency's minor units: 12.34 USD is
// 1234.
func ToMinorUnits(amount decimal.Decimal, o Options) (*big.Int, error) {
	units, _, err := o.amount(amount)
	return units, err
}

// FromMinorUnits returns minor units as an amount: 1234 cents are 12.34.
func FromMinorUnits(units *big.Int, o Options) (decimal.Decimal, error) {
	digits, err := o.scale()
	if err != nil {
		return decimal.Decimal{}, err
	}
	if units == nil {
		return decimal.Decimal{}, fmt.Errorf("money: minor units are nil: %w", errs.ErrInvalidArgType)
	}
	return fromUnits(units, digits)
}

// one applies op to the minor units of an amount.
func one(amount decimal.Decimal, o Options, op func(*big.Int) *big.Int) (decimal.Decimal, error) {
	units, digits, err := o.amount(amount)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return fromUnits(op(units), digits)
}

// listed combines the minor units of amounts from left to right, for a list of any origin:
// at most MaxAmounts amounts, each of at most MaxAmountDigits digits of minor units. No
// amounts give zero.
func listed(amounts []decimal.Decimal, o Options, op func(total, next *big.Int) *big.Int) (decimal.Decimal, error) {
	digits, err := o.scale()
	if err != nil {
		return decimal.Decimal{}, err
	}
	if len(amounts) > MaxAmounts {
		return decimal.Decimal{}, outOfRange("%d amounts, want at most %d", len(amounts), MaxAmounts)
	}
	for _, amount := range amounts {
		if err := checkAmount("amount", amount, digits); err != nil {
			return decimal.Decimal{}, err
		}
	}
	return combine(digits, amounts, o, op)
}

func combine(digits int, amounts []decimal.Decimal, o Options, op func(total, next *big.Int) *big.Int) (decimal.Decimal, error) {
	units, err := o.units(digits, amounts...)
	if err != nil {
		return decimal.Decimal{}, err
	}
	total := new(big.Int)
	if len(units) > 0 {
		total = units[0]
		for _, next := range units[1:] {
			total = op(total, next)
		}
	}
	return fromUnits(total, digits)
}

// pair combines the minor units of a and b. It builds no list, which Add and Subtract
// would pay for on every call.
func pair(a, b decimal.Decimal, o Options, op func(x, y *big.Int) *big.Int) (decimal.Decimal, error) {
	digits, err := o.scale()
	if err != nil {
		return decimal.Decimal{}, err
	}
	x, err := o.unit(digits, a)
	if err != nil {
		return decimal.Decimal{}, err
	}
	y, err := o.unit(digits, b)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return fromUnits(op(x, y), digits)
}

// Add returns a + b.
func Add(a, b decimal.Decimal, o Options) (decimal.Decimal, error) {
	return pair(a, b, o, add)
}

func add(total, next *big.Int) *big.Int { return total.Add(total, next) }

// Subtract returns a - b.
func Subtract(a, b decimal.Decimal, o Options) (decimal.Decimal, error) {
	return pair(a, b, o, func(x, y *big.Int) *big.Int { return x.Sub(x, y) })
}

// Sum adds amounts; an empty list gives zero. More than MaxAmounts amounts, or one of more
// than MaxAmountDigits digits of minor units, is errs.ErrOutOfRange.
func Sum(amounts []decimal.Decimal, o Options) (decimal.Decimal, error) {
	return listed(amounts, o, add)
}

// Min returns the smallest of amounts. An empty list is errs.ErrOutOfRange, and so is one
// beyond the limits of Sum.
func Min(amounts []decimal.Decimal, o Options) (decimal.Decimal, error) {
	return extreme(amounts, o, -1)
}

// Max returns the largest of amounts. An empty list is errs.ErrOutOfRange, and so is one
// beyond the limits of Sum.
func Max(amounts []decimal.Decimal, o Options) (decimal.Decimal, error) {
	return extreme(amounts, o, 1)
}

// extreme returns the amount that compares as sign with every other.
func extreme(amounts []decimal.Decimal, o Options, sign int) (decimal.Decimal, error) {
	if len(amounts) == 0 {
		if _, err := o.scale(); err != nil {
			return decimal.Decimal{}, err
		}
		return decimal.Decimal{}, outOfRange("amounts must not be empty")
	}
	return listed(amounts, o, func(best, next *big.Int) *big.Int {
		if sign*next.Cmp(best) > 0 {
			return next
		}
		return best
	})
}

// Compare returns -1, 0 or +1 as a is below, equal to or above b in minor units.
func Compare(a, b decimal.Decimal, o Options) (int, error) {
	digits, err := o.scale()
	if err != nil {
		return 0, err
	}
	units, err := o.units(digits, a, b)
	if err != nil {
		return 0, err
	}
	return units[0].Cmp(units[1]), nil
}

// Abs returns the amount without its sign.
func Abs(amount decimal.Decimal, o Options) (decimal.Decimal, error) {
	return one(amount, o, func(u *big.Int) *big.Int { return u.Abs(u) })
}

// Negate returns the amount with the other sign. Zero has none.
func Negate(amount decimal.Decimal, o Options) (decimal.Decimal, error) {
	return one(amount, o, func(u *big.Int) *big.Int { return u.Neg(u) })
}

// Round returns the amount rounded to the currency's decimals. o.Rounding is required.
func Round(amount decimal.Decimal, o Options) (decimal.Decimal, error) {
	if o.Rounding == nil {
		return decimal.Decimal{}, outOfRange("Round needs a rounding mode")
	}
	return one(amount, o, func(u *big.Int) *big.Int { return u })
}

// sign returns the sign of the amount in minor units.
func sign(amount decimal.Decimal, o Options) (int, error) {
	units, _, err := o.amount(amount)
	if err != nil {
		return 0, err
	}
	return units.Sign(), nil
}

// IsZero reports whether the amount is zero minor units.
func IsZero(amount decimal.Decimal, o Options) (bool, error) {
	s, err := sign(amount, o)
	return err == nil && s == 0, err
}

// IsPositive reports whether the amount is above zero minor units.
func IsPositive(amount decimal.Decimal, o Options) (bool, error) {
	s, err := sign(amount, o)
	return s > 0, err
}

// IsNegative reports whether the amount is below zero minor units.
func IsNegative(amount decimal.Decimal, o Options) (bool, error) {
	s, err := sign(amount, o)
	return s < 0, err
}

// times returns amount * num / den, rounded to the currency's decimals. factor is read after
// the amount.
func times(amount decimal.Decimal, o Options, factor func() (num, den *big.Int, err error)) (decimal.Decimal, error) {
	units, digits, err := o.amount(amount)
	if err != nil {
		return decimal.Decimal{}, err
	}
	num, den, err := factor()
	if err != nil {
		return decimal.Decimal{}, err
	}
	mode := o.mode()
	result, err := rounded(units.Mul(units, num), den, &mode)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return fromUnits(result, digits)
}

// Multiply returns amount * factor.
func Multiply(amount, factor decimal.Decimal, o Options) (decimal.Decimal, error) {
	return times(amount, o, func() (*big.Int, *big.Int, error) {
		num, den := fraction(factor)
		return num, den, nil
	})
}

// PercentageOf returns percent hundredths of amount: 15 percent of 200 is 30.
func PercentageOf(amount, percent decimal.Decimal, o Options) (decimal.Decimal, error) {
	return times(amount, o, func() (*big.Int, *big.Int, error) {
		num, den := fraction(percent)
		return num, den.Mul(den, big.NewInt(100)), nil
	})
}

// Prorate returns amount * used / total, for the used part of a period. used may not be
// negative and total has to be positive.
func Prorate(amount, used, total decimal.Decimal, o Options) (decimal.Decimal, error) {
	return times(amount, o, func() (*big.Int, *big.Int, error) {
		if used.Sign() < 0 {
			return nil, nil, outOfRange("used must not be negative")
		}
		if total.Sign() <= 0 {
			return nil, nil, outOfRange("total must be positive")
		}
		un, ud := fraction(used)
		tn, td := fraction(total)
		return un.Mul(un, td), ud.Mul(ud, tn), nil
	})
}

// ConvertOptions names the currencies of a conversion.
type ConvertOptions struct {
	From, To string
	// Rounding applies to the amount and to the result, as Options.Rounding does.
	Rounding *decimal.RoundingMode
	// The decimals of custom codes, as Options.FractionDigits.
	FromFractionDigits, ToFractionDigits *int
}

// Convert returns amount of the currency From in the currency To, for a rate of one From in
// To, which has to be positive.
func Convert(amount, rate decimal.Decimal, o ConvertOptions) (decimal.Decimal, error) {
	from := Options{Currency: o.From, Rounding: o.Rounding, FractionDigits: o.FromFractionDigits}
	to := Options{Currency: o.To, Rounding: o.Rounding, FractionDigits: o.ToFractionDigits}
	fromDigits, err := from.scale()
	if err != nil {
		return decimal.Decimal{}, err
	}
	toDigits, err := to.scale()
	if err != nil {
		return decimal.Decimal{}, err
	}
	units, err := from.units(fromDigits, amount)
	if err != nil {
		return decimal.Decimal{}, err
	}
	if rate.Sign() <= 0 {
		return decimal.Decimal{}, outOfRange("the exchange rate must be positive")
	}
	num, den := fraction(rate)
	num.Mul(num, units[0]).Mul(num, pow10(toDigits))
	mode := to.mode()
	result, err := rounded(num, den.Mul(den, pow10(fromDigits)), &mode)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return fromUnits(result, toDigits)
}
