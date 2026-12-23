package timing_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/timing"
)

func TestThrottlerHoldsUntilTheLastNanosecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runs := 0
		th, err := timing.NewThrottler(func(int) int { runs++; return runs }, time.Second, timing.ThrottleOptions{Leading: true})
		if err != nil {
			t.Fatal(err)
		}
		th.Call(0)
		time.Sleep(time.Second - 1)
		th.Call(0)
		if runs != 1 {
			t.Fatalf("%d runs within the interval, want 1", runs)
		}
		time.Sleep(1)
		th.Call(0)
		if runs != 2 {
			t.Fatalf("%d runs after the interval, want 2", runs)
		}
	})
}
