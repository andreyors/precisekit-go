package redact

import (
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func TestFieldsParity(t *testing.T) {
	paritytest.Run(t, "testdata/parity/data.jsonl", "redactSensitiveFields", 910, func(args []json.RawMessage) (any, error, bool) {
		value, err := paritytest.Decode(args[0])
		if err != nil {
			t.Fatal(err)
		}
		var o struct {
			Keys          []string
			Patterns      [][2]string
			CaseSensitive bool
			Replacement   *string
			Mask          bool
		}
		if err := json.Unmarshal(args[1], &o); err != nil {
			t.Fatal(err)
		}
		opts := Options{Keys: o.Keys, CaseSensitive: o.CaseSensitive, Replacement: o.Replacement}
		if o.Patterns != nil {
			opts.Patterns = []*regexp.Regexp{}
		}
		for _, p := range o.Patterns {
			flags := ""
			if p[1] == "i" {
				flags = "(?i)"
			}
			opts.Patterns = append(opts.Patterns, regexp.MustCompile(flags+p[0]))
		}
		if o.Mask {
			opts.Mask = func(_ any, key string) string { return key + ":***" }
		}
		got, err := Fields(value, opts)
		return got, err, true
	})
}

func TestFields(t *testing.T) {
	t.Run("given nested secrets, when redacted, then the input is untouched", func(t *testing.T) {
		in := map[string]any{"Password": "a", "list": []any{map[string]any{"password": 1}}}
		got, err := Fields(in, Options{Keys: []string{"password"}})
		want := map[string]any{"Password": "[REDACTED]", "list": []any{map[string]any{"password": "[REDACTED]"}}}
		if err != nil || !reflect.DeepEqual(got, want) || in["Password"] != "a" {
			t.Fatalf("Fields = %v, %v; input %v", got, err, in)
		}
	})
	t.Run("given a cycle, then the copy has the same cycle", func(t *testing.T) {
		in := map[string]any{"token": "x"}
		in["self"] = in
		list := []any{nil}
		list[0] = list
		in["list"] = list
		got, err := Fields(in, Options{Keys: []string{"token"}})
		if err != nil {
			t.Fatal(err)
		}
		out, ok := got.(map[string]any)
		if !ok || out["token"] != "[REDACTED]" || reflect.ValueOf(out["self"]).Pointer() != reflect.ValueOf(out).Pointer() {
			t.Fatalf("copy = %T", got)
		}
		inner := out["list"].([]any)
		if &inner[0].([]any)[0] != &inner[0] || &inner[0] == &list[0] {
			t.Fatal("the list cycle was not copied")
		}
	})
	t.Run("given a date, then it is kept", func(t *testing.T) {
		at := time.Unix(1, 0)
		if got, err := Fields(at, Options{Keys: []string{}}); err != nil || got != at {
			t.Fatalf("Fields = %v, %v", got, err)
		}
	})
	t.Run("given data the copy cannot walk, then it is rejected without leaking it", func(t *testing.T) {
		for _, in := range []any{struct{ Password string }{"a"}, map[string]string{"password": "a"}, func() {}, []any{make(chan int)}} {
			if _, err := Fields(in, Options{Keys: []string{"password"}}); !errors.Is(err, errs.ErrInvalidArgType) {
				t.Errorf("Fields(%T) error = %v", in, err)
			}
		}
	})
	t.Run("given neither keys nor patterns, then rejected", func(t *testing.T) {
		if _, err := Fields(1, Options{}); !errors.Is(err, errs.ErrInvalidArgType) {
			t.Errorf("error = %v", err)
		}
	})
}

func TestLength(t *testing.T) {
	t.Run("given a replacement that is a number, then a matched length truncates, as upstream does", func(t *testing.T) {
		for replacement, want := range map[string]int{"": 0, " ": 0, "1": 1, "0x2": 2, "3.0e0": 3, "-0": 0} {
			got, err := Fields([]any{1, 2, 3}, Options{Keys: []string{"length"}, Replacement: &replacement})
			if list, ok := got.([]any); err != nil || !ok || len(list) != want {
				t.Errorf("%q: %v, %v; want length %d", replacement, got, err, want)
			}
		}
	})
	t.Run("given any other replacement, then rejected", func(t *testing.T) {
		for _, replacement := range []string{"x", "-1", "1.5", "4", "1_0", "0x_1", "Infinity"} {
			if _, err := Fields([]any{1, 2, 3}, Options{Keys: []string{"length"}, Replacement: &replacement}); !errors.Is(err, errs.ErrInvalidArgType) {
				t.Errorf("%q: %v", replacement, err)
			}
		}
	})
}

func TestSharedTruncatedAndOrder(t *testing.T) {
	zero := "0"
	length := Options{Keys: []string{"length"}, Replacement: &zero}
	t.Run("given a truncated list held twice, then both copies are truncated", func(t *testing.T) {
		list := []any{1.0, 2.0}
		got, err := Fields([]any{map[string]any{"a": list, "b": list}}, Options{Keys: []string{"length"}, Replacement: new("1")})
		if err != nil {
			t.Fatal(err)
		}
		m := got.([]any)[0].(map[string]any)
		if !reflect.DeepEqual(m, map[string]any{"a": []any{1.0}, "b": []any{1.0}}) {
			t.Fatalf("Fields = %v", m)
		}
	})
	t.Run("given a truncated list that contains itself, then the inner one is truncated too", func(t *testing.T) {
		list := []any{nil, "secret"}
		list[0] = list
		got, err := Fields(list, Options{Keys: []string{"length"}, Replacement: new("1")})
		if err != nil || len(got.([]any)) != 1 || len(got.([]any)[0].([]any)) != 1 {
			t.Fatalf("error = %v", err)
		}
		if got, err := Fields(map[string]any{"a": list}, length); err != nil || len(got.(map[string]any)["a"].([]any)) != 0 {
			t.Fatalf("Fields = %v, %v", got, err)
		}
	})
	t.Run("given a Mask, then keys are visited in the order JavaScript would walk them", func(t *testing.T) {
		input := map[string]any{"b": 1, "a": 1, "10": 1, "2": 1, "c": 1, "e": 1, "d": 1}
		for range 20 {
			var order []string
			_, err := Fields(input, Options{Patterns: []*regexp.Regexp{regexp.MustCompile(".")}, Mask: func(_ any, key string) string {
				order = append(order, key)
				return ""
			}})
			if want := []string{"2", "10", "a", "b", "c", "d", "e"}; err != nil || !slices.Equal(order, want) {
				t.Fatalf("order = %v, %v", order, err)
			}
		}
	})
}
