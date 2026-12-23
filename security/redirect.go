// Package security checks redirect targets and relative paths, cleans file names and
// removes secrets from URLs before they are logged. For constant-time comparison use
// crypto/subtle.
package security

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
	"github.com/andreyors/precisekit-go/internal/whatwg"
)

// RedirectOptions says where a redirect may lead. The zero value allows only paths.
type RedirectOptions struct {
	// AllowedOrigins are http or https origins, such as "https://example.com".
	AllowedOrigins []string
	// DisallowRelative rejects paths such as "/home".
	DisallowRelative bool
}

// hidden reports the characters that browsers drop, fold or read as something else.
func hidden(r rune) bool { return uni.IsSpace(r) || r <= 0x1f || r == 0x7f || r == '\\' }

// ambiguousEscape finds an encoded control, "/", "\" or "%".
func ambiguousEscape(s string) bool {
	for {
		i := strings.IndexByte(s, '%')
		if i < 0 || i+2 >= len(s) {
			return false
		}
		code := strings.ToLower(s[i+1 : i+3])
		if code == "7f" || code == "2f" || code == "5c" || code == "25" ||
			(code[0] == '0' || code[0] == '1') && strings.IndexByte("0123456789abcdef", code[1]) >= 0 {
			return true
		}
		s = s[i+1:]
	}
}

// IsSafeRedirectURL reports whether value is a path on the current site or an http or
// https URL with one of the allowed origins. Anything doubtful is false.
func IsSafeRedirectURL(value string, o RedirectOptions) bool {
	if value == "" || !utf8.ValidString(value) || strings.ContainsFunc(value, hidden) || ambiguousEscape(value) {
		return false
	}
	// Every escape must be complete and the bytes UTF-8. The decoded text is not used.
	if decoded, err := url.PathUnescape(value); err != nil || !utf8.ValidString(decoded) {
		return false
	}
	if value[0] == '/' {
		return !o.DisallowRelative && !strings.HasPrefix(value, "//")
	}
	lower := strings.ToLower(value[:min(len(value), len("https://"))])
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	target, ok := whatwg.Parse(value)
	if !ok || target.Username != "" || target.Password != "" {
		return false
	}
	// As upstream, an origin that does not parse stops the search: later ones are not
	// reached.
	for _, origin := range o.AllowedOrigins {
		allowed, ok := whatwg.Parse(origin)
		if !ok {
			return false
		}
		if allowed.Username == "" && allowed.Password == "" && allowed.Path == "/" &&
			(allowed.Query == nil || *allowed.Query == "") && (allowed.Fragment == nil || *allowed.Fragment == "") &&
			(allowed.Scheme == "https" || allowed.Scheme == "http") && allowed.Origin() == target.Origin() {
			return true
		}
	}
	return false
}

// SafeRedirectTarget returns value if it is a safe redirect and fallback otherwise. An
// unsafe fallback is an error.
func SafeRedirectTarget(value, fallback string, o RedirectOptions) (string, error) {
	if !IsSafeRedirectURL(fallback, o) {
		return "", fmt.Errorf("%w: the redirect fallback must itself be safe", errs.ErrInvalidArgType)
	}
	if IsSafeRedirectURL(value, o) {
		return value, nil
	}
	return fallback, nil
}
