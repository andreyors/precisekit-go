// Package redact copies plain data with the values of sensitive fields replaced.
// Plain data is map[string]any, []any, time.Time, *big.Int, strings, numbers, booleans
// and nil. Anything else is an error, so that nothing is passed through unexamined.
package redact

import (
	"regexp"

	"unsafe"
)

// Options says which fields are sensitive. Keys or Patterns must be non-nil. Elements of
// a slice are fields too, named by their index.
type Options struct {
	Keys     []string
	Patterns []*regexp.Regexp
	// CaseSensitive makes Keys match exactly. Patterns are never affected.
	CaseSensitive bool
	// Replacement is the new value; nil means "[REDACTED]".
	Replacement *string
	// Mask, when set, gives the new value instead of Replacement.
	Mask func(value any, key string) string
}

type sliceID struct {
	first  *any
	length int
}

type copier struct {
	options Options
	keys    map[string]bool
	maps    map[unsafe.Pointer]map[string]any
	slices  map[sliceID][]any
}

func (c *copier) fold(key string) string {
	var r0 string
	return r0
}

func (c *copier) matches(key string) bool {
	var r0 bool
	return r0
}

func (c *copier) field(key string, value any) (any, error) {
	var r0 any
	var r1 error
	return r0, r1
}

func (c *copier) clone(value any) (any, error) {
	var r0 any
	var r1 error
	return r0, r1
}

// Fields returns a copy of value in which every sensitive field is replaced. Shared and
// cyclic references stay shared in the copy; value is not changed.
func Fields(value any, o Options) (any, error) {
	var r0 any
	var r1 error
	return r0, r1
}
