package stream_test

import (
	"context"
	"fmt"
	"slices"

	"github.com/andreyors/precisekit-go/stream"
)

func ExampleMap() {
	source := stream.Values(slices.Values([]int{1, 2, 3}))
	squares, err := stream.Map(context.Background(), source, 2, func(_ context.Context, n, _ int) (int, error) {
		return n * n, nil
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for square, err := range squares {
		fmt.Println(square, err)
	}
	// Output:
	// 1 <nil>
	// 4 <nil>
	// 9 <nil>
}
