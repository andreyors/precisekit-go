package breaker_test

import (
	"context"
	"math"
	"testing"

	"github.com/andreyors/precisekit-go/breaker"
	"github.com/andreyors/precisekit-go/internal/alloctest"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	options := breaker.Defaults()
	options.FailureThreshold = math.MaxInt
	closed, err := breaker.New(options)
	if err != nil {
		t.Fatal(err)
	}
	open, err := breaker.New(options)
	if err != nil {
		t.Fatal(err)
	}
	open.Trip()
	alloctest.Check(t,
		alloctest.Case{Name: "Do/success", Run: func() { _ = closed.Do(ctx, benchSucceed) }},
		alloctest.Case{Name: "Do/failure", Run: func() { _ = closed.Do(ctx, benchFail) }},
		alloctest.Case{Name: "Do/open", Run: func() { _ = open.Do(ctx, benchSucceed) }},
		alloctest.Case{Name: "State", Run: func() { _ = closed.State() }},
		alloctest.Case{Name: "Snapshot", Run: func() { _ = closed.Snapshot() }},
		alloctest.Case{Name: "FailureCount", Run: func() { _ = closed.FailureCount() }},
		alloctest.Case{Name: "Reset", Run: func() { closed.Reset() }},
	)
}
