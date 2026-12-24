package money_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

func TestCompoundInterest(t *testing.T) {
	monthly := money.CompoundOptions{Options: usd, CompoundsPerYear: new(12)}
	yearly := money.CompoundOptions{Options: usd}
	t.Run("Given a rate and a term When compounded Then principal and interest make the total", func(t *testing.T) {
		got, err := money.CompoundInterest(dec(t, "1000"), dec(t, "0.05"), dec(t, "2"), monthly)
		check(t, got, err, money.Interest{Principal: "1000.00", Interest: "104.94", Total: "1104.94"}, nil)
		got, err = money.CompoundInterest(dec(t, "100"), dec(t, "0.1"), dec(t, "2"), yearly)
		check(t, got, err, money.Interest{Principal: "100.00", Interest: "21.00", Total: "121.00"}, nil)
	})
	t.Run("Given nothing to grow When compounded Then there is no interest", func(t *testing.T) {
		for _, c := range [][3]string{{"0", "0.1", "2"}, {"100", "0", "2"}, {"100", "0.1", "0"}} {
			got, err := money.CompoundInterest(dec(t, c[0]), dec(t, c[1]), dec(t, c[2]), yearly)
			if err != nil || got.Interest != "0.00" || got.Total != got.Principal {
				t.Errorf("CompoundInterest(%v) = %v, %v", c, got, err)
			}
		}
	})
	t.Run("Given a rate below 1e-50 When compounded Then the interest is simple interest", func(t *testing.T) {
		got, err := money.CompoundInterest(dec(t, "100"), dec(t, "1e-200000"), dec(t, "1"), money.CompoundOptions{Options: in(decimal.Ceil)})
		check(t, got, err, money.Interest{Principal: "100.00", Interest: "0.01", Total: "100.01"}, nil)
		got, err = money.CompoundInterest(dec(t, "1e60"), dec(t, "1e-51"), dec(t, "100"), yearly)
		check(t, got.Interest, err, "100000000000.00", nil)
	})
	t.Run("Given arguments out of bounds When compounded Then it says why", func(t *testing.T) {
		for _, c := range []struct {
			principal, rate, years string
			o                      money.CompoundOptions
			want                   error
		}{
			{"100", "0.1", "1", money.CompoundOptions{Options: usd, CompoundsPerYear: new(0)}, errs.ErrOutOfRange},
			{"100", "0.1", "1", money.CompoundOptions{Options: usd, CompoundsPerYear: new(367)}, errs.ErrOutOfRange},
			{"-1", "0.1", "1", yearly, errs.ErrOutOfRange},
			{"0.001", "0.1", "1", yearly, errs.ErrOutOfRange},
			{"100", "-0.1", "1", yearly, errs.ErrOutOfRange},
			{"100", "0.1", "-1", yearly, errs.ErrOutOfRange},
			{"100", "0.1", "0.3", yearly, errs.ErrNotInteger},
			{"100", "0.1", "1e300000", monthly, errs.ErrNotInteger},
			{"100", "0.1", "10001", yearly, errs.ErrOutOfRange},
			{"100", "1e200000", "2", yearly, errs.ErrOverflow},
			{"100", "1e40", "10000", yearly, errs.ErrOverflow},
			{"1e299997", "1", "10", yearly, errs.ErrOverflow},
			{"100", "0.1", "1", money.CompoundOptions{}, errs.ErrOutOfRange},
		} {
			got, err := money.CompoundInterest(dec(t, c.principal), dec(t, c.rate), dec(t, c.years), c.o)
			check(t, got, err, money.Interest{}, c.want)
		}
	})
}

func row(period int, payment, principal, interest, balance string) money.Installment {
	return money.Installment{Period: period, Payment: payment, Principal: principal, Interest: interest, Balance: balance}
}

func checkLoan(t *testing.T, got money.Loan, err error, want money.Loan) {
	t.Helper()
	if err != nil || got.Principal != want.Principal || got.MonthlyPayment != want.MonthlyPayment || got.TotalPayment != want.TotalPayment || got.TotalInterest != want.TotalInterest || len(got.Schedule) != len(want.Schedule) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	for i := range want.Schedule {
		if got.Schedule[i] != want.Schedule[i] {
			t.Errorf("row %d = %+v, want %+v", i, got.Schedule[i], want.Schedule[i])
		}
	}
}

