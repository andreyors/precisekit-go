// Package query builds and reads query strings as precisekit does, with the form
// encoding of URLSearchParams. It differs from net/url: "*" is left as it is, "~" is
// encoded, a bad percent escape is kept as text and no pair is rejected for its syntax.
package query

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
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

const formSafe = "*-._0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func encode(out *strings.Builder, s string) {
	const digits = "0123456789ABCDEF"
	s = jsdata.DecodeUTF8(s)
	for i := range len(s) {
		switch c := s[i]; {
		case c == ' ':
			out.WriteByte('+')
		case strings.IndexByte(formSafe, c) >= 0:
			out.WriteByte(c)
		default:
			out.Write([]byte{'%', digits[c>>4], digits[c&15]})
		}
	}
}

// Build writes fields as a query string without a leading "?".
func Build(fields ...Field) (string, error) {
	var out strings.Builder
	add := func(key string, value any) error {
		text, err := scalar(value)
		if err != nil {
			return err
		}
		if out.Len() > 0 {
			out.WriteByte('&')
		}
		encode(&out, key)
		out.WriteByte('=')
		encode(&out, text)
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

var percentHex = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

func unescape(in []byte) []byte {
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); i++ {
		if in[i] == '%' && i+2 < len(in) {
			if b, err := hex.DecodeString(string(in[i+1 : i+3])); err == nil {
				out = append(out, b[0])
				i += 2
				continue
			}
		}
		out = append(out, in[i])
	}
	return out
}

// wellEscaped reports whether every "%" in s starts an escape.
func wellEscaped(s string) bool {
	_, err := url.PathUnescape(s)
	return err == nil
}

// decode reads one name or value as URLSearchParams in Node does, including its fallback:
// when an escape is broken or the bytes are not UTF-8, every literal character is first
// cut to the low byte of each of its UTF-16 code units.
func decode(s string) string {
	s = strings.ReplaceAll(s, "+", " ")
	if !percentHex.MatchString(s) {
		return s
	}
	out := unescape([]byte(s))
	if wellEscaped(s) && utf8.Valid(out) {
		return string(out)
	}
	units := utf16.Encode([]rune(s))
	low := make([]byte, len(units))
	for i, u := range units {
		low[i] = byte(u)
	}
	return jsdata.DecodeUTF8(string(unescape(low)))
}

// Parse reads a query string. One leading "?" is dropped, and then, as upstream does,
// one more.
func Parse(s string) (map[string][]string, error) {
	s = strings.TrimPrefix(strings.TrimPrefix(jsdata.DecodeUTF8(s), "?"), "?")
	values := map[string][]string{}
	for pair := range strings.SplitSeq(s, "&") {
		if pair == "" {
			continue
		}
		name, value, _ := strings.Cut(pair, "=")
		key := decode(name)
		if err := unsafeKey(key); err != nil {
			return nil, err
		}
		values[key] = append(values[key], decode(value))
	}
	return values, nil
}
