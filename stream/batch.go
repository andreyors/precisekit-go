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
	if err := positive("size", size); err != nil {
		return nil, err
	}
	return func(yield func([]T, error) bool) {
		if ctx.Err() != nil {
			yield(nil, context.Cause(ctx))
			return
		}
		var batch []T
		for item, err := range source {
			if ctx.Err() != nil {
				break
			}
			if err != nil {
				yield(nil, err)
				return
			}
			batch = append(batch, item)
			if len(batch) == size {
				if !yield(batch, nil) {
					return
				}
				batch = nil
				if ctx.Err() != nil {
					break
				}
			}
		}
		if ctx.Err() != nil {
			yield(nil, context.Cause(ctx))
		} else if len(batch) > 0 {
			yield(batch, nil)
		}
	}, nil
}
