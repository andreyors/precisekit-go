package breaker_test

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/andreyors/precisekit-go/breaker"
)

var errBench = errors.New("bench")

func newBreaker(b *testing.B, threshold int) *breaker.Breaker {
	options := breaker.Defaults()
	options.FailureThreshold = threshold
	br, err := breaker.New(options)
	if err != nil {
		b.Fatal(err)
	}
	return br
}

func benchSucceed(context.Context) error { return nil }
func benchFail(context.Context) error    { return errBench }

func BenchmarkDo(b *testing.B) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		fn   func(context.Context) error
		trip bool
	}{{"success", benchSucceed, false}, {"failure", benchFail, false}, {"open", benchSucceed, true}} {
		br := newBreaker(b, math.MaxInt)
		if c.trip {
			br.Trip()
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = br.Do(ctx, c.fn)
			}
		})
		b.Run(c.name+"/parallel", func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					_ = br.Do(ctx, c.fn)
				}
			})
		})
	}
}
