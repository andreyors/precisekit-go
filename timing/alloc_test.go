package timing_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/timing"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	debouncer, err := timing.NewDebouncer(identity, time.Hour, timing.DefaultDebounceOptions())
	if err != nil {
		t.Fatal(err)
	}
	defer debouncer.Cancel()
	idle, err := timing.NewDebouncer(identity, time.Hour, timing.DefaultDebounceOptions())
	if err != nil {
		t.Fatal(err)
	}
	waiting, err := timing.NewThrottler(identity, time.Hour, timing.DefaultThrottleOptions())
	if err != nil {
		t.Fatal(err)
	}
	defer waiting.Cancel()
	through, err := timing.NewThrottler(identity, 0, timing.DefaultThrottleOptions())
	if err != nil {
		t.Fatal(err)
	}
	fn := func(context.Context) (int, error) { return 1, nil }
	alloctest.Check(t,
		alloctest.Case{Name: "Debouncer/Call", Run: func() { debouncer.Call(1) }},
		alloctest.Case{Name: "Debouncer/Flush/idle", Run: func() { idle.Flush() }},
		alloctest.Case{Name: "Debouncer/Flush/pending", Allocs: 2, Bytes: 144, Run: func() { debouncer.Call(1); debouncer.Flush() }},
		alloctest.Case{Name: "Throttler/waiting", Run: func() { waiting.Call(1) }},
		alloctest.Case{Name: "Throttler/through", Run: func() { through.Call(1) }},
		alloctest.Case{Name: "Timeout/fast", Allocs: 8, Bytes: 528, Run: func() { _, _ = timing.Timeout(ctx, time.Hour, fn) }},
		alloctest.Case{Name: "Wait/shortest", Allocs: 3, Bytes: 248, Run: func() { _ = timing.Wait(ctx, 0) }},
		alloctest.Case{Name: "Wait/cancelled", Run: func() { _ = timing.Wait(cancelled, 0) }},
	)
}
