package numeric

import (
	"encoding/json"
	"errors"
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func ints(a, b int64) (*big.Int, *big.Int) { return big.NewInt(a), big.NewInt(b) }

func TestGCD(t *testing.T) {
	t.Run("given two integers of any sign, when asked, then the divisor is non-negative", func(t *testing.T) {
		for _, c := range [][3]int64{{12, 18, 6}, {-12, 18, 6}, {12, -18, 6}, {-12, -18, 6}, {0, 5, 5}, {-5, 0, 5}, {0, 0, 0}, {7, 13, 1}} {
			a, b := ints(c[0], c[1])
			got, err := GCD(a, b)
			if err != nil || got.Cmp(big.NewInt(c[2])) != 0 {
				t.Errorf("GCD(%d, %d) = %v, %v; want %d", c[0], c[1], got, err, c[2])
			}
			if a.Int64() != c[0] || b.Int64() != c[1] {
				t.Errorf("GCD(%d, %d) changed its arguments to %v, %v", c[0], c[1], a, b)
			}
		}
	})
	t.Run("given an argument of 10^300000, when asked, then it overflows", func(t *testing.T) {
		limit, one := pow10(300_000), big.NewInt(1)
		for _, args := range [][2]*big.Int{{limit, one}, {one, new(big.Int).Neg(limit)}} {
			if _, err := GCD(args[0], args[1]); !errors.Is(err, errs.ErrOverflow) {
				t.Errorf("GCD error = %v, want errs.ErrOverflow", err)
			}
		}
		if got, err := GCD(new(big.Int).Sub(limit, one), one); err != nil || got.Cmp(one) != 0 {
			t.Errorf("GCD(10^300000-1, 1) = %v, %v", got, err)
		}
	})
}

func TestLCM(t *testing.T) {
	t.Run("given two integers of any sign, when asked, then the multiple is non-negative", func(t *testing.T) {
		for _, c := range [][3]int64{{4, 6, 12}, {-4, 6, 12}, {4, -6, 12}, {-4, -6, 12}, {0, 5, 0}, {5, 0, 0}, {0, 0, 0}, {7, 13, 91}} {
			a, b := ints(c[0], c[1])
			got, err := LCM(a, b)
			if err != nil || got.Cmp(big.NewInt(c[2])) != 0 {
				t.Errorf("LCM(%d, %d) = %v, %v; want %d", c[0], c[1], got, err, c[2])
			}
			if a.Int64() != c[0] || b.Int64() != c[1] {
				t.Errorf("LCM(%d, %d) changed its arguments to %v, %v", c[0], c[1], a, b)
			}
		}
	})
	t.Run("given arguments or a result of 10^300000, when asked, then it overflows", func(t *testing.T) {
		limit, one := pow10(300_000), big.NewInt(1)
		big1 := pow10(150_000)
		big2 := new(big.Int).Add(big1, one)
		for _, args := range [][2]*big.Int{{limit, one}, {one, limit}, {limit, new(big.Int)}, {big1, big2}} {
			if _, err := LCM(args[0], args[1]); !errors.Is(err, errs.ErrOverflow) {
				t.Errorf("LCM error = %v, want errs.ErrOverflow", err)
			}
		}
	})
}

func TestGCDParity(t *testing.T) { paritytest.Run(t, recording, "gcd", 608, bothBig(GCD)) }

func TestLCMParity(t *testing.T) { paritytest.Run(t, recording, "lcm", 602, bothBig(LCM)) }

func bothBig(fn func(a, b *big.Int) (*big.Int, error)) func([]json.RawMessage) (any, error, bool) {
	return func(args []json.RawMessage) (any, error, bool) {
		a, okA := paritytest.BigArg(args[0])
		b, okB := paritytest.BigArg(args[1])
		if !okA || !okB {
			return nil, nil, false
		}
		got, err := fn(a, b)
		return got, err, true
	}
}

// recording holds what the original returned for the integer functions, recorded with
// go-anything v0.5.1.
const recording = "testdata/parity/integer.jsonl"
