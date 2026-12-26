package decimal

// Properties that hold for every input. Each target builds valid values from the fuzz bytes,
// and its seed corpus must reach every kind of input it names.

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// source builds a decimal and, independently of the package, the same value as a rational.
func source(t *testing.T, magnitude []byte, negative bool, exponent int8) (Decimal, *big.Rat) {
	t.Helper()
	coefficient := new(big.Int).SetBytes(magnitude[:min(len(magnitude), 24)])
	text := coefficient.String() + "e" + strconv.Itoa(int(exponent))
	if negative {
		text = "-" + text
	}
	d, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	exact, ok := new(big.Rat).SetString(text)
	if !ok {
		t.Fatalf("big.Rat cannot read %q", text)
	}
	return d, exact
}

// rat reads the text of a decimal as a rational.
func rat(t *testing.T, d Decimal) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(d.String())
	if !ok {
		t.Fatalf("big.Rat cannot read %q", d.String())
	}
	return r
}

func powerOfTen(n int) *big.Rat {
	p := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs(n))), nil))
	if n < 0 {
		p.Inv(p)
	}
	return p
}

func abs(n int) int { return max(n, -n) }

// checkRounding fails unless got is exact rounded in mode to a multiple of 10^unit.
func checkRounding(t *testing.T, got, exact *big.Rat, unit int, mode RoundingMode, negative bool) {
	t.Helper()
	step := powerOfTen(unit)
	steps := new(big.Rat).Quo(new(big.Rat).Abs(exact), step)
	floor := new(big.Int).Quo(steps.Num(), steps.Denom())
	rest := new(big.Rat).Sub(steps, new(big.Rat).SetInt(floor))
	up := false
	if rest.Sign() != 0 {
		half := rest.Cmp(big.NewRat(1, 2))
		switch mode {
		case Up:
			up = true
		case Ceil:
			up = !negative
		case Floor:
			up = negative
		case HalfUp:
			up = half >= 0
		case HalfDown:
			up = half > 0
		case HalfEven:
			up = half > 0 || half == 0 && floor.Bit(0) == 1
		}
	}
	if up {
		floor.Add(floor, big.NewInt(1))
	}
	want := new(big.Rat).Mul(new(big.Rat).SetInt(floor), step)
	if negative {
		want.Neg(want)
	}
	if got.Cmp(want) != 0 {
		t.Fatalf("mode %d at 1e%d: got %v, want %v (exact %v)", mode, unit, got, want, exact)
	}
}

func FuzzTextAndSums(f *testing.F) {
	f.Add([]byte{}, true, int8(3), []byte{1}, false, int8(0))
	f.Add([]byte{1, 2}, true, int8(-30), []byte{1, 2}, true, int8(-30))
	f.Add([]byte{255}, false, int8(100), []byte{7}, true, int8(-100))
	reached := fuzztest.RequireKinds(f, "negative zero", "fraction", "integer", "opposite signs")
	f.Fuzz(func(t *testing.T, am []byte, an bool, ae int8, bm []byte, bn bool, be int8) {
		a, x := source(t, am, an, ae)
		b, y := source(t, bm, bn, be)
		if a.IsZero() && a.Signbit() {
			reached("negative zero")
		}
		if a.IsInteger() {
			reached("integer")
		} else {
			reached("fraction")
		}
		if an != bn {
			reached("opposite signs")
		}
		if rat(t, a).Cmp(x) != 0 || a.Signbit() != an {
			t.Fatalf("parsed %v as %s", x, a)
		}
		again, err := Parse(a.String())
		if err != nil || again.String() != a.String() || again.Cmp(a) != 0 || !a.IsZero() && again.Signbit() != an {
			t.Fatalf("round trip of %s: %s, %v", a, again, err)
		}
		if got := a.Cmp(b); got != x.Cmp(y) {
			t.Fatalf("Cmp(%s, %s) = %d", a, b, got)
		}
		sum, err := a.Add(b)
		if err != nil || rat(t, sum).Cmp(new(big.Rat).Add(x, y)) != 0 {
			t.Fatalf("%s + %s = %s, %v", a, b, sum, err)
		}
		back, err := sum.Sub(b)
		if err != nil || back.Cmp(a) != 0 {
			t.Fatalf("%s + %s - %s = %s, %v", a, b, b, back, err)
		}
		product, err := a.Mul(b)
		if err != nil || rat(t, product).Cmp(new(big.Rat).Mul(x, y)) != 0 || product.Signbit() != (an != bn) {
			t.Fatalf("%s * %s = %s, %v", a, b, product, err)
		}
		if !b.IsZero() {
			remainder, err := a.Rem(b)
			q := new(big.Rat).Quo(x, y)
			whole := new(big.Rat).SetInt(new(big.Int).Quo(q.Num(), q.Denom()))
			want := new(big.Rat).Sub(x, whole.Mul(whole, y))
			if err != nil || rat(t, remainder).Cmp(want) != 0 {
				t.Fatalf("%s rem %s = %s, %v; want %v", a, b, remainder, err, want)
			}
		}
	})
}

