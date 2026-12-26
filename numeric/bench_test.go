package numeric

import (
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
