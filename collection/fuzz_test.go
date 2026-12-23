package collection

import (
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func FuzzSets(f *testing.F) {
	f.Add([]byte("abca"), []byte("cd"))
	f.Add([]byte{}, []byte{1})
	reached := fuzztest.RequireKinds(f, "shared", "disjoint")
	f.Fuzz(func(t *testing.T, a, b []byte) {
		unique, shared, only := Unique(a), Intersection(a, b), Difference(a, b)
		if !slices.Equal(Unique(unique), unique) {
			t.Fatal("Unique twice differs")
		}
		for _, v := range a {
			if !slices.Contains(unique, v) || slices.Contains(shared, v) != slices.Contains(b, v) || slices.Contains(only, v) == slices.Contains(b, v) {
				t.Fatalf("%q in %q and %q", v, a, b)
			}
		}
		if !slices.Equal(Union(a, b), Unique(append(slices.Clone(a), b...))) {
			t.Fatal("Union differs from Unique of both")
		}
		pass, fail := Partition(a, func(v byte, _ int) bool { return slices.Contains(b, v) })
		if len(pass)+len(fail) != len(a) {
			t.Fatal("Partition lost items")
		}
		if len(shared) > 0 {
			reached("shared")
		} else {
			reached("disjoint")
		}
	})
}

func FuzzRange(f *testing.F) {
	f.Add(0, 10, 3, 1)
	f.Add(0, 3, 1, 10)
	f.Add(5, -5, -2, 4)
	f.Add(1, 1, 1, 1)
	reached := fuzztest.RequireKinds(f, "empty", "up", "down", "fraction")
	f.Fuzz(func(t *testing.T, start, end, step, scale int) {
		start, end, step = start%1000, end%1000, step%1000
		scale = []int{1, 10, 100}[max(scale, -(scale+1))%3]
		if step == 0 {
			return
		}
		got, err := Range(float64(start)/float64(scale), float64(end)/float64(scale), float64(step)/float64(scale))
		if err != nil {
			t.Fatal(err)
		}
		// The same range in whole units is exact.
		var want []float64
		for v := start; step > 0 && v < end || step < 0 && v > end; v += step {
			want = append(want, float64(v)/float64(scale))
		}
		if !slices.Equal(got, want) {
			t.Fatalf("Range(%d, %d, %d)/%d = %v, want %v", start, end, step, scale, got, want)
		}
		switch {
		case len(got) == 0:
			reached("empty")
		case scale > 1:
			reached("fraction")
		}
		if step > 0 && len(got) > 0 {
			reached("up")
		} else if len(got) > 0 {
			reached("down")
		}
	})
}
