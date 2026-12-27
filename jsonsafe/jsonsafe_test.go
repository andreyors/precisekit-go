package jsonsafe

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func TestParseParity(t *testing.T) {
	paritytest.Run(t, "testdata/parity/data.jsonl", "safeJsonParse", 1277, func(args []json.RawMessage) (any, error, bool) {
		text, ok := paritytest.StringArg(args[0])
		if !ok {
			return nil, nil, false
		}
		var opts Options
		if len(args) > 1 {
			var o struct {
				MaxBytes, MaxDepth *float64
				ProtoPolicy        *string
			}
			if err := json.Unmarshal(args[1], &o); err != nil {
				t.Fatal(err)
			}
			if o.MaxBytes != nil {
				// Zero means no limit here; fractions do not fit an int.
				if *o.MaxBytes != math.Trunc(*o.MaxBytes) {
					return nil, nil, false
				}
				opts.MaxBytes = int(*o.MaxBytes)
			}
			if o.MaxDepth != nil {
				if *o.MaxDepth != math.Trunc(*o.MaxDepth) {
					return nil, nil, false
				}
				opts.MaxDepth = new(int(*o.MaxDepth))
			}
			if o.ProtoPolicy != nil {
				switch *o.ProtoPolicy {
				case "preserve":
					opts.ProtoPolicy = Preserve
				case "strip":
					opts.ProtoPolicy = Strip
				case "reject":
					opts.ProtoPolicy = Reject
				default:
					opts.ProtoPolicy = ProtoPolicy(99)
				}
			}
		}
		got, err := Parse(text, opts)
		return got, err, true
	})
}

func TestParse(t *testing.T) {
	t.Run("given a syntax error, then invalid format", func(t *testing.T) {
		for _, s := range []string{"", "{", "01", "1 2"} {
			if _, err := Parse(s, Options{}); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("Parse(%q) error = %v", s, err)
			}
		}
	})
	t.Run("given a number beyond float64, then infinity as in JavaScript", func(t *testing.T) {
		got, err := Parse("[1e400,-1e400,{\"a\":2}]", Options{})
		want := []any{math.Inf(1), math.Inf(-1), map[string]any{"a": 2.0}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Parse = %v, %v", got, err)
		}
	})
	t.Run("given very deep input and a depth limit, then the depth limit is exact", func(t *testing.T) {
		deep := strings.Repeat("[", 9000) + strings.Repeat("]", 9000)
		if _, err := Parse(deep, Options{MaxDepth: new(8999)}); !errors.Is(err, errs.ErrOutOfRange) {
			t.Fatalf("error = %v", err)
		}
		if _, err := Parse(deep, Options{MaxDepth: new(9000)}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestMemberOrder(t *testing.T) {
	// The first problem in JavaScript's property order is the one reported: array indexes
	// first, then the other names as written.
	depth := 1
	for text, want := range map[string]error{
		`{"constructor":1,"11":[]}`:         errs.ErrOutOfRange,
		`{"constructor":1,"4294967294":[]}`: errs.ErrOutOfRange,
		`{"constructor":1,"4294967295":[]}`: errs.ErrUnsafeKey,
		`{"constructor":1,"4294967296":[]}`: errs.ErrUnsafeKey,
		`{"constructor":1,"01":[]}`:         errs.ErrUnsafeKey,
		`{"constructor":1,"a":[]}`:          errs.ErrUnsafeKey,
		`{"a":[],"constructor":1}`:          errs.ErrOutOfRange,
	} {
		t.Run("given "+text+", then the first problem", func(t *testing.T) {
			if _, err := Parse(text, Options{MaxDepth: &depth, ProtoPolicy: Reject}); !errors.Is(err, want) {
				t.Errorf("error = %v, want %v", err, want)
			}
		})
	}
}

func TestNestedMemberProblem(t *testing.T) {
	t.Run("given a problem below a named member, then it is reported from there", func(t *testing.T) {
		for text, want := range map[string]error{
			`{"a":{"b":{"prototype":1}}}`: errs.ErrUnsafeKey,
			`{"a":{"b":{"c":[]}}}`:        errs.ErrOutOfRange,
		} {
			if _, err := Parse(text, Options{MaxDepth: new(3), ProtoPolicy: Reject}); !errors.Is(err, want) {
				t.Errorf("%s: error = %v, want %v", text, err, want)
			}
		}
	})
}

func TestBareValue(t *testing.T) {
	t.Run("given a bare string naming an unsafe key, then it is a value and not a key", func(t *testing.T) {
		if got, err := Parse(`"__proto__"`, Options{MaxDepth: new(0), ProtoPolicy: Reject}); err != nil || got != "__proto__" {
			t.Errorf("Parse = %v, %v", got, err)
		}
	})
}

func TestNestingLimit(t *testing.T) {
	nested := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	t.Run("given 10000 levels, then parsed", func(t *testing.T) {
		if _, err := Parse(nested(10_000), Options{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("given one level more, then out of range rather than malformed", func(t *testing.T) {
		for _, o := range []Options{{}, {MaxDepth: new(5)}} {
			if _, err := Parse(nested(10_001), o); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("error = %v", err)
			}
		}
	})
	t.Run("given brackets inside a string, then they do not nest", func(t *testing.T) {
		for _, text := range []string{`"` + strings.Repeat("[", 20_000), `["\"` + strings.Repeat("{", 20_000) + `"`, strings.Repeat("[]", 20_000)} {
			if _, err := Parse(text, Options{}); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("error = %v", err)
			}
		}
	})
}

func TestNestingCount(t *testing.T) {
	t.Run("given malformed text with exactly 10000 levels, then malformed", func(t *testing.T) {
		if _, err := Parse(strings.Repeat("[", 10_000), Options{}); !errors.Is(err, errs.ErrInvalidFormat) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given too deep nesting among other characters and closed strings, then out of range", func(t *testing.T) {
		for _, text := range []string{strings.Repeat("[1,", 10_001), `["\\",` + strings.Repeat("[", 10_000), strings.Repeat(`{"a":`, 10_001)} {
			if _, err := Parse(text, Options{}); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("%.10q: error = %v", text, err)
			}
		}
	})
}
