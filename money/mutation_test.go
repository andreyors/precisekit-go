package money_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

// A failed comparison or sign test must not answer as if it had succeeded.
func TestAnswersWithAnError(t *testing.T) {
	bad := dec(t, "0.001")
	one := dec(t, "1")
	for _, c := range []struct {
		a, b decimal.Decimal
		o    money.Options
	}{{bad, one, usd}, {one, bad, usd}, {one, one, money.Options{}}} {
		if got, err := money.Compare(c.a, c.b, c.o); got != 0 || !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Compare = %v, %v", got, err)
		}
	}
	if got, err := money.IsPositive(bad, usd); got || !errors.Is(err, errs.ErrOutOfRange) {
		t.Errorf("IsPositive = %v, %v", got, err)
	}
	if got, err := money.IsNegative(bad.Neg(), usd); got || !errors.Is(err, errs.ErrOutOfRange) {
		t.Errorf("IsNegative = %v, %v", got, err)
	}
}

func TestCompoundInterestBoundaries(t *testing.T) {
	compound := func(principal, rate, years string, perYear int) (money.Interest, error) {
		return money.CompoundInterest(dec(t, principal), dec(t, rate), dec(t, years), money.CompoundOptions{Options: usd, CompoundsPerYear: &perYear})
	}
	t.Run("Given no time When compounded at a high rate Then there is no interest", func(t *testing.T) {
		got, err := compound("100", "100", "0", 1)
		check(t, interestTexts(got), err, [3]string{"100.00", "0.00", "100.00"}, nil)
	})
	t.Run("Given a rate of 1e-50 When compounded Then it is added to one at 60 digits", func(t *testing.T) {
		got, err := compound("1e70", "1.23456789012345678901e-50", "1", 1)
		checkAmount(t, got.Interest, err, "123456789000000000000.00", nil)
	})
	t.Run("Given a rate at the growth limit When compounded Then it is computed", func(t *testing.T) {
		got, err := compound("1", "1e30", "100", 100)
		check(t, strings.Index(got.Total.StringFixed(2), "."), err, 280001, nil)
	})
	t.Run("Given a rate above the growth limit When compounded Then it overflows, though the result would fit", func(t *testing.T) {
		_, err := compound("1", "1e31", "100", 100)
		check(t, 0, err, 0, errs.ErrOverflow)
	})
	t.Run("Given a loan at the growth limit When amortized Then it is computed", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "1"), dec(t, "1e250"), 1200, usd)
		check(t, len(got.Schedule), err, 1200, nil)
	})
}

func TestTinyRateInterestOfALargeBalance(t *testing.T) {
	t.Run("Given a rate below 1e-50 When the balance is large Then a month owes a twelfth of the yearly interest", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "1e60"), dec(t, "1.2e-51"), 1, usd)
		checkAmount(t, got.TotalInterest, err, "100000000.00", nil)
	})
}

func TestTinyRatePaymentKeepsWhatTheFirstOrderLeavesOut(t *testing.T) {
	t.Run("Given a rate below 1e-50 When the first order lands on a tie or a whole cent Then the payment is above it", func(t *testing.T) {
		for _, c := range []struct {
			principal, rate string
			months          int
			mode            decimal.RoundingMode
		}{
			// Half of 1e49 and its interest over two months end in exactly half a cent.
			{"1e49", "8e-51", 2, decimal.HalfEven},
			// The interest is far below a cent and still rounds up.
			{"100.00", "1e-200000", 1, decimal.Up},
		} {
			got, err := money.AmortizeLoan(dec(t, c.principal), dec(t, c.rate), c.months, in(c.mode))
			check(t, got.MonthlyPayment.StringFixed(2), err, exactPayment(t, c.principal, dec(t, c.rate), c.months, 2, c.mode), nil)
		}
	})
}

func TestAmortizeLoanPaymentJustOffABoundary(t *testing.T) {
	t.Run("Given a payment just below a tie or a whole tie the short fraction misses When amortized Then it is rounded from the annuity", func(t *testing.T) {
		for _, c := range []struct {
			principal, rate string
			months          int
			mode            decimal.RoundingMode
		}{
			// Below half a cent over 50000...000.00 by less than 60 digits can tell.
			{"1e48", "7." + strings.Repeat("9", 40) + "e-50", 2, decimal.HalfEven},
			// Exactly half a cent, from a fraction of 24 bits.
			{"110449.50", "1", 6, decimal.HalfDown},
			{"110449.50", "1", 6, decimal.HalfUp},
		} {
			got, err := money.AmortizeLoan(dec(t, c.principal), dec(t, c.rate), c.months, in(c.mode))
			check(t, got.MonthlyPayment.StringFixed(2), err, exactPayment(t, c.principal, dec(t, c.rate), c.months, 2, c.mode), nil)
		}
	})
	t.Run("Given a rate of 1e-50 with more than 60 digits When a month owes just over half a cent Then it owes a cent", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "1e48"), dec(t, "6."+strings.Repeat("0", 70)+"1e-50"), 1, usd)
		checkAmount(t, got.TotalInterest, err, "0.01", nil)
	})
}
