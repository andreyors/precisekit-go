package numeric

// Properties that hold for every input. Each target builds valid values from the fuzz bytes,
// and its seed corpus must reach every kind of input it names.

import (
	"errors"
	"flag"
	"math"
	"math/big"
	"testing"
)

// requireKinds returns a function that records a kind of input. A plain test run, which
// replays the seed corpus, fails when one of the kinds never occurred.
func requireKinds(f *testing.F, kinds ...string) (reached func(kind string)) {
	seen := map[string]bool{}
	f.Cleanup(func() {
		if flag.Lookup("test.fuzz").Value.String() != "" {
			return
		}
		for _, kind := range kinds {
			if !seen[kind] {
				f.Errorf("the seed corpus never reached %q", kind)
			}
		}
	})
	return func(kind string) { seen[kind] = true }
}

// integer builds a signed integer from bytes.
func integer(magnitude []byte, negative bool) *big.Int {
	n := new(big.Int).SetBytes(magnitude)
	if negative {
		n.Neg(n)
	}
	return n
}

func nearest(x *big.Int) float64 {
	f, _ := x.Float64()
	return f
}

func FuzzFactorial(f *testing.F) {
	for _, n := range []int{-1, 0, 1, 20, MaxFactorial, MaxFactorial + 1, 3000} {
		f.Add(n)
	}
	reached := requireKinds(f, "negative", "float64", "big only")
	f.Fuzz(func(t *testing.T, n int) {
		if n < 0 {
			reached("negative")
			_, errFloat := Factorial(n)
			_, errBig := FactorialBig(big.NewInt(int64(n)))
			if !errors.Is(errFloat, ErrOutOfRange) || !errors.Is(errBig, ErrOutOfRange) {
				t.Fatalf("n=%d: errors %v, %v", n, errFloat, errBig)
			}
			return
		}
		n %= 4000 // keeps one run fast; the limit itself has its own scenario
		got, err := FactorialBig(big.NewInt(int64(n)))
		if err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			previous, err := FactorialBig(big.NewInt(int64(n - 1)))
			if err != nil || previous.Mul(previous, big.NewInt(int64(n))).Cmp(got) != 0 {
				t.Fatalf("%d! is not %d * %d!: %v", n, n, n-1, err)
			}
		}
		float, err := Factorial(n)
		if n > MaxFactorial {
			reached("big only")
			if !errors.Is(err, ErrOutOfRange) {
				t.Fatalf("Factorial(%d) error = %v", n, err)
			}
			return
		}
		reached("float64")
		if err != nil || float != nearest(got) {
			t.Fatalf("Factorial(%d) = %v, %v; want %v", n, float, err, nearest(got))
		}
	})
}

func FuzzFibonacci(f *testing.F) {
	for _, n := range []int{-1, 0, 1, 2, 78, MaxFibonacci, MaxFibonacci + 1, 40000} {
		f.Add(n)
	}
	reached := requireKinds(f, "negative", "float64", "big only")
	f.Fuzz(func(t *testing.T, n int) {
		if n < 0 {
			reached("negative")
			_, errFloat := Fibonacci(n)
			_, errBig := FibonacciBig(big.NewInt(int64(n)))
			if !errors.Is(errFloat, ErrOutOfRange) || !errors.Is(errBig, ErrOutOfRange) {
				t.Fatalf("n=%d: errors %v, %v", n, errFloat, errBig)
			}
			return
		}
		n %= 100_000
		at := func(k int) *big.Int {
			x, err := FibonacciBig(big.NewInt(int64(k)))
			if err != nil {
				t.Fatal(err)
			}
			return x
		}
		got := at(n)
		if sum := new(big.Int).Add(got, at(n+1)); sum.Cmp(at(n+2)) != 0 {
			t.Fatalf("F(%d) + F(%d) != F(%d)", n, n+1, n+2)
		}
		float, err := Fibonacci(n)
		if n > MaxFibonacci {
			reached("big only")
			if !errors.Is(err, ErrOutOfRange) {
				t.Fatalf("Fibonacci(%d) error = %v", n, err)
			}
			return
		}
		reached("float64")
		if err != nil || float != nearest(got) {
			t.Fatalf("Fibonacci(%d) = %v, %v; want %v", n, float, err, nearest(got))
		}
	})
}

