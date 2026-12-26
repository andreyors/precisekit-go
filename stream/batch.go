package stream

import (
	"context"
	"iter"

	"github.com/andreyors/precisekit-go/errs"
)

// Batch groups the items of source into slices of size; the last one may be shorter. An
// error of source, or the cancellation of ctx, is yielded with a nil slice and ends the
// sequence, dropping the items of an unfinished batch. source runs in its own goroutine, one
// item at a time; if it ends that goroutine instead of returning, the error is
// errs.ErrNoResult. When the sequence ends, Batch waits for source to return, except after the
// cancellation of ctx, when it does not wait.
func Batch[T any](ctx context.Context, source iter.Seq2[T, error], size int) (iter.Seq2[[]T, error], error) {
	if err := positive("size", size); err != nil {
		return nil, err
	}
	return func(yield func([]T, error) bool) {
		if ctx.Err() != nil {
			yield(nil, context.Cause(ctx))
			return
		}
		type message struct {
			batch []T
			err   error
			done  bool // the source has ended
		}
		inner, cancel := context.WithCancel(ctx)
		messages := make(chan message)
		more := make(chan struct{}, 1) // the consumer is ready for the next batch
		returned := make(chan struct{})
		send := func(m message) bool {
			select {
			case messages <- m:
				return true
			case <-inner.Done():
				return false
			}
		}
		// read collects the batches itself: waking the consumer for every item would cost far
		// more than the item.
		read := func() {
			var batch []T
			for item, err := range source {
				if err != nil {
					send(message{err: err})
					return
				}
				if ctx.Err() != nil {
					return
				}
				batch = append(batch, item)
				if len(batch) < size {
					continue
				}
				if !send(message{batch: batch}) {
					return
				}
				batch = nil
				select {
				case <-more:
				case <-inner.Done():
					return
				}
			}
			send(message{batch: batch, done: true})
		}
		go func() {
			defer close(returned)
			completed := false
			defer func() {
				if p := recover(); p != nil {
					panic(p) // crash now: nothing to tell the consumer
				}
				if !completed { // source ended this goroutine
					send(message{err: errs.ErrNoResult})
				}
			}()
			read()
			completed = true
		}()
		defer func() {
			cancel()
			if ctx.Err() == nil {
				<-returned
			}
		}()

		for {
			var m message
			select {
			case m = <-messages:
			case <-ctx.Done():
			}
			switch {
			case ctx.Err() != nil:
				yield(nil, context.Cause(ctx))
				return
			case m.err != nil:
				yield(nil, m.err)
				return
			case m.done:
				if len(m.batch) > 0 {
					yield(m.batch, nil)
				}
				return
			}
			if !yield(m.batch, nil) {
				return
			}
			if ctx.Err() != nil {
				yield(nil, context.Cause(ctx))
				return
			}
			more <- struct{}{}
		}
	}, nil
}
