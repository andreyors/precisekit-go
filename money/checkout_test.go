package money_test

import (
	"errors"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/money"
)

// A checkout feeds each result into the next call.
func TestCheckoutNeedsNoParsing(t *testing.T) {
	books, errBooks := money.Multiply(dec(t, "19.99"), decimal.FromInt(3), usd)
	pens, errPens := money.Multiply(dec(t, "5.50"), decimal.FromInt(2), usd)
	subtotal, errSum := money.Sum([]decimal.Decimal{books, pens}, usd)
	discount, errDiscount := money.ApplyDiscount(subtotal, money.Discount{Type: money.Percentage, Value: decimal.FromInt(10)}, usd)
	tax, errTax := money.CalculateTax(discount.Final, dec(t, "0.08"), money.Exclusive, usd)
	got, err := money.Format(tax.Total, money.FormatOptions{Options: usd})
	check(t, got, errors.Join(errBooks, errPens, errSum, errDiscount, errTax, err), "$68.98", nil)
}
