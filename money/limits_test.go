package money_test

import (
	"strings"
	"testing"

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

