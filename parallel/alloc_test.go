package parallel_test

import (
	"context"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/parallel"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	double := func(_ context.Context, item, _ int) (int, error) { return item * 2, nil }
	sum := func(_ context.Context, batch []int) (int, error) { return len(batch), nil }
	few, many := make([]int, 8), make([]int, 1000)
	alloctest.Check(t,
		alloctest.Case{Name: "Map/8x4", Allocs: 20, Bytes: 728, Run: func() { _, _ = parallel.Map(ctx, few, 4, double) }},
		alloctest.Case{Name: "Map/1000x8", Allocs: 28, Bytes: 9080, Run: func() { _, _ = parallel.Map(ctx, many, 8, double) }},
		alloctest.Case{Name: "MapSettled/8x4", Allocs: 21, Bytes: 904, Run: func() { _, _ = parallel.MapSettled(ctx, few, 4, double) }},
		alloctest.Case{Name: "MapSettled/1000x8", Allocs: 29, Bytes: 25512, Run: func() { _, _ = parallel.MapSettled(ctx, many, 8, double) }},
		alloctest.Case{Name: "Batch/8x4", Allocs: 16, Bytes: 568, Run: func() { _, _ = parallel.Batch(ctx, few, 4, 4, sum) }},
		alloctest.Case{Name: "Batch/1000x8", Allocs: 28, Bytes: 2936, Run: func() { _, _ = parallel.Batch(ctx, many, 4, 8, sum) }},
	)
}
