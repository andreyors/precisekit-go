package breaker_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/breaker"
	"github.com/andreyors/precisekit-go/errs"
)

func TestFractionalResetTimeoutIsWaitedOut(t *testing.T) {
	for name, c := range map[string]struct{ reset, refused, admitted time.Duration }{
		"under a millisecond":       {400 * time.Microsecond, 0, time.Millisecond},
		"just over ten and a third": {10400 * time.Microsecond, 10 * time.Millisecond, 11 * time.Millisecond},
	} {
		t.Run("given a pause of "+name+", when it is not over, then a call is refused", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				options := breaker.Defaults()
				options.FailureThreshold, options.ResetTimeout = 1, c.reset
				b, err := breaker.New(options)
				if err != nil {
					t.Fatal(err)
				}
				_ = b.Do(t.Context(), func(context.Context) error { return errors.New("down") })
				time.Sleep(c.refused)
				pass := func(context.Context) error { return nil }
				if err := b.Do(t.Context(), pass); !errors.Is(err, errs.ErrCircuitOpen) {
					t.Errorf("after %v: %v, want ErrCircuitOpen", c.refused, err)
				}
				time.Sleep(c.admitted - c.refused)
				if err := b.Do(t.Context(), pass); err != nil {
					t.Errorf("after %v: %v, want it to run", c.admitted, err)
				}
			})
		})
	}
}
