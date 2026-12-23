package money

import (
	"github.com/andreyors/precisekit-go/decimal"
	"math/big"
)

type Helper struct {
	defaults FormatOptions
	digits   int
}

func NewHelper(defaults FormatOptions) (*Helper, error) {
	var r0 *Helper
	var r1 error
	return r0, r1
}

func (h *Helper) Currency() string {
	var r0 string
	return r0
}

func (h *Helper) FractionDigits() int {
	var r0 int
	return r0
}

func (h *Helper) Defaults() FormatOptions {
	var r0 FormatOptions
	return r0
}

func (h *Helper) ToMinorUnits(amount decimal.Decimal) (*big.Int, error) {
	var r0 *big.Int
	var r1 error
	return r0, r1
}

func (h *Helper) FromMinorUnits(units *big.Int) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Add(a, b decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Subtract(a, b decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Sum(amounts []decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Compare(a, b decimal.Decimal) (int, error) {
	var r0 int
	var r1 error
	return r0, r1
}

func (h *Helper) Multiply(amount, factor decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Allocate(amount decimal.Decimal, ratios []decimal.Decimal) ([]string, error) {
	var r0 []string
	var r1 error
	return r0, r1
}

func (h *Helper) Split(amount decimal.Decimal, parts int) ([]string, error) {
	var r0 []string
	var r1 error
	return r0, r1
}

func (h *Helper) Prorate(amount, used, total decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) PercentageOf(amount, percent decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) CalculateTax(amount, rate decimal.Decimal, mode TaxMode) (TaxResult, error) {
	var r0 TaxResult
	var r1 error
	return r0, r1
}

func (h *Helper) ApplyDiscount(amount decimal.Decimal, discount Discount) (DiscountResult, error) {
	var r0 DiscountResult
	var r1 error
	return r0, r1
}

func (h *Helper) Abs(amount decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Negate(amount decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Min(amounts []decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Max(amounts []decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) IsZero(amount decimal.Decimal) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

func (h *Helper) IsPositive(amount decimal.Decimal) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

func (h *Helper) IsNegative(amount decimal.Decimal) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

func (h *Helper) Convert(amount, rate decimal.Decimal, to string) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Round(amount decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func (h *Helper) Format(amount decimal.Decimal) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}
