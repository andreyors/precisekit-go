// Package collection ports the array helpers of precisekit that the slices and maps packages
// lack. Values are identified as JavaScript's Set does: NaN equals NaN and -0 is 0.
package collection

import (
	"math/big"
)

const (
	maxRangeLength = 10_000_000
	maxSafeInteger = 1<<53 - 1
	// divisionDigits is the number of significant digits upstream keeps when it counts the
	// items of a decimal range.
	divisionDigits = 40
)

// set remembers values as JavaScript's Set does.
type set[T comparable] struct {
	seen map[T]struct{}
	nan  bool
}

func newSet[T comparable](size int) *set[T] {
	var r0 *set[T]
	return r0
}

func isNaN[T comparable](v T) bool {
	var r0 bool
	return r0
}

func (s *set[T]) has(v T) bool {
	var r0 bool
	return r0
}

// add reports whether v was new.
func (s *set[T]) add(v T) bool {
	var r0 bool
	return r0
}

// positiveZero turns -0 into 0, as storing it in a JavaScript Set does.
func positiveZero[T comparable](v T) T {
	var r0 T
	return r0
}

func setOf[T comparable](items []T) *set[T] {
	var r0 *set[T]
	return r0
}

// appendNew appends the values of items that s has not seen.
func appendNew[T comparable](out []T, s *set[T], items []T) []T {
	var r0 []T
	return r0
}

// Unique returns the distinct values in order of first appearance.
func Unique[T comparable](items []T) []T {
	var r0 []T
	return r0
}

// UniqueBy keeps the first item of each key.
func UniqueBy[T any, K comparable](items []T, key func(T) K) []T {
	var r0 []T
	return r0
}

// Difference returns the items that are not in values.
func Difference[T comparable](items, values []T) []T {
	var r0 []T
	return r0
}

// Intersection returns the distinct items that are also in values.
func Intersection[T comparable](items, values []T) []T {
	var r0 []T
	return r0
}

// Union returns the distinct values of all lists.
func Union[T comparable](lists ...[]T) []T {
	var r0 []T
	return r0
}

// Partition splits items into those that pass and those that fail.
func Partition[T any](items []T, predicate func(T, int) bool) (pass, fail []T) {
	var r0 []T
	var r1 []T
	return r0, r1
}

// FindIndexes returns the indexes of the items that match.
func FindIndexes[T any](items []T, predicate func(T) bool) []int {
	var r0 []int
	return r0
}

// CountBy counts the items of each key.
func CountBy[T any, K comparable](items []T, key func(T) K) map[K]int {
	var r0 map[K]int
	return r0
}

// KeyBy maps each key to its last item.
func KeyBy[T any, K comparable](items []T, key func(T) K) map[K]T {
	var r0 map[K]T
	return r0
}

// GroupBy collects the items of each key in order.
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	var r0 map[K][]T
	return r0
}

// Pair holds the items two lists have at one index.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Zip pairs the items of a and b up to the shorter length.
func Zip[A, B any](a []A, b []B) []Pair[A, B] {
	var r0 []Pair[A, B]
	return r0
}

// FlattenDeep splices nested []any values into one list, to any depth or to the given one.
// A list that contains itself is an error unless a depth stops the walk.
func FlattenDeep(items []any, depth ...int) ([]any, error) {
	var r0 []any
	var r1 error
	return r0, r1
}

func finite(name string, v float64) error {
	var r0 error
	return r0
}

// decimal is the exact value of the shortest text of f, the number upstream computes with.
func decimal(f float64) *big.Rat {
	var r0 *big.Rat
	return r0
}

// ceilQuotient rounds a positive quotient up after cutting it to divisionDigits digits.
func ceilQuotient(q *big.Rat) *big.Int {
	var r0 *big.Int
	return r0
}

// Range counts from start towards end, excluding end. The step defaults to 1 or -1.
// Fractional arguments are added as decimals, so 0.1 three times is 0.3.
func Range(start, end float64, step ...float64) ([]float64, error) {
	var r0 []float64
	var r1 error
	return r0, r1
}
