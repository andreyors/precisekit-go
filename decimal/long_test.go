package decimal_test

import (
	"math/big"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

// plain is a simple reference for String: coefficient * 10^exp in plain notation.
func plain(coef string, exp int, neg bool) string {
	coef = strings.TrimLeft(coef, "0")
	if coef == "" {
		return "0"
	}
	short := strings.TrimRight(coef, "0")
	exp += len(coef) - len(short)
	switch point := len(short) + exp; {
	case exp >= 0:
		short += strings.Repeat("0", exp)
	case point > 0:
		short = short[:point] + "." + short[point:]
	default:
		short = "0." + strings.Repeat("0", -point) + short
	}
	if neg {
		return "-" + short
	}
	return short
}

func TestLongCoefficients(t *testing.T) {
	t.Run("given a long coefficient, when parsed and written, then every digit and the point stay", func(t *testing.T) {
		// Lengths around the uint64 limit, the stack buffers and the halving of long input.
		for _, n := range []int{19, 20, 39, 45, 46, 47, 64, 65, 200, 1999, 2000, 2001, 4000, 4001, 8001, 20_011} {
			varied := strings.Repeat("9081726354", n/10+1)[:n]
			for _, coef := range []string{
				varied,
				"1" + strings.Repeat("0", n-1),
				"000" + varied + "000",
				"5" + strings.Repeat("0", n) + "7",
			} {
				for _, exp := range []int{0, 1, 70, 300, -1, -2, -n / 2, -n + 1, -n, -n - 1, -n - 90, -2 * n} {
					for _, neg := range []bool{false, true} {
						units, _ := new(big.Int).SetString(coef, 10)
						if neg {
							units.Neg(units)
						}
						d, err := decimal.New(units, exp)
						if err != nil {
							t.Fatal(err)
						}
						want := plain(coef, exp, neg)
						if got := d.String(); got != want {
							t.Fatalf("String of %.20s... (%d digits) e%d = %.60q; want %.60q", coef, len(coef), exp, got, want)
						}
						// The same value written as text, with the point in the middle.
						point := len(coef) / 2
						text := coef[:point] + "." + coef[point:]
						if neg {
							text = "-" + text
						}
						parsed, err := decimal.Parse(text)
						wantParsed := plain(coef, point-len(coef), neg)
						if err != nil || parsed.String() != wantParsed {
							t.Fatalf("Parse(%.20s...) = %.60q, %v; want %.60q", text, parsed.String(), err, wantParsed)
						}
					}
				}
			}
		}
	})
	t.Run("given a root or a power of a long value with trailing zeros, when computed, then the zeros count", func(t *testing.T) {
		long := dec(t, "4"+strings.Repeat("0", 5000))
		root, err := long.Sqrt(10)
		if err != nil || root.String() != "2"+strings.Repeat("0", 2500) {
			t.Errorf("Sqrt = %.40q, %v", root.String(), err)
		}
		coef, _ := new(big.Int).SetString("2"+strings.Repeat("0", 3000), 10)
		scaled, err := decimal.New(coef, -3000)
		if err != nil {
			t.Fatal(err)
		}
		power, err := scaled.Pow(decimal.FromInt(10), 40)
		if err != nil || power.String() != "1024" {
			t.Errorf("Pow = %.40q, %v", power.String(), err)
		}
	})
}
