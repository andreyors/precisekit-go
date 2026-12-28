package money

// Sum may take a shortcut; it has to answer as the general path does, listed with add, to the
// last byte of the value and of the error.

import (
	"encoding/binary"
	"errors"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

// sumOptions are the currencies of 0, 2, 3 and 18 decimals, with and without a rounding mode,
// and options that are refused.
var sumOptions = func() []Options {
	eighteen, bad := 18, 19
	invalid := decimal.RoundingMode(200)
	out := []Options{
		{},
		{Currency: "usd", FractionDigits: &bad},
		{Currency: "USD", Rounding: &invalid},
		{Currency: "usd"},
	}
	for _, o := range []Options{{Currency: "JPY"}, {Currency: "USD"}, {Currency: "BHD"}, {Currency: "XTS", FractionDigits: &eighteen}} {
		out = append(out, o)
		for mode := decimal.HalfUp; mode <= decimal.Floor; mode++ {
			o.Rounding = &mode
			out = append(out, o)
		}
	}
	return out
}()

func sameSum(t *testing.T, amounts []decimal.Decimal, o Options) {
	t.Helper()
	got, gotErr := Sum(amounts, o)
	want, wantErr := listed(amounts, o, add)
	describe := func(d decimal.Decimal, err error) string {
		c, e := d.Coefficient()
		text := c.String() + "e" + strconv.Itoa(e) + " " + strconv.FormatBool(d.Signbit())
		if err != nil {
			text += " " + err.Error()
			for _, kind := range []error{errs.ErrOutOfRange, errs.ErrOverflow, errs.ErrInvalidArgValue, errs.ErrInvalidArgType} {
				text += " " + strconv.FormatBool(errors.Is(err, kind))
			}
		}
		return text
	}
	if g, w := describe(got, gotErr), describe(want, wantErr); g != w {
		t.Fatalf("Sum of %d amounts in %q: got %.300s, want %.300s", len(amounts), o.Currency, g, w)
	}
}

// amountAt returns coefficient * 10^exponent.
func amountAt(t *testing.T, coefficient string, exponent int) decimal.Decimal {
	t.Helper()
	c, ok := new(big.Int).SetString(coefficient, 10)
	if !ok {
		t.Fatalf("bad integer %q", coefficient)
	}
	d, err := decimal.New(c, exponent)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// edges are integers around the limits of 32, 64 and 128 bits.
var edges = []string{
	"0", "1", "-1", "5", "10", "-100", "2147483647", "2147483648", "-2147483649", "4294967296",
	"92233720368547758", "92233720368547759", "-92233720368547758", "-92233720368547759",
	"922337203685477580", "922337203685477581", "999999999999999999", "1000000000000000000",
	"4611686018427387903", "4611686018427387904",
	"9223372036854775806", "9223372036854775807", "9223372036854775808",
	"-9223372036854775807", "-9223372036854775808", "-9223372036854775809",
	"18446744073709551615", "18446744073709551616",
	"340282366920938463463374607431768211455", "-340282366920938463463374607431768211456",
}

func TestSumMatchesTheGeneralPathAtTheEdges(t *testing.T) {
	values := []decimal.Decimal{{}, decimal.FromInt(0).Neg(), amountAt(t, "1", -300_000), amountAt(t, "-1", 299_000),
		amountAt(t, strings.Repeat("9", 1000), -2), amountAt(t, "-"+strings.Repeat("9", 1001), -2), amountAt(t, strings.Repeat("1", 200), -198)}
	for _, edge := range edges {
		for _, exponent := range []int{-40, -21, -20, -19, -18, -4, -3, -2, -1, 0, 1, 2, 16, 17, 18, 19, 20, 997, 998, 1000} {
			values = append(values, amountAt(t, edge, exponent))
		}
	}
	// An amount without a mode that is too fine, and one that is too long: the earlier check
	// of all lengths wins over the conversion of the first.
	fine, long := amountAt(t, "1", -30), amountAt(t, "1", 1000)
	partners := []decimal.Decimal{{}, decimal.FromInt(1), decimal.FromInt(-1), decimal.FromInt(math.MaxInt64), decimal.FromInt(math.MinInt64), fine, long}
	for _, o := range sumOptions {
		sameSum(t, nil, o)
		for _, v := range values {
			sameSum(t, []decimal.Decimal{v}, o)
			for _, p := range partners {
				sameSum(t, []decimal.Decimal{v, p}, o)
				sameSum(t, []decimal.Decimal{p, v}, o)
			}
		}
	}
}

func TestSumMatchesTheGeneralPathAtTheLimits(t *testing.T) {
	most := decimal.FromInt(math.MaxInt64)
	for name, amounts := range map[string][]decimal.Decimal{
		"the most amounts":                slices.Repeat([]decimal.Decimal{amountAt(t, "123456", -2)}, MaxAmounts),
		"one amount too many":             slices.Repeat([]decimal.Decimal{decimal.FromInt(1)}, MaxAmounts+1),
		"too many, one of them too long":  append(slices.Repeat([]decimal.Decimal{decimal.FromInt(1)}, MaxAmounts), amountAt(t, "1", 1000)),
		"a sum that leaves 64 bits":       slices.Repeat([]decimal.Decimal{most}, MaxAmounts),
		"a sum that comes back":           slices.Concat(slices.Repeat([]decimal.Decimal{most}, 5000), slices.Repeat([]decimal.Decimal{most.Neg()}, 5000)),
		"the last amount is too fine":     append(slices.Repeat([]decimal.Decimal{decimal.FromInt(1)}, MaxAmounts-1), amountAt(t, "1", -30)),
		"the last amount is long":         append(slices.Repeat([]decimal.Decimal{decimal.FromInt(1)}, MaxAmounts-1), amountAt(t, strings.Repeat("7", 500), -2)),
		"mixed scales and trailing zeros": {amountAt(t, "1000", -3), amountAt(t, "5", 1), amountAt(t, "25", -2), amountAt(t, "1000000000000000000", -18)},
	} {
		t.Run(name, func(t *testing.T) {
			for _, o := range sumOptions {
				sameSum(t, amounts, o)
			}
		})
	}
}

// Every ten bytes make an amount: a form, an exponent and 64 bits of coefficient.
func FuzzSumMatchesTheGeneralPath(f *testing.F) {
	entry := func(form, exponent int8, c int64) []byte {
		return binary.BigEndian.AppendUint64([]byte{byte(form), byte(exponent)}, uint64(c))
	}
	f.Add([]byte(nil), uint8(11), uint16(1))
	f.Add(slices.Concat(entry(0, -2, 12345), entry(0, 0, -7), entry(0, -5, 100_000)), uint8(11), uint16(1))
	f.Add(slices.Concat(entry(0, -2, math.MaxInt64), entry(0, -2, 1)), uint8(11), uint16(1))
	f.Add(slices.Concat(entry(0, -2, math.MinInt64), entry(0, -2, -1)), uint8(11), uint16(1))
	f.Add(slices.Concat(entry(0, 1, math.MaxInt64/10), entry(0, -9, 5)), uint8(12), uint16(3))
	f.Add(slices.Concat(entry(1, 0, -3), entry(2, 100, 1), entry(0, -30, 1)), uint8(11), uint16(1))
	f.Add(entry(0, 0, 999_999_999), uint8(4), uint16(MaxAmounts+1))
	f.Fuzz(func(t *testing.T, data []byte, option uint8, repeat uint16) {
		var amounts []decimal.Decimal
		for data = data[:min(len(data), 320)]; len(data) >= 10; data = data[10:] {
			c := big.NewInt(int64(binary.BigEndian.Uint64(data[2:])))
			exponent := int(int8(data[1]))
			switch data[0] % 8 {
			case 1: // beyond 128 bits
				c.Lsh(c, 120)
			case 2: // around the longest amount
				exponent += 990
			}
			d, err := decimal.New(c, exponent)
			if err != nil {
				t.Fatal(err)
			}
			amounts = append(amounts, d)
		}
		// A long list is the short one repeated, so that its sum can leave 64 bits.
		if n := len(amounts); n > 0 && repeat > 1 {
			amounts = slices.Repeat(amounts, min(int(repeat), MaxAmounts/n+1))
		}
		sameSum(t, amounts, sumOptions[int(option)%len(sumOptions)])
	})
}
