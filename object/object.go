// Package object ports the object utilities of precisekit. A JavaScript plain object is a
// map[string]any, an array is a []any, and both null and undefined are nil. Keys that
// reach a prototype in JavaScript (__proto__, constructor, prototype) stay unsafe here:
// the data may be handed on to code where they matter.
//
// A map has no insertion order, so keys are walked as JavaScript walks an object whose keys
// were added in sorted order: array indexes first, by value, then the rest by UTF-16 units.
package object

import (
	"fmt"
	"maps"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
)

const (
	defaultDepth = 32
	maxDepth     = 100
	// maxIndexGap limits how many empty elements one Set creates over all levels, because a
	// Go slice, unlike a JavaScript array, allocates every element in between.
	maxIndexGap = 1 << 16
	// MaxRepeated limits how many differences and nested maps Diff visits again in pairs
	// of maps that it has walked before.
	MaxRepeated = 1 << 16
	// MaxCopied limits how many entries Unflatten copies, over all levels, from maps that
	// the input holds.
	MaxCopied = 1 << 16
)

func unsafeKey(key string) bool {
	return key == "__proto__" || key == "constructor" || key == "prototype"
}

// ident tells containers apart: two values with the same ident are the same container.
type ident struct {
	pointer uintptr
	length  int
}

func identOf(v reflect.Value) ident {
	id := ident{pointer: v.Pointer()}
	if v.Kind() == reflect.Slice {
		id.length = v.Len()
	}
	return id
}

