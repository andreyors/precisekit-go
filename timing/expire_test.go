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
			call   func(int) (int, bool)
			expire func(int)
			state  func() int
		}{
			"given a debounce timer, when it expires after being replaced, then nothing runs": {d.Call, d.expire, func() int { return d.lazy.generation }},
			"given a throttle timer, when it expires after being stopped, then nothing runs":  {th.Call, th.expire, func() int { return th.lazy.generation }},
		} {
			tc.call(1)
			tc.expire(tc.state() - 1)
			if runs != 0 {
				t.Errorf("%s: ran %d times", name, runs)
			}
		}
		d.Cancel()
		th.Cancel()
	})
}