func FuzzRounding(f *testing.F) {
	for mode := range uint8(7) {
		f.Add([]byte{25}, false, int8(-1), []byte{1}, false, int8(0), mode, uint8(1), uint8(0))
		f.Add([]byte{25}, true, int8(-1), []byte{3}, false, int8(0), mode, uint8(5), uint8(0))
		f.Add([]byte{24}, false, int8(-1), []byte{3}, false, int8(0), mode, uint8(5), uint8(0))
		f.Add([]byte{25}, false, int8(-1), []byte{3}, false, int8(0), mode, uint8(5), uint8(1))
	}
	reached := fuzztest.RequireKinds(f, "tie", "inexact", "exact", "negative")
	f.Fuzz(func(t *testing.T, am []byte, an bool, ae int8, bm []byte, bn bool, be int8, m, p uint8, places uint8) {
		a, x := source(t, am, an, ae)
		b, y := source(t, bm, bn, be)
		mode, precision := RoundingMode(m%7), int(p%40)+1

		rounded, err := a.Round(int(places), mode)
		if err != nil {
			t.Fatal(err)
		}
		checkRounding(t, rat(t, rounded), x, -int(places), mode, an)
		twice := new(big.Rat).Quo(x, powerOfTen(-int(places)))
		twice.Add(twice, twice)
		switch {
		case rat(t, rounded).Cmp(x) == 0:
			reached("exact")
		case twice.IsInt():
			reached("tie")
		default:
			reached("inexact")
		}

		if a.IsZero() || b.IsZero() {
			return
		}
		negative := an != bn
		if negative {
			reached("negative")
		}
		exact := new(big.Rat).Quo(x, y)
		quotient, err := a.Quo(b, precision, mode)
		if err != nil {
			t.Fatal(err)
		}
		// The position of the leading digit of the exact quotient.
		lead := 0
		for magnitude := new(big.Rat).Abs(exact); magnitude.Cmp(powerOfTen(lead+1)) >= 0; {
			lead++
		}
		for magnitude := new(big.Rat).Abs(exact); magnitude.Cmp(powerOfTen(lead)) < 0; {
			lead--
		}
		checkRounding(t, rat(t, quotient), exact, lead-precision+1, mode, negative)
	})
}

func FuzzPowerRootDivisor(f *testing.F) {
	f.Add([]byte{3}, false, int8(-1), []byte{6}, true, int8(-2), int8(3), uint8(10))
	f.Add([]byte{2}, false, int8(0), []byte{4}, false, int8(0), int8(-7), uint8(0))
	f.Add([]byte{}, false, int8(0), []byte{4}, false, int8(0), int8(0), uint8(3))
	f.Add([]byte{9, 9, 9, 9, 9, 9}, true, int8(-3), []byte{}, false, int8(0), int8(60), uint8(2))
	reached := fuzztest.RequireKinds(f, "zero", "negative power", "cut power", "divisors")
	f.Fuzz(func(t *testing.T, am []byte, an bool, ae int8, bm []byte, bn bool, be int8, e int8, p uint8) {
		a, x := source(t, am, an, ae)
		b, y := source(t, bm, bn, be)
		precision := int(p%30) + 1

		if a.IsZero() {
			reached("zero")
		} else {
			exact := big.NewRat(1, 1)
			for range abs(int(e)) {
				exact.Mul(exact, x)
			}
			if e < 0 {
				reached("negative power")
				exact.Inv(exact)
			}
			got, err := a.Pow(FromInt(int64(e)), precision)
			if err != nil {
				t.Fatal(err)
			}
			digits, _ := got.Abs().trimmed(nil)
			if digits := len(digits); digits > precision && e != 0 {
				t.Fatalf("%s^%d has %d digits, want at most %d", a, e, digits, precision)
			}
			if e != 0 {
				reached("cut power")
				// Bases this small never sit close enough to a tie to be rounded wrongly.
				magnitude := new(big.Rat).Abs(exact)
				lead := len(magnitude.Num().String()) - len(magnitude.Denom().String())
				if magnitude.Cmp(powerOfTen(lead)) < 0 {
					lead--
				}
				checkRounding(t, rat(t, got), exact, lead-precision+1, HalfUp, exact.Sign() < 0)
			}
		}

		root, err := a.Abs().Sqrt(precision)
		if err != nil {
			t.Fatal(err)
		}
		if !a.IsZero() {
			square := new(big.Rat).Mul(rat(t, root), rat(t, root))
			off := square.Sub(square, new(big.Rat).Abs(x))
			bound := new(big.Rat).Mul(new(big.Rat).Abs(x), powerOfTen(2-precision))
			if off.Abs(off).Cmp(bound) > 0 {
				t.Fatalf("sqrt(%s) = %s, square is %v off", a.Abs(), root, off)
			}
		}

		divisor, err := GCD(a, b)
		if err != nil {
			t.Fatal(err)
		}
		multiple, err := LCM(a, b)
		if err != nil {
			t.Fatal(err)
		}
		if a.IsZero() || b.IsZero() {
			return
		}
		reached("divisors")
		g, l := rat(t, divisor), rat(t, multiple)
		whole := func(n, d *big.Rat) bool { return new(big.Rat).Quo(n, d).IsInt() }
		product := new(big.Rat).Abs(new(big.Rat).Mul(x, y))
		if g.Sign() <= 0 || !whole(x, g) || !whole(y, g) || !whole(l, x) || !whole(l, y) || new(big.Rat).Mul(g, l).Cmp(product) != 0 {
			t.Fatalf("GCD(%s, %s) = %s, LCM = %s", a, b, divisor, multiple)
		}
	})
}
