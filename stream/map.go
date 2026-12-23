// Package stream maps and batches sequences that are produced over time. A source is an
// iter.Seq2 whose error, when not nil, ends the stream.
package stream

import (
	"context"
	"iter"
	"sync"
)

// Values turns a sequence that cannot fail into a source.
func Values[T any](seq iter.Seq[T]) iter.Seq2[T, error] {
	var r0_ iter.Seq2[T, error] = func(func(T, error) bool) {}
	return r0_
}

// Map calls fn for the items of source as they arrive and yields the results in input order.
// At most concurrency items are taken from source and not yet handed to the consumer; while
// the consumer is busy with a result, no new read of source starts.
//
// The first error of source or fn, or the cancellation of ctx, is yielded with a zero value
// and ends the sequence; results not yet yielded are dropped. When the sequence ends, the
// context given to fn is cancelled and Map waits for source and fn to return, except after
// the cancellation of ctx, when it does not wait.
func Map[T, R any](ctx context.Context, source iter.Seq2[T, error], concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) (iter.Seq2[R, error], error) {
	var r0_ iter.Seq2[R, error] = func(func(R, error) bool) {}
	var r1_ error
	return r0_, r1_
}

// MapUnordered is Map that yields each result as soon as it is ready.
func MapUnordered[T, R any](ctx context.Context, source iter.Seq2[T, error], concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) (iter.Seq2[R, error], error) {
	var r0_ iter.Seq2[R, error] = func(func(R, error) bool) {}
	var r1_ error
	return r0_, r1_
}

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
	var r0_ bool
	return r0_
}

// pump is called each time the consumer asks for a result. A waiting reader gets a place if
// one is free now; a place freed by the result handed over by this call, when take is true,
// is seen by a reader that is running but does not start one, as in the original.
func (g *gate) pump(take bool) {
}

// fail records err, unless there is an earlier failure or the caller's ctx is already
// cancelled: the first of the two ends the sequence, as in the original.
func (g *gate) fail(ctx context.Context, err error) {
}

func (g *gate) failed() error {
	var r0_ error
	return r0_
}

func mapping[T, R any](ctx context.Context, source iter.Seq2[T, error], concurrency int, ordered bool, fn func(context.Context, T, int) (R, error)) (iter.Seq2[R, error], error) {
	var r0_ iter.Seq2[R, error] = func(func(R, error) bool) {}
	var r1_ error
	return r0_, r1_
}

// feed reads source, one item for each free place, and starts fn for each item in calls.
func feed[T, R any](caller, ctx context.Context, calls *sync.WaitGroup, source iter.Seq2[T, error], taken *gate, messages chan<- message[R], fn func(context.Context, T, int) (R, error)) {
}

func positive(name string, n int) error {
	var r0_ error
	return r0_
}
