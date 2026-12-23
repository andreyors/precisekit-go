// Package collection ports the array helpers of precisekit that the slices and maps packages
// lack. Values are identified as JavaScript's Set does: NaN equals NaN and -0 is 0.
package collection

import (
	"fmt"
	"math"
	"math/big"
	"strconv"

	"github.com/andreyors/precisekit-go/errs"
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

func newSet[T comparable](size int) *set[T] { return &set[T]{seen: make(map[T]struct{}, size)} }

func isNaN[T comparable](v T) bool {
	switch f := any(v).(type) {
	case float64:
		return f != f
	case float32:
		return f != f
	}
	return false
}

func (s *set[T]) has(v T) bool {
	if isNaN(v) {
		return s.nan
	}
	_, ok := s.seen[v]
	return ok
}

// add reports whether v was new.
func (s *set[T]) add(v T) bool {
	if s.has(v) {
		return false
	}
	if isNaN(v) {
		s.nan = true
	} else {
		s.seen[v] = struct{}{}
	}
	return true
}

// positiveZero turns -0 into 0, as storing it in a JavaScript Set does.
func positiveZero[T comparable](v T) T {
	if f, ok := any(v).(float64); ok && f == 0 {
		return any(float64(0)).(T)
	}
	return v
}

func setOf[T comparable](items []T) *set[T] {
	s := newSet[T](len(items))
	for _, v := range items {
		s.add(v)
	}
	return s
}

// appendNew appends the values of items that s has not seen.
func appendNew[T comparable](out []T, s *set[T], items []T) []T {
	for _, v := range items {
		if s.add(v) {
			out = append(out, positiveZero(v))
		}
	}
	return out
}

// Unique returns the distinct values in order of first appearance.
func Unique[T comparable](items []T) []T { return appendNew([]T{}, newSet[T](len(items)), items) }

// UniqueBy keeps the first item of each key.
func UniqueBy[T any, K comparable](items []T, key func(T) K) []T {
	seen := newSet[K](len(items))
	out := []T{}
	for _, v := range items {
		if seen.add(key(v)) {
			out = append(out, v)
		}
	}
	return out
}

// Difference returns the items that are not in values.
func Difference[T comparable](items, values []T) []T {
	exclude := setOf(values)
	out := []T{}
	for _, v := range items {
		if !exclude.has(v) {
			out = append(out, v)
		}
	}
	return out
}

// Intersection returns the distinct items that are also in values.
func Intersection[T comparable](items, values []T) []T {
	include := setOf(values)
	seen := newSet[T](len(items))
	out := []T{}
	for _, v := range items {
		if include.has(v) && seen.add(v) {
			out = append(out, positiveZero(v))
		}
	}
	return out
}

// Union returns the distinct values of all lists.
func Union[T comparable](lists ...[]T) []T {
	seen := newSet[T](0)
	out := []T{}
	for _, items := range lists {
		out = appendNew(out, seen, items)
	}
	return out
}

// Partition splits items into those that pass and those that fail.
func Partition[T any](items []T, predicate func(T, int) bool) (pass, fail []T) {
	pass, fail = []T{}, []T{}
	for i, v := range items {
		if predicate(v, i) {
			pass = append(pass, v)
		} else {
			fail = append(fail, v)
		}
	}
	return pass, fail
}

// FindIndexes returns the indexes of the items that match.
func FindIndexes[T any](items []T, predicate func(T) bool) []int {
	out := []int{}
	for i, v := range items {
		if predicate(v) {
			out = append(out, i)
		}
	}
	return out
}

// CountBy counts the items of each key.
func CountBy[T any, K comparable](items []T, key func(T) K) map[K]int {
	out := map[K]int{}
	for _, v := range items {
		out[key(v)]++
	}
	return out
}

// KeyBy maps each key to its last item.
func KeyBy[T any, K comparable](items []T, key func(T) K) map[K]T {
	out := map[K]T{}
	for _, v := range items {
		out[key(v)] = v
	}
	return out
}

// GroupBy collects the items of each key in order.
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	out := map[K][]T{}
	for _, v := range items {
		k := key(v)
		out[k] = append(out[k], v)
	}
	return out
}

// Pair holds the items two lists have at one index.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Zip pairs the items of a and b up to the shorter length.
func Zip[A, B any](a []A, b []B) []Pair[A, B] {
	out := make([]Pair[A, B], min(len(a), len(b)))
	for i := range out {
		out[i] = Pair[A, B]{a[i], b[i]}
	}
	return out
}

