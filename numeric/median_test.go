package numeric

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

// stableMedian is the definition of Median: the middle of a stable sort.
func stableMedian(t *testing.T, values []decimal.Decimal) decimal.Decimal {
	t.Helper()
	if len(values) == 0 {
		return decimal.Decimal{}
	}
	sorted := slices.Clone(values)
	slices.SortStableFunc(sorted, decimal.Decimal.Cmp)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	sum, err := sorted[middle-1].Add(sorted[middle])
	if err != nil {
		t.Fatal(err)
	}
	if sum, err = sum.Mul(half); err != nil {
		t.Fatal(err)
	}
	return sum
}

// representation tells equal numbers of different scale or sign of zero apart.
func representation(d decimal.Decimal) string {
	c, e := d.Coefficient()
	return fmt.Sprint(c, e, d.Signbit())
}

func checkMedian(t *testing.T, values []decimal.Decimal) {
	t.Helper()
	before := slices.Clone(values)
	got, err := Median(values)
	if err != nil {
		t.Fatal(err)
	}
	if want := stableMedian(t, values); representation(got) != representation(want) {
		t.Fatalf("Median of %d values %v = %s, want %s", len(values), values, representation(got), representation(want))
	}
	if !slices.EqualFunc(values, before, func(a, b decimal.Decimal) bool { return representation(a) == representation(b) }) {
		t.Fatal("Median changed its argument")
	}
}

// tied returns a number out of few, in one of several representations of it.
func tied(t *testing.T, n int64, extra int, negZero bool) decimal.Decimal {
	t.Helper()
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(extra)), nil)
	d, err := decimal.New(scale.Mul(scale, big.NewInt(n)), -extra)
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 && negZero {
		d = d.Neg()
	}
	return d
}

func TestMedianKeepsTheElementOfAStableSort(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for i := range 3000 {
		n := 1 + r.IntN(100)
		if i%100 == 0 {
			n = 1000 + r.IntN(4000)
		}
		distinct := 1 + r.IntN(2*n)
		values := make([]decimal.Decimal, n)
		for j := range values {
			// Up to 30 extra places put some coefficients beyond an int64.
			values[j] = tied(t, int64(r.IntN(distinct)-distinct/2), r.IntN(1+i%31), r.IntN(2) == 0)
		}
		checkMedian(t, values)
		slices.SortFunc(values, decimal.Decimal.Cmp)
		checkMedian(t, values)        // sorted, ties in any order
		for range 1 + r.IntN(1+n/6) { // a few values appended to a sorted run
			values = append(values, values[r.IntN(n)])
			checkMedian(t, values)
		}
		values = values[:n]
		slices.Reverse(values)
		checkMedian(t, values)
		if n > 1 {
			j, k := r.IntN(n), r.IntN(n)
			values[j], values[k] = values[k], values[j]
			checkMedian(t, values)
		}
	}
}

func TestMedianOfPatterns(t *testing.T) {
	patterns := map[string]func(i, n int) int{
		"ascending":  func(i, _ int) int { return i },
		"descending": func(i, n int) int { return n - i },
		"equal":      func(int, int) int { return 7 },
		"organ pipe": func(i, n int) int { return min(i, n-i) },
		"sawtooth":   func(i, _ int) int { return i % 17 },
		"zeros":      func(i, _ int) int { return (i % 3) / 2 },
	}
	for name, pattern := range patterns {
		t.Run(name, func(t *testing.T) {
			for _, n := range []int{1, 2, 3, 11, 12, 13, 14, 31, 32, 33, 64, 65, 1000, 10_001} {
				values := make([]decimal.Decimal, n)
				for i := range values {
					values[i] = tied(t, int64(pattern(i, n)), i%4, i%2 == 0)
				}
				checkMedian(t, values)
			}
		})
	}
}

func FuzzMedian(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 1, 0, 0, 0, 2})
	f.Add([]byte("a median keeps the element that a stable sort puts in the middle"))
	f.Fuzz(func(t *testing.T, data []byte) {
		var values []decimal.Decimal
		for ; len(data) >= 2; data = data[2:] {
			values = append(values, tied(t, int64(int8(data[0])%8), int(data[1]%24), data[1] >= 128))
		}
		checkMedian(t, values)
	})
}

func BenchmarkMedian(b *testing.B) {
	for _, n := range []int{5, 10, 20, 40, 100, 1000, 100_000, 1_000_000} {
		r := rand.New(rand.NewPCG(1, 2))
		random := make([]decimal.Decimal, n)
		mixed := make([]decimal.Decimal, n)
		for i := range random {
			random[i] = mustParse(fmt.Sprintf("%d.%02d", r.IntN(100_000), r.IntN(100)))
			mixed[i] = mustParse(fmt.Sprintf("%d.%0*d", r.IntN(100_000), 1+r.IntN(6), r.IntN(10)))
		}
		sorted := slices.Clone(random)
		slices.SortFunc(sorted, decimal.Decimal.Cmp)
		reversed := slices.Clone(sorted)
		slices.Reverse(reversed)
		nearly := slices.Clone(sorted) // one value appended out of place
		nearly[n-1] = sorted[0]
		for _, in := range []struct {
			name   string
			values []decimal.Decimal
		}{{"random", random}, {"mixed", mixed}, {"sorted", sorted}, {"reversed", reversed}, {"nearly", nearly}} {
			b.Run(fmt.Sprintf("%d/%s", n, in.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := Median(in.values); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
