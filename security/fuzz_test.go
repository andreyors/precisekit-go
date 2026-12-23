package security

import (
	"path"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/whatwg"
)

// pieces builds text from the parts that redirect and path checks care about.
func pieces(choices []byte, parts ...string) string {
	var out strings.Builder
	for _, c := range choices {
		out.WriteString(parts[int(c)%len(parts)])
	}
	return out.String()
}

var urlParts = []string{"https://", "http://", "//", "/", "\\", "example.com", "evil.test", "good.test", "@", ":", ".", "..",
	"%2f", "%2e", "%5c", "%25", "%00", "%41", "?", "#", "a", " ", "\t", "\n", "１２７", "。", "xn--", "0x7f", "[", "]", "443", "ß", "é", "\u200d"}

func FuzzRedirect(f *testing.F) {
	allowed := []string{"https://example.com", "http://good.test:8080"}
	for _, s := range []string{"/home", "//evil.test", "https://example.com/a", "http://good.test:8080/", "https://evil.test", "ftp://example.com"} {
		f.Add(s, []byte(nil))
	}
	f.Add("", []byte{0, 5, 3, 20})
	reached := fuzztest.RequireKinds(f, "relative", "absolute", "rejected")
	f.Fuzz(func(t *testing.T, value string, choices []byte) {
		value += pieces(choices, urlParts...)
		if !IsSafeRedirectURL(value, RedirectOptions{AllowedOrigins: allowed}) {
			reached("rejected")
			return
		}
		if strings.HasPrefix(value, "/") {
			reached("relative")
			// A browser resolves the path against the current page.
			if strings.HasPrefix(value, "//") || strings.ContainsAny(value, "\\\t\r\n") {
				t.Fatalf("%q leaves the site", value)
			}
			return
		}
		reached("absolute")
		u, ok := whatwg.Parse(value)
		if !ok || !slices.Contains(allowed, u.Origin()) || u.Username != "" || u.Password != "" {
			t.Fatalf("%q was accepted, parsed %+v", value, u)
		}
	})
}

func FuzzValidRedirect(f *testing.F) {
	f.Add([]byte("abc"), false)
	f.Add([]byte{}, true)
	reached := fuzztest.RequireKinds(f, "relative", "absolute")
	f.Fuzz(func(t *testing.T, choices []byte, absolute bool) {
		value := "/" + pieces(choices, "a", "b", "1", "-", "_", "~", "%20", "%C3%A9", "é")
		if absolute {
			reached("absolute")
			value = "https://example.com" + value
		} else {
			reached("relative")
			if strings.HasPrefix(value, "//") {
				return
			}
		}
		if !IsSafeRedirectURL(value, RedirectOptions{AllowedOrigins: []string{"https://example.com"}}) {
			t.Fatalf("%q was rejected", value)
		}
	})
}

func FuzzRelativePath(f *testing.F) {
	for _, s := range []string{"a/b.txt", "../a", "/a", "a//b", "C:x", "a/./b"} {
		f.Add(s)
	}
	reached := fuzztest.RequireKinds(f, "accepted", "rejected")
	f.Fuzz(func(t *testing.T, p string) {
		if !IsSafeRelativePath(p) {
			reached("rejected")
			return
		}
		reached("accepted")
		if joined := path.Join("/base", p); joined != "/base/"+p {
			t.Fatalf("%q joins to %q", p, joined)
		}
	})
}

func FuzzFilename(f *testing.F) {
	for _, s := range []string{"report.pdf", "../x", "CON", " . ", "a\u202ez.txt", strings.Repeat("é", 300) + ".txt"} {
		f.Add(s)
	}
	reached := fuzztest.RequireKinds(f, "shortened", "kept", "changed")
	f.Fuzz(func(t *testing.T, name string) {
		got, err := SanitizeFilename(name, FilenameOptions{})
		if err != nil || !IsSafeRelativePath(got) {
			t.Fatalf("%q became %q, %v", name, got, err)
		}
		if strings.ContainsAny(got, forbidden) || strings.ContainsFunc(got, invisible) || utf8.RuneCountInString(got) > 255 {
			t.Fatalf("%q became %q", name, got)
		}
		switch {
		case utf8.RuneCountInString(name) > 255:
			reached("shortened")
		case got == name:
			reached("kept")
		default:
			reached("changed")
		}
		if again, _ := SanitizeFilename(got, FilenameOptions{}); again != got && utf8.RuneCountInString(name) <= 255 {
			t.Fatalf("cleaning %q twice gave %q then %q", name, got, again)
		}
	})
}

func FuzzLogURL(f *testing.F) {
	for _, s := range []string{"https://u:p@example.com/?token=abc&a=1#f", "nonsense", "https://example.com/?PASSWORD=%zz", "https://example.com/"} {
		f.Add(s)
	}
	reached := fuzztest.RequireKinds(f, "invalid", "redacted", "clean")
	f.Fuzz(func(t *testing.T, value string) {
		got := SanitizeURLForLogging(value, LogOptions{})
		if got == invalidURL {
			reached("invalid")
			return
		}
		u, ok := whatwg.Parse(got)
		if !ok || u.Username != "" || u.Password != "" || u.Fragment != nil {
			t.Fatalf("%q became %q", value, got)
		}
		if strings.Contains(got, "%5BREDACTED%5D") {
			reached("redacted")
		} else {
			reached("clean")
		}
		if again := SanitizeURLForLogging(got, LogOptions{}); again != got {
			t.Fatalf("%q: %q then %q", value, got, again)
		}
	})
}
