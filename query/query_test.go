package query

import (
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"strings"
	"testing"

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
	oneQuestionMark := 0
	defer func() {
		if oneQuestionMark != 5 {
			t.Errorf("one-question-mark excluded %d calls, want 5", oneQuestionMark)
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
	// Recorded in Node 26.15.1: URLSearchParams cuts characters to bytes on this path.
	for in, want := range map[string]string{
		"a=%zz😀":       "%zz😀",
		"a=%41%zz😀":    "A%zz=\x00",
		"a=%FF\u0141":  "\ufffdA",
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
