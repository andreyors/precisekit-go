// Package stream maps and batches sequences that are produced over time. A source is an
// iter.Seq2 whose error, when not nil, ends the stream.
package stream

import (
	"context"
	"fmt"
	"iter"
	"sync"
	"unsafe"

	"github.com/andreyors/precisekit-go/errs"
)

// Values turns a sequence that cannot fail into a source.
func Values[T any](seq iter.Seq[T]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for v := range seq {
			if !yield(v, nil) {
				return
			}
		}
	}
}

// Map calls fn for the items of source as they arrive and yields the results in input order.
// At most concurrency items are taken from source and not yet handed to the consumer; while
// the consumer is busy with a result, no new read of source starts.
//
// The first error of source or fn, or the cancellation of ctx, is yielded with a zero value
// and ends the sequence (source or fn ending its goroutine instead of returning is the error
// errs.ErrNoResult); results not yet yielded are dropped. When the sequence ends, the
// context given to fn is cancelled and Map waits for source and fn to return, except after
// the cancellation of ctx, when it does not wait.
func Map[T, R any](ctx context.Context, source iter.Seq2[T, error], concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) (iter.Seq2[R, error], error) {
	return mapping(ctx, source, concurrency, true, fn)
}

// MapUnordered is Map that yields each result as soon as it is ready.
func MapUnordered[T, R any](ctx context.Context, source iter.Seq2[T, error], concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) (iter.Seq2[R, error], error) {
	return mapping(ctx, source, concurrency, false, fn)
}

// Up to maxBuffered messages, of bufferedBytes in all, wait for the consumer without
// blocking their sender, so that a call does not have to meet the consumer to return. The
// buffer is allocated for every run, hence both bounds; larger messages are not buffered. How
// far the source is read ahead is up to the gate alone.
const (
	maxBuffered   = 64
	bufferedBytes = 4096
)

// message is what the reader of the source and the calls of fn send to the consumer.
type message[R any] struct {
	index  int // of the result, or the number of items when done
	value  R
	failed bool // the failure is in the gate
	done   bool // the source has ended
}

// gate counts the items that are taken from the source and not yet handed to the consumer.
type gate struct {
	mu      sync.Mutex
	used    int
	limit   int
	waiting bool          // the reader of the source waits for a place
	failure error         // the first failure, after which no more items are taken
	granted chan struct{} // gives the waiting reader its place
}

// enter takes a place, waiting for one. It returns false when no more items may be taken.
func (g *gate) enter(ctx context.Context) bool {
	g.mu.Lock()
	failed, free := g.failure != nil, g.used < g.limit
	switch {
	case failed:
	case free:
		g.used++
	default:
		g.waiting = true
	}
	g.mu.Unlock()
	if !failed && !free {
		select {
		case <-g.granted:
		case <-ctx.Done():
		}
	}
	return !failed && ctx.Err() == nil
}

// pump is called each time the consumer asks for a result. A waiting reader gets a place if
// one is free now; a place freed by the result handed over by this call, when take is true,
// is seen by a reader that is running but does not start one, as in the original.
func (g *gate) pump(take bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	start := g.waiting && g.used < g.limit
	if take {
		g.used--
	}
	if start {
		g.used++
		g.waiting = false
		g.granted <- struct{}{}
	}
}

// fail records err, unless there is an earlier failure or the caller's ctx is already
// cancelled: the first of the two ends the sequence, as in the original.
func (g *gate) fail(ctx context.Context, err error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.failure == nil && ctx.Err() == nil {
		g.failure = err
	}
}

func (g *gate) failed() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.failure
}

