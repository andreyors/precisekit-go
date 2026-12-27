package retry_test

import (
	"context"
	"errors"
	"testing"

	"github.com/andreyors/precisekit-go/retry"
)

var errBench = errors.New("bench")

func BenchmarkDo(b *testing.B) {
	ctx := context.Background()
	succeed := func(context.Context) (int, error) { return 1, nil }
	fail := func(context.Context) (int, error) { return 0, errBench }
	b.Run("success", func(b *testing.B) {
		options := retry.Defaults()
		b.ReportAllocs()
		for b.Loop() {
			_, _ = retry.Do(ctx, options, succeed)
		}
	})
	b.Run("10retries", func(b *testing.B) {
		options := retry.Options{Retries: 10, Delay: retry.Fixed(0)}
		b.ReportAllocs()
		for b.Loop() {
			_, _ = retry.Do(ctx, options, fail)
		}
	})
}

func BenchmarkBackoff(b *testing.B) {
	for _, c := range []struct {
		name   string
		jitter retry.Jitter
	}{{"none", retry.NoJitter}, {"full", retry.FullJitter}} {
		options := retry.DefaultBackoff()
		options.Jitter = c.jitter
		delay, err := retry.NewBackoff(options)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = delay(5, nil)
			}
		})
	}
}

func BenchmarkFallback(b *testing.B) {
	succeed := func() (int, error) { return 1, nil }
	fail := func() (int, error) { return 0, errBench }
	fallback := func(error) (int, error) { return 2, nil }
	for _, c := range []struct {
		name string
		fn   func() (int, error)
	}{{"success", succeed}, {"fallback", fail}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = retry.Fallback(c.fn, fallback, retry.FallbackOptions{})
			}
		})
	}
}
