package security

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/data.jsonl"

func option[T any](t *testing.T, args []json.RawMessage, at int) (o T) {
	if at < len(args) {
		if err := json.Unmarshal(args[at], &o); err != nil {
			t.Fatal(err)
		}
	}
	return o
}

type redirect struct {
	AllowedOrigins []string
	AllowRelative  *bool
	Fallback       string
}

func (r redirect) options() RedirectOptions {
	return RedirectOptions{AllowedOrigins: r.AllowedOrigins, DisallowRelative: r.AllowRelative != nil && !*r.AllowRelative}
}

func TestRedirectParity(t *testing.T) {
	paritytest.Run(t, recording, "isSafeRedirectUrl", 5113, func(args []json.RawMessage) (any, error, bool) {
		value, ok := paritytest.StringArg(args[0])
		return IsSafeRedirectURL(value, option[redirect](t, args, 1).options()), nil, ok
	})
}

func TestRedirectTargetParity(t *testing.T) {
	paritytest.Run(t, recording, "getSafeRedirectTarget", 503, func(args []json.RawMessage) (any, error, bool) {
		value, ok := paritytest.StringArg(args[0])
		o := option[redirect](t, args, 1)
		got, err := SafeRedirectTarget(value, o.Fallback, o.options())
		return got, err, ok
	})
}

func TestLoggingParity(t *testing.T) {
	paritytest.Run(t, recording, "sanitizeUrlForLogging", 5087, func(args []json.RawMessage) (any, error, bool) {
		value, ok := paritytest.StringArg(args[0])
		o := option[struct {
			SensitiveQueryKeys []string
			CaseSensitive      bool
			Replacement        *string
			PreserveFragment   bool
		}](t, args, 1)
		return SanitizeURLForLogging(value, LogOptions{SensitiveQueryKeys: o.SensitiveQueryKeys, CaseSensitive: o.CaseSensitive, Replacement: o.Replacement, PreserveFragment: o.PreserveFragment}), nil, ok
	})
}

func TestFilenameParity(t *testing.T) {
	paritytest.Run(t, recording, "sanitizeFilename", 1526, func(args []json.RawMessage) (any, error, bool) {
		name, ok := paritytest.StringArg(args[0])
		o := option[struct {
			Replacement *string
			Fallback    string
			MaxLength   *float64
		}](t, args, 1)
		opts := FilenameOptions{Replacement: o.Replacement, Fallback: o.Fallback}
		if o.MaxLength != nil {
			if *o.MaxLength != math.Trunc(*o.MaxLength) {
				return nil, nil, false
			}
			opts.MaxLength = int(*o.MaxLength)
		}
		got, err := SanitizeFilename(name, opts)
		return got, err, ok
	})
}

func TestRelativePathParity(t *testing.T) {
	paritytest.Run(t, recording, "isSafeRelativePath", 1013, func(args []json.RawMessage) (any, error, bool) {
		path, ok := paritytest.StringArg(args[0])
		return IsSafeRelativePath(path), nil, ok
	})
}

func TestHostileRedirects(t *testing.T) {
	opts := RedirectOptions{AllowedOrigins: []string{"https://example.com"}}
	for name, value := range map[string]string{
		"protocol relative":    "//evil.com",
		"backslash":            "/\\evil.com",
		"tab":                  "/\t/evil.com",
		"encoded slash":        "/%2fevil.com",
		"double encoding":      "/%252f",
		"credentials":          "https://example.com@evil.com/",
		"own credentials":      "https://u@example.com/",
		"other scheme":         "javascript://example.com/",
		"one slash":            "https:/example.com",
		"other port":           "https://example.com:444/",
		"other host":           "https://example.com.evil.com/",
		"broken UTF-8":         "/%C3",
		"invalid UTF-8 input":  "/\xff",
		"non-breaking space":   "/\u00a0",
		"empty":                "",
		"relative without dot": "dashboard",
	} {
		t.Run(name, func(t *testing.T) {
			if IsSafeRedirectURL(value, opts) {
				t.Errorf("accepted %q", value)
			}
		})
	}
	for name, value := range map[string]string{"path": "/a?b=c#d", "same origin": "HTTPS://EXAMPLE.com:443/x", "encoded UTF-8": "/%C3%A9"} {
		t.Run(name, func(t *testing.T) {
			if !IsSafeRedirectURL(value, opts) {
				t.Errorf("rejected %q", value)
			}
		})
	}
}

func TestOptionErrors(t *testing.T) {
	t.Run("given an unsafe fallback, then an error", func(t *testing.T) {
		if _, err := SafeRedirectTarget("/a", "//evil", RedirectOptions{}); !errors.Is(err, errs.ErrInvalidArgType) {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("given an unsafe replacement, fallback or length, then an error", func(t *testing.T) {
		for _, c := range []struct {
			o    FilenameOptions
			want error
		}{
			{FilenameOptions{Replacement: new("/")}, errs.ErrInvalidArgValue},
			{FilenameOptions{Replacement: new("\u202e")}, errs.ErrInvalidArgValue},
			{FilenameOptions{Fallback: "  "}, errs.ErrInvalidArgValue},
			{FilenameOptions{Fallback: "a/b"}, errs.ErrInvalidArgValue},
			{FilenameOptions{Fallback: "a\n"}, errs.ErrInvalidArgValue},
			{FilenameOptions{MaxLength: -1}, errs.ErrOutOfRange},
		} {
			if _, err := SanitizeFilename("x", c.o); !errors.Is(err, c.want) {
				t.Errorf("%+v: %v", c.o, err)
			}
		}
	})
}

func TestOriginOrder(t *testing.T) {
	t.Run("given an origin that does not parse, then later ones are not tried, as upstream does", func(t *testing.T) {
		const value = "https://example.com/"
		if IsSafeRedirectURL(value, RedirectOptions{AllowedOrigins: []string{"", "https://example.com"}}) {
			t.Error("accepted after a bad origin")
		}
		if !IsSafeRedirectURL(value, RedirectOptions{AllowedOrigins: []string{"https://example.com", ""}}) {
			t.Error("rejected before the bad origin")
		}
	})
}
