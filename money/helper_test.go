package money_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

func TestHelper(t *testing.T) {
	mode, digits := decimal.Down, 3
	defaults := money.FormatOptions{Options: money.Options{Currency: "gem", Rounding: &mode, FractionDigits: &digits}, Locale: "vi-VN"}
	h, err := money.NewHelper(defaults)
	if err != nil {
		h = &money.Helper{}
		t.Errorf("NewHelper: %v", err)
	}
	mode, digits = decimal.Up, 2
	a, b := dec(t, "10.0009"), dec(t, "3")

	t.Run("Given defaults When the caller changes its own values later Then the helper keeps them", func(t *testing.T) {
		d := h.Defaults()
		if h.Currency() != "GEM" || h.FractionDigits() != 3 || d.Currency != "GEM" || d.Rounding == nil || *d.Rounding != decimal.Down || d.Locale != "vi-VN" {
			t.Errorf("helper = %s %d %+v", h.Currency(), h.FractionDigits(), d)
		}
		if d.Rounding != nil {
			*d.Rounding, *d.FractionDigits = decimal.Up, 1
		}
		if again := h.Defaults(); again.Rounding == nil || *again.Rounding != decimal.Down || *again.FractionDigits != 3 {
			t.Errorf("Defaults can be changed through its copy: %+v", again)
		}
	})
	t.Run("Given a helper When used Then each method is its function with the defaults", func(t *testing.T) {
		for want, f := range map[string]func() (decimal.Decimal, error){
			"13.000":  func() (decimal.Decimal, error) { return h.Add(a, b) },
			"7.000":   func() (decimal.Decimal, error) { return h.Subtract(a, b) },
			"23.000":  func() (decimal.Decimal, error) { return h.Sum(decs(t, "20", "3")) },
			"30.000":  func() (decimal.Decimal, error) { return h.Multiply(a, b) },
			"5.000":   func() (decimal.Decimal, error) { return h.Prorate(a, dec(t, "1"), dec(t, "2")) },
			"0.300":   func() (decimal.Decimal, error) { return h.PercentageOf(a, b) },
			"10.000":  func() (decimal.Decimal, error) { return h.Abs(a.Neg()) },
			"-10.000": func() (decimal.Decimal, error) { return h.Negate(a) },
			"3.000":   func() (decimal.Decimal, error) { return h.Min(decs(t, "10", "3")) },
			"11.000":  func() (decimal.Decimal, error) { return h.Max(decs(t, "11", "3")) },
			"10.00":   func() (decimal.Decimal, error) { return h.Convert(a, dec(t, "1"), "USD") },
			"1.000":   func() (decimal.Decimal, error) { return h.Round(dec(t, "1.0009")) },
			"2.000":   func() (decimal.Decimal, error) { return h.FromMinorUnits(dec(t, "2000").BigInt()) },
		} {
			got, err := f()
			checkAmount(t, got, err, want, nil)
		}
		text, err := h.Format(a)
		check(t, text, err, "10,000\u00a0GEM", nil)
		units, err := h.ToMinorUnits(a)
		check(t, units.String(), err, "10000", nil)
		order, err := h.Compare(a, b)
		check(t, order, err, 1, nil)
		shares, err := h.Allocate(a, decs(t, "1", "1"))
		checkShares(t, shares, err, "5.000", "5.000")
		shares, err = h.Split(a, 2)
		checkShares(t, shares, err, "5.000", "5.000")
		tax, err := h.CalculateTax(a, dec(t, "0.1"), money.Exclusive)
		checkShares(t, []decimal.Decimal{tax.Subtotal, tax.Tax, tax.Total}, err, "10", "1", "11")
		discount, err := h.ApplyDiscount(a, money.Discount{Type: money.Fixed, Value: b})
		checkShares(t, []decimal.Decimal{discount.Original, discount.Discount, discount.Final}, err, "10", "3", "7")
		zero, err := h.IsZero(a)
		check(t, zero, err, false, nil)
		positive, err := h.IsPositive(a)
		check(t, positive, err, true, nil)
		negative, err := h.IsNegative(a)
		check(t, negative, err, false, nil)
	})
	t.Run("Given defaults that cannot be used When a helper is made Then it fails", func(t *testing.T) {
		got, err := money.NewHelper(money.FormatOptions{Options: money.Options{Currency: "GEM"}})
		check(t, got, err, nil, errs.ErrOutOfRange)
	})
}
