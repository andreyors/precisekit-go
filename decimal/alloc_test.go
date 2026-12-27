package decimal_test

import (
	"math/big"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/alloctest"
)

func TestAllocsDecimal(t *testing.T) {
	money, integer, small := "-1234567.89", "1200000", "0.000000123456789"
	long := strings.Repeat("1234567890", 10) + "." + strings.Repeat("9876543210", 10)
	parse := func(s string) decimal.Decimal {
		d, err := decimal.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	moneyD, integerD, smallD, longD := parse(money), parse(integer), parse(small), parse(long)
	x, y, z := parse("1234567.89"), parse("-0.0725"), parse("98765.43")
	n, _ := new(big.Int).SetString("-123456789012345678901234567890", 10)
	a, b, twelve := decimal.FromInt(1234567890), decimal.FromInt(987654321), decimal.FromInt(12)
	text, quoted := []byte(money), []byte(`"-1234567.89"`)
	var out decimal.Decimal
	alloctest.Check(t,
		alloctest.Case{Name: "parse/money", Allocs: 1, Bytes: 48, Run: func() { _, _ = decimal.Parse(money) }},
		alloctest.Case{Name: "parse/integer", Allocs: 1, Bytes: 48, Run: func() { _, _ = decimal.Parse(integer) }},
		alloctest.Case{Name: "parse/small", Allocs: 1, Bytes: 48, Run: func() { _, _ = decimal.Parse(small) }},
		alloctest.Case{Name: "parse/long", Allocs: 6, Bytes: 424, Run: func() { _, _ = decimal.Parse(long) }},
		alloctest.Case{Name: "string/money", Allocs: 0, Bytes: 0, Run: func() { _ = moneyD.String() }},
		alloctest.Case{Name: "string/integer", Allocs: 0, Bytes: 0, Run: func() { _ = integerD.String() }},
		alloctest.Case{Name: "string/small", Allocs: 0, Bytes: 0, Run: func() { _ = smallD.String() }},
		alloctest.Case{Name: "string/long", Allocs: 6, Bytes: 1088, Run: func() { _ = longD.String() }},
		alloctest.Case{Name: "stringFixed/money", Allocs: 1, Bytes: 16, Run: func() { _ = moneyD.StringFixed(2) }},
		alloctest.Case{Name: "stringFixed/integer", Allocs: 1, Bytes: 16, Run: func() { _ = integerD.StringFixed(2) }},
		alloctest.Case{Name: "stringFixed/small", Allocs: 1, Bytes: 4, Run: func() { _ = smallD.StringFixed(2) }},
		alloctest.Case{Name: "stringFixed/long", Allocs: 15, Bytes: 1272, Run: func() { _ = longD.StringFixed(2) }},
		alloctest.Case{Name: "add", Allocs: 1, Bytes: 48, Run: func() { _, _ = x.Add(y) }},
		alloctest.Case{Name: "addSameScale", Allocs: 1, Bytes: 48, Run: func() { _, _ = x.Add(z) }},
		alloctest.Case{Name: "sub", Allocs: 1, Bytes: 48, Run: func() { _, _ = x.Sub(z) }},
		alloctest.Case{Name: "mul", Allocs: 1, Bytes: 48, Run: func() { _, _ = x.Mul(y) }},
		alloctest.Case{Name: "quo", Allocs: 5, Bytes: 216, Run: func() { _, _ = x.Quo(z, decimal.DefaultPrecision, decimal.HalfUp) }},
		alloctest.Case{Name: "rem", Allocs: 1, Bytes: 48, Run: func() { _, _ = x.Rem(y) }},
		alloctest.Case{Name: "round", Allocs: 1, Bytes: 48, Run: func() { _, _ = y.Round(2, decimal.HalfEven) }},
		alloctest.Case{Name: "sqrt", Allocs: 30, Bytes: 1440, Run: func() { _, _ = x.Sqrt(decimal.DefaultPrecision) }},
		alloctest.Case{Name: "pow", Allocs: 12, Bytes: 560, Run: func() { _, _ = y.Pow(twelve, decimal.DefaultPrecision) }},
		alloctest.Case{Name: "cmp", Allocs: 0, Bytes: 0, Run: func() { _ = x.Cmp(z) }},
		alloctest.Case{Name: "equal", Allocs: 0, Bytes: 0, Run: func() { _ = x.Equal(x) }},
		alloctest.Case{Name: "places", Allocs: 0, Bytes: 0, Run: func() { _ = x.DecimalPlaces() }},
		alloctest.Case{Name: "float64", Allocs: 0, Bytes: 0, Run: func() { _, _ = x.Float64() }},
		alloctest.Case{Name: "new", Allocs: 1, Bytes: 48, Run: func() { _, _ = decimal.New(n, -4) }},
		alloctest.Case{Name: "fromBig", Allocs: 1, Bytes: 48, Run: func() { _, _ = decimal.FromBig(n) }},
		alloctest.Case{Name: "fromFloat", Allocs: 2, Bytes: 64, Run: func() { _, _ = decimal.FromFloat(-1234567.89) }},
		alloctest.Case{Name: "gcd", Allocs: 7, Bytes: 224, Run: func() { _, _ = decimal.GCD(a, b) }},
		alloctest.Case{Name: "lcm", Allocs: 9, Bytes: 280, Run: func() { _, _ = decimal.LCM(a, b) }},
		alloctest.Case{Name: "abs", Allocs: 0, Bytes: 0, Run: func() { _ = x.Abs() }},
		alloctest.Case{Name: "sign", Allocs: 0, Bytes: 0, Run: func() { _ = x.Sign() }},
		alloctest.Case{Name: "bigInt", Allocs: 3, Bytes: 48, Run: func() { _ = x.BigInt() }},
		alloctest.Case{Name: "coefficient", Allocs: 1, Bytes: 48, Run: func() { _, _ = x.Coefficient() }},
		alloctest.Case{Name: "marshalText", Allocs: 1, Bytes: 16, Run: func() { _, _ = x.MarshalText() }},
		alloctest.Case{Name: "unmarshalText", Allocs: 2, Bytes: 64, Run: func() { _ = out.UnmarshalText(text) }},
		alloctest.Case{Name: "marshalJSON", Allocs: 1, Bytes: 16, Run: func() { _, _ = x.MarshalJSON() }},
		alloctest.Case{Name: "unmarshalJSON/string", Allocs: 2, Bytes: 64, Run: func() { _ = out.UnmarshalJSON(quoted) }},
		alloctest.Case{Name: "unmarshalJSON/number", Allocs: 2, Bytes: 64, Run: func() { _ = out.UnmarshalJSON(text) }},
		alloctest.Case{Name: "value", Allocs: 0, Bytes: 0, Run: func() { _, _ = x.Value() }},
		alloctest.Case{Name: "scan/string", Allocs: 1, Bytes: 48, Run: func() { _ = out.Scan(money) }},
		alloctest.Case{Name: "scan/bytes", Allocs: 3, Bytes: 88, Run: func() { _ = out.Scan(text) }},
	)
}
