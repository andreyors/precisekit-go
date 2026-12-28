package money_test

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/money"
)

func TestAllocsMoney(t *testing.T) {
	parse := func(s string) decimal.Decimal {
		d, err := decimal.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	usd := money.Options{Currency: "USD"}
	mode := decimal.HalfEven
	rounding := money.Options{Currency: "usd", Rounding: &mode}
	x, y := parse("1234567.89"), parse("98765.4")
	rate, fine := parse("0.0725"), parse("19.98765")
	amounts := make([]decimal.Decimal, 100)
	ratios := make([]decimal.Decimal, 100)
	for i := range amounts {
		amounts[i] = parse(strconv.Itoa(i*37) + ".25")
		ratios[i] = decimal.FromInt(int64(i%7 + 1))
	}
	few := []decimal.Decimal{decimal.FromInt(50), decimal.FromInt(30), decimal.FromInt(20)}
	years, units := decimal.FromInt(5), big.NewInt(123456789)
	cent, steep := parse("0.01"), parse("1e250")
	monthly := 12
	compound := money.CompoundOptions{Options: usd, CompoundsPerYear: &monthly}
	format := money.FormatOptions{Options: usd}
	h, err := money.NewHelper(format)
	if err != nil {
		t.Fatal(err)
	}
	alloctest.Check(t,
		alloctest.Case{Name: "add", Allocs: 3, Bytes: 144, Run: func() { _, _ = money.Add(x, y, usd) }},
		alloctest.Case{Name: "subtract", Allocs: 3, Bytes: 144, Run: func() { _, _ = money.Subtract(x, y, usd) }},
		alloctest.Case{Name: "sum100", Allocs: 103, Bytes: 5776, Run: func() { _, _ = money.Sum(amounts, usd) }},
		alloctest.Case{Name: "min100", Allocs: 103, Bytes: 5776, Run: func() { _, _ = money.Min(amounts, usd) }},
		alloctest.Case{Name: "max100", Allocs: 103, Bytes: 5776, Run: func() { _, _ = money.Max(amounts, usd) }},
		alloctest.Case{Name: "compare", Allocs: 3, Bytes: 112, Run: func() { _, _ = money.Compare(x, y, usd) }},
		alloctest.Case{Name: "abs", Allocs: 2, Bytes: 96, Run: func() { _, _ = money.Abs(x, usd) }},
		alloctest.Case{Name: "negate", Allocs: 2, Bytes: 96, Run: func() { _, _ = money.Negate(x, usd) }},
		alloctest.Case{Name: "round", Allocs: 5, Bytes: 144, Run: func() { _, _ = money.Round(fine, rounding) }},
		alloctest.Case{Name: "isZero", Allocs: 1, Bytes: 48, Run: func() { _, _ = money.IsZero(x, usd) }},
		alloctest.Case{Name: "isPositive", Allocs: 1, Bytes: 48, Run: func() { _, _ = money.IsPositive(x, usd) }},
		alloctest.Case{Name: "isNegative", Allocs: 1, Bytes: 48, Run: func() { _, _ = money.IsNegative(x, usd) }},
		alloctest.Case{Name: "toMinorUnits", Allocs: 1, Bytes: 48, Run: func() { _, _ = money.ToMinorUnits(x, usd) }},
		alloctest.Case{Name: "fromMinorUnits", Allocs: 1, Bytes: 48, Run: func() { _, _ = money.FromMinorUnits(units, usd) }},
		alloctest.Case{Name: "multiply", Allocs: 7, Bytes: 224, Run: func() { _, _ = money.Multiply(x, rate, usd) }},
		alloctest.Case{Name: "percentageOf", Allocs: 8, Bytes: 272, Run: func() { _, _ = money.PercentageOf(x, rate, usd) }},
		alloctest.Case{Name: "prorate", Allocs: 11, Bytes: 360, Run: func() { _, _ = money.Prorate(x, years, y, usd) }},
		alloctest.Case{Name: "convert", Allocs: 9, Bytes: 280, Run: func() { _, _ = money.Convert(x, rate, money.ConvertOptions{From: "USD", To: "JPY"}) }},
		alloctest.Case{Name: "tax/inclusive", Allocs: 13, Bytes: 504, Run: func() { _, _ = money.CalculateTax(x, rate, money.Inclusive, usd) }},
		alloctest.Case{Name: "tax/exclusive", Allocs: 11, Bytes: 448, Run: func() { _, _ = money.CalculateTax(x, rate, money.Exclusive, usd) }},
		alloctest.Case{Name: "discount", Allocs: 13, Bytes: 504, Run: func() { _, _ = money.ApplyDiscount(x, money.Discount{Type: money.Percentage, Value: years}, usd) }},
		alloctest.Case{Name: "allocate3", Allocs: 14, Bytes: 544, Run: func() { _, _ = money.Allocate(x, few, usd) }},
		alloctest.Case{Name: "allocate100", Allocs: 212, Bytes: 16920, Run: func() { _, _ = money.Allocate(x, ratios, usd) }},
		alloctest.Case{Name: "split10", Allocs: 8, Bytes: 496, Run: func() { _, _ = money.Split(x, 10, usd) }},
		alloctest.Case{Name: "split1000", Allocs: 8, Bytes: 24832, Run: func() { _, _ = money.Split(x, 1000, usd) }},
		alloctest.Case{Name: "compound", Allocs: 160, Bytes: 8576, Run: func() { _, _ = money.CompoundInterest(x, rate, years, compound) }},
		alloctest.Case{Name: "amortize12", Allocs: 221, Bytes: 11944, Run: func() { _, _ = money.AmortizeLoan(x, rate, 12, usd) }},
		alloctest.Case{Name: "amortize360", Allocs: 1359, Bytes: 107564, Run: func() { _, _ = money.AmortizeLoan(x, rate, 360, usd) }},
		alloctest.Case{Name: "amortize120/steep", Allocs: 988, Bytes: 82108, Run: func() { _, _ = money.AmortizeLoan(cent, steep, 120, usd) }},
		alloctest.Case{Name: "format", Allocs: 7, Bytes: 168, Run: func() { _, _ = money.Format(x, format) }},
		alloctest.Case{Name: "helper/new", Allocs: 1, Bytes: 112, Run: func() { _, _ = money.NewHelper(format) }},
		alloctest.Case{Name: "helper/toMinorUnits", Allocs: 1, Bytes: 48, Run: func() { _, _ = h.ToMinorUnits(x) }},
		alloctest.Case{Name: "helper/fromMinorUnits", Allocs: 1, Bytes: 48, Run: func() { _, _ = h.FromMinorUnits(units) }},
		alloctest.Case{Name: "helper/add", Allocs: 3, Bytes: 144, Run: func() { _, _ = h.Add(x, y) }},
		alloctest.Case{Name: "helper/subtract", Allocs: 3, Bytes: 144, Run: func() { _, _ = h.Subtract(x, y) }},
		alloctest.Case{Name: "helper/sum", Allocs: 6, Bytes: 248, Run: func() { _, _ = h.Sum(few) }},
		alloctest.Case{Name: "helper/min", Allocs: 6, Bytes: 248, Run: func() { _, _ = h.Min(few) }},
		alloctest.Case{Name: "helper/max", Allocs: 6, Bytes: 248, Run: func() { _, _ = h.Max(few) }},
		alloctest.Case{Name: "helper/compare", Allocs: 3, Bytes: 112, Run: func() { _, _ = h.Compare(x, y) }},
		alloctest.Case{Name: "helper/abs", Allocs: 2, Bytes: 96, Run: func() { _, _ = h.Abs(x) }},
		alloctest.Case{Name: "helper/negate", Allocs: 2, Bytes: 96, Run: func() { _, _ = h.Negate(x) }},
		alloctest.Case{Name: "helper/isZero", Allocs: 1, Bytes: 48, Run: func() { _, _ = h.IsZero(x) }},
		alloctest.Case{Name: "helper/isPositive", Allocs: 1, Bytes: 48, Run: func() { _, _ = h.IsPositive(x) }},
		alloctest.Case{Name: "helper/isNegative", Allocs: 1, Bytes: 48, Run: func() { _, _ = h.IsNegative(x) }},
		alloctest.Case{Name: "helper/multiply", Allocs: 7, Bytes: 224, Run: func() { _, _ = h.Multiply(x, rate) }},
		alloctest.Case{Name: "helper/percentageOf", Allocs: 8, Bytes: 272, Run: func() { _, _ = h.PercentageOf(x, rate) }},
		alloctest.Case{Name: "helper/prorate", Allocs: 11, Bytes: 360, Run: func() { _, _ = h.Prorate(x, years, y) }},
		alloctest.Case{Name: "helper/convert", Allocs: 9, Bytes: 280, Run: func() { _, _ = h.Convert(x, rate, "JPY") }},
		alloctest.Case{Name: "helper/allocate", Allocs: 14, Bytes: 544, Run: func() { _, _ = h.Allocate(x, few) }},
		alloctest.Case{Name: "helper/split", Allocs: 8, Bytes: 496, Run: func() { _, _ = h.Split(x, 10) }},
		alloctest.Case{Name: "helper/calculateTax", Allocs: 13, Bytes: 504, Run: func() { _, _ = h.CalculateTax(x, rate, money.Inclusive) }},
		alloctest.Case{Name: "helper/applyDiscount", Allocs: 13, Bytes: 504, Run: func() { _, _ = h.ApplyDiscount(x, money.Discount{Type: money.Percentage, Value: years}) }},
		alloctest.Case{Name: "helper/format", Allocs: 7, Bytes: 168, Run: func() { _, _ = h.Format(x) }},
		alloctest.Case{Name: "helper/currency", Allocs: 0, Bytes: 0, Run: func() { _ = h.Currency() }},
		alloctest.Case{Name: "helper/fractionDigits", Allocs: 0, Bytes: 0, Run: func() { _ = h.FractionDigits() }},
		alloctest.Case{Name: "helper/defaults", Allocs: 0, Bytes: 0, Run: func() { _ = h.Defaults() }},
	)
}
