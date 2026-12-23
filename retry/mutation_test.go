package retry_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/retry"
)

func TestBackoffEdges(t *testing.T) {
	bad := retry.DefaultBackoff()
	bad.Factor = math.Inf(-1)
	if _, err := retry.NewBackoff(bad); !errors.Is(err, errs.ErrInvalidNumber) {
		t.Errorf("Factor -Inf: %v, want ErrInvalidNumber", err)
	}

	// A cap that floating-point milliseconds cannot hold comes back exactly.
	const huge = time.Duration(1<<53 + 1)
	delay, err := retry.NewBackoff(retry.Backoff{Base: huge, Max: huge, Factor: 2})
	if err != nil {
		t.Fatal(err)
	}
	if d, err := delay(1, nil); err != nil || d != huge {
		t.Errorf("capped delay = %d, %v; want %d", d, err, huge)
	}
	if d, err := delay(-1, nil); !errors.Is(err, errs.ErrOutOfRange) || d != 0 {
		t.Errorf("count -1 = %v, %v; want 0 and ErrOutOfRange", d, err)
	}

	jittered := retry.DefaultBackoff()
	jittered.Jitter, jittered.Random = retry.FullJitter, func() float64 { return 1 }
	delay, err = retry.NewBackoff(jittered)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := delay(0, nil); !errors.Is(err, errs.ErrInvalidArgValue) || d != 0 {
		t.Errorf("Random 1 = %v, %v; want 0 and ErrInvalidArgValue", d, err)
	}
}
