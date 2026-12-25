package money

import (
	"math/big"

	"github.com/andreyors/precisekit-go/decimal"
)

// TaxMode says whether an amount already holds its tax.
type TaxMode string

// The tax modes.
const (
	Inclusive TaxMode = "inclusive" // the amount is the total
	Exclusive TaxMode = "exclusive" // the amount is the subtotal
)

// TaxResult is an amount taken apart: Subtotal + Tax is Total.
type TaxResult struct{ Subtotal, Tax, Total decimal.Decimal }

// CalculateTax adds tax to an exclusive amount or finds it in an inclusive one. ratio is the
// tax as a ratio, 0.08 for 8 percent, not a percentage as in PercentageOf, and may not be
// negative. A refund keeps its sign.
func CalculateTax(amount, ratio decimal.Decimal, mode TaxMode, o Options) (TaxResult, error) {
	units, digits, err := o.amount(amount)
	if err != nil {
		return TaxResult{}, err
	}
	if ratio.Sign() < 0 || mode != Inclusive && mode != Exclusive {
		return TaxResult{}, outOfRange("invalid tax ratio or mode")
	}
	num, den := fraction(ratio)
	rounding := o.mode()
	var subtotal, tax *big.Int
	if mode == Inclusive {
		subtotal, err = rounded(new(big.Int).Mul(units, den), num.Add(num, den), &rounding)
		if err != nil {
			return TaxResult{}, err
		}
		tax = new(big.Int).Sub(units, subtotal)
	} else {
		subtotal = units
		if tax, err = rounded(num.Mul(num, units), den, &rounding); err != nil {
			return TaxResult{}, err
		}
	}
	parts, err := allFromUnits(digits, subtotal, tax, new(big.Int).Add(subtotal, tax))
	if err != nil {
		return TaxResult{}, err
	}
	return TaxResult{parts[0], parts[1], parts[2]}, nil
}

// DiscountType says what the value of a discount is.
type DiscountType string

// The discount types.
const (
	Fixed      DiscountType = "fixed"      // an amount of money
	Percentage DiscountType = "percentage" // percent of the original, 0 to 100
)

// Discount is a price reduction.
type Discount struct {
	Type  DiscountType
	Value decimal.Decimal
}

// DiscountResult is a discounted price: Original - Discount is Final.
type DiscountResult struct{ Original, Discount, Final decimal.Decimal }

// ApplyDiscount reduces a non-negative amount. A discount above the amount is
// errs.ErrOutOfRange; nothing is clamped.
func ApplyDiscount(amount decimal.Decimal, discount Discount, o Options) (DiscountResult, error) {
	units, digits, err := o.amount(amount)
	if err != nil {
		return DiscountResult{}, err
	}
	reduction, err := o.reduction(digits, amount, units, discount)
	if err != nil {
		return DiscountResult{}, err
	}
	parts, err := allFromUnits(digits, units, reduction, new(big.Int).Sub(units, reduction))
	if err != nil {
		return DiscountResult{}, err
	}
	return DiscountResult{parts[0], parts[1], parts[2]}, nil
}

// reduction returns the minor units a discount takes off an amount.
func (o Options) reduction(digits int, amount decimal.Decimal, units *big.Int, discount Discount) (*big.Int, error) {
	if amount.Sign() < 0 || discount.Type != Fixed && discount.Type != Percentage {
		return nil, outOfRange("invalid discount")
	}
	value := discount.Value
	if value.Sign() < 0 || discount.Type == Percentage && value.Cmp(decimal.FromInt(100)) > 0 {
		return nil, outOfRange("invalid discount value")
	}
	if discount.Type == Fixed {
		if value.Cmp(amount) > 0 {
			return nil, outOfRange("discount exceeds the original amount")
		}
		fixed, err := o.units(digits, value)
		if err != nil {
			return nil, err
		}
		return fixed[0], nil
	}
	num, den := fraction(value)
	rounding := o.mode()
	return rounded(num.Mul(num, units), den.Mul(den, big.NewInt(100)), &rounding)
}
