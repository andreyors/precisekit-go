package breaker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/breaker"
	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// This runs on the real clock, where two readings are a whole number of milliseconds apart
// only up to the drift between the wall and the monotonic clock. A goroutine preempted between
// those two reads can be a millisecond out, so a few of the tries may miss.
func TestPauseOverAtItsMillisecond(t *testing.T) {
	options := breaker.Defaults()
	options.FailureThreshold, options.ResetTimeout = 1, time.Millisecond
	early := 0
	for range 2000 {
		b, err := breaker.New(options)
		if err != nil {
			t.Fatal(err)
		}
		_ = b.Do(t.Context(), func(context.Context) error { return errors.New("down") })
		at := b.Snapshot().NextAttemptAt
		for jstimer.Since(at) < 0 {
		}
		if b.Snapshot().State != breaker.HalfOpen {
			early++
		}
	}
	if early > 100 {
		t.Errorf("still open %d of 2000 times in the millisecond that ends the pause", early)
	}
}
