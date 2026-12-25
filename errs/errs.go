// Package errs holds the errors the other packages report. There is one sentinel for each
// error code of precisekit; test for them with errors.Is.
package errs

import (
	"context"
	"errors"
)

var (
	ErrInvalidNumber         = errors.New("precisekit: invalid number")
	ErrNotInteger            = errors.New("precisekit: not an integer")
	ErrDivisionByZero        = errors.New("precisekit: division by zero")
	ErrOverflow              = errors.New("precisekit: overflow")
	ErrUnderflow             = errors.New("precisekit: underflow")
	ErrOutOfRange            = errors.New("precisekit: out of range")
	ErrPrecisionLoss         = errors.New("precisekit: precision loss")
	ErrInvalidFormat         = errors.New("precisekit: invalid format")
	ErrAmbiguousTime         = errors.New("precisekit: ambiguous time")
	ErrNonexistentTime       = errors.New("precisekit: nonexistent time")
	ErrInvalidArgType        = errors.New("precisekit: invalid argument type")
	ErrInvalidArgValue       = errors.New("precisekit: invalid argument value")
	ErrUnsafeKey             = errors.New("precisekit: unsafe key")
	ErrTimeout         error = timeout{} // also a context.DeadlineExceeded
	ErrCircuitOpen           = errors.New("precisekit: circuit open")
)

type timeout struct{}

func (timeout) Error() string        { return "precisekit: timeout" }
func (timeout) Is(target error) bool { return target == context.DeadlineExceeded }

// ErrNoResult is the failure of a callback or source that ended its goroutine instead of
// returning, as runtime.Goexit and t.FailNow do. precisekit has no code for it.
var ErrNoResult = errors.New("precisekit: ended without returning")

// The limits of a running operation, which precisekit reports as ERR_OUT_OF_RANGE.
var (
	ErrQueueFull         = errors.New("precisekit: queue full")
	ErrAttemptsExhausted = errors.New("precisekit: attempts exhausted")
)

var byCode = map[string]error{
	"ERR_INVALID_NUMBER":    ErrInvalidNumber,
	"ERR_NOT_INTEGER":       ErrNotInteger,
	"ERR_DIVISION_BY_ZERO":  ErrDivisionByZero,
	"ERR_OVERFLOW":          ErrOverflow,
	"ERR_UNDERFLOW":         ErrUnderflow,
	"ERR_OUT_OF_RANGE":      ErrOutOfRange,
	"ERR_PRECISION_LOSS":    ErrPrecisionLoss,
	"ERR_INVALID_FORMAT":    ErrInvalidFormat,
	"ERR_AMBIGUOUS_TIME":    ErrAmbiguousTime,
	"ERR_NONEXISTENT_TIME":  ErrNonexistentTime,
	"ERR_INVALID_ARG_TYPE":  ErrInvalidArgType,
	"ERR_INVALID_ARG_VALUE": ErrInvalidArgValue,
	"ERR_UNSAFE_KEY":        ErrUnsafeKey,
	"ERR_TIMEOUT":           ErrTimeout,
	"ERR_CIRCUIT_OPEN":      ErrCircuitOpen,
}

// ByCode returns the sentinel for a precisekit error code, or nil for an unknown code.
func ByCode(code string) error { return byCode[code] }