func mapping[T, R any](ctx context.Context, source iter.Seq2[T, error], concurrency int, ordered bool, fn func(context.Context, T, int) (R, error)) (iter.Seq2[R, error], error) {
	if err := positive("concurrency", concurrency); err != nil {
		return nil, err
	}
	return func(yield func(R, error) bool) {
		var zero R
		if ctx.Err() != nil {
			yield(zero, context.Cause(ctx))
			return
		}
		inner, cancel := context.WithCancel(ctx)
		taken := &gate{limit: concurrency, granted: make(chan struct{}, 1)}
		messages := make(chan message[R], min(concurrency, maxBuffered, bufferedBytes/int(unsafe.Sizeof(message[R]{}))))
		read := make(chan struct{})     // closed when source is no longer read
		finished := make(chan struct{}) // closed when the calls of fn have returned too
		go func() {
			var calls sync.WaitGroup
			returned := false
			defer func() {
				if p := recover(); p != nil {
					panic(p) // crash now: waiting for the calls of fn could last for ever
				}
				if !returned { // source ended this goroutine
					taken.fail(ctx, errs.ErrNoResult)
					select {
					case messages <- message[R]{failed: true}:
					case <-inner.Done():
					}
				}
				close(read)
				calls.Wait()
				close(finished)
			}()
			feed(ctx, inner, &calls, source, taken, messages, fn)
			returned = true
		}()
		defer func() {
			cancel()
			if ctx.Err() == nil {
				<-finished
			}
		}()

		ready := map[int]R{}
		arrived, total := 0, -1
		take := func(m message[R]) {
			switch {
			case m.failed:
			case m.done:
				total = m.index
			case ordered:
				ready[m.index] = m.value
			default:
				ready[arrived] = m.value
				arrived++
			}
		}
		for next := 0; ; {
			// Take everything already sent, so that a failure beats a ready result.
			for waiting := true; waiting; {
				select {
				case m := <-messages:
					take(m)
				default:
					waiting = false
				}
			}
			value, ok := ready[next]
			failure := taken.failed()
			switch {
			case failure != nil:
				// As in the original, a failure is reported once the source has stopped.
				cancel()
				select {
				case <-read:
				case <-ctx.Done():
				}
				yield(zero, failure)
				return
			case ctx.Err() != nil:
				yield(zero, context.Cause(ctx))
				return
			case ok:
				delete(ready, next)
				next++
				taken.pump(true)
				if !yield(value, nil) {
					return
				}
			case next == total:
				return
			default:
				taken.pump(false)
				select {
				case m := <-messages:
					take(m)
				case <-ctx.Done():
				}
			}
		}
	}, nil
}

// feed reads source, one item for each free place, and starts fn for each item in calls.
func feed[T, R any](caller, ctx context.Context, calls *sync.WaitGroup, source iter.Seq2[T, error], taken *gate, messages chan<- message[R], fn func(context.Context, T, int) (R, error)) {
	if !taken.enter(ctx) {
		return
	}
	index := 0
	for item, err := range source {
		if ctx.Err() != nil || taken.failed() != nil {
			return
		}
		if err != nil {
			taken.fail(caller, err)
			send(ctx, messages, message[R]{failed: true})
			// The yield of the source returns once the consumer has seen the failure and
			// cancelled ctx, not as soon as the message is buffered.
			<-ctx.Done()
			return
		}
		// Not calls.Go, which would cost a second allocation for every item.
		calls.Add(1)
		go call(caller, ctx, calls, taken, messages, fn, item, index)
		index++
		if !taken.enter(ctx) {
			return
		}
	}
	send(ctx, messages, message[R]{index: index, done: true})
}

// send passes m to the consumer, unless the sequence has ended.
func send[R any](ctx context.Context, messages chan<- message[R], m message[R]) {
	select {
	case messages <- m:
	case <-ctx.Done():
	}
}

// call runs fn for one item and sends what it returned. It is one of calls.
func call[T, R any](caller, ctx context.Context, calls *sync.WaitGroup, taken *gate, messages chan<- message[R], fn func(context.Context, T, int) (R, error), item T, index int) {
	// The error stands if fn ends this goroutine.
	var value R
	err := errs.ErrNoResult
	defer func() {
		if p := recover(); p != nil {
			panic(p) // without Done: the process must not outlive the panic
		}
		if err != nil {
			taken.fail(caller, err)
		}
		send(ctx, messages, message[R]{index: index, value: value, failed: err != nil})
		calls.Done()
	}()
	value, err = fn(ctx, item, index)
}

func positive(name string, n int) error {
	if n <= 0 {
		return fmt.Errorf("%w: %s must be positive, received %d", errs.ErrOutOfRange, name, n)
	}
	return nil
}
