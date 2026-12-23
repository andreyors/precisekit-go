// Package redact copies plain data with the values of sensitive fields replaced.
// Plain data is map[string]any, []any, time.Time, *big.Int, strings, numbers, booleans
// and nil. Anything else is an error, so that nothing is passed through unexamined.
package redact

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/uni"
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
	if c.options.CaseSensitive {
		return key
	}
	return uni.ToLower(key)
}

func (c *copier) matches(key string) bool {
	if c.keys[c.fold(key)] {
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
		for _, key := range jsdata.Keys(v) {
			next, err := c.field(key, v[key])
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
		// The new length is decided first, so that every reference gets the short list.
		kept, err := c.truncate(out)
		if err != nil {
			return nil, err
		}
		c.slices[id] = kept
		for i, item := range v {
			next, err := c.field(strconv.Itoa(i), item)
			if err != nil {
				return nil, err
			}
			out[i] = next
		}
		return kept, nil
	}
	return nil, fmt.Errorf("%w: %T is not plain data", errs.ErrInvalidArgType, value)
}

// truncate applies a redaction of "length", which a JavaScript array has like any other
// field: the replacement becomes the new length. A list can only get shorter here.
func (c *copier) truncate(list []any) ([]any, error) {
	if !c.matches("length") {
		return list, nil
	}
	next, err := c.field("length", float64(len(list)))
	if err != nil {
		return nil, err
	}
	text, _ := next.(string)
	n, ok := number(text)
	if !ok || n != math.Trunc(n) || n < 0 || n > float64(len(list)) {
		return nil, fmt.Errorf("%w: a list cannot get the length %q", errs.ErrInvalidArgType, text)
	}
	return list[:int(n)], nil
}

var decimal = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

// number is Number(s) in JavaScript, for finite results.
func number(s string) (float64, bool) {
	s = strings.TrimFunc(s, uni.IsSpace)
	if s == "" {
		return 0, true
	}
	if decimal.MatchString(s) {
		f, err := strconv.ParseFloat(s, 64)
		return f, err == nil
	}
	if len(s) > 2 && s[0] == '0' && strings.IndexByte("xXoObB", s[1]) >= 0 {
		n, err := strconv.ParseUint(s, 0, 64)
		return float64(n), err == nil && !strings.Contains(s, "_")
	}
	return 0, false
}

// Fields returns a copy of value in which every sensitive field is replaced. Shared and
// cyclic references stay shared in the copy; value is not changed.
func Fields(value any, o Options) (any, error) {
	if o.Keys == nil && o.Patterns == nil {
		return nil, fmt.Errorf("%w: Keys or Patterns is required", errs.ErrInvalidArgType)
	}
	c := &copier{options: o, keys: make(map[string]bool, len(o.Keys)), maps: map[unsafe.Pointer]map[string]any{}, slices: map[sliceID][]any{}}
	for _, key := range o.Keys {
		c.keys[c.fold(key)] = true
	}
	return c.clone(value)
}