// Pick copies the listed keys that m has.
func Pick[V any](m map[string]V, names ...string) map[string]V {
	out := map[string]V{}
	for _, k := range names {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}

// Omit copies m without the listed keys.
func Omit[V any](m map[string]V, names ...string) map[string]V {
	drop := make(map[string]bool, len(names))
	for _, k := range names {
		drop[k] = true
	}
	return PickBy(m, func(_ V, k string) bool { return !drop[k] })
}

// PickBy copies the entries the predicate accepts.
func PickBy[V any](m map[string]V, predicate func(V, string) bool) map[string]V {
	out := map[string]V{}
	for _, k := range jsdata.Keys(m) {
		if predicate(m[k], k) {
			out[k] = m[k]
		}
	}
	return out
}

// MapValues maps every value. Unsafe keys are left out.
func MapValues[V, R any](m map[string]V, fn func(V, string) R) map[string]R {
	out := map[string]R{}
	for _, k := range jsdata.Keys(m) {
		if !unsafeKey(k) {
			out[k] = fn(m[k], k)
		}
	}
	return out
}

// Clone copies every map and slice in v, keeping shared and cyclic references shared.
// Other values, pointers and structs included, are returned as they are, except *big.Int.
func Clone(v any) any {
	seen := map[ident]reflect.Value{}
	var clone func(reflect.Value) reflect.Value
	clone = func(v reflect.Value) reflect.Value {
		switch v.Kind() {
		case reflect.Interface:
			if v.IsNil() {
				return v
			}
			return clone(v.Elem())
		case reflect.Pointer:
			if n, ok := v.Interface().(*big.Int); ok && n != nil {
				return reflect.ValueOf(new(big.Int).Set(n))
			}
		case reflect.Map, reflect.Slice:
			if v.IsNil() {
				return v
			}
			id := identOf(v)
			if done, ok := seen[id]; ok && done.Type() == v.Type() {
				return done
			}
			if v.Kind() == reflect.Slice {
				out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
				seen[id] = out
				for i := range v.Len() {
					out.Index(i).Set(clone(v.Index(i)))
				}
				return out
			}
			out := reflect.MakeMapWithSize(v.Type(), v.Len())
			seen[id] = out
			for it := v.MapRange(); it.Next(); {
				out.SetMapIndex(it.Key(), clone(it.Value()))
			}
			return out
		}
		return v
	}
	if v == nil {
		return nil
	}
	return clone(reflect.ValueOf(v)).Interface()
}

// DeepMerge merges source into a copy of target. Maps merge key by key; every other value
// replaces what was there. Unsafe keys are dropped.
func DeepMerge(target, source map[string]any) (map[string]any, error) {
	open := map[uintptr]bool{}
	var merge func(target, source map[string]any) (map[string]any, error)
	merge = func(target, source map[string]any) (map[string]any, error) {
		out := map[string]any{}
		for _, from := range []map[string]any{target, source} {
			if len(from) == 0 {
				continue
			}
			id := reflect.ValueOf(from).Pointer()
			if open[id] {
				return nil, fmt.Errorf("%w: deepMerge inputs must not contain circular references", errs.ErrInvalidArgValue)
			}
			open[id] = true
			for _, k := range jsdata.Keys(from) {
				if unsafeKey(k) {
					continue
				}
				value := from[k]
				if child, ok := value.(map[string]any); ok {
					existing, _ := out[k].(map[string]any)
					merged, err := merge(existing, child)
					if err != nil {
						return nil, err
					}
					value = merged
				}
				out[k] = value
			}
			delete(open, id)
		}
		return out, nil
	}
	return merge(target, source)
}

// ParsePath splits "a.b[0]" into its keys.
func ParsePath(path string) []string {
	out := strings.FieldsFunc(path, func(r rune) bool { return r == '.' || r == '[' || r == ']' })
	if out == nil {
		return []string{}
	}
	return out
}

// own reads a property that v itself has, as Object.hasOwn sees it. Strings are indexed by
// UTF-16 units, as in JavaScript.
func own(v any, key string) (any, bool) {
	switch v := v.(type) {
	case map[string]any:
		child, ok := v[key]
		return child, ok
	case []any:
		if key == "length" {
			return len(v), true
		}
		if i, ok := jsdata.Index(key); ok && i < int64(len(v)) {
			return v[i], true
		}
	case string:
		units := utf16.Encode([]rune(v))
		if key == "length" {
			return len(units), true
		}
		if i, ok := jsdata.Index(key); ok && i < int64(len(units)) {
			return string(utf16.Decode(units[i : i+1])), true
		}
	}
	return nil, false
}

// Get returns the value at path, or fallback when the path does not exist.
func Get(v any, path []string, fallback any) any {
	for _, key := range path {
		child, ok := own(v, key)
		if !ok {
			return fallback
		}
		v = child
	}
	return v
}

// Has reports whether every key of path exists.
func Has(v any, path []string) bool {
	for _, key := range path {
		if _, isString := v.(string); isString {
			return false
		}
		child, ok := own(v, key)
		if !ok {
			return false
		}
		v = child
	}
	return len(path) > 0
}

// scalar reports whether v is what JavaScript calls a primitive.
func scalar(v any) bool {
	switch v.(type) {
	case nil, bool, string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, *big.Int:
		return true
	}
	return false
}

func checkWrite(v any, path []string) error {
	switch v.(type) {
	case map[string]any, []any:
	default:
		if v == nil || scalar(v) {
			return fmt.Errorf("%w: obj must be a map or a slice, received %T", errs.ErrInvalidArgType, v)
		}
	}
	if len(path) == 0 {
		return fmt.Errorf("%w: path must contain at least one key", errs.ErrInvalidArgValue)
	}
	if i := slices.IndexFunc(path, unsafeKey); i >= 0 {
		return fmt.Errorf("%w: path must not contain the unsafe key %q", errs.ErrUnsafeKey, path[i])
	}
	return nil
}

func crossing(path []string, depth int) error {
	at := strings.Join(path[:depth], ".")
	if at == "" {
		at = "(root)"
	}
	return fmt.Errorf("%w: path crosses a value that is no map or slice at %q", errs.ErrInvalidArgType, at)
}

// Set returns a copy of v with value written at path. Only the containers on the path are
// copied. Missing containers are created: a slice before an index, a map otherwise.
func Set(v any, path []string, value any) (any, error) {
	if err := checkWrite(v, path); err != nil {
		return nil, err
	}
	gapLeft := maxIndexGap
	var write func(node any, depth int) (any, error)
	write = func(node any, depth int) (any, error) {
		key := path[depth]
		i, isIndex := jsdata.Index(key)
		switch node.(type) {
		case map[string]any, []any:
		default:
			if !scalar(node) {
				return nil, crossing(path, depth)
			}
			node = map[string]any{}
			if isIndex {
				node = []any{}
			}
		}
		child := value
		if depth < len(path)-1 {
			existing, _ := own(node, key)
			var err error
			if child, err = write(existing, depth+1); err != nil {
				return nil, err
			}
		}
		if list, ok := node.([]any); ok {
			if !isIndex {
				return nil, fmt.Errorf("%w: a slice has no key %q", errs.ErrInvalidArgValue, key)
			}
			if gap := i - int64(len(list)); gap > 0 {
				if gap > int64(gapLeft) {
					return nil, fmt.Errorf("%w: index %s would create more than %d empty elements", errs.ErrOutOfRange, key, maxIndexGap)
				}
				gapLeft -= int(gap)
			}
			out := make([]any, max(len(list), int(i)+1))
			copy(out, list)
			out[i] = child
			return out, nil
		}
		m := node.(map[string]any)
		out := make(map[string]any, len(m)+1)
		for k, v := range m {
			out[k] = v
		}
		out[key] = child
		return out, nil
	}
	return write(v, 0)
}

// Delete returns a copy of v without the value at path. A slice element is removed, not
// left empty. A path that does not exist changes nothing.
func Delete(v any, path []string) (any, error) {
	if err := checkWrite(v, path); err != nil {
		return nil, err
	}
	var remove func(node any, depth int) (any, error)
	remove = func(node any, depth int) (any, error) {
		key := path[depth]
		switch node.(type) {
		case map[string]any, []any:
		default:
			return nil, crossing(path, depth)
		}
		next, ok := own(node, key)
		last := depth == len(path)-1
		if ok && !last && (next == nil || scalar(next)) {
			ok = false
		}
		if ok && !last {
			var err error
			if next, err = remove(next, depth+1); err != nil {
				return nil, err
			}
		}
		if list, isList := node.([]any); isList {
			out := slices.Clone(list)
			if !ok {
				return out, nil
			}
			i, isIndex := jsdata.Index(key)
			if !isIndex {
				return nil, fmt.Errorf("%w: the length of a slice cannot be deleted", errs.ErrInvalidArgType)
			}
			if last {
				return slices.Delete(out, int(i), int(i)+1), nil
			}
			out[i] = next
			return out, nil
		}
		m := node.(map[string]any)
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[k] = v
		}
		switch {
		case !ok:
		case last:
			delete(out, key)
		default:
			out[key] = next
		}
		return out, nil
	}
	return remove(v, 0)
}

