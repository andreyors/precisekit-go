package decimal

import (
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
)

// The text of a number is the reference for its digit count.
func checkDigitCount(t *testing.T, n *big.Int) {
	t.Helper()
	if got, want := digitCount(n), len(n.Text(10)); got != want {
		t.Fatalf("digitCount of a %d-digit number of %d bits = %d", want, n.BitLen(), got)
	}
}

// Next to a power of ten the leading bits cannot tell the count, on either side of the
// lengths where they are used.
func TestDigitCountNextToPowersOfTen(t *testing.T) {
	ten, one := big.NewInt(10), big.NewInt(1)
	power := big.NewInt(1)
	check := func(k int, power *big.Int) {
		for _, c := range []struct {
			n    *big.Int
			want int
		}{
			{new(big.Int).Sub(power, one), k},
			{power, k + 1},
			{new(big.Int).Add(power, one), k + 1},
		} {
			if got := digitCount(c.n); got != c.want {
				t.Fatalf("digitCount next to 10^%d = %d, want %d", k, got, c.want)
			}
		}
	}
	for k := 1; k <= 2000; k++ {
		power.Mul(power, ten)
		check(k, power)
	}
	for _, k := range []int{4096, 9999, 10000, 10001, 33333, 100000, 300000} {
		check(k, new(big.Int).Exp(ten, big.NewInt(int64(k)), nil))
	}
}

func TestDigitCountOfLongNumbers(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	one := big.NewInt(1)
	for length := 120; length <= 1500; length++ {
		low := new(big.Int).Lsh(one, uint(length-1))
		high := new(big.Int).Lsh(one, uint(length))
		checkDigitCount(t, low)
		checkDigitCount(t, high.Sub(high, one))
		for range 8 {
			b := make([]byte, (length+7)/8)
			for i := range b {
				b[i] = byte(r.Uint32())
			}
			n := new(big.Int).SetBytes(b)
			checkDigitCount(t, n.Mod(n, low).Add(n, low))
		}
	}
}

// Numbers whose leading digits are all but a power of ten: the closest the logarithm comes
// to the boundary without being on it.
func TestDigitCountCloseToPowersOfTen(t *testing.T) {
	ten, one := big.NewInt(10), big.NewInt(1)
	for _, k := range []int{100, 250, 1000, 5000} {
		power := new(big.Int).Exp(ten, big.NewInt(int64(k)), nil)
		for shift := 1; shift < power.BitLen()-1; shift += 3 {
			delta := new(big.Int).Lsh(one, uint(shift))
			checkDigitCount(t, new(big.Int).Sub(power, delta))
			checkDigitCount(t, delta.Add(delta, power))
		}
	}
}

func FuzzDigitCount(f *testing.F) {
	f.Add([]byte{1}, uint16(0), int8(0))
	f.Add([]byte{0xff, 0xff}, uint16(400), int8(0))
	f.Add([]byte{}, uint16(100), int8(-1))
	f.Add([]byte{}, uint16(1000), int8(1))
	f.Fuzz(func(t *testing.T, head []byte, zeros uint16, delta int8) {
		// head followed by zeros decimal zeros, or a power of ten without a head, plus delta.
		n := new(big.Int).SetBytes(head[:min(len(head), 256)])
		if n.Sign() == 0 {
			n.SetInt64(1)
		}
		n.Mul(n, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(zeros%3000)), nil))
		checkDigitCount(t, n.Abs(n.Add(n, big.NewInt(int64(delta)))))
	})
}

// Trailing zeros move into the exponent whether or not the coefficient, long or short,
// is a multiple of 5.
func TestWithoutZerosOfLongCoefficients(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	ten := big.NewInt(10)
	for range 20000 {
		n := new(big.Int).SetUint64(r.Uint64() | 1)
		for range r.IntN(6) {
			n.Mul(n, new(big.Int).SetUint64(r.Uint64()|1))
		}
		n.Lsh(n, uint(r.IntN(3)))
		n.Mul(n, new(big.Int).Exp(ten, big.NewInt(int64(r.IntN(3)*r.IntN(30))), nil))
		short := strings.TrimRight(n.Text(10), "0")
		got := Decimal{coef: n, exp: -7}.withoutZeros()
		if got.coef.Text(10) != short || got.exp != len(n.Text(10))-len(short)-7 {
			t.Fatalf("withoutZeros(%se-7) = %se%d", n, got.coef, got.exp)
		}
	}
}
