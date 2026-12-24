package numeric

import (
	"errors"
	"math"
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// replay returns a source that repeats draws.
func replay(draws ...float64) func() float64 {
	next := 0
	return func() float64 {
		next++
		return draws[(next-1)%len(draws)]
	}
}

func TestRandomInt(t *testing.T) {
	t.Run("given a source, when asked, then the integer follows from it", func(t *testing.T) {
		for _, c := range []struct {
			low, high int64
			draw      float64
			want      int64
		}{{1, 6, 0, 1}, {1, 6, 0.9999999999999999, 6}, {-3, 3, 0.5, 0}, {6, 6, 0.7, 6}, {-(1 << 52), 1<<52 - 1, 0, -(1 << 52)}, {-(1 << 52), 1<<52 - 1, 0.9999999999999999, 1<<52 - 1}, {1, 1 << 53, 0.9999999999999999, 1 << 53}} {
			if got, err := RandomInt(c.low, c.high, replay(c.draw)); err != nil || got != c.want {
				t.Errorf("RandomInt(%d, %d, %v) = %d, %v; want %d", c.low, c.high, c.draw, got, err, c.want)
			}
		}
	})
	t.Run("given no source, when asked, then the default one stays in range", func(t *testing.T) {
		for range 100 {
			if got, err := RandomInt(1, 3, nil); err != nil || got < 1 || got > 3 {
				t.Fatalf("RandomInt = %d, %v", got, err)
			}
			if got, err := RandomBig(big.NewInt(1), big.NewInt(3), nil); err != nil || got.Int64() < 1 || got.Int64() > 3 {
				t.Fatalf("RandomBig = %v, %v", got, err)
			}
		}
	})
	t.Run("given a bad range or a bad draw, when asked, then it is out of range", func(t *testing.T) {
		for _, args := range [][2]int64{{6, 1}, {0, 1 << 53}, {-(1 << 52), 1 << 52}, {0, 1<<53 + 2}, {math.MinInt64, math.MaxInt64}} {
			if _, err := RandomInt(args[0], args[1], replay(0)); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("RandomInt(%d, %d) error = %v", args[0], args[1], err)
			}
		}
		for _, bad := range []float64{1, -0.1, math.NaN()} {
			if _, err := RandomInt(1, 6, replay(bad)); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("draw %v: error = %v", bad, err)
			}
		}
	})
}

func TestRandomBig(t *testing.T) {
	t.Run("given a wide range, when asked, then 32-bit words are drawn most significant first", func(t *testing.T) {
		low, high := big.NewInt(5), new(big.Int).Lsh(big.NewInt(1), 64)
		high.Add(high, big.NewInt(4))
		got, err := RandomBig(low, high, replay(0.5, 0.25))
		if err != nil || got.String() != "9223372037928517637" || low.Int64() != 5 {
			t.Errorf("RandomBig = %v, %v", got, err)
		}
	})
	t.Run("given draws that are always above the span, when asked, then the remainder is taken", func(t *testing.T) {
		draws := 0
		got, err := RandomBig(new(big.Int), big.NewInt(1<<33), func() float64 { draws++; return 0.9999999999999999 })
		if err != nil || got.Cmp(big.NewInt(1<<33)) > 0 || draws != 128 {
			t.Errorf("RandomBig = %v, %v after %d draws", got, err, draws)
		}
	})
	t.Run("given a bad range or a bad draw, when asked, then it is an error", func(t *testing.T) {
		huge := new(big.Int).Lsh(big.NewInt(1), 996_578)
		for _, c := range []struct {
			low, high *big.Int
			want      error
		}{{big.NewInt(6), big.NewInt(1), errs.ErrOutOfRange}, {new(big.Int), huge, errs.ErrOverflow}} {
			if _, err := RandomBig(c.low, c.high, replay(0)); !errors.Is(err, c.want) {
				t.Errorf("RandomBig error = %v, want %v", err, c.want)
			}
		}
		for _, high := range []int64{6, 1 << 40} {
			if _, err := RandomBig(new(big.Int), big.NewInt(high), replay(2)); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("draw 2: error = %v", err)
			}
		}
	})
}
