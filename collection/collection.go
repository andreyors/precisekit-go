// Package collection ports the array helpers of precisekit that the slices and maps packages
// lack. Values are identified as JavaScript's Set does: NaN equals NaN, -0 is 0, and maps
// and slices are equal only to themselves.
package collection

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"unsafe"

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
	// special is whether a value of T may be a NaN, a zero or a reference.
	special bool
	seen    map[T]struct{}
	refs    map[ref]struct{}
	nan     bool
}

// ref is what tells apart maps and slices, which JavaScript compares by reference.
type ref struct {
	pointer unsafe.Pointer
	length  int
	kind    reflect.Type
}

func newSet[T comparable](size int) *set[T] {
	return &set[T]{special: special[T](), seen: make(map[T]struct{}, size)}
}

// special reports whether values of T may need the care that plain tells them apart for.
// It is asked once per call, so that the other types cost no check per value.
func special[T comparable]() bool {
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Float32, reflect.Float64, reflect.Interface, reflect.Struct, reflect.Array:
		return true
	}
	return false
}

// plain reports whether v is of a type that needs no special care: comparable, and not a
// float. Deciding it does not allocate, unlike asking reflect.
func plain[T comparable](v T) bool {
	switch any(v).(type) {
	case nil, string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, uintptr:
		return true
	}
	return false
}

func isNaN[T comparable](v T) bool {
	if plain(v) {
		return false
	}
	switch f := any(v).(type) {
	case float64:
		return math.IsNaN(f)
	case float32:
		return math.IsNaN(float64(f))
	}
	r := reflect.ValueOf(v)
	return r.CanFloat() && math.IsNaN(r.Float())
}

// add reports whether v was new.
func (s *set[T]) add(v T) bool { return s.look(v, true) }

func (s *set[T]) has(v T) bool { return !s.look(v, false) }

// look reports whether v is absent, and stores it if asked to.
func (s *set[T]) look(v T, store bool) (absent bool) {
	if s.special && !plain(v) {
		switch f := any(v).(type) {
		case float64:
			if math.IsNaN(f) {
				return s.lookNaN(store)
			}
		case float32:
			if math.IsNaN(float64(f)) {
				return s.lookNaN(store)
			}
		default:
			switch r := reflect.ValueOf(v); {
			case r.CanFloat() && math.IsNaN(r.Float()):
				return s.lookNaN(store)
			case !r.Comparable():
				return s.lookRef(r, store)
			}
		}
	}
	_, found := s.seen[v]
	if !found && store {
		s.seen[v] = struct{}{}
	}
	return !found
}

// lookNaN is look for NaN, which equals only itself here.
func (s *set[T]) lookNaN(store bool) bool {
	absent := !s.nan
	s.nan = s.nan || store
	return absent
}

// lookRef is look for a value Go cannot compare. One without a reference, an empty slice
// included, equals nothing.
func (s *set[T]) lookRef(v reflect.Value, store bool) bool {
	if kind := v.Kind(); kind != reflect.Map && (kind != reflect.Slice || v.Cap() == 0) {
		return true
	}
	id := ref{pointer: v.UnsafePointer(), kind: v.Type()}
	if v.Kind() == reflect.Slice {
		id.length = v.Len()
	}
	_, found := s.refs[id]
	if !found && store {
		if s.refs == nil {
			s.refs = map[ref]struct{}{}
		}
		s.refs[id] = struct{}{}
	}
	return !found
}

