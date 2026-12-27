package breaker_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/breaker"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/tracetest"
)

const recording = "testdata/parity/async.jsonl"

var errBoom = errors.New("boom")

func fail(context.Context) error    { return errBoom }
func succeed(context.Context) error { return nil }

// tripped runs test on a breaker that opens after 2 failures for a minute and needs 2 good
// probes, one at a time, to close.
func tripped(t *testing.T, test func(t *testing.T, b *breaker.Breaker, changes *[]breaker.State)) {
	synctest.Test(t, func(t *testing.T) {
		var changes []breaker.State
		b, err := breaker.New(breaker.Options{
			FailureThreshold: 2, ResetTimeout: time.Minute, SuccessThreshold: 2, HalfOpenMaxCalls: 1,
			OnStateChange: func(c breaker.Change) { changes = append(changes, c.To) },
		})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := b.Do(t.Context(), fail); !errors.Is(err, errBoom) {
				t.Fatalf("Do = %v, want the error of the call", err)
			}
		}
		test(t, b, &changes)
	})
}

func TestBreaker(t *testing.T) {
	t.Run("given two failures, when called again, then the call is refused until the pause ends", func(t *testing.T) {
		tripped(t, func(t *testing.T, b *breaker.Breaker, changes *[]breaker.State) {
			want := breaker.Snapshot{State: breaker.Open, FailureCount: 2, NextAttemptAt: time.Now().Add(time.Minute)}
			if got := b.Snapshot(); got != want {
				t.Errorf("Snapshot = %+v, want %+v", got, want)
			}
			time.Sleep(time.Minute - 1)
			err := b.Do(t.Context(), func(context.Context) error { t.Error("call ran"); return nil })
			if !errors.Is(err, errs.ErrCircuitOpen) {
				t.Errorf("Do = %v", err)
			}
			time.Sleep(1)
			if b.State() != breaker.HalfOpen {
				t.Errorf("State = %s, want half-open", b.State())
			}
		})
	})
	t.Run("given a half-open circuit, when enough probes succeed, then it closes", func(t *testing.T) {
		tripped(t, func(t *testing.T, b *breaker.Breaker, changes *[]breaker.State) {
			time.Sleep(time.Minute)
			b.Do(t.Context(), succeed)
			if got := b.Snapshot(); got.State != breaker.HalfOpen || got.SuccessCount != 1 {
				t.Errorf("after one probe: %+v", got)
			}
			b.Do(t.Context(), succeed)
			if got := b.Snapshot(); got != (breaker.Snapshot{State: breaker.Closed}) {
				t.Errorf("after two probes: %+v", got)
			}
			want := []breaker.State{breaker.Open, breaker.HalfOpen, breaker.Closed}
			if len(*changes) != 3 || (*changes)[0] != want[0] || (*changes)[1] != want[1] || (*changes)[2] != want[2] {
				t.Errorf("changes = %v, want %v", *changes, want)
			}
		})
	})
	t.Run("given a half-open circuit, when a probe fails, then it opens again", func(t *testing.T) {
		tripped(t, func(t *testing.T, b *breaker.Breaker, _ *[]breaker.State) {
			time.Sleep(time.Minute)
			b.Do(t.Context(), fail)
			if b.State() != breaker.Open || b.FailureCount() != 3 {
				t.Errorf("State = %s, FailureCount = %d, want open, 3", b.State(), b.FailureCount())
			}
		})
	})
	t.Run("given a probe in flight, when called again, then the call is refused", func(t *testing.T) {
		tripped(t, func(t *testing.T, b *breaker.Breaker, _ *[]breaker.State) {
			time.Sleep(time.Minute)
			go b.Do(t.Context(), func(context.Context) error { time.Sleep(time.Second); return nil })
			synctest.Wait()
			if err := b.Do(t.Context(), succeed); !errors.Is(err, errs.ErrCircuitOpen) {
				t.Errorf("Do = %v", err)
			}
			time.Sleep(time.Second)
			synctest.Wait()
			if err := b.Do(t.Context(), succeed); err != nil {
				t.Errorf("Do after the probe = %v", err)
			}
		})
	})
	t.Run("given a probe that is cancelled, when it ends, then the next probe may run", func(t *testing.T) {
		tripped(t, func(t *testing.T, b *breaker.Breaker, _ *[]breaker.State) {
			time.Sleep(time.Minute)
			b.Do(t.Context(), func(context.Context) error { return context.Canceled })
			if b.State() != breaker.HalfOpen || b.FailureCount() != 2 {
				t.Errorf("State = %s, FailureCount = %d, want half-open, 2", b.State(), b.FailureCount())
			}
			if err := b.Do(t.Context(), succeed); err != nil {
				t.Errorf("Do = %v", err)
			}
		})
	})
	t.Run("given a probe that panics, when it unwinds, then the next probe may run", func(t *testing.T) {
		tripped(t, func(t *testing.T, b *breaker.Breaker, _ *[]breaker.State) {
			time.Sleep(time.Minute)
			func() {
				defer func() {
					if recover() == nil {
						t.Error("the panic did not reach the caller")
					}
				}()
				b.Do(t.Context(), func(context.Context) error { panic("boom") })
			}()
			if err := b.Do(t.Context(), succeed); err != nil {
				t.Errorf("Do = %v", err)
			}
		})
	})
	t.Run("given a call begun before a trip, when it fails late, then it is ignored", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			b, _ := breaker.New(breaker.Defaults())
			go b.Do(t.Context(), func(context.Context) error { time.Sleep(time.Second); return errBoom })
			synctest.Wait()
			b.Trip()
			time.Sleep(time.Second)
			synctest.Wait()
			if got := b.Snapshot(); got.State != breaker.Open || got.FailureCount != 0 {
				t.Errorf("Snapshot = %+v", got)
			}
			b.Reset()
			if got := b.Snapshot(); got != (breaker.Snapshot{State: breaker.Closed}) {
				t.Errorf("after Reset: %+v", got)
			}
		})
	})
	t.Run("given a success between failures, when counted, then the count starts over", func(t *testing.T) {
		b, _ := breaker.New(breaker.Defaults())
		b.Do(t.Context(), fail)
		if b.FailureCount() != 1 {
			t.Errorf("FailureCount = %d, want 1", b.FailureCount())
		}
		b.Do(t.Context(), succeed)
		if b.FailureCount() != 0 {
			t.Errorf("FailureCount = %d, want 0", b.FailureCount())
		}
	})
	t.Run("given a cancelled context, when called, then nothing runs or is recorded", func(t *testing.T) {
		b, _ := breaker.New(breaker.Defaults())
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		err := b.Do(ctx, func(context.Context) error { t.Error("call ran"); return nil })
		if !errors.Is(err, context.Canceled) || b.FailureCount() != 0 {
			t.Errorf("Do = %v", err)
		}
	})
	t.Run("given bad settings, when made, then each is refused", func(t *testing.T) {
		for _, change := range []func(*breaker.Options){
			func(o *breaker.Options) { o.FailureThreshold = 0 },
			func(o *breaker.Options) { o.ResetTimeout = 0 },
			func(o *breaker.Options) { o.SuccessThreshold = 0 },
			func(o *breaker.Options) { o.HalfOpenMaxCalls = 0 },
		} {
			options := breaker.Defaults()
			change(&options)
			if _, err := breaker.New(options); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("New(%+v) = %v", options, err)
			}
		}
	})
}

