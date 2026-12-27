package money_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

// nines is a whole number of n digits.
func nines(n int) string { return strings.Repeat("9", n) }

func TestAmortizeLoanSizeLimits(t *testing.T) {
	// 998 digits and the two decimals of a cent make 1000 digits of minor units.
	t.Run("Given the longest principal and rate When amortized Then the schedule is computed", func(t *testing.T) {
		for _, c := range [][2]string{
			{nines(998), "0.05"},
			{"100", "9e999"},
			{"100", "1e1000"},
			{"100", "0." + nines(1000)},
		} {
			got, err := money.AmortizeLoan(dec(t, c[0]), dec(t, c[1]), 2, usd)
			check(t, len(got.Schedule), err, 2, nil)
		}
	})
	t.Run("Given a longer principal or rate When amortized Then it is out of range", func(t *testing.T) {
		for _, c := range [][2]string{
			{nines(999), "0.05"},
			{nines(999), "0"},
			{"7e299900", "0.05"},
			{"100", "0." + nines(1001)},
		} {
			got, err := money.AmortizeLoan(dec(t, c[0]), dec(t, c[1]), 2, usd)
			check(t, len(got.Schedule), err, 0, errs.ErrOutOfRange)
		}
	})
}

func TestAllocateSizeLimits(t *testing.T) {
	ones := func(n int) []decimal.Decimal { return slices.Repeat(decs(t, "1"), n) }
	t.Run("Given the most and the longest ratios When allocated Then the shares are computed", func(t *testing.T) {
		got, err := money.Allocate(dec(t, nines(998)), ones(10_000), usd)
		check(t, len(got), err, 10_000, nil)
		// From the lowest digit of one ratio to the leading digit of another: 1000 digits.
		for _, ratios := range [][]decimal.Decimal{decs(t, "1e999", "1"), decs(t, "1e998", "0.1"), decs(t, "1e-300000", "1e-299001"), decs(t, "1e200000", "1e200999"), decs(t, "1", "0e-200000")} {
			got, err = money.Allocate(dec(t, "1"), ratios, usd)
			check(t, len(got), err, len(ratios), nil)
		}
	})
	t.Run("Given more or longer ratios or a longer amount When allocated Then it is out of range", func(t *testing.T) {
		for _, c := range []struct {
			amount string
			ratios []decimal.Decimal
		}{
			{"1", ones(10_001)},
			{"1", decs(t, "1e1000", "1")},
			{"1", decs(t, strings.Repeat("1", 1001))},
			{"1", decs(t, "1e999", "0.1")},
			{"1", decs(t, "1e-300000", "1e-299000")},
			{"1", decs(t, "1e-300000", "1e299999")},
			{nines(999), ones(2)},
			{"-" + nines(999), ones(2)},
		} {
			got, err := money.Allocate(dec(t, c.amount), c.ratios, usd)
			check(t, len(got), err, 0, errs.ErrOutOfRange)
		}
	})
}

func TestSumMinMaxSizeLimits(t *testing.T) {
	functions := []func([]decimal.Decimal, money.Options) (decimal.Decimal, error){money.Sum, money.Min, money.Max}
	ones := func(n int) []decimal.Decimal { return slices.Repeat(decs(t, "1"), n) }
	t.Run("Given the most and the longest amounts When combined Then there is a result", func(t *testing.T) {
		for _, f := range functions {
			for _, amounts := range [][]decimal.Decimal{ones(10_000), decs(t, nines(998), "-"+nines(998))} {
				_, err := f(amounts, usd)
				check(t, 0, err, 0, nil)
			}
		}
		got, err := money.Sum(decs(t, "1e-300000", "0.001", "0"), in(decimal.Up))
		checkAmount(t, got, err, "0.02", nil)
		got, err = money.Sum(decs(t, "-1e-300000", "1"), in(decimal.Down))
		checkAmount(t, got, err, "1.00", nil)
		_, err = money.Sum(decs(t, "1e-300000"), usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
	})
	t.Run("Given more amounts or a longer one When combined Then it is out of range", func(t *testing.T) {
		for _, f := range functions {
			for _, amounts := range [][]decimal.Decimal{ones(10_001), decs(t, "1", nines(999)), decs(t, "-1e299000")} {
				got, err := f(amounts, usd)
				checkAmount(t, got, err, "", errs.ErrOutOfRange)
			}
		}
	})
}

func TestBadInputToListsAndShares(t *testing.T) {
	bad := money.Options{}
	_, err := money.Sum(decs(t, "1"), bad)
	check(t, 0, err, 0, errs.ErrOutOfRange)
	_, err = money.Max(nil, bad)
	check(t, 0, err, 0, errs.ErrOutOfRange)
	// An amount finer than a cent has no shares without a rounding mode.
	_, err = money.Allocate(dec(t, "1.001"), decs(t, "1", "1"), usd)
	check(t, 0, err, 0, errs.ErrOutOfRange)
	_, err = money.Split(dec(t, "1.001"), 2, usd)
	check(t, 0, err, 0, errs.ErrOutOfRange)
}
