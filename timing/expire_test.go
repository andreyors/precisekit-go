package timing

import (
	"testing"
	"testing/synctest"
	"time"
)

// A timer can fire while its owner is being stopped under the lock; it then finds that the
// generation has moved on. No public call can force that order.
func TestExpiryAfterStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runs := 0
		fn := func(int) int { runs++; return runs }
		d, _ := NewDebouncer(fn, time.Hour, DefaultDebounceOptions())
		th, _ := NewThrottler(fn, time.Hour, ThrottleOptions{Trailing: true})
		for name, tc := range map[string]struct {
			call      func(int) (int, bool)
			supersede func()
			expire    func(int)
			state     func() int
		}{
			// Stopping the timer first stands for it having fired: Call then cannot reuse it.
			"given a debounce timer, when it expires after a new call replaced it, then nothing runs": {d.Call, func() { d.lazy.timer.Stop(); d.Call(2) }, d.expire, func() int { return d.lazy.generation }},
			"given a throttle timer, when it expires after Cancel and a new call, then nothing runs":  {th.Call, func() { th.Cancel(); th.Call(2) }, th.expire, func() int { return th.lazy.generation }},
		} {
			tc.call(1)
			superseded := tc.state() // the generation the pending timer holds
			tc.supersede()
			tc.expire(superseded)
			if runs != 0 {
				t.Errorf("%s: ran %d times", name, runs)
			}
		}
		d.Cancel()
		th.Cancel()
	})
}
