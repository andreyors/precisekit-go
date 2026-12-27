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

func TestByCode(t *testing.T) {
	for code, want := range map[string]error{
		"ERR_INVALID_NUMBER":    errs.ErrInvalidNumber,
		"ERR_NOT_INTEGER":       errs.ErrNotInteger,
		"ERR_DIVISION_BY_ZERO":  errs.ErrDivisionByZero,
		"ERR_OVERFLOW":          errs.ErrOverflow,
		"ERR_UNDERFLOW":         errs.ErrUnderflow,
		"ERR_OUT_OF_RANGE":      errs.ErrOutOfRange,
		"ERR_PRECISION_LOSS":    errs.ErrPrecisionLoss,
		"ERR_INVALID_FORMAT":    errs.ErrInvalidFormat,
		"ERR_AMBIGUOUS_TIME":    errs.ErrAmbiguousTime,
		"ERR_NONEXISTENT_TIME":  errs.ErrNonexistentTime,
		"ERR_INVALID_ARG_TYPE":  errs.ErrInvalidArgType,
		"ERR_INVALID_ARG_VALUE": errs.ErrInvalidArgValue,
		"ERR_UNSAFE_KEY":        errs.ErrUnsafeKey,
		"ERR_TIMEOUT":           errs.ErrTimeout,
		"ERR_CIRCUIT_OPEN":      errs.ErrCircuitOpen,
		"":                      nil,
		"ERR_UNKNOWN":           nil,
		"err_overflow":          nil,
	} {
		if got := errs.ByCode(code); got != want {
			t.Errorf("ByCode(%q) = %v, want %v", code, got, want)
		}
	}
}
