// Package breaker stops calling an operation that keeps failing, and tries it again after a
// pause.
package breaker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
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
// run without any lock held. OnStateChange is called once at a time and in the order of the
// changes, so a call that changes the state while it runs, from inside it or from another
// goroutine, may return before its change is delivered.
type Breaker struct {
	options Options

	mu         sync.Mutex
	snapshot   Snapshot
	probes     int      // half-open calls still running
	epoch      int      // changes when the circuit opens or closes; older results are ignored
	changes    []Change // not yet passed to OnStateChange
	delivering bool     // a caller is passing them on

	// fast lets a healthy circuit pass successful calls without the lock. It is epoch<<1,
	// with bit 0 set while the circuit is closed with no failure counted and no change to
	// deliver: then admitting a call and recording its success would change nothing.
	fast atomic.Uint64
}

// publish stores fast. Whatever opens or closes the circuit, counts a failure or queues a
// change calls it before it releases mu, so nothing shows that fast does not show too. A
// bit 0 left behind after that only costs the next call the lock.
func (b *Breaker) publish() {
	v := uint64(b.epoch) << 1
	if b.snapshot.State == Closed && b.snapshot.FailureCount == 0 && len(b.changes) == 0 {
		v |= 1
	}
	if b.fast.Load() != v {
		b.fast.Store(v)
	}
}

// The refusals are made once: an open circuit must be cheap to hit.
var (
	errOpen       = fmt.Errorf("%w: circuit breaker is open", errs.ErrCircuitOpen)
	errProbeLimit = fmt.Errorf("%w: half-open probe limit reached", errs.ErrCircuitOpen)
)

// New returns a closed Breaker.
func New(options Options) (*Breaker, error) {
	if options.FailureThreshold < 1 || options.ResetTimeout <= 0 || options.SuccessThreshold < 1 || options.HalfOpenMaxCalls < 1 {
		return nil, fmt.Errorf("%w: thresholds, ResetTimeout and HalfOpenMaxCalls must be positive", errs.ErrOutOfRange)
	}
	if options.ShouldRecordFailure == nil {
		options.ShouldRecordFailure = func(err error) bool { return !errors.Is(err, context.Canceled) }
	}
	b := &Breaker{options: options, snapshot: Snapshot{State: Closed}}
	b.publish()
	return b, nil
}

// Do runs fn unless the circuit is open, records how it went and returns its error. A
// refused call is errs.ErrCircuitOpen. If ctx is already cancelled, Do returns the cause and
// records nothing.
func (b *Breaker) Do(ctx context.Context, fn func(context.Context) error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	var probe, changed bool
	var epoch int
	if v := b.fast.Load(); v&1 != 0 {
		epoch = int(v >> 1) // as admit would return, without the lock
	} else {
		var err error
		probe, epoch, changed, err = b.admit()
		if err != nil {
			if changed {
				b.notify()
			}
			return err
		}
	}
	returned := false
	defer func() {
		if !returned { // fn, ShouldRecordFailure or OnStateChange panicked: free the probe, record nothing
			b.finish(probe, epoch, func() {})
		}
	}()
	if changed {
		b.notify() // may panic, so only once the probe is sure to be freed
	}
	err := fn(ctx)
	if err == nil && b.fast.Load()&1 != 0 { // finish would change nothing
		returned = true
		return nil
	}
	record := func() {}
	switch {
	case err == nil:
		record = func() { b.succeeded(probe) }
	case b.options.ShouldRecordFailure(err):
		record = func() { b.failed(probe) }
	}
	returned = true
	b.finish(probe, epoch, record)
	return err
}

// admit decides whether a call may run, and whether it runs as a probe. changed says that
// OnStateChange has changes to hear of.
func (b *Breaker) admit() (probe bool, epoch int, changed bool, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cool()
	changed = len(b.changes) > 0
	switch {
	case b.snapshot.State == Open:
		return false, 0, changed, errOpen
	case b.snapshot.State == Closed:
		return false, b.epoch, changed, nil
	case b.probes >= b.options.HalfOpenMaxCalls:
		return false, 0, changed, errProbeLimit
	}
	b.probes++
	return true, b.epoch, changed, nil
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
	changed := len(b.changes) > 0
	b.publish()
	b.mu.Unlock()
	if changed {
		b.notify()
	}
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
	if b.snapshot.State == Open && jstimer.Since(b.snapshot.NextAttemptAt.Add(-b.options.ResetTimeout)) >= b.options.ResetTimeout {
		b.snapshot.NextAttemptAt = time.Time{}
		b.snapshot.SuccessCount = 0
		b.probes = 0
		b.move(HalfOpen)
	}
}

func (b *Breaker) open() {
	b.epoch++
	b.snapshot.NextAttemptAt = jstimer.Now().Add(b.options.ResetTimeout)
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
		b.changes = append(b.changes, Change{From: b.snapshot.State, To: to, At: jstimer.Now()})
	}
	b.snapshot.State = to
}

// notify tells OnStateChange of the changes made under the lock, in the order they were
// made. One caller delivers at a time; the others leave their changes to it.
func (b *Breaker) notify() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.delivering {
		return
	}
	b.delivering = true
	defer func() { b.delivering = false }() // runs before the unlock
	for len(b.changes) > 0 {
		change := b.changes[0]
		b.changes = b.changes[1:]
		b.deliver(change)
	}
}

// deliver calls OnStateChange with the lock released, and takes it back.
func (b *Breaker) deliver(change Change) {
	b.mu.Unlock()
	defer b.mu.Lock()
	b.options.OnStateChange(change)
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
	b.publish()
	b.mu.Unlock()
	b.notify()
}

// Trip opens the circuit for ResetTimeout.
func (b *Breaker) Trip() {
	b.mu.Lock()
	b.open()
	b.publish()
	b.mu.Unlock()
	b.notify()
}
