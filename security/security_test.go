package security

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/whatwg"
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

// asUpstream ends the list at the first origin that does not parse: upstream ends the
// check there (origin-after-bad-entry), the port goes on. cut counts the changed lists.
func asUpstream(o RedirectOptions, cut *int) RedirectOptions {
	for i, origin := range o.AllowedOrigins {
		if _, ok := whatwg.Parse(origin); !ok {
			if i < len(o.AllowedOrigins)-1 {
				*cut++
			}
			o.AllowedOrigins = o.AllowedOrigins[:i]
			break
		}
	}
	return o
}

func TestRedirectParity(t *testing.T) {
	cut := 0
	defer func() {
		if cut != 102 {
			t.Errorf("origin-after-bad-entry rewrote %d calls, want 102", cut)
		}
	}()
	paritytest.Run(t, recording, "isSafeRedirectUrl", 5113, func(args []json.RawMessage) (any, error, bool) {
		value, ok := paritytest.StringArg(args[0])
		return IsSafeRedirectURL(value, asUpstream(option[redirect](t, args, 1).options(), &cut)), nil, ok
	})
}

func TestRedirectTargetParity(t *testing.T) {
	cut := 0
	defer func() {
		if cut != 24 {
			t.Errorf("origin-after-bad-entry rewrote %d calls, want 24", cut)
		}
	}()
	paritytest.Run(t, recording, "getSafeRedirectTarget", 503, func(args []json.RawMessage) (any, error, bool) {
		value, ok := paritytest.StringArg(args[0])
		o := option[redirect](t, args, 1)
		got, err := SafeRedirectTarget(value, o.Fallback, asUpstream(o.options(), &cut))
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
	// replacement-patterns: upstream expands "$&", "$$", "$`" and "$'" in the replacement.
	expanded := 0
	defer func() {
		if expanded != 66 {
			t.Errorf("replacement-patterns excluded %d calls, want 66", expanded)
		}
	}()
	paritytest.Run(t, recording, "sanitizeFilename", 1460, func(args []json.RawMessage) (any, error, bool) {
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
		// In two calls upstream's expansion happens to give the same text.
		same := name == ".*nul" || name == "\":>A:.pdf\ufeff\u061c"
		// Only a result that still shows the pattern differs: upstream has expanded it.
		if r := o.Replacement; !same && err == nil && r != nil && strings.ContainsAny(name, forbidden) &&
			(strings.Contains(*r, "$$") || strings.Contains(*r, "$&") || strings.Contains(*r, "$`") || strings.Contains(*r, "$'")) &&
			// A cut result may keep the "$" of a pattern that upstream replaced; "$$" leaves one.
			(strings.Contains(got, *r) || !strings.HasPrefix(*r, "$$") && strings.Contains(got, "$")) {
			expanded++
			return nil, nil, false
		}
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
	t.Run("given an origin that does not parse, then the others still count and nothing more", func(t *testing.T) {
		o := RedirectOptions{AllowedOrigins: []string{"", "https://[", "https://example.com/path", "https://example.com"}}
		if !IsSafeRedirectURL("https://example.com/", o) {
			t.Error("rejected after a bad origin")
		}
		if IsSafeRedirectURL("https://evil.com/", o) {
			t.Error("accepted an origin that is not listed")
		}
		o.AllowedOrigins = o.AllowedOrigins[:3]
		if IsSafeRedirectURL("https://example.com/", o) {
			t.Error("accepted without a valid origin")
		}
	})
}

func TestCharacterBoundaries(t *testing.T) {
	t.Run("given the edges of each invisible range, then only those inside are removed", func(t *testing.T) {
		for _, r := range []rune{0x1f, 0x7f, 0x061c, 0x200e, 0x200f, 0x202a, 0x202e, 0x2066, 0x2069} {
			got, err := SanitizeFilename("a"+string(r)+"b", FilenameOptions{})
			if err != nil || got != "ab" || IsSafeRelativePath("a"+string(r)+"b") {
				t.Errorf("%U: %q, %v", r, got, err)
			}
		}
		for _, r := range []rune{0x2010, 0x202f, 0x206a, 0x80} {
			if !IsSafeRelativePath("a" + string(r) + "b") {
				t.Errorf("%U rejected", r)
			}
		}
	})
	t.Run("given a drive letter at either end of the alphabet, then rejected", func(t *testing.T) {
		for _, path := range []string{"a:x", "z:x", "A:x", "Z:x"} {
			if IsSafeRelativePath(path) {
				t.Errorf("%q accepted", path)
			}
		}
		for _, path := range []string{"@:x", "{:x", "1:x"} {
			if !IsSafeRelativePath(path) {
				t.Errorf("%q rejected", path)
			}
		}
	})
	t.Run("given controls in a redirect, then rejected, and U+0080 is not one", func(t *testing.T) {
		for _, value := range []string{"/a\x1fb", "/a\x7fb"} {
			if IsSafeRedirectURL(value, RedirectOptions{}) {
				t.Errorf("%q accepted", value)
			}
		}
		if !IsSafeRedirectURL("/a\u0080b", RedirectOptions{}) {
			t.Error("U+0080 rejected")
		}
	})
	t.Run("given a fallback ending in a dot that is too long, then it is cut as a stem", func(t *testing.T) {
		if got, err := SanitizeFilename("", FilenameOptions{Fallback: "abc.", MaxLength: 2}); err != nil || got != "ab" {
			t.Errorf("SanitizeFilename = %q, %v", got, err)
		}
	})
	t.Run("given an empty query name and value, then the query is kept", func(t *testing.T) {
		if got := SanitizeURLForLogging("https://example.com/?=", LogOptions{}); got != "https://example.com/?=" {
			t.Errorf("got %q", got)
		}
	})
}

func TestDoubledPercent(t *testing.T) {
	// A later check also refuses such a URL, so the scan is tested on its own.
	t.Run("given a percent sign before an encoded slash, when scanned, then the escape is found", func(t *testing.T) {
		for _, s := range []string{"/%%2f", "%%2f"} {
			if !ambiguousEscape(s) {
				t.Errorf("ambiguousEscape(%q) = false", s)
			}
		}
	})
}

func TestFilenameReplacementIsLiteral(t *testing.T) {
	for _, replacement := range []string{"$&", "$$", "$`", "$'", "a$&b"} {
		got, err := SanitizeFilename("x:y", FilenameOptions{Replacement: &replacement})
		if want := "x" + replacement + "y"; err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", replacement, got, err, want)
		}
	}
}

func TestFilenameFallbackWhenNothingSurvives(t *testing.T) {
	t.Run("given a length that leaves only dots, then the whole short fallback", func(t *testing.T) {
		got, err := SanitizeFilename("con", FilenameOptions{Replacement: new("..."), Fallback: "ab", MaxLength: 3})
		if err != nil || got != "ab" {
			t.Errorf("SanitizeFilename = %q, %v", got, err)
		}
	})
}
