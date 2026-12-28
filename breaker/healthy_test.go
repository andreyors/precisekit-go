package breaker_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/breaker"
	"github.com/andreyors/precisekit-go/errs"
)

// None of these breakers has OnStateChange unless it says so: a change waiting to be
// delivered would hide one that a successful call failed to see.
func unheard(t *testing.T, threshold int) *breaker.Breaker {
	t.Helper()
	b, err := breaker.New(breaker.Options{
		FailureThreshold: threshold, ResetTimeout: time.Hour, SuccessThreshold: 1, HalfOpenMaxCalls: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	// A healthy call first, so that whatever it leaves behind is in place.
	if err := b.Do(t.Context(), succeed); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHealthyCircuitSeesEveryChange(t *testing.T) {
	t.Run("given a healthy circuit, when tripped, then the next call is refused", func(t *testing.T) {
		b := unheard(t, 5)
		b.Trip()
		if err := b.Do(t.Context(), succeed); !errors.Is(err, errs.ErrCircuitOpen) {
			t.Errorf("Do = %v, want a refusal", err)
		}
	})
	t.Run("given a healthy circuit, when a failure reaches the threshold, then the next call is refused", func(t *testing.T) {
		b := unheard(t, 1)
		_ = b.Do(t.Context(), fail)
		if err := b.Do(t.Context(), succeed); !errors.Is(err, errs.ErrCircuitOpen) {
			t.Errorf("Do = %v, want a refusal", err)
		}
	})
	t.Run("given a counted failure, when a call succeeds, then the count starts over", func(t *testing.T) {
		b := unheard(t, 2)
		_ = b.Do(t.Context(), fail)
		_ = b.Do(t.Context(), succeed)
		if got := b.FailureCount(); got != 0 {
			t.Errorf("FailureCount = %d, want 0", got)
		}
	})
	t.Run("given a call begun on a healthy circuit, when another fails before it succeeds, then the count starts over", func(t *testing.T) {
		b := unheard(t, 2)
		_ = b.Do(t.Context(), func(ctx context.Context) error {
			_ = b.Do(ctx, fail)
			return nil
		})
		if got := b.FailureCount(); got != 0 {
			t.Errorf("FailureCount = %d, want 0", got)
		}
	})
	t.Run("given a healthy circuit, when reset, then the failures of later calls are counted", func(t *testing.T) {
		b := unheard(t, 5)
		b.Reset()
		_ = b.Do(t.Context(), fail)
		if got := b.FailureCount(); got != 1 {
			t.Errorf("FailureCount = %d, want 1", got)
		}
	})
	t.Run("given a call begun on a healthy circuit, when reset before it fails, then it is ignored", func(t *testing.T) {
		b := unheard(t, 5)
		_ = b.Do(t.Context(), func(context.Context) error {
			b.Reset()
			return errBoom
		})
		if got := b.FailureCount(); got != 0 {
			t.Errorf("FailureCount = %d, want 0", got)
		}
	})
}

func TestSuccessDeliversPendingChanges(t *testing.T) {
	var br *breaker.Breaker
	var heard []breaker.State
	options := breaker.Defaults()
	options.OnStateChange = func(c breaker.Change) {
		heard = append(heard, c.To)
		if len(heard) == 1 {
			br.Reset() // closed and clean, with this change still to deliver
			panic("listener")
		}
	}
	br, err := breaker.New(options)
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() { _ = recover() }()
		br.Trip()
	}()
	err = br.Do(t.Context(), func(context.Context) error {
		if want := []breaker.State{breaker.Open, breaker.Closed}; !slices.Equal(heard, want) {
			t.Errorf("heard %v before the call ran, want %v", heard, want)
		}
		return nil
	})
	if err != nil {
		t.Errorf("Do = %v", err)
	}
}

// Successful calls run all the while: whatever they read without waiting must still show
// each change as soon as the call that made it has returned.
func TestChangesSeenUnderConcurrentSuccesses(t *testing.T) {
	b := unheard(t, 1)
	ctx := t.Context()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					_ = b.Do(ctx, succeed)
				}
			}
		})
	}
	defer wg.Wait()
	defer close(stop)
	for i := range 500 {
		b.Trip()
		if err := b.Do(ctx, succeed); !errors.Is(err, errs.ErrCircuitOpen) {
			t.Fatalf("round %d: Do after Trip = %v, want a refusal", i, err)
		}
		b.Reset()
		if err := b.Do(ctx, fail); !errors.Is(err, errBoom) {
			t.Fatalf("round %d: Do after Reset = %v, want the call to run", i, err)
		}
		if got := b.State(); got != breaker.Open {
			t.Fatalf("round %d: State after a failure = %s, want open", i, got)
		}
		b.Reset()
	}
}
