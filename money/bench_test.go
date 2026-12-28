package money

import (
	"math/big"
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
	units := big.NewInt(123456789)
	cent, steep := benchDecimal(b, "0.01"), benchDecimal(b, "1e250")
	monthly := 12
	ops := []struct {
		name string
		op   func() error
	}{
		{"add", func() error { _, err := Add(x, y, usd); return err }},
		{"min100", func() error { _, err := Min(amounts, usd); return err }},
		{"abs", func() error { _, err := Abs(x, usd); return err }},
		{"negate", func() error { _, err := Negate(x, usd); return err }},
		{"isZero", func() error { _, err := IsZero(x, usd); return err }},
		{"isNegative", func() error { _, err := IsNegative(x, usd); return err }},
		{"fromMinorUnits", func() error { _, err := FromMinorUnits(units, usd); return err }},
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
		{"amortize120steep", func() error { _, err := AmortizeLoan(cent, steep, 120, usd); return err }},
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

func BenchmarkHelper(b *testing.B) {
	defaults := FormatOptions{Options: Options{Currency: "usd"}}
	h, err := NewHelper(defaults)
	if err != nil {
		b.Fatal(err)
	}
	x, y := benchDecimal(b, "-1234567.89"), benchDecimal(b, "98765.4")
	rate, used, total := benchDecimal(b, "0.0725"), decimal.FromInt(5), decimal.FromInt(30)
	units := big.NewInt(-123456789)
	few := []decimal.Decimal{decimal.FromInt(50), decimal.FromInt(30), decimal.FromInt(20)}
	// Round needs a rounding mode, which the other methods must do without.
	mode := decimal.HalfEven
	rounding, err := NewHelper(FormatOptions{Options: Options{Currency: "usd", Rounding: &mode}})
	if err != nil {
		b.Fatal(err)
	}
	ops := []struct {
		name string
		op   func() error
	}{
		{"new", func() error { _, err := NewHelper(defaults); return err }},
		{"currency", func() error { _ = h.Currency(); return nil }},
		{"fractionDigits", func() error { _ = h.FractionDigits(); return nil }},
		{"defaults", func() error { _ = h.Defaults(); return nil }},
		{"toMinorUnits", func() error { _, err := h.ToMinorUnits(x); return err }},
		{"fromMinorUnits", func() error { _, err := h.FromMinorUnits(units); return err }},
		{"add", func() error { _, err := h.Add(x, y); return err }},
		{"subtract", func() error { _, err := h.Subtract(x, y); return err }},
		{"sum", func() error { _, err := h.Sum(few); return err }},
		{"compare", func() error { _, err := h.Compare(x, y); return err }},
		{"multiply", func() error { _, err := h.Multiply(x, rate); return err }},
		{"allocate", func() error { _, err := h.Allocate(x, few); return err }},
		{"split", func() error { _, err := h.Split(x, 10); return err }},
		{"prorate", func() error { _, err := h.Prorate(x, used, total); return err }},
		{"percentageOf", func() error { _, err := h.PercentageOf(x, rate); return err }},
		{"calculateTax", func() error { _, err := h.CalculateTax(x, rate, Inclusive); return err }},
		{"applyDiscount", func() error { _, err := h.ApplyDiscount(y, Discount{Percentage, used}); return err }},
		{"abs", func() error { _, err := h.Abs(x); return err }},
		{"negate", func() error { _, err := h.Negate(x); return err }},
		{"min", func() error { _, err := h.Min(few); return err }},
		{"max", func() error { _, err := h.Max(few); return err }},
		{"isZero", func() error { _, err := h.IsZero(x); return err }},
		{"isPositive", func() error { _, err := h.IsPositive(x); return err }},
		{"isNegative", func() error { _, err := h.IsNegative(x); return err }},
		{"convert", func() error { _, err := h.Convert(x, rate, "JPY"); return err }},
		{"round", func() error { _, err := rounding.Round(x); return err }},
		{"format", func() error { _, err := h.Format(x); return err }},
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
