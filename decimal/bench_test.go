package decimal

import (
	"math/big"
	"strconv"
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

// BenchmarkParseHuge reads 600k characters, about the longest text Parse accepts.
func BenchmarkParseHuge(b *testing.B) {
	text := "0." + strings.Repeat("1234567890", 60_000)[:599_990] + "e299000"
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(text); err != nil {
			b.Fatal(err)
		}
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

func BenchmarkConstruct(b *testing.B) {
	n, _ := new(big.Int).SetString("-123456789012345678901234567890", 10)
	ops := []struct {
		name string
		op   func() error
	}{
		{"new", func() error { _, err := New(n, -4); return err }},
		{"fromBig", func() error { _, err := FromBig(n); return err }},
		{"fromFloat", func() error { _, err := FromFloat(-1234567.89); return err }},
		{"gcd", func() error { _, err := GCD(FromInt(1234567890), FromInt(987654321)); return err }},
		{"lcm", func() error { _, err := LCM(FromInt(1234567890), FromInt(987654321)); return err }},
		{"parseRoundingMode", func() error { _, err := ParseRoundingMode("half-even"); return err }},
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

func BenchmarkAccessors(b *testing.B) {
	for _, in := range benchInputs {
		d := benchDecimal(b, in.text)
		ops := []struct {
			name string
			op   func()
		}{
			{"abs", func() { _ = d.Abs() }},
			{"equal", func() { _ = d.Equal(d) }},
			{"sign", func() { _ = d.Sign() }},
			{"signbit", func() { _ = d.Signbit() }},
			{"isZero", func() { _ = d.IsZero() }},
			{"isInteger", func() { _ = d.IsInteger() }},
			{"exponent", func() { _ = d.Exponent() }},
			{"bigInt", func() { _ = d.BigInt() }},
			{"coefficient", func() { _, _ = d.Coefficient() }},
		}
		for _, o := range ops {
			b.Run(o.name+"/"+in.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					o.op()
				}
			})
		}
	}
}

func BenchmarkEncoding(b *testing.B) {
	d := benchDecimal(b, "-1234567.89")
	text := []byte("-1234567.89")
	var out Decimal
	ops := []struct {
		name string
		op   func() error
	}{
		{"marshalText", func() error { _, err := d.MarshalText(); return err }},
		{"unmarshalText", func() error { return out.UnmarshalText(text) }},
		{"value", func() error { _, err := d.Value(); return err }},
		{"scan/string", func() error { return out.Scan("-1234567.89") }},
		{"scan/bytes", func() error { return out.Scan(text) }},
		{"scan/int64", func() error { return out.Scan(int64(-1234567)) }},
		{"scan/float64", func() error { return out.Scan(-1234567.89) }},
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

// Long coefficients: the leading digit is counted without building a power of ten.
func BenchmarkLongExponent(b *testing.B) {
	for _, n := range []int{50, 98, 101, 200, 1000, 10000, 100000} {
		x := benchDecimal(b, strings.Repeat("123456789", n/9+1)[:n])
		y := benchDecimal(b, "1"+strings.Repeat("7", n-1)+"e-2")
		b.Run("exponent/"+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x.Exponent()
			}
		})
		b.Run("cmp/"+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x.Cmp(y)
			}
		})
	}
}

// Next to a power of ten the leading bits cannot settle the count.
func BenchmarkNearPowerOfTenExponent(b *testing.B) {
	for _, n := range []int{101, 1000, 10000} {
		x := benchDecimal(b, "1"+strings.Repeat("0", n-1)+"1")
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x.Exponent()
			}
		})
	}
}

func BenchmarkLongPow(b *testing.B) {
	base := benchDecimal(b, "1.0002")
	for _, c := range []struct{ exponent, precision int }{{100, 40}, {1000, 40}, {100, 100}, {100, 1000}, {100, 10000}, {10000, 1000}} {
		exponent := FromInt(int64(c.exponent))
		b.Run(strconv.Itoa(c.exponent)+"-p"+strconv.Itoa(c.precision), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := base.Pow(exponent, c.precision); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