// FlattenDeep splices nested []any values into one list, to any depth or to the given one.
// A list that contains itself is an error unless a depth stops the walk.
func FlattenDeep(items []any, depth ...int) ([]any, error) {
	limit := math.MaxInt
	if len(depth) > 0 {
		limit = depth[0]
	}
	out := []any{}
	// open holds the lists on the current path, to find cycles when no depth ends them.
	var open map[*any]int
	var walk func([]any, int) error
	walk = func(list []any, level int) error {
		for _, v := range list {
			inner, ok := v.([]any)
			if !ok || level >= limit {
				out = append(out, v)
				continue
			}
			if len(inner) == 0 {
				continue
			}
			if len(depth) == 0 {
				if n, onPath := open[&inner[0]]; onPath && n == len(inner) {
					return fmt.Errorf("%w: the list contains itself", errs.ErrInvalidArgValue)
				}
				if open == nil {
					open = map[*any]int{}
				}
				previous, had := open[&inner[0]]
				open[&inner[0]] = len(inner)
				if err := walk(inner, level+1); err != nil {
					return err
				}
				if had {
					open[&inner[0]] = previous
				} else {
					delete(open, &inner[0])
				}
				continue
			}
			if err := walk(inner, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	if len(items) > 0 {
		if len(depth) == 0 {
			open = map[*any]int{&items[0]: len(items)}
		}
		if err := walk(items, 0); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func finite(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: %s must be finite", errs.ErrInvalidNumber, name)
	}
	return nil
}

// decimal is the exact value of the shortest text of f, the number upstream computes with.
func decimal(f float64) *big.Rat {
	r, _ := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', -1, 64))
	return r
}

// ceilQuotient rounds a positive quotient up after cutting it to divisionDigits digits.
func ceilQuotient(q *big.Rat) *big.Int {
	whole, remainder := new(big.Int).QuoRem(q.Num(), q.Denom(), new(big.Int))
	if remainder.Sign() == 0 {
		return whole
	}
	if whole.Sign() > 0 {
		// Below half a unit of the last digit, the rounded quotient is the whole number.
		unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(divisionDigits-len(whole.String()))), nil)
		if new(big.Int).Lsh(new(big.Int).Mul(remainder, unit), 1).Cmp(q.Denom()) < 0 {
			return whole
		}
	}
	return whole.Add(whole, big.NewInt(1))
}

// Range counts from start towards end, excluding end. The step defaults to 1 or -1.
// Fractional arguments are added as decimals, so 0.1 three times is 0.3.
func Range(start, end float64, step ...float64) ([]float64, error) {
	increment := 1.0
	if end < start {
		increment = -1
	}
	if len(step) > 0 {
		increment = step[0]
	}
	for _, err := range []error{finite("start", start), finite("end", end), finite("step", increment)} {
		if err != nil {
			return nil, err
		}
	}
	if increment == 0 {
		return nil, fmt.Errorf("%w: step must not be 0", errs.ErrOutOfRange)
	}
	if math.Abs(start) > maxSafeInteger || math.Abs(end) > maxSafeInteger {
		return nil, fmt.Errorf("%w: start and end must not exceed 2^53 - 1", errs.ErrOutOfRange)
	}
	tooLong := func() error {
		return fmt.Errorf("%w: a range holds at most %d items", errs.ErrOutOfRange, maxRangeLength)
	}
	if start == math.Trunc(start) && end == math.Trunc(end) && increment == math.Trunc(increment) {
		length := max(math.Ceil((end-start)/increment), 0)
		if length > maxRangeLength {
			return nil, tooLong()
		}
		out := make([]float64, int(length))
		for i := range out {
			// The conversion stops the compiler from fusing the two operations.
			out[i] = start + float64(float64(i)*increment)
		}
		return out, nil
	}
	base, delta := decimal(start), decimal(increment)
	quotient := new(big.Rat).Sub(decimal(end), base)
	quotient.Quo(quotient, delta)
	if quotient.Sign() <= 0 {
		return []float64{}, nil
	}
	count := ceilQuotient(quotient)
	if count.Cmp(big.NewInt(maxRangeLength)) > 0 {
		return nil, tooLong()
	}
	out := make([]float64, count.Int64())
	sum := new(big.Rat).Set(base)
	for i := range out {
		out[i], _ = sum.Float64()
		sum.Add(sum, delta)
	}
	if start == 0 && len(out) > 0 {
		// A rational has no -0: the first item keeps the sign of start + increment*0.
		if math.Signbit(start) && math.Signbit(increment) {
			out[0] = start
		}
	}
	return out, nil
}
