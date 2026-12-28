// Package object ports the object utilities of precisekit. A JavaScript plain object is a
// map[string]any, an array is a []any, and both null and undefined are nil. Keys that
// reach a prototype in JavaScript (__proto__, constructor, prototype) stay unsafe here:
// the data may be handed on to code where they matter.
//
// A map has no insertion order, so keys are walked as JavaScript walks an object whose keys
// were added in sorted order: array indexes first, by value, then the rest by UTF-16 units.
package object

import (
	"bytes"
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
	"unsafe"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
)

const (
	defaultDepth = 32
	maxDepth     = 100
	// maxIndexGap limits how many empty elements one Set creates over all levels, because a
	// Go slice, unlike a JavaScript array, allocates every element in between.
	maxIndexGap = 1 << 16
	// MaxWork limits what one Diff or Flatten does, in units of one key or element looked
	// at or one byte of path text built. Some hundred thousand values, or 150,000 differences,
	// fit.
	MaxWork = 1 << 24
	// MaxNesting limits how deeply Equal and Diff follow one value: each container,
	// pointer, interface or struct inside another is one level. It bounds the stack.
	MaxNesting = 20_000
	// diffCost and flattenCost are the units of one map pair or difference, and of one
	// flattened value, which each allocate.
	diffCost    = 64
	flattenCost = 16
	// lookupCost is the units of one map key, which is hashed, sorted or both.
	lookupCost = 4
	// elementCost is the units, beside its size, of one element copied out of a typed
	// container.
	elementCost = 16
	// MaxCopied limits how many entries Unflatten copies again, over all levels, from maps
	// that the input holds under more than one key.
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
	out := make(map[string]R, len(m))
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
	var c cloner
	return c.value(v)
}

// cloner remembers the copies Clone made. The containers of decoded JSON are copied
// without reflection; every other map and slice goes through it.
type cloner struct {
	maps      map[uintptr]map[string]any
	slices    map[element][]any
	reflected map[ident]reflect.Value
}

// element tells slices apart, as ident does.
type element struct {
	first  *any
	length int
}

func (c *cloner) value(v any) any {
	switch v := v.(type) {
	case nil, bool, string, int, float64:
	case map[string]any:
		if v == nil {
			break
		}
		id := reflect.ValueOf(v).Pointer()
		if done, ok := c.maps[id]; ok {
			return done
		}
		if c.maps == nil {
			c.maps = map[uintptr]map[string]any{}
		}
		out := make(map[string]any, len(v))
		c.maps[id] = out
		for k, item := range v {
			out[k] = c.value(item)
		}
		return out
	case []any:
		if v == nil {
			break
		}
		if len(v) == 0 {
			return []any{}
		}
		id := element{&v[0], len(v)}
		if done, ok := c.slices[id]; ok {
			return done
		}
		if c.slices == nil {
			c.slices = map[element][]any{}
		}
		out := make([]any, len(v))
		c.slices[id] = out
		for i, item := range v {
			out[i] = c.value(item)
		}
		return out
	default:
		return c.reflect(reflect.ValueOf(v)).Interface()
	}
	return v
}

func (c *cloner) reflect(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		return reflect.ValueOf(c.value(v.Interface()))
	case reflect.Pointer:
		if n, ok := v.Interface().(*big.Int); ok && n != nil {
			return reflect.ValueOf(new(big.Int).Set(n))
		}
	case reflect.Map, reflect.Slice:
		if v.IsNil() {
			return v
		}
		if t := v.Type(); t == reflect.TypeFor[map[string]any]() || t == reflect.TypeFor[[]any]() {
			return reflect.ValueOf(c.value(v.Interface()))
		}
		id := identOf(v)
		if done, ok := c.reflected[id]; ok && done.Type() == v.Type() {
			return done
		}
		if c.reflected == nil {
			c.reflected = map[ident]reflect.Value{}
		}
		if v.Kind() == reflect.Slice {
			out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			c.reflected[id] = out
			for i := range v.Len() {
				out.Index(i).Set(c.reflect(v.Index(i)))
			}
			return out
		}
		out := reflect.MakeMapWithSize(v.Type(), v.Len())
		c.reflected[id] = out
		for it := v.MapRange(); it.Next(); {
			out.SetMapIndex(it.Key(), c.reflect(it.Value()))
		}
		return out
	}
	return v
}

