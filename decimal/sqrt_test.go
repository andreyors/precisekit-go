package decimal

import (
	"math/big"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

// referenceSqrt is Sqrt of d > 0 worked in full: it takes the root of every digit of the
// coefficient with big.Int.Sqrt and rounds afterwards.
func referenceSqrt(t *testing.T, d Decimal, precision int) (Decimal, error) {
	t.Helper()
	trimmed := d.withoutZeros()
	c, exp := trimmed.coef, trimmed.exp
	if exp%2 != 0 {
		c, exp = new(big.Int).Mul(c, big.NewInt(10)), exp-1
	}
	var root Decimal
	var err error
	if rootDigits := (len(c.String()) + 1) / 2; rootDigits <= precision {
		shift := precision - rootDigits
		scaled := new(big.Int).Mul(c, pow10(2*shift))
		r := new(big.Int).Sqrt(scaled)
		if scaled.Sub(scaled, new(big.Int).Mul(r, r)).Cmp(r) > 0 {
			r.Add(r, big.NewInt(1))
		}
		root, err = settle(false, r, exp/2-shift)
	} else if root, err = settle(false, new(big.Int).Sqrt(c), exp/2); err == nil {
		root, err = root.significant(precision)
	}
	return root.withoutZeros(), err
}

// TestIsqrt compares isqrt with big.Int.Sqrt around squares and powers of two of every
// length up to a few words past the sizes where its steps change, and on random integers.
func TestIsqrt(t *testing.T) {
	check := func(n *big.Int) {
		t.Helper()
		if n.Sign() < 0 {
			return
		}
		if got, want := isqrt(n), new(big.Int).Sqrt(n); got.Cmp(want) != 0 {
			t.Fatalf("isqrt(%v) = %v, want %v", n, got, want)
		}
	}
	around := func(n *big.Int) {
		t.Helper()
		for delta := int64(-2); delta <= 2; delta++ {
			check(new(big.Int).Add(n, big.NewInt(delta)))
		}
	}
	r := rand.New(rand.NewPCG(3, 4))
	for length := range uint(700) {
		power := new(big.Int).Lsh(big.NewInt(1), length)
		around(power)
		around(new(big.Int).Mul(power, power))
		for range 20 {
			n := new(big.Int)
			for range length/64 + 1 {
				n.Lsh(n, 64).Or(n, new(big.Int).SetUint64(r.Uint64()))
			}
			n.Rsh(n, uint(n.BitLen())-min(uint(n.BitLen()), length))
			check(n)
			around(n.Mul(n, n))
		}
	}
	for _, length := range []uint{4000, 33_221, 200_000} {
		ones := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), length), big.NewInt(1))
		around(ones)
		around(new(big.Int).Mul(ones, ones))
	}
}

func checkSqrt(t *testing.T, text string, precision int) {
	t.Helper()
	d, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%.60q): %v", text, err)
	}
	if d.Sign() <= 0 {
		return
	}
	got, err := d.Sqrt(precision)
	want, wantErr := referenceSqrt(t, d, precision)
	if (err == nil) != (wantErr == nil) || got.exp != want.exp || got.neg != want.neg || got.magnitude().Cmp(want.magnitude()) != 0 {
		t.Fatalf("Sqrt(%.60s (%d characters), %d) = %.60v, %v; want %.60v, %v", text, len(text), precision, got, err, want, wantErr)
	}
}

// TestSqrtAgainstReference covers both sides of the precision, ties, exact squares and their
// neighbours, long runs of nines and zeros, and both exponent parities.
func TestSqrtAgainstReference(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	digits := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte('0' + r.IntN(10))
		}
		b[0] = byte('1' + r.IntN(9))
		return string(b)
	}
	// near checks the precisions around the number of digits of the root, and two others.
	near := func(coefficient string) {
		exp := "e" + strconv.Itoa(r.IntN(9)-4)
		rootDigits := (len(coefficient) + 1) / 2
		for _, precision := range []int{rootDigits - 2, rootDigits - 1, rootDigits, rootDigits + 1, 1 + r.IntN(rootDigits+1), 1 + r.IntN(100)} {
			checkSqrt(t, coefficient+exp, max(1, precision))
		}
	}
	for i := range 600 {
		length := 1 + r.IntN(100)
		if i%20 == 0 {
			length = 1 + r.IntN(2000)
		}
		near(digits(length))
		near(strings.Repeat("9", length))
		near(digits(length) + strings.Repeat("0", r.IntN(2*length)) + digits(1))
		// The square of a root that ends in 5 is a tie one digit short of the root.
		root, _ := new(big.Int).SetString(digits(length)+"5", 10)
		if i%2 == 0 {
			root, _ = new(big.Int).SetString(strings.Repeat("9", length)+"5", 10)
		}
		square := new(big.Int).Mul(root, root)
		for _, delta := range []int64{-1, 0, 1} {
			near(new(big.Int).Add(square, big.NewInt(delta)).String())
		}
	}
	for _, text := range []string{"1", "2", "3", "4", "10", "99", "1e-300000", "1e300000", "9.9e300000", "2e-299999"} {
		for _, precision := range []int{1, 2, 40, 1000} {
			checkSqrt(t, text, precision)
		}
	}
}

func FuzzSqrtAgainstReference(f *testing.F) {
	f.Add([]byte{2}, uint16(0), int16(0), uint16(39))
	f.Add([]byte{0x3b, 0x9a, 0xc9, 0xff}, uint16(3), int16(-3), uint16(0))
	f.Add([]byte(strings.Repeat("\xff", 200)), uint16(100), int16(7), uint16(5))
	f.Fuzz(func(t *testing.T, magnitude []byte, zeros uint16, exponent int16, precision uint16) {
		n := new(big.Int).SetBytes(magnitude[:min(len(magnitude), 2048)])
		text := n.String() + strings.Repeat("0", int(zeros%512)) + "e" + strconv.Itoa(int(exponent))
		checkSqrt(t, text, 1+int(precision%2000))
		checkSqrt(t, new(big.Int).Mul(n, n).String()+"e"+strconv.Itoa(int(exponent)), 1+int(precision%2000))
	})
}
