// Package query builds and reads query strings as precisekit does, with the form
// encoding of URLSearchParams. It differs from net/url: "*" is left as it is, "~" is
// encoded, a bad percent escape is kept as text and no pair is rejected for its syntax.
package query

import (
	"fmt"
	"math/big"
	"reflect"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/form"
	"github.com/andreyors/precisekit-go/internal/jsdata"
)

// Field is one name and its value. Fields are written in the order given.
type Field struct {
	Key string
	// Value is nil (omitted), a string, a bool, a number, a *big.Int, or a slice of
	// those, which repeats the key.
	Value any
}

func unsafeKey(key string) error {
	if key == "__proto__" || key == "constructor" || key == "prototype" {
		return fmt.Errorf("%w: %q", errs.ErrUnsafeKey, key)
	}
	return nil
}

// scalar is String(value) in JavaScript for the types a query value may have.
func scalar(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case bool:
		return strconv.FormatBool(v), nil
	case int:
		return strconv.Itoa(v), nil
	case int8:
		return strconv.FormatInt(int64(v), 10), nil
	case int16:
		return strconv.FormatInt(int64(v), 10), nil
	case int32:
		return strconv.FormatInt(int64(v), 10), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case uint:
		return strconv.FormatUint(uint64(v), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(v), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(v), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(v), 10), nil
	case uint64:
		return strconv.FormatUint(v, 10), nil
	case float32:
		return jsdata.Number(float64(v)), nil
	case float64:
		return jsdata.Number(v), nil
	case *big.Int:
		return v.String(), nil
	}
	return "", fmt.Errorf("%w: a query value cannot be a %T", errs.ErrInvalidArgType, value)
}

// Build writes fields as a query string without a leading "?".
func Build(fields ...Field) (string, error) {
	var out strings.Builder
	size := 0
	for _, f := range fields {
		// A guess at what a field takes: its name, a short value and the two separators.
		size += len(f.Key) + 16
	}
	out.Grow(size)
	add := func(key string, value any) error {
		text, err := scalar(value)
		if err != nil {
			return err
		}
		form.Append(&out, key, text)
		return nil
	}
	for _, f := range fields {
		if err := unsafeKey(f.Key); err != nil {
			return "", err
		}
		switch v := f.Value.(type) {
		case nil:
		case string:
			form.Append(&out, f.Key, v)
		case []string:
			for _, text := range v {
				form.Append(&out, f.Key, text)
			}
		default:
			list := reflect.ValueOf(f.Value)
			if list.Kind() != reflect.Slice {
				if err := add(f.Key, f.Value); err != nil {
					return "", err
				}
				continue
			}
			for i := range list.Len() {
				if err := add(f.Key, list.Index(i).Interface()); err != nil {
					return "", err
				}
			}
		}
	}
	return out.String(), nil
}

// Parse reads a query string. One leading "?" is dropped.
func Parse(s string) (map[string][]string, error) {
	s = strings.TrimPrefix(jsdata.DecodeUTF8(s), "?")
	// Room for the pairs of an ordinary query. Empty parts give none and repeated names
	// share one entry, so the count of separators only bounds it from above.
	pairs := 0
	if s != "" {
		pairs = min(strings.Count(s, "&")+1, 32)
	}
	values := make(map[string][]string, pairs)
	// The first value of every name lives in one array; its capacity ends where it does,
	// so a second value moves to an array of its own.
	firsts := make([]string, 0, pairs)
	for name, value := range form.All(s) {
		if err := unsafeKey(name); err != nil {
			return nil, err
		}
		if list, ok := values[name]; ok {
			values[name] = append(list, value)
			continue
		}
		firsts = append(firsts, value)
		values[name] = firsts[len(firsts)-1 : len(firsts) : len(firsts)]
	}
	return values, nil
}
