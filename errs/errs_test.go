package errs_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

func TestTimeoutIsADeadline(t *testing.T) {
	err := fmt.Errorf("%w: timed out after 1s", errs.ErrTimeout)
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, errs.ErrTimeout) {
		t.Errorf("%v is not both context.DeadlineExceeded and errs.ErrTimeout", err)
	}
	for _, other := range []error{context.Canceled, errs.ErrOutOfRange} {
		if errors.Is(err, other) {
			t.Errorf("%v is %v", err, other)
		}
	}
}
