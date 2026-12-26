package poll_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/poll"
)

func BenchmarkUntil(b *testing.B) {
	ctx := context.Background()
	for _, c := range []struct {
		name     string
		timeout  time.Duration
		attempts int
	}{{"first", poll.Forever, 1}, {"100attempts", poll.Forever, 100}, {"timeout/first", time.Hour, 1}, {"timeout/100attempts", time.Hour, 100}} {
		options := poll.Defaults()
		options.Interval, options.Timeout = 0, c.timeout
		fn := func(_ context.Context, attempt int) (int, bool, error) { return attempt, attempt == c.attempts-1, nil }
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = poll.Until(ctx, options, fn)
			}
		})
	}
}
