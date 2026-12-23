// Package jsonsafe parses JSON as precisekit does: the values JavaScript would see, with
// optional limits on size and depth and a policy for keys that reach a prototype there.
// To write JSON use encoding/json.
package jsonsafe

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
)

// maxNesting is how deep encoding/json reads.
const maxNesting = 10_000

// nesting is the deepest level of brackets outside strings.
func nesting(text string) (deepest int) {
	depth, quoted := 0, false
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case quoted && c == '\\':
			i++
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '[' || c == '{':
			depth++
			deepest = max(deepest, depth)
		case c == ']' || c == '}':
			depth--
		}
	}
	return deepest
}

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
	// MaxDepth limits how deep objects and arrays nest; nil means no limit of its own and
	// 0 allows only a bare value. Text nested deeper than 10000 is always out of range.
	MaxDepth    *int
	ProtoPolicy ProtoPolicy
}

// Parse reads one JSON value into map[string]any, []any, string, float64, bool and nil.
// A number beyond float64 becomes an infinity, and the last of repeated keys wins.
func Parse(text string, o Options) (any, error) {
	if o.MaxBytes < 0 {
		return nil, fmt.Errorf("%w: MaxBytes must be positive", errs.ErrOutOfRange)
	}
	if o.MaxDepth != nil && *o.MaxDepth < 0 {
		return nil, fmt.Errorf("%w: MaxDepth must not be negative", errs.ErrOutOfRange)
	}
	if o.ProtoPolicy < Preserve || o.ProtoPolicy > Reject {
		return nil, fmt.Errorf("%w: unknown ProtoPolicy %d", errs.ErrInvalidArgValue, o.ProtoPolicy)
	}
	if o.MaxBytes > 0 && len(text) > o.MaxBytes {
		return nil, fmt.Errorf("%w: JSON input exceeds MaxBytes", errs.ErrOutOfRange)
	}
	if !json.Valid([]byte(text)) {
		if nesting(text) > maxNesting {
			return nil, fmt.Errorf("%w: JSON nests deeper than %d", errs.ErrOutOfRange, maxNesting)
		}
		return nil, fmt.Errorf("%w: not a JSON value", errs.ErrInvalidFormat)
	}
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	value, root, err := build(d)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errs.ErrInvalidFormat, err)
	}
	if o.MaxDepth == nil && o.ProtoPolicy == Preserve {
		return value, nil
	}
	if err := inspect(root, o); err != nil {
		return nil, err
	}
	return value, nil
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
	token, err := d.Token()
	if err != nil {
		return nil, nil, err
	}
	switch t := token.(type) {
	case json.Number:
		// ParseFloat already returns the infinity or zero JavaScript would.
		f, _ := strconv.ParseFloat(t.String(), 64)
		return f, nil, nil
	case json.Delim:
		c := &container{}
		if t == '[' {
			list := []any{}
			for d.More() {
				value, child, err := build(d)
				if err != nil {
					return nil, nil, err
				}
				list = append(list, value)
				if child != nil {
					c.elements = append(c.elements, child)
				}
			}
			_, err = d.Token()
			return list, c, err
		}
		c.object, c.named = map[string]any{}, map[string]*container{}
		for d.More() {
			name, err := d.Token()
			if err != nil {
				return nil, nil, err
			}
			key, _ := name.(string)
			value, child, err := build(d)
			if err != nil {
				return nil, nil, err
			}
			if _, seen := c.object[key]; !seen {
				c.keys = append(c.keys, key)
			}
			c.object[key], c.named[key] = value, child
		}
		_, err = d.Token()
		return c.object, c, err
	}
	return token, nil, nil
}

// index reports whether JavaScript treats key as an array index, which it lists first.
func index(key string) (uint64, bool) {
	n, err := strconv.ParseUint(key, 10, 32)
	return n, err == nil && n != 1<<32-1 && strconv.FormatUint(n, 10) == key
}

func propertyOrder(a, b string) int {
	x, first := index(a)
	y, second := index(b)
	switch {
	case first && second:
		return cmp.Compare(x, y)
	case first:
		return -1
	case second:
		return 1
	}
	return 0
}

func inspect(root *container, o Options) error {
	if root == nil {
		return nil
	}
	tooDeep := func(depth int) bool { return o.MaxDepth != nil && depth > *o.MaxDepth }
	deep := fmt.Errorf("%w: JSON nesting depth exceeds MaxDepth", errs.ErrOutOfRange)
	if tooDeep(1) {
		return deep
	}
	type item struct {
		c     *container
		depth int
	}
	stack := []item{{root, 1}}
	push := func(c *container, depth int) error {
		if c == nil {
			return nil
		}
		if tooDeep(depth) {
			return deep
		}
		stack = append(stack, item{c, depth})
		return nil
	}
	for len(stack) > 0 {
		next := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, child := range next.c.elements {
			if err := push(child, next.depth+1); err != nil {
				return err
			}
		}
		slices.SortStableFunc(next.c.keys, propertyOrder)
		for _, key := range next.c.keys {
			if key == "__proto__" || key == "constructor" || key == "prototype" {
				if o.ProtoPolicy == Reject {
					return fmt.Errorf("%w: disallowed JSON property %q", errs.ErrUnsafeKey, key)
				}
				if o.ProtoPolicy == Strip {
					delete(next.c.object, key)
					continue
				}
			}
			if err := push(next.c.named[key], next.depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}