func FuzzGCDAndLCM(f *testing.F) {
	f.Add([]byte{6}, []byte{4}, []byte{9}, false, true)
	f.Add([]byte{}, []byte{1}, []byte{5}, false, false)
	f.Add([]byte{1}, []byte{}, []byte{}, true, false)
	f.Add([]byte{255, 255, 255, 255, 255, 255, 255, 255, 255}, []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}, []byte{3}, true, true)
	reached := requireKinds(f, "zero", "negative", "above 64 bits", "shared factor")
	f.Fuzz(func(t *testing.T, factor, x, y []byte, negA, negB bool) {
		// A shared factor makes the divisor interesting; random pairs are mostly coprime.
		shared := integer(factor, false)
		a := new(big.Int).Mul(shared, integer(x, negA))
		b := new(big.Int).Mul(shared, integer(y, negB))
		g, errG := GCD(a, b)
		l, errL := LCM(a, b)
		if errG != nil || errL != nil {
			t.Fatal(errG, errL)
		}
		if a.Sign() < 0 || b.Sign() < 0 {
			reached("negative")
		}
		if a.BitLen() > 64 || b.BitLen() > 64 {
			reached("above 64 bits")
		}
		swapped, _ := GCD(b, a)
		unsigned, _ := GCD(new(big.Int).Abs(a), new(big.Int).Abs(b))
		if g.Sign() < 0 || l.Sign() < 0 || swapped.Cmp(g) != 0 || unsigned.Cmp(g) != 0 {
			t.Fatalf("GCD(%v, %v) = %v, swapped %v, unsigned %v, LCM %v", a, b, g, swapped, unsigned, l)
		}
		product := new(big.Int).Mul(a, b)
		if product.Abs(product).Cmp(new(big.Int).Mul(g, l)) != 0 {
			t.Fatalf("gcd*lcm != |a*b| for %v, %v: %v, %v", a, b, g, l)
		}
		if a.Sign() == 0 || b.Sign() == 0 {
			reached("zero")
			if l.Sign() != 0 {
				t.Fatalf("LCM(%v, %v) = %v", a, b, l)
			}
			return
		}
		if g.Cmp(big.NewInt(1)) > 0 {
			reached("shared factor")
		}
		rest := new(big.Int)
		for _, n := range []*big.Int{a, b} {
			if rest.Rem(n, g).Sign() != 0 || rest.Rem(l, n).Sign() != 0 {
				t.Fatalf("%v and %v: %v does not divide or %v is no multiple", a, b, g, l)
			}
		}
		one := new(big.Int).GCD(nil, nil, new(big.Int).Quo(a, g), new(big.Int).Quo(b, g))
		if one.Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("GCD(%v, %v) = %v is not the greatest", a, b, g)
		}
	})
}

func FuzzIsPrime(f *testing.F) {
	f.Add([]byte{2}, []byte{3})
	f.Add([]byte{0x0f, 0x42, 0x43}, []byte{7})                   // 1000003
	f.Add([]byte{0x1f, 0xff, 0xff, 0xff}, []byte{0x7f, 0xff})    // large factors
	f.Add([]byte{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}, []byte{5}) // above 2^64
	reached := requireKinds(f, "prime", "composite", "below the division limit", "Miller-Rabin", "float64")
	f.Fuzz(func(t *testing.T, x, y []byte) {
		if len(x) > 32 || len(y) > 32 {
			return // larger values only make each run slower
		}
		n := integer(x, false)
		got, err := IsPrime(n)
		if err != nil {
			t.Fatal(err)
		}
		// math/big uses a different algorithm (Baillie-PSW), exact below 2^64.
		if want := n.ProbablyPrime(20); got != want {
			t.Fatalf("IsPrime(%v) = %v, math/big says %v", n, got, want)
		}
		if got {
			reached("prime")
		}
		if n.Cmp(big.NewInt(trialDivisionLimit)) < 0 {
			reached("below the division limit")
		} else {
			reached("Miller-Rabin")
		}
		if n.BitLen() <= 53 {
			reached("float64")
			if float := IsPrimeFloat(float64(n.Uint64())); float != got {
				t.Fatalf("IsPrimeFloat(%v) = %v, IsPrime says %v", n, float, got)
			}
		}
		m := integer(y, false)
		if n.Cmp(big.NewInt(1)) <= 0 || m.Cmp(big.NewInt(1)) <= 0 {
			return
		}
		reached("composite")
		product := new(big.Int).Mul(n, m)
		if composite, err := IsPrime(product); err != nil || composite {
			t.Fatalf("IsPrime(%v * %v) = %v, %v", n, m, composite, err)
		}
	})
}

func FuzzIsPrimeFloat(f *testing.F) {
	for _, n := range []float64{math.NaN(), math.Inf(1), -3, 2.5, 7, 1e6 + 3, 1 << 60} {
		f.Add(n)
	}
	reached := requireKinds(f, "not an integer", "unsafe", "safe integer")
	f.Fuzz(func(t *testing.T, n float64) {
		got := IsPrimeFloat(n)
		switch {
		case math.IsNaN(n) || n != math.Trunc(n):
			reached("not an integer")
		case math.Abs(n) > maxSafeInteger:
			reached("unsafe")
		default:
			reached("safe integer")
			want, err := IsPrime(big.NewInt(int64(n)))
			if err != nil || got != want {
				t.Fatalf("IsPrimeFloat(%v) = %v; IsPrime = %v, %v", n, got, want, err)
			}
			return
		}
		if got {
			t.Fatalf("IsPrimeFloat(%v) = true", n)
		}
	})
}
