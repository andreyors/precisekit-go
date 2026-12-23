package numeric

import (
	"encoding/binary"
	"math"
	"math/big"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// smallValues builds one small decimal from every three bytes, and the same values as rationals.
func smallValues(data []byte) (values []decimal.Decimal, exact []*big.Rat) {
	for len(data) >= 3 && len(values) < 32 {
		coefficient := int64(int16(binary.BigEndian.Uint16(data)))
		places := int64(data[2] % 8)
		d, err := decimal.New(big.NewInt(coefficient), int(-places))
		if err != nil {
			panic(err)
		}
		values = append(values, d)
		exact = append(exact, big.NewRat(coefficient, int64(math.Pow10(int(places)))))
		data = data[3:]
	}
	return values, exact
}

func ratOf(t *testing.T, d decimal.Decimal) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(d.String())
	if !ok {
		t.Fatalf("big.Rat cannot read %q", d.String())
	}
	return r
}

// halfUp rounds x to digits significant digits, ties away from zero.
func halfUp(x *big.Rat, digits int) *big.Rat {
	if x.Sign() == 0 {
		return new(big.Rat)
	}
	tenTo := func(n int) *big.Rat {
		p := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(n, -n))), nil)
		if n < 0 {
			return new(big.Rat).SetFrac(big.NewInt(1), p)
		}
		return new(big.Rat).SetInt(p)
	}
	magnitude := new(big.Rat).Abs(x)
	lead := len(magnitude.Num().String()) - len(magnitude.Denom().String())
	if magnitude.Cmp(tenTo(lead)) < 0 {
		lead--
	}
	step := tenTo(lead - digits + 1)
	units := magnitude.Quo(magnitude, step)
	units.Add(units, big.NewRat(1, 2))
	rounded := new(big.Rat).SetInt(new(big.Int).Quo(units.Num(), units.Denom()))
	rounded.Mul(rounded, step)
	if x.Sign() < 0 {
		rounded.Neg(rounded)
	}
	return rounded
}

func FuzzAggregatesAndClamp(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 0, 255, 255, 2, 0, 7, 1})
	f.Add([]byte{0, 1, 0, 0, 2, 0, 0, 3, 0, 0, 4, 0})
	f.Add([]byte{0, 2, 0, 0, 0, 0, 0, 0, 0}) // the mean 2/3 rounds up
	reached := fuzztest.RequireKinds(f, "none", "odd count", "even count")
	f.Fuzz(func(t *testing.T, data []byte) {
		values, exact := smallValues(data)
		sum, errSum := Sum(values)
		average, errAverage := Average(values, 30)
		median, errMedian := Median(values)
		if errSum != nil || errAverage != nil || errMedian != nil {
			t.Fatal(errSum, errAverage, errMedian)
		}
		if len(values) == 0 {
			reached("none")
			if !sum.IsZero() || !average.IsZero() || !median.IsZero() {
				t.Fatalf("aggregates of nothing: %s %s %s", sum, average, median)
			}
			return
		}
		total := new(big.Rat)
		for _, v := range exact {
			total.Add(total, v)
		}
		if ratOf(t, sum).Cmp(total) != 0 {
			t.Fatalf("Sum = %s, want %v", sum, total)
		}
		mean := total.Quo(total, big.NewRat(int64(len(values)), 1))
		if want := halfUp(mean, 30); ratOf(t, average).Cmp(want) != 0 {
			t.Fatalf("Average = %s, want %v rounded to %v", average, mean, want)
		}
		slices.SortFunc(exact, (*big.Rat).Cmp)
		middle := len(exact) / 2
		want := new(big.Rat).Set(exact[middle])
		if len(exact)%2 == 0 {
			reached("even count")
			want.Add(want, exact[middle-1]).Mul(want, big.NewRat(1, 2))
		} else {
			reached("odd count")
		}
		if ratOf(t, median).Cmp(want) != 0 {
			t.Fatalf("Median = %s, want %v", median, want)
		}
		low, high := slices.MinFunc(values, decimal.Decimal.Cmp), slices.MaxFunc(values, decimal.Decimal.Cmp)
		clamped, err := Clamp(values[0], median, high)
		if err != nil || clamped.Cmp(median) < 0 || clamped.Cmp(high) > 0 || median.Cmp(low) < 0 {
			t.Fatalf("Clamp = %s, %v", clamped, err)
		}
	})
}

func FuzzRandom(f *testing.F) {
	f.Add(int64(1), int64(6), 0.5, []byte{1}, uint64(0))
	f.Add(int64(-1<<52), int64(1<<52), 0.9999999999999999, []byte{255, 255, 255, 255, 255, 255, 255, 255, 255}, uint64(math.MaxUint64))
	f.Add(int64(6), int64(1), 0.0, []byte{}, uint64(1))
	reached := fuzztest.RequireKinds(f, "int", "narrow big", "wide big", "reversed")
	f.Fuzz(func(t *testing.T, low, high int64, draw float64, width []byte, seed uint64) {
		draw = math.Abs(draw - math.Trunc(draw))
		if !(draw >= 0 && draw < 1) {
			draw = 0.5
		}
		if low > high {
			reached("reversed")
			if _, err := RandomInt(low, high, nil); err == nil {
				t.Fatalf("RandomInt(%d, %d) accepted", low, high)
			}
			low, high = high, low
		}
		// Bounds that a float64 holds exactly, as every caller of the original has.
		low, high = low%(1<<52), high%(1<<52)
		if low > high {
			low, high = high, low
		}
		reached("int")
		got, err := RandomInt(low, high, func() float64 { return draw })
		if err != nil || got < low || got > high {
			t.Fatalf("RandomInt(%d, %d, %v) = %d, %v", low, high, draw, got, err)
		}

		from := big.NewInt(low)
		to := new(big.Int).Add(from, new(big.Int).SetBytes(width[:min(len(width), 40)]))
		if len(width) > 4 {
			reached("wide big")
		} else {
			reached("narrow big")
		}
		// A counter stepping by an odd number visits draws all over [0, 1).
		state := seed
		value, err := RandomBig(from, to, func() float64 {
			state = state*6364136223846793005 + 1442695040888963407
			return float64(state>>11) / (1 << 53)
		})
		if err != nil || value.Cmp(from) < 0 || value.Cmp(to) > 0 {
			t.Fatalf("RandomBig(%v, %v) = %v, %v", from, to, value, err)
		}
	})
}
