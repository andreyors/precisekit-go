// Package jsonsafe parses JSON as precisekit does: the values JavaScript would see, with
// optional limits on size and depth and a policy for keys that reach a prototype there.
// To write JSON use encoding/json.
package jsonsafe

import (
	"encoding/json"
)

// ProtoPolicy says what Parse does with the keys __proto__, constructor and prototype.
type ProtoPolicy int

// The policies. Preserve, the zero value, keeps the keys as ordinary map keys.
const (
	Preserve ProtoPolicy = iota
	Strip
	Reject
)

// Options configures Parse. The zero value has no limits and keeps every key.
type Options struct {
	// MaxBytes limits the length of the text; 0 means no limit.
	MaxBytes int
	// MaxDepth limits how deep objects and arrays nest; nil means no limit and 0 allows
	// only a bare value.
	MaxDepth    *int
	ProtoPolicy ProtoPolicy
}

// Parse reads one JSON value into map[string]any, []any, string, float64, bool and nil.
// A number beyond float64 becomes an infinity, and the last of repeated keys wins.
func Parse(text string, o Options) (any, error) {
	var r0 any
	var r1 error
	return r0, r1
}

// container remembers the order of the members of an object or array, which decides
// which of two problems is reported.
type container struct {
	object   map[string]any // nil for an array
	keys     []string
	named    map[string]*container
	elements []*container
}

func build(d *json.Decoder) (any, *container, error) {
	var r0 any
	var r1 *container
	var r2 error
	return r0, r1, r2
}

// index reports whether JavaScript treats key as an array index, which it lists first.
func index(key string) (uint64, bool) {
	var r0 uint64
	var r1 bool
	return r0, r1
}

func propertyOrder(a, b string) int {
	var r0 int
	return r0
}

func inspect(root *container, o Options) error {
	var r0 error
	return r0
}
