package redact

import (
	"reflect"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func FuzzFields(f *testing.F) {
	f.Add("password", "s3cret", "user", "an")
	f.Add("PassWord", "s3cret", "password", "x")
	f.Add("a", "1", "b", "2")
	reached := fuzztest.RequireKinds(f, "hidden", "kept")
	f.Fuzz(func(t *testing.T, key, secret, other, value string) {
		input := map[string]any{"list": []any{map[string]any{key: secret, other: value}}}
		options := Options{Keys: []string{"password"}}
		got, err := Fields(input, options)
		if err != nil {
			t.Fatal(err)
		}
		if input["list"].([]any)[0].(map[string]any)[other] != value {
			t.Fatal("the input changed")
		}
		item := got.(map[string]any)["list"].([]any)[0].(map[string]any)
		for name, held := range item {
			switch {
			case (&copier{options: options, keys: map[string]bool{"password": true}}).matches(name):
				reached("hidden")
				if held != "[REDACTED]" {
					t.Fatalf("%q holds %v", name, held)
				}
			default:
				reached("kept")
				if held != input["list"].([]any)[0].(map[string]any)[name] {
					t.Fatalf("%q changed to %v", name, held)
				}
			}
		}
		again, err := Fields(got, options)
		if err != nil || !reflect.DeepEqual(again, got) {
			t.Fatalf("redacting twice: %v then %v, %v", got, again, err)
		}
	})
}
