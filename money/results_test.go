package money_test

import (
	"math/big"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

// written writes a result, one amount or several, with digits decimals.
func written(t *testing.T, v any, digits int) string {
	t.Helper()
	switch v := v.(type) {
	case decimal.Decimal:
		return v.StringFixed(digits)
	case []decimal.Decimal:
		out := make([]string, len(v))
		for i, d := range v {
			out[i] = d.StringFixed(digits)
		}
		return strings.Join(out, " ")
	}
	t.Errorf("result is %T, want decimal amounts", v)
	return ""
}

func TestResultsAreAmounts(t *testing.T) {
	gem1 := "0.000000000000000001"
	t.Run("given a negative zero, when it is negated or rounded, then the result is an unsigned zero", func(t *testing.T) {
		negated, err1 := money.Negate(dec(t, "-0"), usd)
		rounded, err2 := money.Round(dec(t, "-0.001"), in(decimal.HalfEven))
		for _, v := range []any{negated, rounded} {
			check(t, written(t, v, 2), nil, "0.00", nil)
			if d, ok := v.(decimal.Decimal); ok && d.String() != "0" {
				t.Errorf("zero is signed: %v", d)
			}
		}
		check(t, 0, err1, 0, nil)
		check(t, 0, err2, 0, nil)
	})
	t.Run("given currencies of 0 and 18 decimals, when amounts are added, then no unit is lost", func(t *testing.T) {
		dong, err := money.Add(dec(t, "-7"), dec(t, "2"), vnd)
		check(t, written(t, dong, 0), err, "-5", nil)
		gems, err := money.Add(dec(t, "123456789012345678901234567890"), dec(t, gem1), gem)
		check(t, written(t, gems, 18), err, "123456789012345678901234567890"+gem1[1:], nil)
	})
	t.Run("given no amounts, when summed, then the result is zero", func(t *testing.T) {
		sum, err := money.Sum(nil, usd)
		check(t, written(t, sum, 2), err, "0.00", nil)
	})
	t.Run("given a product on a tie, when multiplied, then it rounds half-even", func(t *testing.T) {
		low, err := money.Multiply(dec(t, "0.05"), dec(t, "0.5"), usd)
		check(t, written(t, low, 2), err, "0.02", nil)
		high, err := money.Multiply(dec(t, "-0.15"), dec(t, "0.5"), usd)
		check(t, written(t, high, 2), err, "-0.08", nil)
	})
	t.Run("given a refund, when split, allocated or taxed, then every part keeps the sign", func(t *testing.T) {
		shares, err := money.Split(dec(t, "-1"), 3, usd)
		check(t, written(t, shares, 2), err, "-0.34 -0.33 -0.33", nil)
		parts, err := money.Allocate(dec(t, "-1"), decs(t, "1", "0", "1"), usd)
		check(t, written(t, parts, 2), err, "-0.50 0.00 -0.50", nil)
		tax, err := money.CalculateTax(dec(t, "-10.80"), dec(t, "0.08"), money.Inclusive, usd)
		check(t, written(t, any(tax.Subtotal), 2), err, "-10.00", nil)
		check(t, written(t, any(tax.Tax), 2), err, "-0.80", nil)
		check(t, written(t, any(tax.Total), 2), err, "-10.80", nil)
	})
	t.Run("given a ratio of 8, when taxed, then the tax is eight times the amount", func(t *testing.T) {
		tax, err := money.CalculateTax(dec(t, "10"), dec(t, "8"), money.Exclusive, usd)
		check(t, written(t, any(tax.Tax), 2), err, "80.00", nil)
	})
	t.Run("given a discount of the whole amount, when applied, then nothing is left", func(t *testing.T) {
		got, err := money.ApplyDiscount(dec(t, "10"), money.Discount{Type: money.Fixed, Value: dec(t, "10")}, usd)
		check(t, written(t, any(got.Original), 2), err, "10.00", nil)
		check(t, written(t, any(got.Discount), 2), err, "10.00", nil)
		check(t, written(t, any(got.Final), 2), err, "0.00", nil)
	})
	t.Run("given a target currency without decimals, when converted, then the result is whole", func(t *testing.T) {
		got, err := money.Convert(dec(t, "1.50"), dec(t, "1"), money.ConvertOptions{From: "USD", To: "JPY"})
		check(t, written(t, got, 0), err, "2", nil)
	})
	t.Run("given no principal, when interest and a loan are computed, then every amount is zero", func(t *testing.T) {
		interest, err := money.CompoundInterest(dec(t, "0"), dec(t, "0.1"), dec(t, "1"), money.CompoundOptions{Options: usd})
		for _, v := range []any{interest.Principal, interest.Interest, interest.Total} {
			check(t, written(t, v, 2), err, "0.00", nil)
		}
		loan, err := money.AmortizeLoan(dec(t, "0"), dec(t, "0.1"), 1, usd)
		check(t, len(loan.Schedule), err, 1, nil)
		row := loan.Schedule[0]
		for _, v := range []any{loan.Principal, loan.MonthlyPayment, loan.TotalPayment, loan.TotalInterest, row.Payment, row.Principal, row.Interest, row.Balance} {
			check(t, written(t, v, 2), nil, "0.00", nil)
		}
	})
	t.Run("given no or too large minor units, when read, then the error comes with a zero amount", func(t *testing.T) {
		huge := new(big.Int).Lsh(big.NewInt(1), decimal.MaxBigBits)
		for _, c := range []struct {
			units *big.Int
			want  error
		}{{nil, errs.ErrInvalidArgType}, {huge, errs.ErrOverflow}} {
			got, err := money.FromMinorUnits(c.units, usd)
			check(t, 0, err, 0, c.want)
			check(t, written(t, got, 2), nil, "0.00", nil)
		}
	})
	t.Run("given a helper, when its methods answer, then the results are amounts of its currency", func(t *testing.T) {
		h, err := money.NewHelper(money.FormatOptions{Options: usd})
		check(t, 0, err, 0, nil)
		cents, err := h.FromMinorUnits(big.NewInt(-5))
		check(t, written(t, cents, h.FractionDigits()), err, "-0.05", nil)
		yen, err := h.Convert(dec(t, "1"), dec(t, "150"), "JPY")
		check(t, written(t, yen, 0), err, "150", nil)
	})
	t.Run("given an amount finer than the currency, when it is computed with, then the error comes with zero results", func(t *testing.T) {
		fine := dec(t, "0.001")
		least, err := money.Min(decs(t, "1", "0.001"), usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
		check(t, written(t, least, 2), nil, "0.00", nil)
		shares, err := money.Split(fine, 2, usd)
		check(t, len(shares), err, 0, errs.ErrOutOfRange)
		allocated, err := money.Allocate(fine, decs(t, "1"), usd)
		check(t, len(allocated), err, 0, errs.ErrOutOfRange)
		discounted, err := money.ApplyDiscount(fine, money.Discount{Type: money.Fixed}, usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
		check(t, written(t, any(discounted.Final), 2), nil, "0.00", nil)
		printed, err := money.Format(fine, money.FormatOptions{Options: usd})
		check(t, printed, err, "", errs.ErrOutOfRange)
	})
	t.Run("given a result past the largest amount, when it is computed, then it overflows with a zero result", func(t *testing.T) {
		most := dec(t, "5e299997")
		sum, err := money.Add(most, most, usd)
		check(t, 0, err, 0, errs.ErrOverflow)
		check(t, written(t, sum, 2), nil, "0.00", nil)
		for _, ratio := range []string{"1", "10"} {
			tax, err := money.CalculateTax(most, dec(t, ratio), money.Exclusive, usd)
			check(t, 0, err, 0, errs.ErrOverflow)
			check(t, written(t, any(tax.Total), 2), nil, "0.00", nil)
		}
		interest, err := money.CompoundInterest(most, dec(t, "1"), dec(t, "1"), money.CompoundOptions{Options: usd})
		check(t, 0, err, 0, errs.ErrOverflow)
		check(t, written(t, any(interest.Total), 2), nil, "0.00", nil)
	})
}
