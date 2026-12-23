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
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(v), nil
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
		if f.Value == nil {
			continue
		}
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
	return out.String(), nil
}

// Parse reads a query string. One leading "?" is dropped, and then, as upstream does,
// one more.
func Parse(s string) (map[string][]string, error) {
	values := map[string][]string{}
	for _, pair := range form.Parse(strings.TrimPrefix(jsdata.DecodeUTF8(s), "?")) {
		if err := unsafeKey(pair.Name); err != nil {
			return nil, err
		}
		values[pair.Name] = append(values[pair.Name], pair.Value)
	}
	return values, nil
}
