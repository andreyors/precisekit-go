package stream_test

import (
	"context"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/stream"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	double := func(_ context.Context, item, _ int) (int, error) { return item * 2, nil }
	drained := func(seq func(func(int, error) bool), err error) func() {
		if err != nil {
			t.Fatal(err)
		}
		return func() {
			for range seq {
			}
		}
	}
	batched := func(items, size int) func() {
		seq, err := stream.Batch(ctx, stream.Values(slices.Values(make([]int, items))), size)
		if err != nil {
			t.Fatal(err)
		}
		return func() {
			for range seq {
			}
		}
	}
	few := stream.Values(slices.Values(make([]int, 8)))
	many := stream.Values(slices.Values(make([]int, 1000)))
	alloctest.Check(t,
		alloctest.Case{Name: "Map/8x4", Allocs: 23, Bytes: 1760, Run: drained(stream.Map(ctx, few, 4, double))},
		alloctest.Case{Name: "Map/1000x8", Allocs: 1015, Bytes: 96992, Run: drained(stream.Map(ctx, many, 8, double))},
		alloctest.Case{Name: "MapUnordered/8x4", Allocs: 23, Bytes: 1760, Run: drained(stream.MapUnordered(ctx, few, 4, double))},
		alloctest.Case{Name: "MapUnordered/1000x8", Allocs: 1015, Bytes: 96992, Run: drained(stream.MapUnordered(ctx, many, 8, double))},
		alloctest.Case{Name: "Batch/8x4", Allocs: 20, Bytes: 992, Run: batched(8, 4)},
		alloctest.Case{Name: "Batch/1000x8", Allocs: 514, Bytes: 15880, Run: batched(1000, 8)},
	)
}
