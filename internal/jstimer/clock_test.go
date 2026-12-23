package jstimer_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

func TestClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now() // a whole second in a bubble
		time.Sleep(10*time.Millisecond + 400*time.Microsecond)
		then := jstimer.Now()
		if got := then.Sub(start); got != 10*time.Millisecond {
			t.Errorf("Now is %v after the start, want 10ms", got)
		}
		time.Sleep(2*time.Millisecond + 700*time.Microsecond)
		if got := jstimer.Since(then); got != 3*time.Millisecond {
			t.Errorf("Since = %v, want 3ms", got)
		}
	})
}
