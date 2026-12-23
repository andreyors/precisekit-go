// Package numeric is exact arithmetic ported from precisekit's math module.
package numeric

import "errors"

var (
	// ErrOutOfRange reports an argument outside the range a function accepts.
	ErrOutOfRange = errors.New("numeric: out of range")
	// ErrOverflow reports a value of 10^300000 or more in magnitude.
	ErrOverflow = errors.New("numeric: overflow")
)
