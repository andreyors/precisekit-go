package jsonsafe

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func FuzzParse(f *testing.F) {
	for _, s := range []string{"1", "[1,[2]]", `{"a":{"__proto__":1}}`, "{", "1e400", `{"a":1,"a":[]}`} {
		f.Add(s, 1)
	}
	f.Add(`{"__proto__":1}`, 1)
	reached := fuzztest.RequireKinds(f, "invalid", "as encoding/json", "stripped", "too deep")
	f.Fuzz(func(t *testing.T, text string, depth int) {
		got, err := Parse(text, Options{})
		var want any
		if wantErr := json.Unmarshal([]byte(text), &want); wantErr == nil {
			reached("as encoding/json")
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("Parse(%q) = %#v, %v; want %#v", text, got, err, want)
			}
		}
		if err != nil {
			reached("invalid")
			return
		}
		if depth < 0 {
			return
		}
		limited, err := Parse(text, Options{MaxDepth: &depth, ProtoPolicy: Strip})
		if err != nil {
			reached("too deep")
			if !errors.Is(err, errs.ErrOutOfRange) {
				t.Fatal(err)
			}
			return
		}
		text2, err := json.Marshal(limited)
		if err != nil {
			return // an infinity has no JSON form
		}
		if _, err := Parse(string(text2), Options{MaxDepth: &depth, ProtoPolicy: Reject}); err != nil {
			t.Fatalf("Strip left %q: %v", text2, err)
		}
		if !reflect.DeepEqual(limited, got) {
			reached("stripped")
		}
	})
}
