// Package security checks redirect targets and relative paths, cleans file names and
// removes secrets from URLs before they are logged. For constant-time comparison use
// crypto/subtle.
package security

import (
	"fmt"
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
		switch high, low := s[i+1], s[i+2]|0x20; high {
		case '0', '1':
			if isHex(s[i+2]) {
				return true
			}
		case '2':
			if low == 'f' || s[i+2] == '5' {
				return true
			}
		case '5':
			if low == 'c' {
				return true
			}
		case '7':
			if low == 'f' {
				return true
			}
		}
		s = s[i+1:]
	}
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'f' }

func unhex(c byte) byte {
	if c <= '9' {
		return c - '0'
	}
	return c | 0x20 - 'a' + 10
}

// completeEscapes reports whether every "%" of s, which is valid UTF-8, starts an escape
// and the bytes the escapes stand for make UTF-8.
func completeEscapes(s string) bool {
	if strings.IndexByte(s, '%') < 0 {
		return true
	}
	var stack [256]byte
	decoded := stack[:0]
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '%' {
			if i+2 >= len(s) || !isHex(s[i+1]) || !isHex(s[i+2]) {
				return false
			}
			c = unhex(s[i+1])<<4 | unhex(s[i+2])
			i += 2
		}
		decoded = append(decoded, c)
	}
	return utf8.Valid(decoded)
}

// hasPrefixFold reports whether s starts with prefix, in ASCII letters of either case.
func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := range len(prefix) {
		c := s[i]
		if c-'A' < 26 {
			c += 'a' - 'A'
		}
		if c != prefix[i] {
			return false
		}
	}
	return true
}

// IsSafeRedirectURL reports whether value is a path on the current site or an http or
// https URL with one of the allowed origins. Anything doubtful is false.
func IsSafeRedirectURL(value string, o RedirectOptions) bool {
	if value == "" || !utf8.ValidString(value) || strings.ContainsFunc(value, hidden) || ambiguousEscape(value) {
		return false
	}
	if !completeEscapes(value) {
		return false
	}
	if value[0] == '/' {
		return !o.DisallowRelative && !strings.HasPrefix(value, "//")
	}
	if !hasPrefixFold(value, "http://") && !hasPrefixFold(value, "https://") {
		return false
	}
	target, ok := whatwg.Parse(value)
	if !ok || target.Username != "" || target.Password != "" {
		return false
	}
	// An entry that is not an origin allows nothing; the others still count.
	for _, origin := range o.AllowedOrigins {
		allowed, ok := whatwg.Parse(origin)
		if !ok {
			continue
		}
		if allowed.Username == "" && allowed.Password == "" && allowed.Path == "/" &&
			(allowed.Query == nil || *allowed.Query == "") && (allowed.Fragment == nil || *allowed.Fragment == "") &&
			(allowed.Scheme == "https" || allowed.Scheme == "http") &&
			// Both are http or https, whose origin is these three parts.
			allowed.Scheme == target.Scheme && allowed.Host == target.Host && allowed.Port == target.Port {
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
