package timing_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/timing"
)

func identity(v int) int { return v }

func serialAndParallel(b *testing.B, name string, op func()) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			op()
		}
	})
	b.Run(name+"/parallel", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				op()
			}
		})
	})
}

func BenchmarkDebouncer(b *testing.B) {
	d, err := timing.NewDebouncer(identity, time.Hour, timing.DefaultDebounceOptions())
	if err != nil {
		b.Fatal(err)
	}
	defer d.Cancel()
	serialAndParallel(b, "Call", func() { d.Call(1) })
}

func BenchmarkThrottler(b *testing.B) {
	inside, err := timing.NewThrottler(identity, time.Hour, timing.DefaultThrottleOptions())
	if err != nil {
		b.Fatal(err)
	}
	defer inside.Cancel()
	serialAndParallel(b, "waiting", func() { inside.Call(1) })
	through, err := timing.NewThrottler(identity, 0, timing.DefaultThrottleOptions())
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "through", func() { through.Call(1) })
}

func BenchmarkTimeout(b *testing.B) {
	ctx := context.Background()
	fn := func(context.Context) (int, error) { return 1, nil }
	serialAndParallel(b, "fast", func() { _, _ = timing.Timeout(ctx, time.Hour, fn) })
}

func BenchmarkDebouncerFlush(b *testing.B) {
	d, err := timing.NewDebouncer(identity, time.Hour, timing.DefaultDebounceOptions())
	if err != nil {
		b.Fatal(err)
	}
	defer d.Cancel()
	b.Run("idle", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			d.Flush()
		}
	})
	b.Run("pending", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			d.Call(1)
			d.Flush()
		}
	})
}

// BenchmarkWait measures the shortest wait, one millisecond, and a context that is already
// cancelled.
func BenchmarkWait(b *testing.B) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, c := range []struct {
		name string
		ctx  context.Context
	}{{"shortest", context.Background()}, {"cancelled", cancelled}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = timing.Wait(c.ctx, 0)
			}
		})
	}
}