func TestAmortizeLoan(t *testing.T) {
	t.Run("Given an interest-free plan When amortized Then the last payment takes the remainder", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "100"), dec(t, "0"), 3, usd)
		checkLoan(t, got, err, money.Loan{Principal: "100.00", MonthlyPayment: "33.33", TotalPayment: "100.00", TotalInterest: "0.00", Schedule: []money.Installment{
			row(1, "33.33", "33.33", "0.00", "66.67"), row(2, "33.33", "33.33", "0.00", "33.34"), row(3, "33.34", "33.34", "0.00", "0.00"),
		}})
	})
	t.Run("Given an interest-bearing loan When amortized Then the balance ends at zero", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "1000"), dec(t, "0.12"), 3, usd)
		checkLoan(t, got, err, money.Loan{Principal: "1000.00", MonthlyPayment: "340.02", TotalPayment: "1020.07", TotalInterest: "20.07", Schedule: []money.Installment{
			row(1, "340.02", "330.02", "10.00", "669.98"), row(2, "340.02", "333.32", "6.70", "336.66"), row(3, "340.03", "336.66", "3.37", "0.00"),
		}})
	})
	t.Run("Given a payment that clears the balance early When amortized Then later rows are zero", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "0.02"), dec(t, "0"), 3, in(decimal.Up))
		checkLoan(t, got, err, money.Loan{Principal: "0.02", MonthlyPayment: "0.01", TotalPayment: "0.02", TotalInterest: "0.00", Schedule: []money.Installment{
			row(1, "0.01", "0.01", "0.00", "0.01"), row(2, "0.01", "0.01", "0.00", "0.00"), row(3, "0.00", "0.00", "0.00", "0.00"),
		}})
	})
	t.Run("Given interest above the payment When amortized Then no principal is paid until the end", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "1"), dec(t, "1000"), 3, in(decimal.Down))
		if err != nil || len(got.Schedule) != 3 || got.Schedule[0].Principal != "0.00" || got.Schedule[0].Balance != "1.00" || got.Schedule[2].Principal != "1.00" {
			t.Errorf("got %+v, %v", got, err)
		}
	})
	// Any rate above zero puts the exact payment above principal/months.
	t.Run("Given a rate below 1e-50 When amortized Then the payment is rounded as the annuity", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "100"), dec(t, "1e-200000"), 2, in(decimal.Up))
		checkLoan(t, got, err, money.Loan{Principal: "100.00", MonthlyPayment: "50.01", TotalPayment: "100.02", TotalInterest: "0.02", Schedule: []money.Installment{
			row(1, "50.01", "50.00", "0.01", "50.00"), row(2, "50.01", "50.00", "0.01", "0.00"),
		}})
		for _, c := range []struct {
			principal, rate, want string
			months                int
			mode                  decimal.RoundingMode
		}{
			{"0.05", "1e-60", "0.03", 2, decimal.HalfEven},
			{"0.05", "1e-60", "0.03", 2, decimal.HalfDown},
			{"0.04", "1e-60", "0.01", 3, decimal.HalfUp},
			{"100", "1e-60", "50.00", 2, decimal.Down},
			{"100", "1e-60", "50.01", 2, decimal.Ceil},
			// The interest of a large principal is more than a cent.
			{"1e60", "1.2e-51", "1" + strings.Repeat("0", 51) + "100000000.00", 1, decimal.HalfEven},
			{"1e60", "1.2e-51", "5" + strings.Repeat("0", 51) + "75000000.00", 2, decimal.HalfEven},
		} {
			got, err := money.AmortizeLoan(dec(t, c.principal), dec(t, c.rate), c.months, in(c.mode))
			check(t, got.MonthlyPayment, err, c.want, nil)
		}
	})
	t.Run("Given no principal When amortized Then every row is zero", func(t *testing.T) {
		got, err := money.AmortizeLoan(dec(t, "0"), dec(t, "0.1"), 2, usd)
		zero := "0.00"
		checkLoan(t, got, err, money.Loan{Principal: zero, MonthlyPayment: zero, TotalPayment: zero, TotalInterest: zero, Schedule: []money.Installment{
			row(1, zero, zero, zero, zero), row(2, zero, zero, zero, zero),
		}})
	})
	t.Run("Given arguments out of bounds When amortized Then it says why", func(t *testing.T) {
		for _, c := range []struct {
			principal, rate string
			months          int
			o               money.Options
			want            error
		}{
			{"100", "0.1", 0, usd, errs.ErrOutOfRange},
			{"100", "0.1", money.MaxMonths + 1, usd, errs.ErrOutOfRange},
			{"-1", "0.1", 3, usd, errs.ErrOutOfRange},
			{"0.001", "0.1", 3, usd, errs.ErrOutOfRange},
			{"100", "-0.1", 3, usd, errs.ErrOutOfRange},
			{"100", "1e200000", 12, usd, errs.ErrOverflow},
			{"100", "1e300000", 1, usd, errs.ErrOverflow},
			{"1e299998", "12", 2, usd, errs.ErrOutOfRange},
			{"100", "0.1", 3, money.Options{}, errs.ErrOutOfRange},
		} {
			got, err := money.AmortizeLoan(dec(t, c.principal), dec(t, c.rate), c.months, c.o)
			check(t, len(got.Schedule), err, 0, c.want)
		}
	})
}

