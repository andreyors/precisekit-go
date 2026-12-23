// Package parallel maps a slice with a bounded number of goroutines and keeps the results in
// input order.
package parallel

import (
	"context"
)

// Result is the outcome of one item in MapSettled.
type Result[R any] struct {
	Value R
	Err   error
}

// Map calls fn for every item, at most concurrency at once, starting them in input order.
// The first failure, or the cancellation of ctx, stops new calls and cancels the context of
// the running ones; Map waits for them and returns that error.
func Map[T, R any](ctx context.Context, items []T, concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) ([]R, error) {
	var r0_ []R
	var r1_ error
	return r0_, r1_
}

// MapSettled is Map that collects the failure of each item and carries on. Only the
// cancellation of ctx makes it fail.
func MapSettled[T, R any](ctx context.Context, items []T, concurrency int, fn func(ctx context.Context, item T, index int) (R, error)) ([]Result[R], error) {
	var r0_ []Result[R]
	var r1_ error
	return r0_, r1_
}

// Batch is Map over consecutive slices of size items; the last one may be shorter. The
// slices share the memory of items.
func Batch[T, R any](ctx context.Context, items []T, size, concurrency int, fn func(ctx context.Context, batch []T) (R, error)) ([]R, error) {
	var r0_ []R
	var r1_ error
	return r0_, r1_
}

func positive(name string, n int) error {
	var r0_ error
	return r0_
}

// run calls task for 0 to n-1 and returns the first of a failed task and the cancellation of
// ctx. A task that ends after the cancellation does not count as done.
func run(ctx context.Context, n, concurrency int, task func(context.Context, int) error) error {
	var r0_ error
	return r0_
}