// number is the exact value of a Go number; nan is set instead for NaN.
func number(v any) (n *big.Float, nan, ok bool) {
	r := reflect.ValueOf(v)
	switch {
	case r.CanInt():
		return new(big.Float).SetInt64(r.Int()), false, true
	case r.CanUint():
		return new(big.Float).SetUint64(r.Uint()), false, true
	case r.CanFloat():
		f := r.Float()
		if math.IsNaN(f) {
			return nil, true, true
		}
		return big.NewFloat(f), false, true
	}
	return nil, false, false
}

// Equal compares deeply. Numbers of any Go type are one kind, as in JavaScript, and NaN
// equals NaN; *big.Int stands for bigint and equals only another *big.Int.
func Equal(a, b any) bool {
	seen := map[[2]ident]bool{}
	var equal func(a, b any) bool
	equal = func(a, b any) bool {
		if x, xNaN, ok := number(a); ok {
			y, yNaN, ok := number(b)
			return ok && xNaN == yNaN && (xNaN || x.Cmp(y) == 0)
		}
		if a == nil || b == nil {
			return a == nil && b == nil
		}
		x, y := reflect.ValueOf(a), reflect.ValueOf(b)
		if x.Type() != y.Type() {
			return false
		}
		switch a := a.(type) {
		case time.Time:
			return a.Equal(b.(time.Time))
		case *regexp.Regexp:
			return a.String() == b.(*regexp.Regexp).String()
		case *big.Int:
			return a.Cmp(b.(*big.Int)) == 0
		}
		switch x.Kind() {
		case reflect.Map, reflect.Slice:
			if x.Len() != y.Len() {
				return false
			}
			pair := [2]ident{identOf(x), identOf(y)}
			if seen[pair] {
				return true
			}
			seen[pair] = true
			if x.Kind() == reflect.Slice {
				for i := range x.Len() {
					if !equal(x.Index(i).Interface(), y.Index(i).Interface()) {
						return false
					}
				}
				return true
			}
			for it := x.MapRange(); it.Next(); {
				other := y.MapIndex(it.Key())
				if !other.IsValid() || !equal(it.Value().Interface(), other.Interface()) {
					return false
				}
			}
			return true
		}
		return reflect.DeepEqual(a, b)
	}
	return equal(a, b)
}

