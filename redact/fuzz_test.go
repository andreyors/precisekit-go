package redact

import (
	"reflect"
	"testing"
	"unicode"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// The expected result comes from how each name is built, not from the code under test: a
// case variant of "password" is sensitive, and a name starting with "x-" never is.
func FuzzFields(f *testing.F) {
	f.Add(uint8(0), "s3cret", "user", "an")
	f.Add(uint8(0b1001), "s3cret", "password", "x")
	f.Add(uint8(255), "1", "", "2")
	reached := fuzztest.RequireKinds(f, "lower case", "mixed case")
	f.Fuzz(func(t *testing.T, upper uint8, secret, rest, value string) {
		name := []rune("password")
		for i := range name {
			if upper&(1<<i) != 0 {
				name[i] = unicode.ToUpper(name[i])
			}
		}
		if upper == 0 {
			reached("lower case")
		} else {
			reached("mixed case")
		}
		key, other := string(name), "x-"+rest
		input := map[string]any{"list": []any{map[string]any{key: secret, other: value}}}
		options := Options{Keys: []string{"password"}}
		got, err := Fields(input, options)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]any{"list": []any{map[string]any{key: "[REDACTED]", other: value}}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Fields = %v, want %v", got, want)
		}
		if input["list"].([]any)[0].(map[string]any)[key] != secret {
			t.Fatal("the input changed")
		}
		again, err := Fields(got, options)
		if err != nil || !reflect.DeepEqual(again, got) {
			t.Fatalf("redacting twice: %v then %v, %v", got, again, err)
		}
	})
}
