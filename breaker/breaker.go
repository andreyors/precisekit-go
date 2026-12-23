// Package breaker stops calling an operation that keeps failing, and tries it again after a
// pause.
package breaker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// State is where a Breaker stands.
type State string

// A closed breaker lets calls through, an open one refuses them, and a half-open one lets a
// few probes through to find out which to become.
const (
	Closed   State = "closed"
	Open     State = "open"
	HalfOpen State = "half-open"
)

// Change is one move between states.
type Change struct {
	From, To State
	At       time.Time
}

// Options configures a Breaker. Start from Defaults.
type Options struct {
	FailureThreshold    int              // consecutive failures that open it
	ResetTimeout        time.Duration    // how long it stays open
	SuccessThreshold    int              // successful probes that close it
	HalfOpenMaxCalls    int              // probes allowed at once
	ShouldRecordFailure func(error) bool // nil counts every error but context.Canceled
	OnStateChange       func(Change)     // if set, is told of each change
}

// Defaults opens after 5 failures for 30 s and closes after one successful probe.
func Defaults() Options {
	return Options{FailureThreshold: 5, ResetTimeout: 30 * time.Second, SuccessThreshold: 1, HalfOpenMaxCalls: 1}
}

// Snapshot is the state of a Breaker at one moment.
type Snapshot struct {
	State         State
	FailureCount  int
	SuccessCount  int
	NextAttemptAt time.Time // zero unless open
}

// Breaker is a circuit breaker. It uses no timers: it moves from open to half-open when it
// is next looked at. It is safe for concurrent use. ShouldRecordFailure and OnStateChange
// run without any lock held.
type Breaker struct {
	options Options

	mu       sync.Mutex
	snapshot Snapshot
	probes   int      // half-open calls still running
	epoch    int      // changes when the circuit opens or closes; older results are ignored
	changes  []Change // not yet passed to OnStateChange
}

// New returns a closed Breaker.
func New(options Options) (*Breaker, error) {
	if options.FailureThreshold < 1 || options.ResetTimeout <= 0 || options.SuccessThreshold < 1 || options.HalfOpenMaxCalls < 1 {
		return nil, fmt.Errorf("%w: thresholds, ResetTimeout and HalfOpenMaxCalls must be positive", errs.ErrOutOfRange)
	}
	if options.ShouldRecordFailure == nil {
		options.ShouldRecordFailure = func(err error) bool { return !errors.Is(err, context.Canceled) }
	}
	return &Breaker{options: options, snapshot: Snapshot{State: Closed}}, nil
}

// Do runs fn unless the circuit is open, records how it went and returns its error. A
// refused call is errs.ErrCircuitOpen. If ctx is already cancelled, Do returns the cause and
// records nothing.
func (b *Breaker) Do(ctx context.Context, fn func(context.Context) error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	probe, epoch, err := b.admit()
	b.notify()
	if err != nil {
		return err
	}
	returned := false
	defer func() {
		if !returned { // fn panicked: free the probe, record nothing
			b.finish(probe, epoch, func() {})
		}
	}()
	err = fn(ctx)
	returned = true
	switch {
	case err == nil:
		b.finish(probe, epoch, func() { b.succeeded(probe) })
	case b.options.ShouldRecordFailure(err):
		b.finish(probe, epoch, func() { b.failed(probe) })
	default:
		b.finish(probe, epoch, func() {})
	}
	return err
}

// admit decides whether a call may run, and whether it runs as a probe.
func (b *Breaker) admit() (probe bool, epoch int, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cool()
	switch {
	case b.snapshot.State == Open:
		return false, 0, fmt.Errorf("%w: circuit breaker is open", errs.ErrCircuitOpen)
	case b.snapshot.State == Closed:
		return false, b.epoch, nil
	case b.probes >= b.options.HalfOpenMaxCalls:
		return false, 0, fmt.Errorf("%w: half-open probe limit reached", errs.ErrCircuitOpen)
	}
	b.probes++
	return true, b.epoch, nil
}

// finish applies a result, unless the circuit has opened or closed since the call began.
func (b *Breaker) finish(probe bool, epoch int, record func()) {
	b.mu.Lock()
	if epoch == b.epoch {
		if probe {
			b.probes--
		}
		record()
	}
	b.mu.Unlock()
	b.notify()
}

func (b *Breaker) succeeded(probe bool) {
	if probe {
		b.snapshot.SuccessCount++
		if b.snapshot.SuccessCount >= b.options.SuccessThreshold {
			b.close()
		}
	} else if b.snapshot.State == Closed {
		b.snapshot.FailureCount = 0
	}
}

func (b *Breaker) failed(probe bool) {
	b.snapshot.FailureCount++
	if probe || b.snapshot.FailureCount >= b.options.FailureThreshold {
		b.open()
	}
}

// cool moves an open circuit to half-open once the pause is over.
func (b *Breaker) cool() {
	if b.snapshot.State == Open && !time.Now().Before(b.snapshot.NextAttemptAt) {
		b.snapshot.NextAttemptAt = time.Time{}
		b.snapshot.SuccessCount = 0
		b.probes = 0
		b.move(HalfOpen)
	}
}

func (b *Breaker) open() {
	b.epoch++
	b.snapshot.NextAttemptAt = time.Now().Add(b.options.ResetTimeout)
	b.snapshot.SuccessCount = 0
	b.probes = 0
	b.move(Open)
}

func (b *Breaker) close() {
	b.epoch++
	b.snapshot = Snapshot{State: b.snapshot.State}
	b.probes = 0
	b.move(Closed)
}

func (b *Breaker) move(to State) {
	if b.snapshot.State == to {
		return
	}
	if b.options.OnStateChange != nil {
		b.changes = append(b.changes, Change{From: b.snapshot.State, To: to, At: time.Now()})
	}
	b.snapshot.State = to
}

// notify tells OnStateChange of the changes made under the lock.
func (b *Breaker) notify() {
	b.mu.Lock()
	changes := b.changes
	b.changes = nil
	b.mu.Unlock()
	for _, change := range changes {
		b.options.OnStateChange(change)
	}
}

// State returns the current state.
func (b *Breaker) State() State { return b.Snapshot().State }

// FailureCount returns the current number of consecutive failures.
func (b *Breaker) FailureCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.snapshot.FailureCount
}

// Snapshot returns the state, the counters and the time of the next probe.
func (b *Breaker) Snapshot() Snapshot {
	b.mu.Lock()
	b.cool()
	snapshot := b.snapshot
	b.mu.Unlock()
	b.notify()
	return snapshot
}

// Reset closes the circuit and clears the counters.
func (b *Breaker) Reset() {
	b.mu.Lock()
	b.close()
	b.mu.Unlock()
	b.notify()
}

// Trip opens the circuit for ResetTimeout.
func (b *Breaker) Trip() {
	b.mu.Lock()
	b.open()
	b.mu.Unlock()
	b.notify()
}
