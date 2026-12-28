package collection_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/collection"
	"github.com/andreyors/precisekit-go/internal/alloctest"
)

func TestAllocsCollection(t *testing.T) {
	alloctest.Check(t,
		alloctest.Case{Name: "Unique/int", Allocs: 12, Bytes: 45072, Run: func() { collection.Unique(ints) }},
		alloctest.Case{Name: "Unique/string", Allocs: 12, Bytes: 63888, Run: func() { collection.Unique(strs) }},
		alloctest.Case{Name: "Unique/float64", Allocs: 12, Bytes: 45072, Run: func() { collection.Unique(floats) }},
		alloctest.Case{Name: "Unique/int32", Allocs: 11, Bytes: 23056, Run: func() { collection.Unique(int32s) }},
		alloctest.Case{Name: "Unique/any", Allocs: 12, Bytes: 63888, Run: func() { collection.Unique(anys) }},
		alloctest.Case{Name: "UniqueBy", Allocs: 7, Bytes: 37136, Run: func() { collection.UniqueBy(ints, func(v int) int { return v % 16 }) }},
		alloctest.Case{Name: "Union", Allocs: 20, Bytes: 36136, Run: func() { collection.Union(strs[:500], strs[250:]) }},
		alloctest.Case{Name: "Difference", Allocs: 14, Bytes: 38712, Run: func() { collection.Difference(strs, strs[:100]) }},
		alloctest.Case{Name: "Intersection", Allocs: 15, Bytes: 41352, Run: func() { collection.Intersection(floats, floats[:100]) }},
		alloctest.Case{Name: "Partition", Allocs: 14, Bytes: 16256, Run: func() { collection.Partition(ints, func(v int) bool { return v%2 == 0 }) }},
		alloctest.Case{Name: "FindIndexes", Allocs: 4, Bytes: 960, Run: func() { collection.FindIndexes(ints, func(v int) bool { return v%16 == 0 }) }},
		alloctest.Case{Name: "GroupBy", Allocs: 119, Bytes: 18392, Run: func() { collection.GroupBy(ints, func(v int) int { return v % 16 }) }},
		alloctest.Case{Name: "CountBy", Allocs: 15, Bytes: 19048, Run: func() { collection.CountBy(floats, func(v float64) float64 { return v }) }},
		alloctest.Case{Name: "KeyBy", Allocs: 7, Bytes: 1128, Run: func() { collection.KeyBy(ints, func(v int) int { return v % 16 }) }},
		alloctest.Case{Name: "Zip", Allocs: 1, Bytes: 24576, Run: func() { collection.Zip(ints, strs) }},
		alloctest.Case{Name: "FlattenDeep", Allocs: 9, Bytes: 9328, Run: func() { _, _ = collection.FlattenDeep(nested) }},
		alloctest.Case{Name: "Range/int", Allocs: 1, Bytes: 8192, Run: func() { _, _ = collection.Range(0, 1000) }},
		alloctest.Case{Name: "Range/decimal", Allocs: 1, Bytes: 8192, Run: func() { _, _ = collection.Range(0, 100, 0.1) }},
		alloctest.Case{Name: "Range/third", Allocs: 43, Bytes: 3776, Run: func() { _, _ = collection.Range(0, 100, 1.0/3) }},
	)
}
