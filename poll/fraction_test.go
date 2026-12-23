package poll_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/poll"
)

// A pause that reaches the deadline ends the polling, although the timer for it drops the
// fraction of a millisecond.
func TestPauseReachingAFractionalDeadline(t *testing.T) {
	for name, c := range map[string]struct{ timeout, pause, took time.Duration }{
		"a pause equal to what is left": {5500 * time.Microsecond, 5500 * time.Microsecond, 5 * time.Millisecond},
		"one nanosecond left":           {1, time.Millisecond, time.Millisecond},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				options := poll.Defaults()
				options.Timeout, options.Interval = c.timeout, c.pause
				calls, start := 0, time.Now()
				_, err := poll.Until(t.Context(), options, func(context.Context, int) (int, bool, error) {
					calls++
					return 0, false, nil
				})
				if !errors.Is(err, errs.ErrTimeout) || calls != 1 || time.Since(start) != c.took {
					t.Errorf("err = %v, calls = %d after %v; want a timeout, 1 call after %v", err, calls, time.Since(start), c.took)
				}
			})
		})
	}
}
