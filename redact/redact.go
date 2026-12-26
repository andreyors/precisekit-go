// Package redact copies plain data with the values of sensitive fields replaced.
// Plain data is map[string]any, []any, time.Time, *big.Int, strings, numbers, booleans
// and nil. Anything else is an error, so that nothing is passed through unexamined.
package redact

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// Options says which fields are sensitive. Keys or Patterns must be non-nil. Elements of
// a slice are fields too, named by their index; its length is not a field.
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
	// ordered walks the fields of a map in JavaScript order, which Mask can observe and
	// which decides what an error names. Otherwise the order makes no difference.
	ordered bool
	// indexed is whether the element of a slice can be sensitive.
	indexed bool
}

func (c *copier) fold(key string) string {
	if c.options.CaseSensitive {
		return key
	}
	return uni.ToLower(key)
}

// listed reports whether the folded key is one of Keys.
func (c *copier) listed(key string) bool {
	if c.options.CaseSensitive {
		return c.keys[key]
	}
	// Short ASCII keys are lowered on the stack.
	var lower [64]byte
	if len(key) > len(lower) {
		return c.keys[uni.ToLower(key)]
	}
	for i := range len(key) {
		b := key[i]
		if b >= utf8.RuneSelf {
			return c.keys[uni.ToLower(key)]
		}
		if 'A' <= b && b <= 'Z' {
			b += 'a' - 'A'
		}
		lower[i] = b
	}
	return c.keys[string(lower[:len(key)])]
}

func (c *copier) matches(key string) bool {
	if c.listed(key) {
		return true
	}
	for _, p := range c.options.Patterns {
		if p.MatchString(key) {
			return true
		}
	}
	return false
}

func (c *copier) field(key string, value any) (any, error) {
	if !c.matches(key) {
		return c.clone(value)
	}
	if c.options.Mask != nil {
		return c.options.Mask(value, key), nil
	}
	if c.options.Replacement != nil {
		return *c.options.Replacement, nil
	}
	return "[REDACTED]", nil
}

func (c *copier) clone(value any) (any, error) {
	switch v := value.(type) {
	case nil, bool, string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, time.Time, *big.Int:
		return v, nil
	case map[string]any:
		id := *(*unsafe.Pointer)(unsafe.Pointer(&v))
		if done, ok := c.maps[id]; ok && id != nil {
			return done, nil
		}
		out := make(map[string]any, len(v))
		c.maps[id] = out
		if c.ordered {
			for _, key := range jsdata.Keys(v) {
				next, err := c.field(key, v[key])
				if err != nil {
					return nil, err
				}
				out[key] = next
			}
			return out, nil
		}
		for key, item := range v {
			next, err := c.field(key, item)
			if err != nil {
				return nil, err
			}
			out[key] = next
		}
		return out, nil
	case []any:
		id := sliceID{unsafe.SliceData(v), len(v)}
		if done, ok := c.slices[id]; ok && len(v) > 0 {
			return done, nil
		}
		out := make([]any, len(v))
		c.slices[id] = out
		for i, item := range v {
			var next any
			var err error
			if c.indexed {
				next, err = c.field(strconv.Itoa(i), item)
			} else {
				next, err = c.clone(item)
			}
			if err != nil {
				return nil, err
			}
			out[i] = next
		}
		return out, nil
	}
	return nil, fmt.Errorf("%w: %T is not plain data", errs.ErrInvalidArgType, value)
}

// Fields returns a copy of value in which every sensitive field is replaced. Shared and
// cyclic references stay shared in the copy; value is not changed.
func Fields(value any, o Options) (any, error) {
	if o.Keys == nil && o.Patterns == nil {
		return nil, fmt.Errorf("%w: Keys or Patterns is required", errs.ErrInvalidArgType)
	}
	c := &copier{options: o, keys: make(map[string]bool, len(o.Keys)), maps: map[unsafe.Pointer]map[string]any{}, slices: map[sliceID][]any{}, ordered: o.Mask != nil, indexed: len(o.Patterns) > 0}
	for _, key := range o.Keys {
		folded := c.fold(key)
		c.keys[folded] = true
		if _, ok := jsdata.Index(folded); ok {
			c.indexed = true
		}
	}
	out, err := c.clone(value)
	if err != nil && !c.ordered {
		// Walk again in order, so that the error names the same value every time.
		clear(c.maps)
		clear(c.slices)
		c.ordered = true
		return c.clone(value)
	}
	return out, err
}
