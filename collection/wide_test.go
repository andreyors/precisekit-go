package collection

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// checkNearest compares nearest with the rounding of the rational of the same value.
func checkNearest(t *testing.T, hi, lo uint64, scale int) {
	t.Helper()
	n := new(big.Int).Lsh(big.NewInt(int64(hi)), 64)
	n.Add(n, new(big.Int).SetUint64(lo))
	d := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	want, _ := new(big.Rat).SetFrac(n, d).Float64()
	if got := nearest(hi, lo, scale); math.Float64bits(got) != math.Float64bits(want) {
		t.Fatalf("nearest(%#x, %#x, %d) = %v, want %v", hi, lo, scale, got, want)
	}
}

func TestNearest(t *testing.T) {
	for scale := range fives {
		// Every bit length, at and around powers of two, of both signs.
		for bit := range 127 {
			v := new(big.Int).Lsh(big.NewInt(1), uint(bit))
			for _, off := range []int64{-1, 0, 1} {
				n := new(big.Int).Add(v, big.NewInt(off))
				hi, lo := new(big.Int).Rsh(n, 64).Uint64(), n.Uint64()
				checkNearest(t, hi, lo, scale)
				hi, lo = negate(hi, lo)
				checkNearest(t, hi, lo, scale)
			}
		}
		// Halfway between two floats, and one unit of the last place either side.
		for _, mantissa := range []uint64{1<<53 + 1, 1<<53 + 3, 1<<54 - 1} {
			for _, twos := range []int{0, 1, 20, 40} {
				n := new(big.Int).SetUint64(mantissa)
				n.Mul(n, new(big.Int).SetUint64(fives[scale]))
				n.Lsh(n, uint(twos))
				if n.BitLen() > 126 {
					continue
				}
				for _, off := range []int64{-1, 0, 1} {
					m := new(big.Int).Add(n, big.NewInt(off))
					checkNearest(t, new(big.Int).Rsh(m, 64).Uint64(), m.Uint64(), scale)
				}
			}
		}
	}
	r := rand.New(rand.NewPCG(3, 4))
	for range 200_000 {
		// A shift of the sign bit keeps both signs and gives every length.
		hi, lo, shift := r.Uint64(), r.Uint64(), r.IntN(127)
		if shift >= 64 {
			hi, lo = uint64(int64(hi)>>63), uint64(int64(hi)>>(shift-64))
		} else {
			hi, lo = uint64(int64(hi)>>shift), lo>>shift|hi<<(64-shift)
		}
		checkNearest(t, hi, lo, r.IntN(len(fives)))
	}
}

func TestWideRangeBounds(t *testing.T) {
	for _, c := range []struct {
		name        string
		start, step float64
		ok          bool
	}{
		{"27 places", 0, 1e-27, true},
		{"28 places", 0, 1e-28, false},
		{"step below 2^100", 0.1, 1.2e29, true},
		{"step above 2^100", 0.1, 1.3e29, false},
		{"start below 2^123", 1e15, 1e-22, true},
		{"start above 2^123", 2e15, 1e-22, false},
	} {
		if _, ok := wideRange(c.start, c.step, 1); ok != c.ok {
			t.Errorf("%s: wideRange(%v, %v) ok = %v", c.name, c.start, c.step, ok)
		}
	}
}
