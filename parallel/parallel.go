// Package parallel maps a slice with a bounded number of goroutines and keeps the results in
// input order.
package parallel

import (
	"context"
	"fmt"
	"sync"

	"github.com/andreyors/precisekit-go/errs"
)

// Result is the outcome of one item in MapSettled.
type Result[R any] struct {
	Value R
	Err   error
}

// Map calls fn for every item, at most concurrency at once, starting them in input order.
// The first failure, or the cancellation of ctx, stops new calls and cancels the context of
// the running ones; Map waits for them and returns that error. A call that ends its
// goroutine instead of returning fails with errs.ErrNoResult.
func Map[T, R any](ctx context.Context, items []T, concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) ([]R, error) {
	if err := positive("concurrency", concurrency); err != nil {
		return nil, err
	}
	results := make([]R, len(items))
	err := run(ctx, len(items), concurrency, func(ctx context.Context, i int) (err error) {
		results[i], err = fn(ctx, items[i], i)
		return err
	}, noResult)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// MapSettled is Map that collects the failure of each item and carries on. Only the
// cancellation of ctx makes it fail.
func MapSettled[T, R any](ctx context.Context, items []T, concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) ([]Result[R], error) {
	if err := positive("concurrency", concurrency); err != nil {
		return nil, err
	}
	results := make([]Result[R], len(items))
	err := run(ctx, len(items), concurrency, func(ctx context.Context, i int) error {
		results[i].Value, results[i].Err = fn(ctx, items[i], i)
		return nil
	}, func(i int) error {
		results[i].Err = errs.ErrNoResult
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

// Batch is Map over consecutive slices of size items; the last one may be shorter. The
// slices share the memory of items.
func Batch[T, R any](ctx context.Context, items []T, size, concurrency int, fn func(ctx context.Context, batch []T) (R, error)) ([]R, error) {
	if err := positive("size", size); err != nil {
		return nil, err
	}
	if err := positive("concurrency", concurrency); err != nil {
		return nil, err
	}
	count := len(items) / size
	if len(items)%size != 0 {
		count++
	}
	results := make([]R, count)
	err := run(ctx, count, concurrency, func(ctx context.Context, i int) (err error) {
		start := i * size
		end := start + min(size, len(items)-start)
		results[i], err = fn(ctx, items[start:end:end])
		return err
	}, noResult)
	if err != nil {
		return nil, err
	}
	return results, nil
}

func positive(name string, n int) error {
	if n <= 0 {
		return fmt.Errorf("%w: %s must be positive, received %d", errs.ErrOutOfRange, name, n)
	}
	return nil
}

func noResult(int) error { return errs.ErrNoResult }

// run calls task for 0 to n-1 and returns the first of a failed task and the cancellation of
// ctx. A task that ends after the cancellation does not count as done. exited gives the
// failure of a task that ends its goroutine.
func run(ctx context.Context, n, concurrency int, task func(context.Context, int) error, exited func(int) error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	inner, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		mu         sync.Mutex
		next, done int
		failure    error
		workers    sync.WaitGroup
	)
	// claim returns the next index, or false when no more tasks may start.
	claim := func() (int, bool) {
		mu.Lock()
		defer mu.Unlock()
		if next >= n || failure != nil || ctx.Err() != nil {
			return 0, false
		}
		next++
		return next - 1, true
	}
	finish := func(err error) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case ctx.Err() != nil || failure != nil:
		case err != nil:
			failure = err
			cancel()
		default:
			done++
		}
	}
	var work func(first int)
	call := func(i int) {
		returned := false
		defer func() {
			if returned {
				return
			}
			if p := recover(); p != nil {
				panic(p)
			}
			// The goroutine is ending: another takes over the items that are left.
			finish(exited(i))
			if next, ok := claim(); ok {
				work(next)
			}
		}()
		finish(task(inner, i))
		returned = true
	}
	work = func(first int) {
		workers.Go(func() {
			for i, ok := first, true; ok; i, ok = claim() {
				call(i)
			}
		})
	}
	// The first items are claimed before any of them runs, so that a quick failure does not
	// stop the others from starting, as in the original.
	next = min(n, concurrency)
	for first := range next {
		work(first)
	}
	workers.Wait()
	switch {
	case failure != nil:
		return failure
	case done < n:
		return context.Cause(ctx)
	}
	return nil
}
