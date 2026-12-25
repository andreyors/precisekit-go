package money_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/money"
)

// A checkout feeds each result into the next call, so results have to be numbers.
func TestCheckoutNeedsNoParsing(t *testing.T) {
	number := func(v any, err error) decimal.Decimal {
		t.Helper()
		d, ok := v.(decimal.Decimal)
		if err != nil || !ok {
			t.Fatalf("result is %T, %v; want a decimal.Decimal", v, err)
		}
		return d
	}
	books := number(money.Multiply(dec(t, "19.99"), decimal.FromInt(3), usd))
	pens := number(money.Multiply(dec(t, "5.50"), decimal.FromInt(2), usd))
	subtotal := number(money.Sum([]decimal.Decimal{books, pens}, usd))
	discount, err := money.ApplyDiscount(subtotal, money.Discount{Type: money.Percentage, Value: decimal.FromInt(10)}, usd)
	tax, taxErr := money.CalculateTax(number(discount.Final, err), dec(t, "0.08"), money.Exclusive, usd)
	got, err := money.Format(number(tax.Total, taxErr), money.FormatOptions{Options: usd})
	check(t, got, err, "$68.98", nil)
}