type spec struct {
	Failures, Reset, Successes, Probes int
	Ops                                []struct {
		Us, Run     int
		Op, Outcome string
	}
}

func TestBreakerParity(t *testing.T) {
	tracetest.Run(t, recording, "breaker", 400, func(tr *tracetest.Trace, s spec) {
		b, err := breaker.New(breaker.Options{
			FailureThreshold: s.Failures, ResetTimeout: time.Duration(s.Reset) * time.Millisecond,
			SuccessThreshold: s.Successes, HalfOpenMaxCalls: s.Probes,
			OnStateChange: func(c breaker.Change) { tr.Log("change %s %s", c.From, c.To) },
		})
		if err != nil {
			tr.Log("%v", err)
			return
		}
		look := func() string {
			s := b.Snapshot()
			return fmt.Sprintf("%s %d %d %d", s.State, s.FailureCount, s.SuccessCount, tr.Since(s.NextAttemptAt))
		}
		for i, o := range s.Ops {
			tr.At(o.Us, func() {
				switch o.Op {
				case "trip":
					b.Trip()
				case "reset":
					b.Reset()
				case "call":
					err := b.Do(context.Background(), func(context.Context) error {
						tr.Log("start %d", i)
						time.Sleep(time.Duration(o.Run) * time.Microsecond)
						switch o.Outcome {
						case "abort":
							return context.Canceled
						case "fail":
							return tracetest.ErrFailed
						}
						return nil
					})
					if err != nil {
						tr.Log("error %d %s", i, tracetest.Code(err))
						return
					}
					tr.Log("done %d %s", i, look())
					return
				}
				tr.Log("look %d %s", i, look())
			})
		}
	})
}

