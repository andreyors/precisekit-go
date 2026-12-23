package stream

import (
	"context"
	"iter"
)

// Batch groups the items of source into slices of size; the last one may be shorter. An
// error of source, or the cancellation of ctx, is yielded with a nil slice and ends the
// sequence, dropping the items of an unfinished batch. ctx is checked between items, so a
// source that blocks must watch ctx itself.
func Batch[T any](ctx context.Context, source iter.Seq2[T, error], size int) (iter.Seq2[[]T, error], error) {
	var r0_ iter.Seq2[[]T, error] = func(func([]T, error) bool) {}
	var r1_ error
	return r0_, r1_
}
