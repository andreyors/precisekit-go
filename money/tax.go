package money

import (
	"github.com/andreyors/precisekit-go/decimal"
)

type TaxMode string

const (
	Inclusive TaxMode = "inclusive"
	Exclusive TaxMode = "exclusive"
)

type TaxResult struct{ Subtotal, Tax, Total string }

func CalculateTax(amount, rate decimal.Decimal, mode TaxMode, o Options) (TaxResult, error) {
	var r0 TaxResult
	var r1 error
	return r0, r1
}

type DiscountType string

const (
	Fixed      DiscountType = "fixed"
	Percentage DiscountType = "percentage"
)

type Discount struct {
	Type  DiscountType
	Value decimal.Decimal
}

type DiscountResult struct{ Original, Discount, Final string }

func ApplyDiscount(amount decimal.Decimal, discount Discount, o Options) (DiscountResult, error) {
	var r0 DiscountResult
	var r1 error
	return r0, r1
}
