package breaker_test

// Random sequences of operations checked against a simple model of the circuit breaker.

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/breaker"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
)

type model struct {
	options             breaker.Options
	state               breaker.State
	failures, successes int
	probes, epoch       int
	until               time.Time
}

func (m *model) cool() {
	if m.state == breaker.Open && !time.Now().Before(m.until) {
		m.state, m.until, m.successes, m.probes = breaker.HalfOpen, time.Time{}, 0, 0
	}
}

func (m *model) open() {
	m.state, m.until, m.successes, m.probes = breaker.Open, time.Now().Add(m.options.ResetTimeout), 0, 0
	m.epoch++
}

func (m *model) close() {
	*m = model{options: m.options, state: breaker.Closed, epoch: m.epoch + 1}
}

type running struct {
	probe  bool
	epoch  int
	result chan error
	done   chan error
}

func FuzzBreaker(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 5, 0, 0, 0, 1, 0, 1, 0, 0, 3, 200, 0, 0, 0, 0, 1, 0, 0})
	f.Add([]byte{0, 9, 1, 1, 4, 0, 3, 11, 0, 0, 0, 1, 0, 0, 0, 0, 5, 0, 0, 0})
	f.Add([]byte{2, 3, 0, 0, 0, 0, 0, 2, 0, 4, 5, 1, 0, 1, 2})
	f.Add([]byte{0, 4, 0, 0, 2, 3, 25, 0, 1, 0, 3})
	reached := fuzztest.RequireKinds(f, "closed", "open", "half-open", "refused", "stale", "ignored")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			options := breaker.Defaults()
			options.FailureThreshold = 1 + script.Int(3)
			options.ResetTimeout = time.Duration(1+script.Int(20)) * time.Millisecond
			options.SuccessThreshold = 1 + script.Int(3)
			options.HalfOpenMaxCalls = 1 + script.Int(3)
			last := breaker.Closed
			options.OnStateChange = func(c breaker.Change) {
				if c.From != last || c.From == c.To {
					t.Fatalf("change %v -> %v after %v", c.From, c.To, last)
				}
				last = c.To
			}
			b, err := breaker.New(options)
			if err != nil {
				t.Fatal(err)
			}
			m := &model{options: options, state: breaker.Closed}
			var calls []*running
			check := func() {
				t.Helper()
				m.cool()
				got := b.Snapshot()
				want := breaker.Snapshot{State: m.state, FailureCount: m.failures, SuccessCount: m.successes, NextAttemptAt: m.until}
				if got != want || last != m.state {
					t.Fatalf("snapshot %+v, want %+v, told %v", got, want, last)
				}
				reached(string(m.state))
			}
			finish := func(i int, result error) {
				t.Helper()
				c := calls[i]
				calls = slices.Delete(calls, i, i+1)
				c.result <- result
				if got := <-c.done; got != result {
					t.Fatalf("Do = %v, want %v", got, result)
				}
				if c.epoch != m.epoch {
					reached("stale")
					return
				}
				if c.probe {
					m.probes--
				}
				switch {
				case result == nil && c.probe:
					m.successes++
					if m.successes >= options.SuccessThreshold {
						m.close()
					}
				case result == nil:
					if m.state == breaker.Closed {
						m.failures = 0
					}
				case errors.Is(result, context.Canceled):
					reached("ignored")
				default:
					m.failures++
					if c.probe || m.failures >= options.FailureThreshold {
						m.open()
					}
				}
			}
			for script.More() {
				switch script.Int(6) {
				case 0:
					c := &running{result: make(chan error), done: make(chan error, 1)}
					m.cool()
					refused := m.state == breaker.Open || m.state == breaker.HalfOpen && m.probes >= options.HalfOpenMaxCalls
					go func() {
						c.done <- b.Do(t.Context(), func(context.Context) error { return <-c.result })
					}()
					synctest.Wait()
					if refused {
						if err := <-c.done; !errors.Is(err, errs.ErrCircuitOpen) {
							t.Fatalf("Do = %v, want refused", err)
						}
						reached("refused")
					} else {
						c.probe, c.epoch = m.state == breaker.HalfOpen, m.epoch
						if c.probe {
							m.probes++
						}
						calls = append(calls, c)
					}
				case 1:
					if len(calls) > 0 {
						i := script.Int(len(calls))
						result := []error{nil, errBoom, errBoom, context.Canceled}[script.Int(4)]
						finish(i, result)
					}
				case 2:
					m.cool()
					m.open()
					b.Trip()
				case 3:
					time.Sleep(time.Duration(script.Int(30)) * time.Millisecond)
				case 4:
					b.Reset()
					m.close()
				case 5:
					if len(calls) > 0 {
						finish(0, errBoom)
					}
				}
				check()
			}
			for len(calls) > 0 {
				finish(0, nil)
				check()
			}
		})
	})
}
