package redact

import (
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func TestFieldsParity(t *testing.T) {
	// list-length: upstream redacts a list's "length" and so shortens or refuses the list.
	listLength := 0
	defer func() {
		if listLength != 39 {
			t.Errorf("list-length excluded %d calls, want 39", listLength)
		}
	}()
	paritytest.Run(t, "testdata/parity/data.jsonl", "redactSensitiveFields", 871, func(args []json.RawMessage) (any, error, bool) {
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
		if matches(opts, "length") && shortens(value, opts) {
			listLength++
			return nil, nil, false
		}
		got, err := Fields(value, opts)
		return got, err, true
	})
}

// shortens reports whether upstream, with a key that matches "length", changes or refuses
// a list of value: one that is not under a redacted field, unless it is empty and stays so.
func shortens(value any, o Options) bool {
	switch v := value.(type) {
	case []any:
		return len(v) > 0 || o.Mask != nil || o.Replacement == nil || *o.Replacement != ""
	case map[string]any:
		for key, item := range v {
			if !matches(o, key) && shortens(item, o) {
				return true
			}
		}
	}
	return false
}

func matches(o Options, name string) bool {
	for _, key := range o.Keys {
		if key == name || !o.CaseSensitive && strings.EqualFold(key, name) {
			return true
		}
	}
	return slices.ContainsFunc(o.Patterns, func(p *regexp.Regexp) bool { return p.MatchString(name) })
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
	t.Run("given a key that matches length, then no list is shortened or refused", func(t *testing.T) {
		list := []any{1, map[string]any{"password": "x"}, 3}
		for name, o := range map[string]Options{
			"key":     {Keys: []string{"length", "password"}},
			"pattern": {Patterns: []*regexp.Regexp{regexp.MustCompile("length|password")}},
			"zero":    {Keys: []string{"length", "password"}, Replacement: new("0")},
		} {
			got, err := Fields(list, o)
			secret := "[REDACTED]"
			if o.Replacement != nil {
				secret = *o.Replacement
			}
			want := []any{1, map[string]any{"password": secret}, 3}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("%s: Fields = %v, %v", name, got, err)
			}
		}
	})
}

func TestOrder(t *testing.T) {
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

func TestLongKey(t *testing.T) {
	t.Run("given a key longer than the lowering buffer, then it still matches in either case", func(t *testing.T) {
		key := strings.Repeat("Secret", 20)
		got, err := Fields(map[string]any{key: "x"}, Options{Keys: []string{strings.ToUpper(key)}})
		if want := map[string]any{key: "[REDACTED]"}; err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Fields = %v, %v", got, err)
		}
	})
}

func TestRejectedUnderMap(t *testing.T) {
	t.Run("given a value inside a map that cannot be walked, then no copy is returned", func(t *testing.T) {
		in := map[string]any{"user": map[string]any{"pin": struct{}{}}}
		for name, o := range map[string]Options{
			"replacement": {Keys: []string{"password"}},
			"mask":        {Keys: []string{"password"}, Mask: func(any, string) string { return "" }},
		} {
			if got, err := Fields(in, o); got != nil || !errors.Is(err, errs.ErrInvalidArgType) {
				t.Errorf("%s: Fields = %v, %v", name, got, err)
			}
		}
	})
}
