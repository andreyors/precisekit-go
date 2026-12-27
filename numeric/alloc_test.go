package numeric_test

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/numeric"
)

func TestAllocsNumeric(t *testing.T) {
	parse := func(s string) decimal.Decimal {
		d, err := decimal.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	values := make([]decimal.Decimal, 100)
	for i := range values {
		values[i] = parse(strconv.Itoa((i*7919)%1000) + ".25")
	}
	x, y, r, e := parse("1234567.89"), parse("98765.4"), parse("-0.0725"), decimal.FromInt(12)
	m, n := big.NewInt(1234567890), big.NewInt(987654321)
	smallPrime, prime := big.NewInt(999983), new(big.Int).SetUint64(18446744073709551557)
	hundred, thousand := big.NewInt(100), big.NewInt(1000)
	low, high := new(big.Int), new(big.Int).Lsh(big.NewInt(1), 256)
	random := func() float64 { return 0.5 }
	alloctest.Check(t,
		alloctest.Case{Name: "sum100", Allocs: 99, Bytes: 4752, Run: func() { _, _ = numeric.Sum(values) }},
		alloctest.Case{Name: "average100", Allocs: 103, Bytes: 4960, Run: func() { _, _ = numeric.Average(values, 40) }},
		alloctest.Case{Name: "median100", Allocs: 3, Bytes: 2784, Run: func() { _, _ = numeric.Median(values) }},
		alloctest.Case{Name: "multiply", Allocs: 1, Bytes: 48, Run: func() { _, _ = numeric.Multiply(x, r) }},
		alloctest.Case{Name: "divide", Allocs: 5, Bytes: 216, Run: func() { _, _ = numeric.Divide(x, r, 40) }},
		alloctest.Case{Name: "power", Allocs: 48, Bytes: 2168, Run: func() { _, _ = numeric.Power(y, e, 40) }},
		alloctest.Case{Name: "percentage", Allocs: 6, Bytes: 264, Run: func() { _, _ = numeric.Percentage(x, y, 40) }},
		alloctest.Case{Name: "percentageChange", Allocs: 7, Bytes: 312, Run: func() { _, _ = numeric.PercentageChange(x, y, 40) }},
		alloctest.Case{Name: "clamp", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.Clamp(x, y, x) }},
		alloctest.Case{Name: "toNumber", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.ToNumber("-1234567.89") }},
		alloctest.Case{Name: "safeToNumber", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.SafeToNumber(" 1234567.89 ") }},
		alloctest.Case{Name: "safeToInteger", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.SafeToInteger(" 1234567 ") }},
		alloctest.Case{Name: "safeToBigInt", Allocs: 4, Bytes: 120, Run: func() { _, _ = numeric.SafeToBigInt("123456789012345678901234567890") }},
		alloctest.Case{Name: "safeToDecimalString", Allocs: 2, Bytes: 64, Run: func() { _, _ = numeric.SafeToDecimalString(" 1234567.8900 ") }},
		alloctest.Case{Name: "gcd", Allocs: 4, Bytes: 56, Run: func() { _, _ = numeric.GCD(m, n) }},
		alloctest.Case{Name: "lcm", Allocs: 5, Bytes: 104, Run: func() { _, _ = numeric.LCM(m, n) }},
		alloctest.Case{Name: "isPrime/small", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.IsPrime(smallPrime) }},
		alloctest.Case{Name: "isPrime/uint64", Allocs: 84, Bytes: 2512, Run: func() { _, _ = numeric.IsPrime(prime) }},
		alloctest.Case{Name: "isPrimeFloat", Allocs: 1, Bytes: 8, Run: func() { _ = numeric.IsPrimeFloat(999983) }},
		alloctest.Case{Name: "factorial", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.Factorial(170) }},
		alloctest.Case{Name: "factorialBig", Allocs: 200, Bytes: 5760, Run: func() { _, _ = numeric.FactorialBig(hundred) }},
		alloctest.Case{Name: "fibonacci", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.Fibonacci(1000) }},
		alloctest.Case{Name: "fibonacciBig", Allocs: 16, Bytes: 1128, Run: func() { _, _ = numeric.FibonacciBig(thousand) }},
		alloctest.Case{Name: "percentToRate", Allocs: 1, Bytes: 48, Run: func() { _, _ = numeric.PercentToRate(x) }},
		alloctest.Case{Name: "rateToPercent", Allocs: 1, Bytes: 48, Run: func() { _, _ = numeric.RateToPercent(r) }},
		alloctest.Case{Name: "basisPointsToRate", Allocs: 1, Bytes: 48, Run: func() { _, _ = numeric.BasisPointsToRate(x) }},
		alloctest.Case{Name: "rateToBasisPoints", Allocs: 1, Bytes: 48, Run: func() { _, _ = numeric.RateToBasisPoints(r) }},
		alloctest.Case{Name: "randomInt", Allocs: 0, Bytes: 0, Run: func() { _, _ = numeric.RandomInt(1, 1000, random) }},
		alloctest.Case{Name: "randomBig", Allocs: 6, Bytes: 256, Run: func() { _, _ = numeric.RandomBig(low, high, random) }},
	)
}
