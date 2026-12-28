package collection_test

import (
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/collection"
)

var (
	ints = func() []int {
		s := make([]int, 1000)
		for i := range s {
			s[i] = i % 300
		}
		return s
	}()
	strs = func() []string {
		s := make([]string, 1000)
		for i := range s {
			s[i] = strconv.Itoa(i % 300)
		}
		return s
	}()
	floats = func() []float64 {
		s := make([]float64, 1000)
		for i := range s {
			s[i] = float64(i % 300)
		}
		return s
	}()
	int32s = func() []int32 {
		s := make([]int32, 1000)
		for i := range s {
			s[i] = int32(i % 300)
		}
		return s
	}()
	anys = func() []any {
		s := make([]any, 1000)
		for i := range s {
			s[i] = i % 300
		}
		return s
	}()
	nested = func() []any {
		s := make([]any, 100)
		for i := range s {
			s[i] = []any{i, []any{i, i}}
		}
		return s
	}()
)

func bench(b *testing.B, f func()) {
	b.ReportAllocs()
	for b.Loop() {
		f()
	}
}

func BenchmarkUnique(b *testing.B) {
	b.Run("int", func(b *testing.B) { bench(b, func() { collection.Unique(ints) }) })
	b.Run("string", func(b *testing.B) { bench(b, func() { collection.Unique(strs) }) })
	b.Run("float64", func(b *testing.B) { bench(b, func() { collection.Unique(floats) }) })
	b.Run("int32", func(b *testing.B) { bench(b, func() { collection.Unique(int32s) }) })
	b.Run("any", func(b *testing.B) { bench(b, func() { collection.Unique(anys) }) })
}
func BenchmarkDifference(b *testing.B) { bench(b, func() { collection.Difference(strs, strs[:100]) }) }
func BenchmarkIntersection(b *testing.B) {
	bench(b, func() { collection.Intersection(floats, floats[:100]) })
}
func BenchmarkGroupBy(b *testing.B) {
	bench(b, func() { collection.GroupBy(ints, func(v int) int { return v % 16 }) })
}
func BenchmarkCountBy(b *testing.B) {
	bench(b, func() { collection.CountBy(floats, func(v float64) float64 { return v }) })
}
func BenchmarkFlattenDeep(b *testing.B) { bench(b, func() { _, _ = collection.FlattenDeep(nested) }) }
func BenchmarkRange(b *testing.B) {
	b.Run("int", func(b *testing.B) { bench(b, func() { _, _ = collection.Range(0, 1000) }) })
	b.Run("decimal", func(b *testing.B) { bench(b, func() { _, _ = collection.Range(0, 100, 0.1) }) })
	// A step of 1/3 has no short decimal, so the items do not fit the scaled integers.
	for _, items := range []int{3, 300, 30_000} {
		b.Run("third/"+strconv.Itoa(items), func(b *testing.B) {
			bench(b, func() { _, _ = collection.Range(0, float64(items)/3, 1.0/3) })
		})
	}
}
func BenchmarkUniqueBy(b *testing.B) {
	bench(b, func() { collection.UniqueBy(ints, func(v int) int { return v % 16 }) })
}
func BenchmarkUnion(b *testing.B) {
	bench(b, func() { collection.Union(strs[:500], strs[250:]) })
}
func BenchmarkPartition(b *testing.B) {
	bench(b, func() { collection.Partition(ints, func(v int) bool { return v%2 == 0 }) })
}
func BenchmarkFindIndexes(b *testing.B) {
	bench(b, func() { collection.FindIndexes(ints, func(v int) bool { return v%16 == 0 }) })
}
func BenchmarkKeyBy(b *testing.B) {
	bench(b, func() { collection.KeyBy(ints, func(v int) int { return v % 16 }) })
}
func BenchmarkZip(b *testing.B) { bench(b, func() { collection.Zip(ints, strs) }) }
