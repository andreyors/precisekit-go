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
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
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
	// Containers are recorded only when something could be wrong with them.
	deep := o.MaxDepth != nil && nesting(text) > *o.MaxDepth
	inspected := deep || o.ProtoPolicy != Preserve && mayNameUnsafeKey(text)
	p := parser{text: text, record: inspected}
	value, root := p.value()
	if !inspected {
		return value, nil
	}
	if err := inspect(root, o); err != nil {
		return nil, err
	}
	return value, nil
}

func unsafeKey(key string) bool {
	return key == "__proto__" || key == "constructor" || key == "prototype"
}

// mayNameUnsafeKey reports whether a key of text could be one that reaches a prototype: it
// is written out or takes an escape.
func mayNameUnsafeKey(text string) bool {
	return strings.IndexByte(text, '\\') >= 0 || strings.Contains(text, "__proto__") ||
		strings.Contains(text, "constructor") || strings.Contains(text, "prototype")
}

// container remembers the order of the members of an object or array, which decides
// which of two problems is reported.
type container struct {
	object   map[string]any // nil for an array
	keys     []string
	named    map[string]*container
	elements []*container
}

// parser reads text that json.Valid has accepted, so it does not check the syntax again.
type parser struct {
	text   string
	at     int
	record bool // whether to keep a container for every object and array
	// The members of the open arrays and objects, so that each is allocated once at its size.
	elements []any
	members  []member
}

type member struct {
	key   string
	value any
	child *container
}

// next returns the first byte of the next token or delimiter.
func (p *parser) next() byte {
	for {
		switch c := p.text[p.at]; c {
		case ' ', '\t', '\r', '\n', ',', ':':
			p.at++
		default:
			return c
		}
	}
}

// string reads the string that starts here into memory of its own, so that a kept value
// does not hold on to the whole text.
func (p *parser) string() string {
	start, escaped := p.at, false
	for p.at++; p.text[p.at] != '"'; p.at++ {
		if p.text[p.at] == '\\' {
			escaped = true
			p.at++
		}
	}
	p.at++
	if raw := p.text[start+1 : p.at-1]; !escaped && utf8.ValidString(raw) {
		return strings.Clone(raw)
	}
	// encoding/json decodes the escapes and replaces what is not UTF-8.
	var decoded string
	_ = json.Unmarshal([]byte(p.text[start:p.at]), &decoded) // valid by now
	return decoded
}

func (p *parser) value() (any, *container) {
	switch p.next() {
	case '"':
		return p.string(), nil
	case '{':
		return p.object()
	case '[':
		return p.array()
	case 't':
		p.at += len("true")
		return true, nil
	case 'f':
		p.at += len("false")
		return false, nil
	case 'n':
		p.at += len("null")
		return nil, nil
	}
	start := p.at
	for p.at < len(p.text) && strings.IndexByte("+-.0123456789Ee", p.text[p.at]) >= 0 {
		p.at++
	}
	// ParseFloat already returns the infinity or zero JavaScript would.
	f, _ := strconv.ParseFloat(p.text[start:p.at], 64)
	return f, nil
}

func (p *parser) array() (any, *container) {
	var c *container
	if p.record {
		c = &container{}
	}
	p.at++
	mark := len(p.elements)
	for p.next() != ']' {
		value, child := p.value()
		p.elements = append(p.elements, value)
		if child != nil {
			c.elements = append(c.elements, child)
		}
	}
	p.at++
	list := make([]any, len(p.elements)-mark)
	copy(list, p.elements[mark:])
	p.elements = p.elements[:mark]
	return list, c
}

func (p *parser) object() (any, *container) {
	p.at++
	mark := len(p.members)
	for p.next() != '}' {
		key := p.string()
		p.next()
		value, child := p.value()
		p.members = append(p.members, member{key, value, child})
	}
	p.at++
	members := p.members[mark:]
	object := make(map[string]any, len(members))
	var c *container
	if p.record {
		c = &container{object: object, named: make(map[string]*container, len(members))}
	}
	for _, m := range members {
		if c != nil {
			if _, seen := object[m.key]; !seen {
				c.keys = append(c.keys, m.key)
			}
			c.named[m.key] = m.child
		}
		object[m.key] = m.value
	}
	p.members = p.members[:mark]
	return object, c
}

// index reports whether JavaScript treats key as an array index, which it lists first.
func index(key string) (int64, bool) {
	n, ok := jsdata.Index(key)
	return n, ok && n < 1<<32-1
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
			if unsafeKey(key) {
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
