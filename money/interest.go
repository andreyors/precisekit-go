package money

import (
	"fmt"
	"math/big"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

const (
	// MaxMonths is the longest loan of AmortizeLoan.
	MaxMonths = 1200
	// MaxRateDigits is the most significant digits of the yearly rate of AmortizeLoan.
	MaxRateDigits = 1000
	// maxPeriods is the most compounding periods of CompoundInterest.
	maxPeriods = 10_000
	// precision is the number of significant digits of intermediate results.
	precision = 60
	// tinyRate: a rate whose leading digit is below this power of ten is too small to add
	// to 1, and first-order interest is exact far beyond the precision.
	tinyRate = -50
)

// CompoundOptions adds how often interest is compounded.
type CompoundOptions struct {
	Options
	CompoundsPerYear *int // 1 to 366, 1 when nil
}

// Interest is the result of CompoundInterest: Principal + Interest is Total.
type Interest struct{ Principal, Interest, Total decimal.Decimal }

// CompoundInterest returns principal * (1 + annualRate/n)^(n*years) for n periods a year.
// principal, annualRate and years may not be negative, and n*years has to be a whole number
// of at most 10000 periods.
func CompoundInterest(principal, annualRate, years decimal.Decimal, o CompoundOptions) (Interest, error) {
	digits, err := o.scale()
	if err != nil {
		return Interest{}, err
	}
	perYear := 1
	if o.CompoundsPerYear != nil {
		perYear = *o.CompoundsPerYear
	}
	if perYear < 1 || perYear > 366 {
		return Interest{}, outOfRange("compoundsPerYear %d, want 1 to 366", perYear)
	}
	units, err := o.loan(digits, principal, annualRate)
	if err != nil {
		return Interest{}, err
	}
	periods, err := countPeriods(years, perYear)
	if err != nil {
		return Interest{}, err
	}
	total := units
	if periods != 0 && !annualRate.IsZero() && units.Sign() != 0 {
		if total, err = grow(units, digits, annualRate, years, perYear, periods, o.mode()); err != nil {
			return Interest{}, err
		}
	}
	parts, err := allFromUnits(digits, units, new(big.Int).Sub(total, units), total)
	if err != nil {
		return Interest{}, err
	}
	return Interest{parts[0], parts[1], parts[2]}, nil
}

// loan converts a principal and checks that it and the rate are not negative.
func (o Options) loan(digits int, principal, annualRate decimal.Decimal) (*big.Int, error) {
	units, err := o.units(digits, principal)
	if err != nil {
		return nil, err
	}
	if units[0].Sign() < 0 {
		return nil, outOfRange("principal must not be negative")
	}
	if annualRate.Sign() < 0 {
		return nil, outOfRange("annualRate must not be negative")
	}
	return units[0], nil
}

// countPeriods returns years * perYear as a whole number of periods.
func countPeriods(years decimal.Decimal, perYear int) (int, error) {
	if years.Sign() < 0 {
		return 0, outOfRange("years must not be negative")
	}
	periods, err := years.Mul(decimal.FromInt(int64(perYear)))
	if err != nil || !periods.IsInteger() {
		return 0, fmt.Errorf("money: years * compoundsPerYear must be a whole number of periods: %w", errs.ErrNotInteger)
	}
	if periods.Cmp(decimal.FromInt(maxPeriods)) > 0 {
		return 0, outOfRange("more than %d compounding periods", maxPeriods)
	}
	return int(periods.BigInt().Int64()), nil
}

// grow returns the minor units a positive principal has grown to after periods.
func grow(units *big.Int, digits int, rate, years decimal.Decimal, perYear, periods int, mode decimal.RoundingMode) (*big.Int, error) {
	if err := checkGrowth(rate, periods); err != nil {
		return nil, err
	}
	principal, err := decimal.New(units, -digits)
	if err != nil {
		return nil, err
	}
	if rate.Exponent() < tinyRate {
		interest, err := product(principal, rate, years)
		if err != nil {
			return nil, err
		}
		extra, err := minorUnits(interest, digits, mode)
		if err != nil {
			return nil, err
		}
		return checked(extra.Add(extra, units))
	}
	growth, err := compound(rate, perYear, periods, precision)
	if err != nil {
		return nil, err
	}
	total, err := principal.Mul(growth)
	if err != nil {
		return nil, err
	}
	return minorUnits(total, digits, mode)
}

// checkGrowth rejects a rate that is certain to overflow, before raising it to a power.
func checkGrowth(rate decimal.Decimal, periods int) error {
	if e := rate.Exponent(); e > 0 && e > decimal.MaxExponent/periods {
		return overflow()
	}
	return nil
}

// compound returns (1 + annualRate/perYear)^periods to digits significant digits.
func compound(annualRate decimal.Decimal, perYear, periods, digits int) (decimal.Decimal, error) {
	rate, err := annualRate.Quo(decimal.FromInt(int64(perYear)), digits, decimal.HalfUp)
	if err != nil {
		return decimal.Decimal{}, err
	}
	base, err := decimal.FromInt(1).Add(rate)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return base.Pow(decimal.FromInt(int64(periods)), digits)
}

// product multiplies from left to right.
func product(first decimal.Decimal, factors ...decimal.Decimal) (decimal.Decimal, error) {
	for _, f := range factors {
		var err error
		if first, err = first.Mul(f); err != nil {
			return decimal.Decimal{}, err
		}
	}
	return first, nil
}

// minorUnits rounds a computed value to minor units.
func minorUnits(d decimal.Decimal, digits int, mode decimal.RoundingMode) (*big.Int, error) {
	if d.IsZero() {
		return new(big.Int), nil
	}
	lead := d.Exponent() + digits
	if lead > decimal.MaxExponent {
		return nil, overflow()
	}
	// Below a tenth of a minor unit only the direction matters: stand in one tenth rather
	// than divide by a huge power of ten.
	if lead < -1 {
		return rounded(big.NewInt(int64(d.Sign())), big.NewInt(10), &mode)
	}
	value, exp := d.Coefficient()
	if shift := exp + digits; shift < 0 {
		return rounded(value, pow10(-shift), &mode)
	} else {
		return checked(value.Mul(value, pow10(shift)))
	}
}

// Installment is one month of a loan: Payment is Principal + Interest, and Balance is what
// is still owed after it.
type Installment struct {
	Period                                int
	Payment, Principal, Interest, Balance decimal.Decimal
}

// Loan is a loan paid off in monthly installments.
type Loan struct {
	Principal, MonthlyPayment, TotalPayment, TotalInterest decimal.Decimal
	Schedule                                               []Installment
}

// AmortizeLoan schedules months payments, 1 to MaxMonths, of a loan at a yearly rate. The
// last payment takes what is left, so that the balance ends at zero and the principal parts
// add up to the principal.
//
// The principal has at most MaxAmountDigits digits of minor units and the rate at most
// MaxRateDigits significant digits; a longer one is errs.ErrOutOfRange.
func AmortizeLoan(principal, annualRate decimal.Decimal, months int, o Options) (Loan, error) {
	digits, err := o.scale()
	if err != nil {
		return Loan{}, err
	}
	if months < 1 || months > MaxMonths {
		return Loan{}, outOfRange("months %d, want 1 to %d", months, MaxMonths)
	}
	if err := checkAmount("principal", principal, digits); err != nil {
		return Loan{}, err
	}
	if err := checkRate(annualRate); err != nil {
		return Loan{}, err
	}
	units, err := o.loan(digits, principal, annualRate)
	if err != nil {
		return Loan{}, err
	}
	payment := new(big.Int)
	interest := noInterest
	if units.Sign() != 0 {
		if payment, interest, err = terms(units, digits, annualRate, months, o.mode()); err != nil {
			return Loan{}, err
		}
	}
	return schedule(units, payment, digits, months, interest)
}

// checkRate bounds the digits of a yearly rate before it is turned into integers. Its size
// is bounded by checkGrowth.
func checkRate(rate decimal.Decimal) error {
	if rate.IsZero() {
		return nil
	}
	if _, low := rate.Coefficient(); rate.Exponent()-low >= MaxRateDigits {
		return outOfRange("annualRate has more than %d digits", MaxRateDigits)
	}
	return nil
}

// noInterest is the interest of a month at no rate, or on nothing.
func noInterest(*big.Int) (*big.Int, error) { return zero, nil }

// zero is shared and read only.
var zero = new(big.Int)

// terms returns the monthly payment and the interest of a month on a balance. The interest
// is read only and holds until the next call.
func terms(units *big.Int, digits int, rate decimal.Decimal, months int, mode decimal.RoundingMode) (*big.Int, func(*big.Int) (*big.Int, error), error) {
	if rate.IsZero() {
		payment, err := rounded(units, big.NewInt(int64(months)), &mode)
		return payment, noInterest, err
	}
	if err := checkGrowth(rate, months); err != nil {
		return nil, nil, err
	}
	twelve := decimal.FromInt(12)
	if rate.Exponent() < tinyRate {
		payment, err := monthlyPayment(units, digits, rate, months, mode)
		return payment, func(balance *big.Int) (*big.Int, error) {
			owed, err := decimal.New(balance, -digits)
			if err != nil {
				return nil, err
			}
			yearly, err := owed.Mul(rate)
			if err != nil {
				return nil, err
			}
			monthly, err := yearly.Quo(twelve, precision, decimal.HalfUp)
			if err != nil {
				return nil, err
			}
			return minorUnits(monthly, digits, mode)
		}, err
	}
	payment, err := monthlyPayment(units, digits, rate, months, mode)
	num, den := fraction(rate)
	den.Mul(den, big.NewInt(12))
	// One set of integers serves every month.
	owed, interest, rest := new(big.Int), new(big.Int), new(big.Int)
	return payment, func(balance *big.Int) (*big.Int, error) {
		return roundedTo(interest, rest, owed.Mul(balance, num), den, &mode)
	}, err
}

// monthlyPayment returns the annuity units*r*(1+r)^n / ((1+r)^n - 1) for a monthly rate r
// above zero, in minor units.
func monthlyPayment(units *big.Int, digits int, annualRate decimal.Decimal, months int, mode decimal.RoundingMode) (*big.Int, error) {
	// An interest this small cannot reach the next half or whole unit above units/months:
	// a quarter of 1/months stands for it, and spares a huge power of ten.
	if len(units.String())+annualRate.Exponent() < -3 {
		num := new(big.Int).Lsh(units, 2)
		return rounded(num.Add(num, big.NewInt(1)), big.NewInt(4*int64(months)), &mode)
	}
	// With r = a/b in lowest terms and d = ((a+b)^n - b^n)/a, the payment is
	// units*(a+b)^n / (b*d), with no factor common to (a+b)^n and b*d. It is a whole or
	// half unit only if b*d divides 2*units, and d is at least (a+b)^(n-1): where that
	// allows it, the exact fraction is short.
	num, den := fraction(annualRate)
	r := new(big.Rat).SetFrac(num, den.Mul(den, big.NewInt(12)))
	a, b := r.Num(), r.Denom()
	sum := new(big.Int).Add(a, b)
	if (months-1)*(sum.BitLen()-1) <= units.BitLen() {
		n := big.NewInt(int64(months))
		grown := new(big.Int).Exp(sum, n, nil)
		d := new(big.Int).Exp(b, n, nil)
		d.Quo(d.Sub(grown, d), a)
		return rounded(grown.Mul(grown, units), d.Mul(d, b), &mode)
	}
	return annuity(units, digits, annualRate, months, mode)
}

// annuity is monthlyPayment for a payment which is not a whole or half unit: it takes
// more digits until the error of the computation cannot change the rounding. A payment
// longer than the precision keeps its error.
func annuity(units *big.Int, digits int, annualRate decimal.Decimal, months int, mode decimal.RoundingMode) (*big.Int, error) {
	principal, err := decimal.New(units, -digits)
	if err != nil {
		return nil, err
	}
	// (1+r)^n - 1 cancels as many leading digits as the rate has zeros after the point, so
	// those are worked on top of the digits that count.
	zeros := max(0, -annualRate.Exponent())
	for counting := precision; ; counting *= 2 {
		working := min(counting+zeros, decimal.MaxPrecision)
		payment, err := quotient(principal, annualRate, months, working)
		if err != nil {
			return nil, err
		}
		if payment.Exponent()+digits >= precision || working == decimal.MaxPrecision {
			return minorUnits(payment, digits, mode)
		}
		// The last 8 counting digits are more than the error reaches.
		slack, err := decimal.New(big.NewInt(1), payment.Exponent()+8-counting)
		if err != nil {
			return nil, err
		}
		low, err := payment.Sub(slack)
		if err != nil {
			return nil, err
		}
		high, err := payment.Add(slack)
		if err != nil {
			return nil, err
		}
		down, err := minorUnits(low, digits, mode)
		if err != nil {
			return nil, err
		}
		up, err := minorUnits(high, digits, mode)
		if err != nil || down.Cmp(up) == 0 {
			return up, err
		}
	}
}

// quotient computes the annuity with working significant digits.
func quotient(principal, annualRate decimal.Decimal, months, working int) (decimal.Decimal, error) {
	rate, err := annualRate.Quo(decimal.FromInt(12), working, decimal.HalfUp)
	if err != nil {
		return decimal.Decimal{}, err
	}
	growth, err := compound(annualRate, 12, months, working)
	if err != nil {
		return decimal.Decimal{}, err
	}
	numerator, err := product(principal, rate, growth)
	if err != nil {
		return decimal.Decimal{}, err
	}
	// Past every digit of principal * rate and of the result, the 1 of growth - 1 cannot
	// reach the rounding, and subtracting it exactly would write out all of growth.
	denominator := growth
	if coef, _ := numerator.Coefficient(); growth.Exponent() <= coef.BitLen()/3+working+2 {
		if denominator, err = growth.Sub(decimal.FromInt(1)); err != nil {
			return decimal.Decimal{}, err
		}
	}
	return numerator.Quo(denominator, working, decimal.HalfUp)
}

// schedule pays off a balance month by month.
func schedule(units, payment *big.Int, digits, months int, interestOn func(*big.Int) (*big.Int, error)) (Loan, error) {
	balance := new(big.Int).Set(units)
	totalPayment, totalInterest := new(big.Int), new(big.Int)
	rows := make([]Installment, months)
	// fromUnits copies, so one integer of each serves every month.
	paid, total := new(big.Int), new(big.Int)
	// Most months pay exactly the monthly payment, and a Decimal never changes: one serves
	// all of them and the loan.
	monthly, err := fromUnits(payment, digits)
	if err != nil {
		return Loan{}, err
	}
	for i := range rows {
		interest, err := interestOn(balance)
		if err != nil {
			return Loan{}, err
		}
		// What the payment leaves for the principal, at least nothing and at most all of
		// it; the last month takes all.
		paid.Sub(payment, interest)
		if i == months-1 || paid.Cmp(balance) >= 0 {
			paid.Set(balance)
		} else if paid.Sign() < 0 {
			paid.SetInt64(0)
		}
		balance.Sub(balance, paid)
		total.Add(paid, interest)
		totalPayment.Add(totalPayment, total)
		totalInterest.Add(totalInterest, interest)
		row := &rows[i]
		row.Period = i + 1
		if total.Cmp(payment) == 0 {
			row.Payment = monthly
		} else if row.Payment, err = fromUnits(total, digits); err != nil {
			return Loan{}, err
		}
		for _, part := range [...]struct {
			to    *decimal.Decimal
			units *big.Int
		}{{&row.Principal, paid}, {&row.Interest, interest}, {&row.Balance, balance}} {
			if *part.to, err = fromUnits(part.units, digits); err != nil {
				return Loan{}, err
			}
		}
	}
	totals, err := allFromUnits(digits, units, totalPayment, totalInterest)
	if err != nil {
		return Loan{}, err
	}
	return Loan{totals[0], monthly, totals[1], totals[2], rows}, nil
}