func TestInvalidParity(t *testing.T) {
	tracetest.Invalid(t, recording, 17, func(kind string, a, _ json.RawMessage) (error, bool) {
		options := breaker.Defaults()
		n, whole := tracetest.Int(a)
		d, ok := tracetest.Millis(a)
		switch kind {
		case "failures":
			options.FailureThreshold, ok = n, whole
		case "reset":
			options.ResetTimeout, ok = d, ok && d != math.MaxInt64 // a Duration has no infinity
		case "successes":
			options.SuccessThreshold, ok = n, whole
		case "probes":
			options.HalfOpenMaxCalls, ok = n, whole
		}
		// Infinity is not an integer in the original, so Unbounded does not stand for it.
		if !ok || n == math.MaxInt && kind != "reset" {
			return nil, false
		}
		_, err := breaker.New(options)
		return err, true
	})
}

func TestProbeFreedWhenClassifierPanics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		options := breaker.Defaults()
		options.ShouldRecordFailure = func(error) bool { panic("classify") }
		b, err := breaker.New(options)
		if err != nil {
			t.Fatal(err)
		}
		b.Trip()
		time.Sleep(options.ResetTimeout)
		func() {
			defer func() { _ = recover() }()
			_ = b.Do(t.Context(), func(context.Context) error { return errors.New("probe") })
		}()
		if err := b.Do(t.Context(), func(context.Context) error { return nil }); err != nil {
			t.Errorf("next probe: %v, want it to run", err)
		}
	})
}

func TestChangesDeliveredInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var got []breaker.State
		options := breaker.Defaults()
		options.OnStateChange = func(c breaker.Change) {
			if c.To == breaker.Open {
				time.Sleep(time.Second) // a slow listener
			}
			mu.Lock()
			defer mu.Unlock()
			got = append(got, c.To)
		}
		b, err := breaker.New(options)
		if err != nil {
			t.Fatal(err)
		}
		go b.Trip()
		synctest.Wait()
		b.Reset()
		time.Sleep(time.Minute)
		mu.Lock()
		defer mu.Unlock()
		if !slices.Equal(got, []breaker.State{breaker.Open, breaker.Closed}) {
			t.Errorf("delivered %v, want open then closed", got)
		}
	})
}

func TestChangesDeliveredAfterListenerPanics(t *testing.T) {
	var got []breaker.State
	options := breaker.Defaults()
	options.OnStateChange = func(c breaker.Change) {
		if c.To == breaker.Open {
			panic("listener")
		}
		got = append(got, c.To)
	}
	b, err := breaker.New(options)
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() { _ = recover() }()
		b.Trip()
	}()
	b.Reset()
	if !slices.Equal(got, []breaker.State{breaker.Closed}) {
		t.Errorf("delivered %v, want closed", got)
	}
}

func TestProbeFreedWhenListenerPanicsOnAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		options := breaker.Defaults()
		options.OnStateChange = func(c breaker.Change) {
			if c.To == breaker.HalfOpen {
				panic("listen")
			}
		}
		b, err := breaker.New(options)
		if err != nil {
			t.Fatal(err)
		}
		b.Trip()
		time.Sleep(options.ResetTimeout)
		succeed := func(context.Context) error { return nil }
		func() {
			defer func() { _ = recover() }()
			_ = b.Do(t.Context(), succeed)
		}()
		if err := b.Do(t.Context(), succeed); err != nil {
			t.Errorf("next probe: %v, want it to run", err)
		}
	})
}

// A callback that panics leaves the changes made meanwhile undelivered. The next call, even
// a refused one, passes them on.
func TestRefusedCallDeliversPendingChanges(t *testing.T) {
	var br *breaker.Breaker
	var heard []string
	options := breaker.Defaults()
	options.OnStateChange = func(c breaker.Change) {
		heard = append(heard, string(c.From)+">"+string(c.To))
		if len(heard) == 1 {
			br.Reset()
			br.Trip()
			panic("boom")
		}
	}
	br, err := breaker.New(options)
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic did not reach the caller")
			}
		}()
		br.Trip()
	}()
	ran := false
	err = br.Do(t.Context(), func(context.Context) error { ran = true; return nil })
	if !errors.Is(err, errs.ErrCircuitOpen) || ran {
		t.Errorf("Do = %v, ran %v, want a refusal", err, ran)
	}
	if got, want := strings.Join(heard, " "), "closed>open open>closed closed>open"; got != want {
		t.Errorf("changes = %q, want %q", got, want)
	}
}
