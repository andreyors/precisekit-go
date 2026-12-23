// Package object ports the object utilities of precisekit. A JavaScript plain object is a
// map[string]any, an array is a []any, and both null and undefined are nil. Keys that
// reach a prototype in JavaScript (__proto__, constructor, prototype) stay unsafe here:
// the data may be handed on to code where they matter.
//
// A map has no insertion order, so keys are walked as JavaScript walks an object whose keys
// were added in sorted order: array indexes first, by value, then the rest by UTF-16 units.
package object

import (
	"math/big"
	"reflect"
)

const (
	defaultDepth = 32
	maxDepth     = 100
	// maxIndexGap limits how far past the end of a list Set writes, because a Go slice,
	// unlike a JavaScript array, allocates every element in between.
	maxIndexGap = 1 << 16
	maxIndex    = 1<<32 - 2
)

func unsafeKey(key string) bool {
	var r0 bool
	return r0
}

// index reads a canonical array index: "0" or digits without a leading zero.
func index(key string) (int, bool) {
	var r0 int
	var r1 bool
	return r0, r1
}

// keys lists the keys of m in the order JavaScript would walk them.
func keys[V any](m map[string]V) []string {
	var r0 []string
	return r0
}

// ident tells containers apart: two values with the same ident are the same container.
type ident struct {
	pointer uintptr
	length  int
}

func identOf(v reflect.Value) ident {
	var r0 ident
	return r0
}

// Pick copies the listed keys that m has.
func Pick[V any](m map[string]V, names ...string) map[string]V {
	var r0 map[string]V
	return r0
}

// Omit copies m without the listed keys.
func Omit[V any](m map[string]V, names ...string) map[string]V {
	var r0 map[string]V
	return r0
}

// PickBy copies the entries the predicate accepts.
func PickBy[V any](m map[string]V, predicate func(V, string) bool) map[string]V {
	var r0 map[string]V
	return r0
}

// MapValues maps every value. Unsafe keys are left out.
func MapValues[V, R any](m map[string]V, fn func(V, string) R) map[string]R {
	var r0 map[string]R
	return r0
}

// Clone copies every map and slice in v, keeping shared and cyclic references shared.
// Other values, pointers and structs included, are returned as they are, except *big.Int.
func Clone(v any) any {
	var r0 any
	return r0
}

// DeepMerge merges source into a copy of target. Maps merge key by key; every other value
// replaces what was there. Unsafe keys are dropped.
func DeepMerge(target, source map[string]any) (map[string]any, error) {
	var r0 map[string]any
	var r1 error
	return r0, r1
}

// ParsePath splits "a.b[0]" into its keys.
func ParsePath(path string) []string {
	var r0 []string
	return r0
}

// own reads a property that v itself has, as Object.hasOwn sees it. Strings are indexed by
// UTF-16 units, as in JavaScript.
func own(v any, key string) (any, bool) {
	var r0 any
	var r1 bool
	return r0, r1
}

// Get returns the value at path, or fallback when the path does not exist.
func Get(v any, path []string, fallback any) any {
	var r0 any
	return r0
}

// Has reports whether every key of path exists.
func Has(v any, path []string) bool {
	var r0 bool
	return r0
}

// scalar reports whether v is what JavaScript calls a primitive.
func scalar(v any) bool {
	var r0 bool
	return r0
}

func checkWrite(v any, path []string) error {
	var r0 error
	return r0
}

func crossing(path []string, depth int) error {
	var r0 error
	return r0
}

// Set returns a copy of v with value written at path. Only the containers on the path are
// copied. Missing containers are created: a slice before an index, a map otherwise.
func Set(v any, path []string, value any) (any, error) {
	var r0 any
	var r1 error
	return r0, r1
}

// Delete returns a copy of v without the value at path. A slice element is removed, not
// left empty. A path that does not exist changes nothing.
func Delete(v any, path []string) (any, error) {
	var r0 any
	var r1 error
	return r0, r1
}

// number is the exact value of a Go number; nan is set instead for NaN.
func number(v any) (n *big.Float, nan, ok bool) {
	var r0 *big.Float
	var r1 bool
	var r2 bool
	return r0, r1, r2
}

// Equal compares deeply. Numbers of any Go type are one kind, as in JavaScript, and NaN
// equals NaN; *big.Int stands for bigint and equals only another *big.Int.
func Equal(a, b any) bool {
	var r0 bool
	return r0
}

// IsEmpty reports whether v is nil or an empty string, slice or map.
func IsEmpty(v any) bool {
	var r0 bool
	return r0
}

// limits applies the defaults of the delimiter and depth options and checks the depth.
func limits(delimiter string, depth int) (string, int, error) {
	var r0 string
	var r1 int
	var r2 error
	return r0, r1, r2
}

func join(prefix, delimiter, key string) string {
	var r0 string
	return r0
}

// FlattenOptions configures Flatten. The zero value uses "." and a depth of 32.
type FlattenOptions struct {
	Delimiter string
	MaxDepth  int
	// Arrays flattens slices into keys too.
	Arrays bool
}

// Flatten turns nested maps into one map with joined keys. Unsafe keys are dropped.
func Flatten(m map[string]any, o FlattenOptions) (map[string]any, error) {
	var r0 map[string]any
	var r1 error
	return r0, r1
}

// UnflattenOptions configures Unflatten. The zero value uses "." and a depth of 32.
type UnflattenOptions struct {
	Delimiter string
	MaxDepth  int
}

// Unflatten rebuilds nested maps from joined keys. As upstream does, it writes into a map
// that the input holds as a value when another key leads into it.
func Unflatten(m map[string]any, o UnflattenOptions) (map[string]any, error) {
	var r0 map[string]any
	var r1 error
	return r0, r1
}

// Kind says how a key differs.
type Kind string

// The kinds of change.
const (
	Added   Kind = "added"
	Removed Kind = "removed"
	Changed Kind = "changed"
)

// Change is one difference. Before is unset for Added and After for Removed.
type Change struct {
	Path          string
	Kind          Kind
	Before, After any
}

// DiffOptions configures Diff. The zero value uses "." and a depth of 32.
type DiffOptions struct {
	Delimiter string
	MaxDepth  int
}

// Diff lists the differences between two maps, by key. Nested maps are compared key by key
// down to MaxDepth; everything else with Equal. Unsafe keys are ignored.
func Diff(before, after map[string]any, o DiffOptions) ([]Change, error) {
	var r0 []Change
	var r1 error
	return r0, r1
}
