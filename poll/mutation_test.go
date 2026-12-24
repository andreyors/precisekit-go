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

// Timers wait at least 1 ms, as in the original, which these limits are built on.
func TestUntilAtTheDeadline(t *testing.T) {
	const ms = time.Millisecond
	sleeps := func(d time.Duration) func(int) time.Duration {
		return func(int) time.Duration { time.Sleep(d); return 0 }
	}
	for _, c := range []struct {
		name     string
		timeout  time.Duration
		interval time.Duration
		next     func(int) time.Duration
		first    time.Duration // how long the first attempt takes
		done     int           // the attempt that reports done, from 1
		attempts int
		elapsed  time.Duration
		err      error
	}{
		{name: "a 1 ns timeout", timeout: 1, done: 1, attempts: 1},
		{name: "the pause ends on the deadline", timeout: ms, interval: 1, done: 9, attempts: 1, elapsed: ms, err: errs.ErrTimeout},
		{name: "the pause ends 1 ns early", timeout: ms + 1, interval: 1, done: 2, attempts: 2, elapsed: ms},
		{name: "a 1 ns interval waits", timeout: time.Second, interval: 1, done: 2, attempts: 2, elapsed: ms},
		{name: "1 ns left and no pause", timeout: 10 * ms, first: 10*ms - 1, done: 2, attempts: 2, elapsed: 10*ms - 1},
		{name: "the deadline passes in NextInterval", timeout: 10 * ms, next: sleeps(10 * ms), done: 9, attempts: 1, elapsed: 10 * ms, err: errs.ErrTimeout},
		{name: "1 ns left for a longer pause", timeout: 10 * ms, next: func(int) time.Duration { time.Sleep(10*ms - 1); return 1 }, done: 9, attempts: 1, elapsed: 11*ms - 1, err: errs.ErrTimeout},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				options := poll.Defaults()
				options.Timeout, options.Interval, options.NextInterval = c.timeout, c.interval, c.next
				attempts, begun := 0, time.Now()
				_, err := poll.Until(t.Context(), options, func(context.Context, int) (int, bool, error) {
					attempts++
					if attempts == 1 {
						time.Sleep(c.first)
					}
					return 0, attempts >= c.done, nil
				})
				if elapsed := time.Since(begun); !errors.Is(err, c.err) || attempts != c.attempts || elapsed != c.elapsed {
					t.Errorf("%d attempts in %v, %v; want %d in %v, %v", attempts, elapsed, err, c.attempts, c.elapsed, c.err)
				}
			})
		})
	}
}

// With no pause, any time left before the deadline is enough for another attempt.
func TestUntilWithOneNanosecondLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		options := poll.Defaults()
		options.Timeout, options.Interval, options.MaxAttempts = 1, 0, 5
		got, err := poll.Until(t.Context(), options, func(_ context.Context, attempt int) (int, bool, error) {
			return attempt, attempt == 2, nil
		})
		if got != 2 || err != nil {
			t.Errorf("Until = %d, %v; want 2, nil", got, err)
		}
	})
}
