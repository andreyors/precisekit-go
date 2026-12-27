package query

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/data.jsonl"

func TestBuildParity(t *testing.T) {
	paritytest.Run(t, recording, "buildQueryString", 703, func(args []json.RawMessage) (any, error, bool) {
		decoded, err := paritytest.Decode(args[0])
		if err != nil {
			t.Fatal(err)
		}
		var fields []Field
		for _, pair := range decoded.([]any) {
			p := pair.([]any)
			fields = append(fields, Field{Key: p[0].(string), Value: p[1]})
		}
		got, err := Build(fields...)
		return got, err, true
	})
}

func TestParseParity(t *testing.T) {
	// one-question-mark: upstream drops two leading "?", the port only one.
	// literal-characters: beside a broken escape upstream cuts literal characters to
	// bytes, the port keeps them. Those calls are compared after cutting the input.
	oneQuestionMark, literalCharacters := 0, 0
	defer func() {
		if oneQuestionMark != 5 || literalCharacters != 344 {
			t.Errorf("one-question-mark excluded %d calls, want 5; literal-characters rewrote %d, want 344", oneQuestionMark, literalCharacters)
		}
	}()
	paritytest.Run(t, recording, "parseQueryString", 1210, func(args []json.RawMessage) (any, error, bool) {
		s, ok := paritytest.StringArg(args[0])
		if !ok {
			return nil, nil, false
		}
		if strings.HasPrefix(s, "??") {
			oneQuestionMark++
			return nil, nil, false
		}
		if cut := cutAsUpstream(s); cut != s {
			literalCharacters++
			s = cut
		}
		values, err := Parse(s)
		got := map[string]any{}
		for k, v := range values {
			if len(v) == 1 {
				got[k] = v[0]
			} else {
				got[k] = v
			}
		}
		return got, err, true
	})
}

// cutAsUpstream writes, as escapes, the bytes upstream makes of literal characters: in a
// name or value with a complete escape and either a broken one or bytes that are not
// UTF-8, every UTF-16 unit outside ASCII keeps its low byte only.
func cutAsUpstream(s string) string {
	escape := regexp.MustCompile(`%[0-9a-fA-F]{2}`)
	cut := func(text string) string {
		if !escape.MatchString(text) {
			return text
		}
		if decoded, err := url.PathUnescape(text); err == nil && utf8.ValidString(decoded) {
			return text
		}
		var out strings.Builder
		for _, unit := range utf16.Encode([]rune(text)) {
			if unit < utf8.RuneSelf {
				out.WriteByte(byte(unit))
			} else {
				fmt.Fprintf(&out, "%%%02X", byte(unit))
			}
		}
		return out.String()
	}
	body, marked := strings.CutPrefix(s, "?")
	parts := strings.Split(body, "&")
	for i, part := range parts {
		name, value, found := strings.Cut(part, "=")
		parts[i] = cut(name)
		if found {
			parts[i] += "=" + cut(value)
		}
	}
	if marked {
		return "?" + strings.Join(parts, "&")
	}
	return strings.Join(parts, "&")
}

func TestBuild(t *testing.T) {
	t.Run("given Go values, then they are written like JavaScript writes them", func(t *testing.T) {
		got, err := Build(
			Field{"a", []string{"x y", "*~"}},
			Field{"b", []int{1, 2}},
			Field{"c", int64(-3)},
			Field{"d", uint8(4)},
			Field{"e", float32(0.5)},
			Field{"f", big.NewInt(7)},
			Field{"g", []float64{1e21}},
			Field{"h", []bool{true}},
			Field{"i", nil},
		)
		const want = "a=x+y&a=*%7E&b=1&b=2&c=-3&d=4&e=0.5&f=7&g=1e%2B21&h=true"
		if err != nil || got != want {
			t.Fatalf("Build = %q, %v; want %q", got, err, want)
		}
	})
	t.Run("given a value with no text form, then rejected", func(t *testing.T) {
		for _, v := range []any{map[string]any{}, struct{}{}, []any{[]any{}}, []any{nil}} {
			if _, err := Build(Field{"a", v}); !errors.Is(err, errs.ErrInvalidArgType) {
				t.Errorf("Build(%T) error = %v", v, err)
			}
		}
	})
	t.Run("given an unsafe key, then rejected even without a value", func(t *testing.T) {
		for _, k := range []string{"__proto__", "constructor", "prototype"} {
			if _, err := Build(Field{k, nil}); !errors.Is(err, errs.ErrUnsafeKey) {
				t.Errorf("Build(%q) error = %v", k, err)
			}
		}
	})
}

func TestParseBrokenEscapes(t *testing.T) {
	// A broken escape or bytes that are not UTF-8 must leave the literal characters.
	for in, want := range map[string]string{
		"a=%zz😀":       "%zz😀",
		"a=%41%zz😀":    "A%zz😀",
		"a=%FF\u0141":  "\ufffd\u0141",
		"a=%4+1":       "%4 1",
		"a=%4+1\u0141": "%4 1\u0141",
		"a=\u0141+%41": "\u0141 A",
	} {
		if got, err := Parse(in); err != nil || len(got["a"]) != 1 || got["a"][0] != want {
			t.Errorf("Parse(%q) = %q, %v; want %q", in, got["a"], err, want)
		}
	}
}

func TestParseOneQuestionMark(t *testing.T) {
	for in, want := range map[string]string{"?a=1": "a", "??a=1": "?a", "???a=1": "??a"} {
		if got, err := Parse(in); err != nil || len(got) != 1 || !slices.Equal(got[want], []string{"1"}) {
			t.Errorf("Parse(%q) = %q, %v; want the name %q", in, got, err, want)
		}
	}
}

func TestBuildIntegerTypes(t *testing.T) {
	for _, c := range []struct {
		value any
		want  string
	}{
		{int8(math.MinInt8), "-128"},
		{int16(math.MinInt16), "-32768"},
		{int32(math.MinInt32), "-2147483648"},
		{int64(math.MinInt64), "-9223372036854775808"},
		{uint(7), "7"},
		{uint8(math.MaxUint8), "255"},
		{uint16(math.MaxUint16), "65535"},
		{uint32(math.MaxUint32), "4294967295"},
		{uint64(math.MaxUint64), "18446744073709551615"},
		{float32(0.5), "0.5"},
	} {
		if got, err := Build(Field{"n", c.value}); err != nil || got != "n="+c.want {
			t.Errorf("Build(%T %v) = %q, %v; want n=%s", c.value, c.value, got, err, c.want)
		}
	}
	if got, err := Build(Field{"n", []uint8{1, 2}}); err != nil || got != "n=1&n=2" {
		t.Errorf("Build([]uint8) = %q, %v", got, err)
	}
}
