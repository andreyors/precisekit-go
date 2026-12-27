package retry_test

import (
	"context"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/retry"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	succeed := func(context.Context) (int, error) { return 1, nil }
	fail := func(context.Context) (int, error) { return 0, errBench }
	once, tenRetries := retry.Defaults(), retry.Options{Retries: 10, Delay: retry.Fixed(0)}
	delay := func(jitter retry.Jitter) retry.Delay {
		options := retry.DefaultBackoff()
		options.Jitter = jitter
		d, err := retry.NewBackoff(options)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	none, full := delay(retry.NoJitter), delay(retry.FullJitter)
	value := func() (int, error) { return 1, nil }
	failure := func() (int, error) { return 0, errBench }
	fallback := func(error) (int, error) { return 2, nil }
	alloctest.Check(t,
		alloctest.Case{Name: "Do/success", Run: func() { _, _ = retry.Do(ctx, once, succeed) }},
		alloctest.Case{Name: "Do/10retries", Run: func() { _, _ = retry.Do(ctx, tenRetries, fail) }},
		alloctest.Case{Name: "Backoff/none", Run: func() { _, _ = none(5, nil) }},
		alloctest.Case{Name: "Backoff/full", Run: func() { _, _ = full(5, nil) }},
		alloctest.Case{Name: "Fallback/success", Run: func() { _, _ = retry.Fallback(value, fallback, retry.FallbackOptions{}) }},
		alloctest.Case{Name: "Fallback/fallback", Run: func() { _, _ = retry.Fallback(failure, fallback, retry.FallbackOptions{}) }},
	)
}