func TestAmortizeLoanSmallRates(t *testing.T) {
	t.Run("Given rates from 1e-50 to 1e-20 When amortized Then the payment is the exact annuity", func(t *testing.T) {
		wrong := 0
		for exp := -50; exp <= -20; exp++ {
			for _, digits := range []string{"1", "7.3"} {
				rate := digits + "e" + strconv.Itoa(exp)
				for _, principal := range []string{"0.05", "100", "50000000", "1000000000000"} {
					for _, months := range []int{1, 2, 7, 60} {
						for _, mode := range []decimal.RoundingMode{decimal.HalfEven, decimal.Up} {
							got, err := money.AmortizeLoan(dec(t, principal), dec(t, rate), months, in(mode))
							want := exactPayment(t, principal, dec(t, rate), months, 2, mode)
							if err != nil || got.MonthlyPayment != want {
								if wrong++; wrong <= 3 {
									t.Errorf("%s at %s over %d, %v: got %s, %v; want %s", principal, rate, months, mode, got.MonthlyPayment, err, want)
								}
							}
						}
					}
				}
			}
		}
		if wrong > 0 {
			t.Errorf("%d payments are wrong", wrong)
		}
	})
}

func TestAmortizeLoanOneMonthAtATinyRate(t *testing.T) {
	zeros := func(n int) string { return strings.Repeat("0", n) }
	t.Run("Given a one-month payment of exactly a whole or half cent When amortized Then nothing is added to it", func(t *testing.T) {
		for _, c := range []struct {
			principal string
			mode      decimal.RoundingMode
			want      string
		}{
			// The interest is exactly half a cent: even keeps the cent below.
			{"5e49", decimal.HalfEven, "5" + zeros(49) + ".00"},
			// The interest is exactly ten million: nothing is left to round up.
			{"1e60", decimal.Up, "1" + zeros(51) + "100000000.00"},
			{"1e60", decimal.Ceil, "1" + zeros(51) + "100000000.00"},
		} {
			got, err := money.AmortizeLoan(dec(t, c.principal), dec(t, "1.2e-51"), 1, in(c.mode))
			check(t, got.MonthlyPayment, err, c.want, nil)
		}
	})
}

func TestAmortizeLoanPaymentOnATie(t *testing.T) {
	t.Run("Given a payment of exactly a whole or half minor unit When amortized Then it is rounded as that", func(t *testing.T) {
		for _, c := range []struct {
			principal, rate string
			months          int
			mode            decimal.RoundingMode
		}{
			{"6", "0.01", 1, decimal.HalfEven},
			{"30", "0.01", 1, decimal.HalfEven},
			{"12", "0.01", 1, decimal.Up},
			{"6", "1", 2, decimal.Up},
			// Half the principal and its interest over two months end in exactly half a cent.
			{"1e48", "8e-50", 2, decimal.HalfEven},
			// Over three months the same tie is passed by less than 60 digits can tell.
			{"1.5e48", "6e-50", 3, decimal.HalfEven},
		} {
			got, err := money.AmortizeLoan(dec(t, c.principal), dec(t, c.rate), c.months, in(c.mode))
			check(t, got.MonthlyPayment, err, exactPayment(t, c.principal, dec(t, c.rate), c.months, 2, c.mode), nil)
		}
	})
}
