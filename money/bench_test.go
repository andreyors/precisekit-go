package money

import (
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

func benchDecimal(b *testing.B, s string) decimal.Decimal {
	b.Helper()
	d, err := decimal.Parse(s)
	if err != nil {
		b.Fatal(err)
	}
	return d
}

func BenchmarkMoney(b *testing.B) {
	usd := Options{Currency: "USD"}
	mode := decimal.HalfEven
	rounding := Options{Currency: "usd", Rounding: &mode}
	x, y := benchDecimal(b, "1234567.89"), benchDecimal(b, "98765.4")
	rate, fine := benchDecimal(b, "0.0725"), benchDecimal(b, "19.98765")
	amounts := make([]decimal.Decimal, 100)
	ratios := make([]decimal.Decimal, 100)
	for i := range amounts {
		amounts[i] = benchDecimal(b, strconv.Itoa(i*37)+".25")
		ratios[i] = decimal.FromInt(int64(i%7 + 1))
	}
	few := []decimal.Decimal{decimal.FromInt(50), decimal.FromInt(30), decimal.FromInt(20)}
	years := decimal.FromInt(5)
	monthly := 12
	ops := []struct {
		name string
		op   func() error
	}{
		{"add", func() error { _, err := Add(x, y, usd); return err }},
		{"subtract", func() error { _, err := Subtract(x, y, usd); return err }},
		{"compare", func() error { _, err := Compare(x, y, usd); return err }},
		{"isPositive", func() error { _, err := IsPositive(x, usd); return err }},
		{"round", func() error { _, err := Round(fine, rounding); return err }},
		{"minorUnits", func() error { _, err := ToMinorUnits(x, usd); return err }},
		{"multiply", func() error { _, err := Multiply(x, rate, usd); return err }},
		{"percentageOf", func() error { _, err := PercentageOf(x, rate, usd); return err }},
		{"prorate", func() error { _, err := Prorate(x, years, y, usd); return err }},
		{"convert", func() error { _, err := Convert(x, rate, ConvertOptions{From: "USD", To: "JPY"}); return err }},
		{"tax", func() error { _, err := CalculateTax(x, rate, Inclusive, usd); return err }},
		{"discount", func() error { _, err := ApplyDiscount(x, Discount{Percentage, years}, usd); return err }},
		{"sum100", func() error { _, err := Sum(amounts, usd); return err }},
		{"max100", func() error { _, err := Max(amounts, usd); return err }},
		{"allocate3", func() error { _, err := Allocate(x, few, usd); return err }},
		{"allocate100", func() error { _, err := Allocate(x, ratios, usd); return err }},
		{"split10", func() error { _, err := Split(x, 10, usd); return err }},
		{"split1000", func() error { _, err := Split(x, 1000, usd); return err }},
		{"compound", func() error {
			_, err := CompoundInterest(x, rate, years, CompoundOptions{Options: usd, CompoundsPerYear: &monthly})
			return err
		}},
		{"amortize360", func() error { _, err := AmortizeLoan(x, rate, 360, usd); return err }},
		{"format", func() error { _, err := Format(x, FormatOptions{Options: usd}); return err }},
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
