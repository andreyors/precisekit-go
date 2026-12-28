package numeric

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

func BenchmarkNumeric(b *testing.B) {
	values := make([]decimal.Decimal, 100)
	for i := range values {
		values[i] = mustParse(strconv.Itoa((i*7919)%1000) + ".25")
	}
	x, y, e := mustParse("1234567.89"), mustParse("98765.4"), decimal.FromInt(12)
	ops := []struct {
		name string
		op   func() error
	}{
		{"sum100", func() error { _, err := Sum(values); return err }},
		{"average100", func() error { _, err := Average(values, 40); return err }},
		{"median100", func() error { _, err := Median(values); return err }},
		{"percentage", func() error { _, err := Percentage(x, y, 40); return err }},
		{"percentageChange", func() error { _, err := PercentageChange(x, y, 40); return err }},
		{"power", func() error { _, err := Power(y, e, 40); return err }},
		{"clamp", func() error { _, err := Clamp(x, y, x); return err }},
		{"toNumber", func() error { _, err := ToNumber("-1234567.89"); return err }},
		{"safeToNumber", func() error { _, _ = SafeToNumber(" 1234567.89 "); return nil }},
		{"safeToBigInt", func() error { _, _ = SafeToBigInt("123456789012345678901234567890"); return nil }},
		{"safeToDecimalString", func() error { _, _ = SafeToDecimalString(" 1234567.8900 "); return nil }},
	}
	for _, o := range ops {
		b.Run(o.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := o.op(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkScalar(b *testing.B) {
	x, y := mustParse("1234567.89"), mustParse("-0.0725")
	m, n := big.NewInt(1234567890), big.NewInt(987654321)
	prime := new(big.Int).SetUint64(18446744073709551557)
	ten, thousand := big.NewInt(100), big.NewInt(1000)
	low, high := new(big.Int), new(big.Int).Lsh(big.NewInt(1), 256)
	random := func() float64 { return 0.5 }
	ops := []struct {
		name string
		op   func() error
	}{
		{"multiply", func() error { _, err := Multiply(x, y); return err }},
		{"divide", func() error { _, err := Divide(x, y, 40); return err }},
		{"gcd", func() error { _, err := GCD(m, n); return err }},
		{"lcm", func() error { _, err := LCM(m, n); return err }},
		{"isPrime/small", func() error { _, err := IsPrime(big.NewInt(999983)); return err }},
		{"isPrime/uint64", func() error { _, err := IsPrime(prime); return err }},
		{"isPrimeFloat", func() error { _ = IsPrimeFloat(999983); return nil }},
		{"factorial", func() error { _, err := Factorial(170); return err }},
		{"factorialBig", func() error { _, err := FactorialBig(ten); return err }},
		{"fibonacci", func() error { _, err := Fibonacci(1000); return err }},
		{"fibonacciBig", func() error { _, err := FibonacciBig(thousand); return err }},
		{"percentToRate", func() error { _, err := PercentToRate(x); return err }},
		{"rateToPercent", func() error { _, err := RateToPercent(y); return err }},
		{"basisPointsToRate", func() error { _, err := BasisPointsToRate(x); return err }},
		{"rateToBasisPoints", func() error { _, err := RateToBasisPoints(y); return err }},
		{"safeToInteger", func() error { _, _ = SafeToInteger(" 1234567 "); return nil }},
		{"randomInt", func() error { _, err := RandomInt(1, 1000, random); return err }},
		{"randomBig", func() error { _, err := RandomBig(low, high, random); return err }},
	}
	for _, o := range ops {
		b.Run(o.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := o.op(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkSumFineScale sums two-decimal amounts of which the first is far finer.
func BenchmarkSumFineScale(b *testing.B) {
	for _, places := range []int{6, 200, 2000} {
		values := make([]decimal.Decimal, 10_000)
		for i := range values {
			values[i] = mustParse(strconv.Itoa((i*7919)%1000) + ".25")
		}
		values[0] = mustParse("1e-" + strconv.Itoa(places))
		b.Run(strconv.Itoa(places), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Sum(values); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
