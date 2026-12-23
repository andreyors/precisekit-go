package breaker_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/breaker"
)

// The defaults are those of the original: 5 failures, 30 s, one probe, one success.
func TestDefaultsBehaviour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, err := breaker.New(breaker.Defaults())
		if err != nil {
			t.Fatal(err)
		}
		fail := func(context.Context) error { return errors.New("down") }
		for range 4 {
			b.Do(t.Context(), fail)
		}
		if got := b.State(); got != breaker.Closed {
			t.Fatalf("after 4 failures: %v", got)
		}
		b.Do(t.Context(), fail)
		time.Sleep(30*time.Second - 1)
		if got := b.State(); got != breaker.Open {
			t.Fatalf("just before 30 s: %v", got)
		}
		time.Sleep(1)
		err = b.Do(t.Context(), func(ctx context.Context) error {
			if b.Do(ctx, func(context.Context) error { return nil }) == nil {
				t.Error("a second probe ran")
			}
			return nil
		})
		if err != nil || b.State() != breaker.Closed {
			t.Fatalf("after one successful probe: %v, %v", b.State(), err)
		}

		options := breaker.Defaults()
		options.ResetTimeout = 1
		if _, err := breaker.New(options); err != nil {
			t.Fatalf("a 1 ns ResetTimeout: %v", err)
		}
	})
}
