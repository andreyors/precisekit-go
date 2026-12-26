package decimal

import (
	"strings"
	"testing"
)

func benchDecimal(b *testing.B, s string) Decimal {
	b.Helper()
	d, err := Parse(s)
	if err != nil {
		b.Fatal(err)
	}
	return d
}

var benchInputs = []struct{ name, text string }{
	{"money", "-1234567.89"},
	{"integer", "1200000"},
	{"small", "0.000000123456789"},
	{"long", strings.Repeat("1234567890", 10) + "." + strings.Repeat("9876543210", 10)},
}

func BenchmarkParse(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Parse(in.text); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkString(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name, func(b *testing.B) {
			d := benchDecimal(b, in.text)
			b.ReportAllocs()
			for b.Loop() {
				_ = d.String()
			}
		})
	}
}

func BenchmarkStringFixed(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name, func(b *testing.B) {
			d := benchDecimal(b, in.text)
			b.ReportAllocs()
			for b.Loop() {
				_ = d.StringFixed(2)
			}
		})
	}
}

func BenchmarkArithmetic(b *testing.B) {
	x, y := benchDecimal(b, "1234567.89"), benchDecimal(b, "-0.0725")
	z := benchDecimal(b, "98765.43")
	ops := []struct {
		name string
		op   func() error
	}{
		{"add", func() error { _, err := x.Add(y); return err }},
		{"addSameScale", func() error { _, err := x.Add(z); return err }},
		{"sub", func() error { _, err := x.Sub(z); return err }},
		{"mul", func() error { _, err := x.Mul(y); return err }},
		{"quo", func() error { _, err := x.Quo(z, DefaultPrecision, HalfUp); return err }},
		{"rem", func() error { _, err := x.Rem(y); return err }},
		{"round", func() error { _, err := y.Round(2, HalfEven); return err }},
		{"sqrt", func() error { _, err := x.Sqrt(DefaultPrecision); return err }},
		{"pow", func() error { _, err := y.Pow(FromInt(12), DefaultPrecision); return err }},
		{"cmp", func() error { _ = x.Cmp(z); return nil }},
		{"cmpScale", func() error { _ = y.Cmp(y.Neg()); _ = x.Cmp(x); return nil }},
		{"places", func() error { _ = x.DecimalPlaces(); return nil }},
		{"float64", func() error { _, err := x.Float64(); return err }},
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

func BenchmarkJSON(b *testing.B) {
	d := benchDecimal(b, "-1234567.89")
	b.Run("marshal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := d.MarshalJSON(); err != nil {
				b.Fatal(err)
			}
		}
	})
	for _, text := range []string{`"-1234567.89"`, `-1234567.89`} {
		b.Run("unmarshal/"+text[:1], func(b *testing.B) {
			data := []byte(text)
			b.ReportAllocs()
			for b.Loop() {
				var out Decimal
				if err := out.UnmarshalJSON(data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