// DeepMerge merges source into a copy of target. Maps merge key by key; every other value
// replaces what was there. Unsafe keys are dropped.
func DeepMerge(target, source map[string]any) (map[string]any, error) {
	open := map[uintptr]bool{}
	// The keys of a map are walked in no order: neither the result nor the one error
	// depends on it.
	var merge func(target, source map[string]any) (map[string]any, error)
	merge = func(target, source map[string]any) (map[string]any, error) {
		out := make(map[string]any, max(len(target), len(source)))
		for _, from := range [...]map[string]any{target, source} {
			if len(from) == 0 {
				continue
			}
			id := reflect.ValueOf(from).Pointer()
			if open[id] {
				return nil, fmt.Errorf("%w: deepMerge inputs must not contain circular references", errs.ErrInvalidArgValue)
			}
			open[id] = true
			for k, value := range from {
				if unsafeKey(k) {
					continue
				}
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

// ParsePath splits "a.b[0]" into its keys. They may share memory with path, as in package
// strings; strings.Clone keeps one without the rest.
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
		out := copyMap(m, key)
		out[key] = child
		return out, nil
	}
	return write(v, 0)
}

// copyMap copies m, with room for key.
func copyMap(m map[string]any, key string) map[string]any {
	if _, has := m[key]; has {
		return maps.Clone(m)
	}
	out := make(map[string]any, len(m)+1)
	maps.Copy(out, m)
	return out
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
		out := copyMap(m, key)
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

// exact is the value of a Go number, so that == compares numbers of different types.
type exact struct {
	negative, nan bool
	// whole is the magnitude of an integer that fits 64 bits; other holds the rest.
	whole uint64
	other float64
}

func number(r reflect.Value) (exact, bool) {
	switch {
	case r.CanInt():
		if n := r.Int(); n < 0 {
			return exact{negative: true, whole: -uint64(n)}, true
		}
		return exact{whole: uint64(r.Int())}, true
	case r.CanUint():
		return exact{whole: r.Uint()}, true
	case r.CanFloat():
		f := r.Float()
		switch {
		case math.IsNaN(f):
			return exact{nan: true}, true
		case f != math.Trunc(f) || math.Abs(f) >= 1<<64:
			return exact{other: f}, true
		}
		return exact{negative: f < 0, whole: uint64(math.Abs(f))}, true
	}
	return exact{}, false
}

// Equal compares deeply. Numbers of any Go type are one kind, as in JavaScript, and NaN
// equals NaN; *big.Int stands for bigint and equals only another *big.Int. Values nested
// deeper than MaxNesting are not equal.
func Equal(a, b any) bool {
	budget := quickValues
	if equal, decided := quickEqual(a, b, 0, &budget); decided {
		return equal
	}
	work := math.MaxInt
	return equalWithin(a, b, &work)
}

// What quickEqual looks at before it leaves a value to equalWithin, which remembers the
// pairs it compared and so ends on cycles and on widely shared containers.
const (
	quickValues = 1 << 18
	quickDepth  = 100
)

// quickEqual compares the types of decoded JSON and int without remembering anything. It
// does not decide for other types, nor beyond its bounds.
func quickEqual(a, b any, depth int, budget *int) (equal, decided bool) {
	if *budget--; *budget < 0 || depth > quickDepth {
		return false, false
	}
	switch a := a.(type) {
	case nil:
		return b == nil, true
	case string:
		if b, ok := b.(string); ok {
			*budget -= min(len(a), len(b)) / 64
			return a == b, true
		}
	case bool:
		if b, ok := b.(bool); ok {
			return a == b, true
		}
	case int:
		if b, ok := b.(int); ok {
			return a == b, true
		}
	case float64:
		if b, ok := b.(float64); ok {
			return a == b || math.IsNaN(a) && math.IsNaN(b), true
		}
	case []any:
		if b, ok := b.([]any); ok {
			if len(a) != len(b) {
				return false, true
			}
			for i := range a {
				if equal, decided := quickEqual(a[i], b[i], depth+1, budget); !equal {
					return false, decided
				}
			}
			return true, true
		}
	case map[string]any:
		if b, ok := b.(map[string]any); ok {
			if len(a) != len(b) {
				return false, true
			}
			for k, v := range a {
				*budget -= len(k) / 64
				other, ok := b[k]
				if !ok {
					return false, true
				}
				if equal, decided := quickEqual(v, other, depth+1, budget); !equal {
					return false, decided
				}
			}
			return true, true
		}
	}
	return false, false
}

// equalWithin is Equal that takes one unit of work for every value it compares, and more
// for long text, for each pair of containers and for what it allocates. It gives up,
// leaving work negative, when there is none left or a value nests too deeply.
func equalWithin(a, b any, work *int) bool {
	var seen map[[2]ident]bool
	// first reports that the two containers have not been compared before.
	first := func(a, b any) bool {
		pair := [2]ident{identOf(reflect.ValueOf(a)), identOf(reflect.ValueOf(b))}
		if seen[pair] {
			return false
		}
		if seen == nil {
			seen = map[[2]ident]bool{}
		}
		seen[pair] = true
		*work -= diffCost
		return true
	}
	var equal func(a, b any) bool
	depth := 0
	// element compares two elements of typed containers. Numbers need no allocation.
	element := func(x, y reflect.Value) bool {
		if n, ok := number(x); ok {
			*work--
			m, _ := number(y)
			return *work >= 0 && n == m
		}
		*work -= elementCost + int(x.Type().Size())
		return equal(x.Interface(), y.Interface())
	}
	equal = func(a, b any) bool {
		if *work--; *work < 0 {
			return false
		}
		if depth++; depth > MaxNesting {
			*work = -1
			return false
		}
		defer func() { depth-- }()
		// The types of decoded JSON and int are compared without allocating.
		switch a := a.(type) {
		case string:
			if b, ok := b.(string); ok {
				*work -= min(len(a), len(b)) / 64
				return a == b
			}
		case bool:
			if b, ok := b.(bool); ok {
				return a == b
			}
		case int:
			if b, ok := b.(int); ok {
				return a == b
			}
		case float64:
			if b, ok := b.(float64); ok {
				return a == b || math.IsNaN(a) && math.IsNaN(b)
			}
		case []any:
			if b, ok := b.([]any); ok {
				if len(a) != len(b) {
					return false
				}
				if !first(a, b) {
					return true
				}
				for i := range a {
					if !equal(a[i], b[i]) {
						return false
					}
				}
				return true
			}
		case map[string]any:
			if b, ok := b.(map[string]any); ok {
				if len(a) != len(b) {
					return false
				}
				if !first(a, b) {
					return true
				}
				for k, v := range a {
					*work -= lookupCost + len(k)/64
					if other, ok := b[k]; !ok || !equal(v, other) {
						return false
					}
				}
				return true
			}
		}
		// The commonest typed slices are compared without reflection, for the same work.
		// first gets a and b themselves: boxing the slices again would allocate.
		switch x := a.(type) {
		case []byte:
			if y, ok := b.([]byte); ok {
				return len(x) == len(y) && (!first(a, b) || equalBytes(x, y, work))
			}
		case []int:
			if y, ok := b.([]int); ok {
				return len(x) == len(y) && (!first(a, b) || equalInts(x, y, work))
			}
		case []string:
			if y, ok := b.([]string); ok {
				return len(x) == len(y) && (!first(a, b) || equalStrings(x, y, depth, work))
			}
		}
		if a == nil || b == nil {
			return a == nil && b == nil
		}
		x, y := reflect.ValueOf(a), reflect.ValueOf(b)
		if n, ok := number(x); ok {
			m, ok := number(y)
			return ok && n == m
		}
		if x.Type() != y.Type() {
			return false
		}
		switch a := a.(type) {
		case time.Time:
			return a.Equal(b.(time.Time))
		case *regexp.Regexp:
			b := b.(*regexp.Regexp)
			if a == nil || b == nil {
				return a == b
			}
			*work -= len(a.String()) / 64
			return a.String() == b.String()
		case *big.Int:
			b := b.(*big.Int)
			if a == nil || b == nil {
				return a == b
			}
			*work -= len(a.Bits())
			return a.Cmp(b) == 0
		}
		switch x.Kind() {
		case reflect.Map, reflect.Slice:
			if x.Len() != y.Len() {
				return false
			}
			if !first(a, b) {
				return true
			}
			if x.Kind() == reflect.Slice {
				for i := range x.Len() {
					if !element(x.Index(i), y.Index(i)) {
						return false
					}
				}
				return true
			}
			for it := x.MapRange(); it.Next(); {
				if *work -= entryCost(it, work); *work < 0 {
					return false
				}
				other := y.MapIndex(it.Key())
				if !other.IsValid() || !element(it.Value(), other) {
					return false
				}
			}
			return true
		}
		return deepEqualWithin(x, y, depth, work)
	}
	return equal(a, b)
}

// equalBytes compares two byte slices of one length, for one unit of work a byte.
func equalBytes(a, b []byte, work *int) bool {
	if len(a) <= *work && bytes.Equal(a, b) {
		*work -= len(a)
		return true
	}
	// Byte by byte, to stop where the work or the equality ends.
	for i := range a {
		if *work--; *work < 0 || a[i] != b[i] {
			return false
		}
	}
	return true
}

// equalInts compares two int slices of one length, for one unit of work an element.
func equalInts(a, b []int, work *int) bool {
	b = b[:len(a)]
	for i := range a {
		if *work--; *work < 0 || a[i] != b[i] {
			return false
		}
	}
	return true
}

// equalStrings compares the elements of two string slices of one length, at the depth of
// the slices, for the work that comparing each as a value of its own takes.
func equalStrings(a, b []string, depth int, work *int) bool {
	b = b[:len(a)]
	for i := range a {
		*work -= elementCost + int(unsafe.Sizeof(a[i])) + 1
		if *work < 0 {
			return false
		}
		if depth >= MaxNesting {
			*work = -1
			return false
		}
		*work -= min(len(a[i]), len(b[i])) / 64
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// entryCost is the units of one entry of a typed map: reflection copies the key and both
// values. The text inside the key, which is hashed and compared, is taken from work.
func entryCost(it *reflect.MapIter, work *int) int {
	key := it.Key()
	spendText(key, 0, work)
	return diffCost + int(key.Type().Size()+it.Value().Type().Size())
}

// spendText takes the work of the text in a map key, however it is wrapped.
func spendText(key reflect.Value, depth int, work *int) {
	if depth > MaxNesting {
		*work = -1
	}
	if *work < 0 {
		return
	}
	switch key.Kind() {
	case reflect.String:
		*work -= key.Len() / 64
	case reflect.Interface:
		if !key.IsNil() {
			spendText(key.Elem(), depth+1, work)
		}
	case reflect.Struct:
		for i := range key.NumField() {
			*work--
			spendText(key.Field(i), depth+1, work)
		}
	case reflect.Array:
		for i := range key.Len() {
			if *work--; *work < 0 {
				return
			}
			spendText(key.Index(i), depth+1, work)
		}
	}
}

// deepEqualWithin is reflect.DeepEqual that takes work as equalWithin does.
func deepEqualWithin(x, y reflect.Value, depth int, work *int) bool {
	type visit struct {
		x, y ident
		kind reflect.Type
	}
	seen := map[visit]bool{}
	var equal func(x, y reflect.Value) bool
	equal = func(x, y reflect.Value) bool {
		if *work--; *work < 0 || x.Type() != y.Type() {
			return false
		}
		if depth++; depth > MaxNesting {
			*work = -1
			return false
		}
		defer func() { depth-- }()
		switch x.Kind() {
		case reflect.Struct:
			for i := range x.NumField() {
				if !equal(x.Field(i), y.Field(i)) {
					return false
				}
			}
			return true
		case reflect.Array:
			for i := range x.Len() {
				if !equal(x.Index(i), y.Index(i)) {
					return false
				}
			}
			return true
		case reflect.String:
			*work -= min(x.Len(), y.Len()) / 64
			return x.String() == y.String()
		case reflect.Interface, reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func:
			if x.IsNil() || y.IsNil() {
				return x.IsNil() && y.IsNil()
			}
		default:
			return x.Equal(y)
		}
		switch x.Kind() {
		case reflect.Func:
			return false
		case reflect.Interface:
			return equal(x.Elem(), y.Elem())
		case reflect.Slice, reflect.Map:
			if x.Len() != y.Len() {
				return false
			}
		}
		pair := visit{identOf(x), identOf(y), x.Type()}
		if pair.x == pair.y || seen[pair] {
			return true
		}
		seen[pair] = true
		*work -= 2 * diffCost
		switch x.Kind() {
		case reflect.Pointer:
			return equal(x.Elem(), y.Elem())
		case reflect.Slice:
			for i := range x.Len() {
				if !equal(x.Index(i), y.Index(i)) {
					return false
				}
			}
			return true
		}
		for it := x.MapRange(); it.Next(); {
			if *work -= entryCost(it, work); *work < 0 {
				return false
			}
			other := y.MapIndex(it.Key())
			if !other.IsValid() || !equal(it.Value(), other) {
				return false
			}
		}
		return true
	}
	return equal(x, y)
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

// Flatten turns nested maps into one map with joined keys. Unsafe keys are dropped. More
// than MaxWork units, as long keys or widely shared maps need, is errs.ErrOutOfRange.
func Flatten(m map[string]any, o FlattenOptions) (map[string]any, error) {
	delimiter, limit, err := limits(o.Delimiter, o.MaxDepth)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	open := map[ident]bool{}
	work := MaxWork
	spend := func(units int) error {
		if work -= units; work < 0 {
			return fmt.Errorf("%w: flattening needs more than %d units of work", errs.ErrOutOfRange, MaxWork)
		}
		return nil
	}
	var visit func(node any, prefix string, depth int) error
	put := func(value any, prefix, name string, depth int) error {
		if err := spend(flattenCost + len(prefix) + len(delimiter) + len(name)); err != nil {
			return err
		}
		key := join(prefix, delimiter, name)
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
				if err := put(value, prefix, strconv.Itoa(i), depth); err != nil {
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
		if err := spend(len(m)); err != nil {
			return err
		}
		for _, k := range jsdata.Keys(m) {
			if unsafeKey(k) {
				continue
			}
			if err := put(m[k], prefix, k, depth); err != nil {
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

func conflict(full string) error {
	return fmt.Errorf("%w: conflicting path at %q", errs.ErrInvalidArgValue, full)
}

// Unflatten rebuilds nested maps from joined keys. A map that the input holds as a value
// is copied before another key writes into it; m is not changed. The first copy of a map
// is free; more than MaxCopied entries copied again is errs.ErrOutOfRange.
func Unflatten(m map[string]any, o UnflattenOptions) (map[string]any, error) {
	delimiter, limit, err := limits(o.Delimiter, o.MaxDepth)
	if err != nil {
		return nil, err
	}
	root := map[string]any{}
	// The maps made here; only these are written into.
	made := map[uintptr]bool{}
	// The maps of the input that have been copied, and the entries copied from them again.
	source := map[uintptr]bool{}
	copied := 0
	var parts []string
	for _, full := range jsdata.Keys(m) {
		parts = parts[:0]
		for part := range strings.SplitSeq(full, delimiter) {
			parts = append(parts, part)
		}
		if len(parts) > limit+1 {
			return nil, fmt.Errorf("%w: key %q exceeds MaxDepth %d", errs.ErrOutOfRange, full, limit)
		}
		if i := slices.IndexFunc(parts, unsafeKey); i >= 0 {
			return nil, fmt.Errorf("%w: key %q must not contain the unsafe segment %q", errs.ErrUnsafeKey, full, parts[i])
		}
		cursor := root
		for _, part := range parts[:len(parts)-1] {
			existing, has := cursor[part]
			next, isMap := existing.(map[string]any)
			if has && !isMap {
				return nil, conflict(full)
			}
			if next == nil || !made[reflect.ValueOf(next).Pointer()] {
				if next != nil {
					id := reflect.ValueOf(next).Pointer()
					if source[id] {
						copied += len(next)
					}
					if copied > MaxCopied {
						return nil, fmt.Errorf("%w: key %q needs more than %d entries copied again from maps of the input", errs.ErrOutOfRange, full, MaxCopied)
					}
					source[id] = true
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
			return nil, conflict(full)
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
// More than MaxWork units, or values nested deeper than MaxNesting, is errs.ErrOutOfRange.
func Diff(before, after map[string]any, o DiffOptions) ([]Change, error) {
	delimiter, limit, err := limits(o.Delimiter, o.MaxDepth)
	if err != nil {
		return nil, err
	}
	changes := []Change{}
	work := MaxWork
	exceeded := func() error {
		return fmt.Errorf("%w: comparing needs more than %d units of work or %d levels of nesting", errs.ErrOutOfRange, MaxWork, MaxNesting)
	}
	spend := func(units int) error {
		if work -= units; work < 0 {
			return exceeded()
		}
		return nil
	}
	type pair [2]uintptr
	type at struct {
		pair  pair
		depth int
	}
	// open holds the pairs on the current path; clean, those without a difference.
	open, clean := map[pair]bool{}, map[at]bool{}
	// walk reports whether it stopped at a pair that is on the current path.
	var walk func(left, right map[string]any, prefix string, depth int) (bool, error)
	walk = func(left, right map[string]any, prefix string, depth int) (bool, error) {
		p := pair{reflect.ValueOf(left).Pointer(), reflect.ValueOf(right).Pointer()}
		switch {
		case p[0] == p[1], clean[at{p, depth}]:
			return false, nil
		case open[p]:
			return true, nil
		}
		if err := spend(diffCost + lookupCost*(len(left)+len(right))); err != nil {
			return false, err
		}
		// Only the keys that differ or lead to two maps are sorted and walked.
		var keys []string
		add := func(k string) error {
			keys = append(keys, k)
			return spend(diffCost + len(k))
		}
		for k, old := range left {
			if unsafeKey(k) {
				continue
			}
			work -= len(k) / 64
			if now, ok := right[k]; ok {
				oldMap, a := old.(map[string]any)
				newMap, b := now.(map[string]any)
				if a && b && depth < limit {
					if reflect.ValueOf(oldMap).Pointer() == reflect.ValueOf(newMap).Pointer() {
						continue
					}
				} else {
					same := equalWithin(old, now, &work)
					if work < 0 {
						return false, exceeded()
					}
					if same {
						continue
					}
				}
			}
			if err := add(k); err != nil {
				return false, err
			}
		}
		for k := range right {
			if _, ok := left[k]; !ok && !unsafeKey(k) {
				if err := add(k); err != nil {
					return false, err
				}
			}
		}
		slices.SortFunc(keys, jsdata.Compare)
		open[p] = true
		defer delete(open, p)
		start, cycle := len(changes), false
		path := func(key string) (string, error) {
			if err := spend(len(prefix) + len(delimiter) + len(key)); err != nil {
				return "", err
			}
			return join(prefix, delimiter, key), nil
		}
		for _, k := range keys {
			old, inLeft := left[k]
			now, inRight := right[k]
			kind := Changed
			switch {
			case !inLeft:
				kind = Added
			case !inRight:
				kind = Removed
			}
			name, err := path(k)
			if err != nil {
				return false, err
			}
			oldMap, a := old.(map[string]any)
			newMap, b := now.(map[string]any)
			if a && b && depth < limit {
				cut, err := walk(oldMap, newMap, name, depth+1)
				if err != nil {
					return false, err
				}
				cycle = cycle || cut
				continue
			}
			changes = append(changes, Change{Path: name, Kind: kind, Before: old, After: now})
		}
		// Nothing below differs, so later paths need not look.
		if !cycle && len(changes) == start {
			clean[at{p, depth}] = true
		}
		return cycle, nil
	}
	if _, err := walk(before, after, "", 0); err != nil {
		return nil, err
	}
	return changes, nil
}
