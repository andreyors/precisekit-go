package timing_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/timing"
)

func TestThrottleWaitsOutAFractionOfTheWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runs := 0
		th, err := timing.NewThrottler(func(int) int { runs++; return runs }, 2*time.Millisecond+1, timing.ThrottleOptions{Leading: true, Trailing: true})
		if err != nil {
			t.Fatal(err)
		}
		th.Call(0)
		time.Sleep(2 * time.Millisecond)
		th.Call(1)
		if runs != 1 {
			t.Errorf("runs = %d with 1ns of the wait left, want 1", runs)
		}
		th.Cancel()
	})
}
