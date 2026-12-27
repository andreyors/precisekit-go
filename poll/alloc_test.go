package poll_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/poll"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	until := func(timeout time.Duration, attempts int) func() {
		options := poll.Defaults()
		options.Interval, options.Timeout = 0, timeout
		fn := func(_ context.Context, attempt int) (int, bool, error) { return attempt, attempt == attempts-1, nil }
		return func() { _, _ = poll.Until(ctx, options, fn) }
	}
	alloctest.Check(t,
		alloctest.Case{Name: "first", Run: until(poll.Forever, 1)},
		alloctest.Case{Name: "100attempts", Run: until(poll.Forever, 100)},
		alloctest.Case{Name: "timeout/first", Allocs: 8, Bytes: 552, Run: until(time.Hour, 1)},
		alloctest.Case{Name: "timeout/100attempts", Allocs: 800, Bytes: 55200, Run: until(time.Hour, 100)},
	)
}
