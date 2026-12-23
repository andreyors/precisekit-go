package money

import (
	"github.com/andreyors/precisekit-go/decimal"
)

const (
	MaxMonths = 1200

	maxPeriods = 10_000

	precision = 60

	tinyRate = -50
)

type CompoundOptions struct {
	Options
	CompoundsPerYear *int
}

type Interest struct{ Principal, Interest, Total string }

func CompoundInterest(principal, annualRate, years decimal.Decimal, o CompoundOptions) (Interest, error) {
	var r0 Interest
	var r1 error
	return r0, r1
}

type Installment struct {
	Period                                int
	Payment, Principal, Interest, Balance string
}

type Loan struct {
	Principal, MonthlyPayment, TotalPayment, TotalInterest string
	Schedule                                               []Installment
}

func AmortizeLoan(principal, annualRate decimal.Decimal, months int, o Options) (Loan, error) {
	var r0 Loan
	var r1 error
	return r0, r1
}