// IsEmpty reports whether v is nil or an empty string, slice or map.
func IsEmpty(v any) bool {
	if v == nil {
		return true
	}
	switch r := reflect.ValueOf(v); r.Kind() {
	case reflect.String, reflect.Slice, reflect.Map:
		return r.Len() == 0
	}
	return false
}

// limits applies the defaults of the delimiter and depth options and checks the depth.
func limits(delimiter string, depth int) (string, int, error) {
	if delimiter == "" {
		delimiter = "."
	}
	if depth == 0 {
		depth = defaultDepth
	}
	if depth < 1 || depth > maxDepth {
		return "", 0, fmt.Errorf("%w: MaxDepth must be from 1 through %d, received %d", errs.ErrOutOfRange, maxDepth, depth)
	}
	return delimiter, depth, nil
}

func join(prefix, delimiter, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + delimiter + key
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
	delimiter, limit, err := limits(o.Delimiter, o.MaxDepth)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	open := map[ident]bool{}
	var visit func(node any, prefix string, depth int) error
	put := func(value any, key string, depth int) error {
		_, isMap := value.(map[string]any)
		_, isList := value.([]any)
		if depth < limit && (isMap || o.Arrays && isList) {
			return visit(value, key, depth+1)
		}
		out[key] = value
		return nil
	}
	visit = func(node any, prefix string, depth int) error {
		id := identOf(reflect.ValueOf(node))
		if open[id] {
			return fmt.Errorf("%w: obj must not contain circular references", errs.ErrInvalidArgValue)
		}
		open[id] = true
		defer delete(open, id)
		if list, ok := node.([]any); ok {
			if len(list) == 0 || depth >= limit {
				out[prefix] = list
				return nil
			}
			for i, value := range list {
				if err := put(value, join(prefix, delimiter, strconv.Itoa(i)), depth); err != nil {
					return err
				}
			}
			return nil
		}
		m := node.(map[string]any)
		if len(m) == 0 && prefix != "" {
			out[prefix] = map[string]any{}
			return nil
		}
		for _, k := range jsdata.Keys(m) {
			if unsafeKey(k) {
				continue
			}
			if err := put(m[k], join(prefix, delimiter, k), depth); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(m, "", 0); err != nil {
		return nil, err
	}
	return out, nil
}

// UnflattenOptions configures Unflatten. The zero value uses "." and a depth of 32.
type UnflattenOptions struct {
	Delimiter string
	MaxDepth  int
}

// Unflatten rebuilds nested maps from joined keys. A map that the input holds as a value
// is copied before another key writes into it; m is not changed. More than MaxCopied
// copied entries is errs.ErrOutOfRange.
func Unflatten(m map[string]any, o UnflattenOptions) (map[string]any, error) {
	delimiter, limit, err := limits(o.Delimiter, o.MaxDepth)
	if err != nil {
		return nil, err
	}
	root := map[string]any{}
	// The maps made here; only these are written into.
	made := map[uintptr]bool{}
	copied := 0
	for _, full := range jsdata.Keys(m) {
		parts := strings.Split(full, delimiter)
		if len(parts) > limit+1 {
			return nil, fmt.Errorf("%w: key %q exceeds MaxDepth %d", errs.ErrOutOfRange, full, limit)
		}
		if i := slices.IndexFunc(parts, unsafeKey); i >= 0 {
			return nil, fmt.Errorf("%w: key %q must not contain the unsafe segment %q", errs.ErrUnsafeKey, full, parts[i])
		}
		conflict := fmt.Errorf("%w: conflicting path at %q", errs.ErrInvalidArgValue, full)
		cursor := root
		for _, part := range parts[:len(parts)-1] {
			existing, has := cursor[part]
			next, isMap := existing.(map[string]any)
			if has && !isMap {
				return nil, conflict
			}
			if next == nil || !made[reflect.ValueOf(next).Pointer()] {
				if copied += len(next); copied > MaxCopied {
					return nil, fmt.Errorf("%w: key %q needs more than %d entries copied from maps of the input", errs.ErrOutOfRange, full, MaxCopied)
				}
				clone := make(map[string]any, len(next)+1)
				maps.Copy(clone, next)
				made[reflect.ValueOf(clone).Pointer()] = true
				cursor[part], next = clone, clone
			}
			cursor = next
		}
		leaf := parts[len(parts)-1]
		if _, isMap := cursor[leaf].(map[string]any); isMap {
			return nil, conflict
		}
		cursor[leaf] = m[full]
	}
	return root, nil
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
// down to MaxDepth; everything else with Equal. Unsafe keys are ignored. A change in a pair
// of maps that several paths share is reported under each of them, a cycle once per path.
// Each pair is compared once. Visiting its differences and nested maps again is limited to
// MaxRepeated in all; past that, inputs that are not Equal give errs.ErrOutOfRange.
func Diff(before, after map[string]any, o DiffOptions) ([]Change, error) {
	delimiter, limit, err := limits(o.Delimiter, o.MaxDepth)
	if err != nil {
		return nil, err
	}
	changes := []Change{}
	// entry is a key of a pair of maps that differs or leads to two maps.
	type entry struct {
		key      string
		kind     Kind
		old, now any
		nested   bool
	}
	// visit is what is known of a pair of maps after its first walk.
	type visit struct {
		open, clean bool
		entries     []entry
	}
	seen := map[[2]uintptr]*visit{}
	// atLimit keeps the result of Equal for the pairs found at MaxDepth.
	atLimit := map[[2]uintptr]bool{}
	pairOf := func(left, right map[string]any) [2]uintptr {
		return [2]uintptr{reflect.ValueOf(left).Pointer(), reflect.ValueOf(right).Pointer()}
	}
	compare := func(left, right map[string]any) []entry {
		var all []string
		for k := range left {
			if !unsafeKey(k) {
				all = append(all, k)
			}
		}
		for k := range right {
			if _, ok := left[k]; !ok && !unsafeKey(k) {
				all = append(all, k)
			}
		}
		slices.SortFunc(all, jsdata.Compare)
		var entries []entry
		for _, k := range all {
			old, inLeft := left[k]
			now, inRight := right[k]
			switch {
			case !inLeft:
				entries = append(entries, entry{key: k, kind: Added, now: now})
			case !inRight:
				entries = append(entries, entry{key: k, kind: Removed, old: old})
			default:
				oldMap, a := old.(map[string]any)
				newMap, b := now.(map[string]any)
				if a && b {
					if pair := pairOf(oldMap, newMap); pair[0] != pair[1] {
						entries = append(entries, entry{key: k, kind: Changed, old: old, now: now, nested: true})
					}
				} else if !Equal(old, now) {
					entries = append(entries, entry{key: k, kind: Changed, old: old, now: now})
				}
			}
		}
		return entries
	}
	repeated := 0
	// walk reports whether it stopped at a pair that is on the current path.
	var walk func(left, right map[string]any, prefix string, depth int) (bool, error)
	walk = func(left, right map[string]any, prefix string, depth int) (bool, error) {
		pair := pairOf(left, right)
		if pair[0] == pair[1] {
			return false, nil
		}
		at, again := seen[pair]
		switch {
		case !again:
			at = &visit{entries: compare(left, right)}
			seen[pair] = at
		case at.open:
			return true, nil
		case at.clean:
			return false, nil
		default:
			if repeated += len(at.entries); repeated > MaxRepeated {
				return false, fmt.Errorf("%w: maps shared by more than one path need more than %d repeated visits", errs.ErrOutOfRange, MaxRepeated)
			}
		}
		at.open = true
		defer func() { at.open = false }()
		start, cycle := len(changes), false
		for _, e := range at.entries {
			path := join(prefix, delimiter, e.key)
			if e.nested {
				oldMap, newMap := e.old.(map[string]any), e.now.(map[string]any)
				if depth < limit {
					cut, err := walk(oldMap, newMap, path, depth+1)
					if err != nil {
						return false, err
					}
					cycle = cycle || cut
					continue
				}
				child := pairOf(oldMap, newMap)
				same, known := atLimit[child]
				if !known {
					same = Equal(oldMap, newMap)
					atLimit[child] = same
				}
				if same {
					continue
				}
			}
			changes = append(changes, Change{Path: path, Kind: e.kind, Before: e.old, After: e.now})
		}
		// Nothing below differs, so later paths need not look.
		at.clean = !cycle && len(changes) == start
		return cycle, nil
	}
	if _, err := walk(before, after, "", 0); err != nil {
		// Equal inputs have no differences, however their maps are shared.
		if Equal(before, after) {
			return []Change{}, nil
		}
		return nil, err
	}
	return changes, nil
}