// positiveZero turns -0 into 0, as storing it in a JavaScript Set does.
func positiveZero[T comparable](v T) T {
	if plain(v) {
		return v
	}
	switch f := any(v).(type) {
	case float64:
		if f == 0 {
			return any(float64(0)).(T)
		}
	case float32:
		if f == 0 {
			return any(float32(0)).(T)
		}
	default:
		if r := reflect.ValueOf(v); r.CanFloat() && r.Float() == 0 {
			return reflect.Zero(r.Type()).Interface().(T)
		}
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
			if s.special {
				v = positiveZero(v)
			}
			out = append(out, v)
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
			if seen.special {
				v = positiveZero(v)
			}
			out = append(out, v)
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
func Partition[T any](items []T, predicate func(T) bool) (pass, fail []T) {
	pass, fail = []T{}, []T{}
	for _, v := range items {
		if predicate(v) {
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

// CountBy counts the items of each key. As in all of CountBy, KeyBy and GroupBy, -0 is
// the key 0, and all NaN keys are one entry, which only ranging over the map can reach.
// A key that Go cannot hash, such as a slice in an any, panics.
func CountBy[T any, K comparable](items []T, key func(T) K) map[K]int {
	out := map[K]int{}
	care := special[K]()
	var nan K
	nans := 0
	for _, v := range items {
		if k := key(v); care && isNaN(k) {
			nan, nans = k, nans+1
		} else {
			if care {
				k = positiveZero(k)
			}
			out[k]++
		}
	}
	if nans > 0 {
		out[nan] = nans
	}
	return out
}

// KeyBy maps each key to its last item.
func KeyBy[T any, K comparable](items []T, key func(T) K) map[K]T {
	out := map[K]T{}
	care := special[K]()
	var nan K
	var last T
	found := false
	for _, v := range items {
		if k := key(v); care && isNaN(k) {
			nan, last, found = k, v, true
		} else {
			if care {
				k = positiveZero(k)
			}
			out[k] = v
		}
	}
	if found {
		out[nan] = last
	}
	return out
}

// GroupBy collects the items of each key in order.
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	out := map[K][]T{}
	care := special[K]()
	var nan K
	var group []T
	for _, v := range items {
		if k := key(v); care && isNaN(k) {
			nan, group = k, append(group, v)
		} else {
			if care {
				k = positiveZero(k)
			}
			out[k] = append(out[k], v)
		}
	}
	if group != nil {
		out[nan] = group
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
	// open holds the length of each list on the current path, to find the cycles that no
	// depth ends.
	open := map[*any]int{}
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
			previous, had := open[&inner[0]]
			if len(depth) == 0 {
				if had && previous == len(inner) {
					return fmt.Errorf("%w: the list contains itself", errs.ErrInvalidArgValue)
				}
				open[&inner[0]] = len(inner)
			}
			if err := walk(inner, level+1); err != nil {
				return err
			}
			if had {
				open[&inner[0]] = previous
			} else {
				delete(open, &inner[0])
			}
		}
		return nil
	}
	if err := walk(items, 0); err != nil {
		return nil, err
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

func checkLength(n float64) error {
	if n > maxRangeLength {
		return fmt.Errorf("%w: a range holds at most %d items", errs.ErrOutOfRange, maxRangeLength)
	}
	return nil
}

// powers are the powers of ten that a float64 holds exactly.
var powers = [...]float64{1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22}

// shortest splits the shortest text of f into digits times a power of ten.
func shortest(f float64) (digits int64, exponent int) {
	var buf [32]byte
	text := strconv.AppendFloat(buf[:0], f, 'e', -1, 64)
	i, fraction := 0, false
	for ; text[i] != 'e'; i++ {
		switch c := text[i]; c {
		case '-':
		case '.':
			fraction = true
		default:
			digits = digits*10 + int64(c-'0')
			if fraction {
				exponent--
			}
		}
	}
	sign := 1
	if text[i+1] == '-' {
		sign = -1
	}
	power := 0
	for _, c := range text[i+2:] {
		power = power*10 + int(c-'0')
	}
	if text[0] == '-' {
		digits = -digits
	}
	return digits, exponent + sign*power
}

// scaledRange is the decimal range counted in integers: start, end and step as multiples
// of one power of ten. It is ok only when every number involved is exact as a float64, so
// that one division rounds each item as the rational sum would be rounded.
func scaledRange(start, end, step float64) (out []float64, ok bool, err error) {
	var digits [3]int64
	var exponents [3]int
	scale := 0
	for i, f := range [...]float64{start, end, step} {
		digits[i], exponents[i] = shortest(f)
		if digits[i] != 0 {
			scale = max(scale, -exponents[i])
		}
	}
	if scale >= len(powers) {
		return nil, false, nil
	}
	for i, n := range digits {
		if n == 0 {
			continue
		}
		for range exponents[i] + scale {
			if n > maxSafeInteger/10 || n < -maxSafeInteger/10 {
				return nil, false, nil
			}
			n *= 10
		}
		if n > maxSafeInteger || n < -maxSafeInteger {
			return nil, false, nil
		}
		digits[i] = n
	}
	base, distance, delta := digits[0], digits[1]-digits[0], digits[2]
	if distance == 0 || (distance < 0) != (delta < 0) {
		return []float64{}, true, nil
	}
	// A remainder is at least one part in 2^53 of the step, far above what cutting the
	// quotient to divisionDigits digits drops, so it always counts one more item.
	count := distance / delta
	if distance%delta != 0 {
		count++
	}
	if err := checkLength(float64(count)); err != nil {
		return nil, true, err
	}
	out = make([]float64, count)
	for i := range out {
		out[i] = float64(base+int64(i)*delta) / powers[scale]
	}
	// An integer has no -0: the first item keeps the sign of start + increment*0.
	if start == 0 && math.Signbit(step) {
		out[0] = start
	}
	return out, true, nil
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
	if start == math.Trunc(start) && end == math.Trunc(end) && increment == math.Trunc(increment) {
		length := max(math.Ceil((end-start)/increment), 0)
		if err := checkLength(length); err != nil {
			return nil, err
		}
		out := make([]float64, int(length))
		for i := range out {
			// The conversion stops the compiler from fusing the two operations.
			out[i] = start + float64(float64(i)*increment)
		}
		return out, nil
	}
	if out, ok, err := scaledRange(start, end, increment); ok {
		return out, err
	}
	base, delta := decimal(start), decimal(increment)
	quotient := new(big.Rat).Sub(decimal(end), base)
	quotient.Quo(quotient, delta)
	if quotient.Sign() <= 0 {
		return []float64{}, nil
	}
	count := ceilQuotient(quotient)
	length, _ := count.Float64()
	if err := checkLength(length); err != nil {
		return nil, err
	}
	if out, ok := wideRange(start, increment, int(count.Int64())); ok {
		return out, nil
	}
	// A step or a start with more than 27 decimal places, or too large next to the other.
	out := make([]float64, count.Int64())
	sum := new(big.Rat).Set(base)
	for i := range out {
		out[i], _ = sum.Float64()
		sum.Add(sum, delta)
	}
	// A rational has no -0: the first item keeps the sign of start + increment*0.
	if start == 0 && math.Signbit(increment) {
		out[0] = start
	}
	return out, nil
}
