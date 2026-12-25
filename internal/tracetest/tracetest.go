// Package tracetest replays the timelines recorded by scripts/record/async.mjs. A scenario
// runs in a testing/synctest bubble, so its clock is exact and it takes no real time. An
// event is the microseconds since the start of the scenario and a text; the events of one
// scenario are compared in sorted order, since the order within one instant is not promised.
package tracetest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

// ErrFailed is the failure of a scripted operation; Code names it "failed".
var ErrFailed = errors.New("failed")

// Trace collects the events of one scenario.
type Trace struct {
	start  time.Time
	mu     sync.Mutex
	events []string
}

// Log notes an event of this instant.
func (tr *Trace) Log(format string, args ...any) {
	tr.Note(tr.Now() + " " + fmt.Sprintf(format, args...))
}

// Now is the time of this instant as events begin with it.
func (tr *Trace) Now() string {
	return fmt.Sprintf("%012d", time.Since(tr.start).Microseconds())
}

// Forget drops the events that begin with one of prefixes.
func (tr *Trace) Forget(prefixes ...string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.events = slices.DeleteFunc(tr.events, func(event string) bool {
		return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(event, p) })
	})
}

// Note notes an event whose time is not compared.
func (tr *Trace) Note(event string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.events = append(tr.events, event)
}

// Since returns the microseconds from the start of the scenario to t, or 0 for a zero t.
func (tr *Trace) Since(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Sub(tr.start).Microseconds()
}

// At calls fn in its own goroutine, us microseconds from now.
func (tr *Trace) At(us int, fn func()) {
	go func() {
		time.Sleep(time.Duration(us) * time.Microsecond)
		fn()
	}()
}

// Context returns a context that is cancelled after us microseconds, never when us is zero.
func (tr *Trace) Context(us int) context.Context {
	if us == 0 {
		return context.Background()
	}
	ctx, cancel := context.WithCancel(context.Background())
	tr.At(us, cancel)
	return ctx
}

// Play runs script in a bubble, lets every timer of the scenario fire and returns the events.
func Play(t *testing.T, script func(*Trace)) []string {
	t.Helper()
	tr := &Trace{}
	synctest.Test(t, func(*testing.T) {
		tr.start = time.Now()
		script(tr)
		time.Sleep(10000 * time.Hour)
		synctest.Wait()
	})
	slices.Sort(tr.events)
	return tr.events
}

// Run replays every scenario of fn in file: script builds it from the recorded spec.
func Run[S any](t *testing.T, file, fn string, want int, script func(*Trace, S), recodes ...*Recode) {
	t.Helper()
	paritytest.Run(t, file, fn, want, func(args []json.RawMessage) (any, error, bool) {
		var spec S
		if err := json.Unmarshal(args[0], &spec); err != nil {
			return nil, err, true
		}
		events := Play(t, func(tr *Trace) { script(tr, spec) })
		if events == nil {
			events = []string{}
		}
		for _, r := range recodes {
			for i, event := range events {
				if head, found := strings.CutSuffix(event, r.From); found {
					events[i] = head + r.To
					r.converted++
				}
			}
		}
		slices.Sort(events) // a renamed event may belong elsewhere
		return events, nil, true
	})
	for _, r := range recodes {
		if r.converted != r.Want {
			t.Errorf("converted %d events from %s to %s, want %d", r.converted, r.From, r.To, r.Want)
		}
	}
}

// Recode names an intended difference: the port names an error From where the original named
// it To. Want pins how many events are converted.
type Recode struct {
	From, To  string
	Want      int
	converted int
}

// Code is the name an event gives to an error: the code of the original, or "AbortError" for
// a cancellation.
func Code(err error) string {
	switch {
	case errors.Is(err, ErrFailed):
		return "failed"
	case errors.Is(err, errs.ErrTimeout):
		return "ERR_TIMEOUT"
	case errors.Is(err, errs.ErrCircuitOpen):
		return "ERR_CIRCUIT_OPEN"
	case errors.Is(err, errs.ErrQueueFull):
		return "ERR_QUEUE_FULL"
	case errors.Is(err, errs.ErrAttemptsExhausted):
		return "ERR_ATTEMPTS_EXHAUSTED"
	case errors.Is(err, errs.ErrOutOfRange):
		return "ERR_OUT_OF_RANGE"
	case errors.Is(err, context.Canceled):
		return "AbortError"
	}
	return err.Error()
}
