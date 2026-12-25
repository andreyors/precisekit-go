package money

import (
	"math/big"

	"github.com/andreyors/precisekit-go/decimal"
)

// Helper is the package's functions bound to one currency, rounding and way of writing. It
// is safe for concurrent use.
type Helper struct {
	defaults FormatOptions
	digits   int
}

// NewHelper returns a helper for defaults, which are checked and copied.
func NewHelper(defaults FormatOptions) (*Helper, error) {
	digits, err := defaults.scale()
	if err != nil {
		return nil, err
	}
	return &Helper{defaults: defaults.clone(), digits: digits}, nil
}

// clone copies what the pointers of the options refer to.
func (o FormatOptions) clone() FormatOptions {
	if o.Rounding != nil {
		o.Rounding = new(*o.Rounding)
	}
	if o.FractionDigits != nil {
		o.FractionDigits = new(*o.FractionDigits)
	}
	return o
}

// Currency returns the helper's currency code in upper case.
func (h *Helper) Currency() string { return h.defaults.code() }

// FractionDigits returns the number of decimals of the currency.
func (h *Helper) FractionDigits() int { return h.digits }

// Defaults returns a copy of the helper's options, with the currency in upper case. To
// override one for a single call, change it and call the package function.
func (h *Helper) Defaults() FormatOptions {
	o := h.defaults.clone()
	o.Currency = h.Currency()
	return o
}

// money is the options of the computing functions.
func (h *Helper) money() Options {
	o := h.defaults.Options
	o.Currency = h.Currency()
	return o
}

// ToMinorUnits is ToMinorUnits in the helper's currency.
func (h *Helper) ToMinorUnits(amount decimal.Decimal) (*big.Int, error) {
	return ToMinorUnits(amount, h.money())
}

// FromMinorUnits is FromMinorUnits in the helper's currency.
func (h *Helper) FromMinorUnits(units *big.Int) (decimal.Decimal, error) {
	return FromMinorUnits(units, h.money())
}

// Add is Add in the helper's currency.
func (h *Helper) Add(a, b decimal.Decimal) (decimal.Decimal, error) { return Add(a, b, h.money()) }

// Subtract is Subtract in the helper's currency.
func (h *Helper) Subtract(a, b decimal.Decimal) (decimal.Decimal, error) {
	return Subtract(a, b, h.money())
}

// Sum is Sum in the helper's currency.
func (h *Helper) Sum(amounts []decimal.Decimal) (decimal.Decimal, error) {
	return Sum(amounts, h.money())
}

// Compare is Compare in the helper's currency.
func (h *Helper) Compare(a, b decimal.Decimal) (int, error) { return Compare(a, b, h.money()) }

// Multiply is Multiply in the helper's currency.
func (h *Helper) Multiply(amount, factor decimal.Decimal) (decimal.Decimal, error) {
	return Multiply(amount, factor, h.money())
}

// Allocate is Allocate in the helper's currency.
func (h *Helper) Allocate(amount decimal.Decimal, ratios []decimal.Decimal) ([]decimal.Decimal, error) {
	return Allocate(amount, ratios, h.money())
}

// Split is Split in the helper's currency.
func (h *Helper) Split(amount decimal.Decimal, parts int) ([]decimal.Decimal, error) {
	return Split(amount, parts, h.money())
}

// Prorate is Prorate in the helper's currency.
func (h *Helper) Prorate(amount, used, total decimal.Decimal) (decimal.Decimal, error) {
	return Prorate(amount, used, total, h.money())
}

// PercentageOf is PercentageOf in the helper's currency.
func (h *Helper) PercentageOf(amount, percent decimal.Decimal) (decimal.Decimal, error) {
	return PercentageOf(amount, percent, h.money())
}

// CalculateTax is CalculateTax in the helper's currency.
func (h *Helper) CalculateTax(amount, ratio decimal.Decimal, mode TaxMode) (TaxResult, error) {
	return CalculateTax(amount, ratio, mode, h.money())
}

// ApplyDiscount is ApplyDiscount in the helper's currency.
func (h *Helper) ApplyDiscount(amount decimal.Decimal, discount Discount) (DiscountResult, error) {
	return ApplyDiscount(amount, discount, h.money())
}

// Abs is Abs in the helper's currency.
func (h *Helper) Abs(amount decimal.Decimal) (decimal.Decimal, error) { return Abs(amount, h.money()) }

// Negate is Negate in the helper's currency.
func (h *Helper) Negate(amount decimal.Decimal) (decimal.Decimal, error) {
	return Negate(amount, h.money())
}

// Min is Min in the helper's currency.
func (h *Helper) Min(amounts []decimal.Decimal) (decimal.Decimal, error) {
	return Min(amounts, h.money())
}

// Max is Max in the helper's currency.
func (h *Helper) Max(amounts []decimal.Decimal) (decimal.Decimal, error) {
	return Max(amounts, h.money())
}

// IsZero is IsZero in the helper's currency.
func (h *Helper) IsZero(amount decimal.Decimal) (bool, error) { return IsZero(amount, h.money()) }

// IsPositive is IsPositive in the helper's currency.
func (h *Helper) IsPositive(amount decimal.Decimal) (bool, error) {
	return IsPositive(amount, h.money())
}

// IsNegative is IsNegative in the helper's currency.
func (h *Helper) IsNegative(amount decimal.Decimal) (bool, error) {
	return IsNegative(amount, h.money())
}

// Convert converts an amount of the helper's currency to the currency to, which has to be a
// legal tender; use the package function for a custom one.
func (h *Helper) Convert(amount, rate decimal.Decimal, to string) (decimal.Decimal, error) {
	return Convert(amount, rate, ConvertOptions{From: h.Currency(), To: to, Rounding: h.defaults.Rounding, FromFractionDigits: h.defaults.FractionDigits})
}

// Round is Round in the helper's currency; the helper needs a rounding mode.
func (h *Helper) Round(amount decimal.Decimal) (decimal.Decimal, error) {
	return Round(amount, h.money())
}

// Format is Format with the helper's options.
func (h *Helper) Format(amount decimal.Decimal) (string, error) { return Format(amount, h.defaults) }
