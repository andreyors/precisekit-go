package validate

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/uni"
	"github.com/andreyors/precisekit-go/internal/whatwg"
)

// Limits of an address, counted in UTF-16 code units as the original counts them.
const (
	maxEmail     = 254
	maxLocalPart = 64
)

// Limits of a number checked by IsValidLuhn.
const (
	minLuhnDigits = 2
	maxLuhnDigits = 64
)

// MaxPunycodeHost is the longest serialised host with an "xn--" label that IsURL accepts.
// It bounds the work of checking such labels, which decodes and encodes them again. A DNS name
// has at most 253 bytes, but a Unicode host that URL parsing takes can encode to more than this,
// through characters such as U+3316 that map to several, and IsURL then refuses it.
const MaxPunycodeHost = 1 << 16

// IsEmail reports whether s looks like local@domain.tld. It is a pragmatic syntax check, not
// RFC 5322, and cannot tell whether the mailbox exists. No label of the domain may start or
// end with a hyphen.
func IsEmail(s string) bool {
	local, domain, found := strings.Cut(s, "@")
	if !found || longer(s, maxEmail) || strings.Contains(domain, "@") || hasSpace(s) {
		return false
	}
	// The last label needs two code points and something before its dot.
	dot := strings.LastIndexByte(domain, '.')
	if local == "" || dot < 1 || utf8.RuneCountInString(domain[dot+1:]) < 2 {
		return false
	}
	return !longer(local, maxLocalPart) &&
		!strings.HasPrefix(local, ".") && !strings.HasSuffix(local, ".") && !strings.Contains(local, "..") &&
		!strings.HasPrefix(domain, ".") && !strings.HasPrefix(domain, "-") && !strings.Contains(domain, ".-") && !strings.Contains(domain, "..") &&
		!strings.HasSuffix(domain, "-") && !strings.Contains(domain, "-.")
}

// hasSpace reports whether s has a space. It reads ASCII by the byte.
func hasSpace(s string) bool {
	for i := range len(s) {
		switch c := s[i]; {
		case c >= utf8.RuneSelf:
			return strings.ContainsFunc(s[i:], uni.IsSpace)
		case c == ' ' || c-'\t' <= '\r'-'\t':
			return true
		}
	}
	return false
}

// longer reports whether s has more than limit UTF-16 code units. It never has more of them
// than bytes, so a short string is not counted.
func longer(s string, limit int) bool { return len(s) > limit && length(s) > limit }

// length counts the UTF-16 code units of s.
func length(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// IsURL reports whether s is an absolute URL with an allowed protocol and a host; a file URL
// needs no host. A protocol is written in lower case, with or without its colon: "https" or
// "https:". Without any argument http and https are allowed; an empty, non-nil list allows
// nothing.
//
// A control character or a line break anywhere in s is refused, although URL parsing would
// remove or encode it. In an "http:", "https:", "ws:", "wss:", "ftp:" or "file:" URL every
// host with an "xn--" label must be valid under UTS #46 as a whole, the Bidi rule on its
// other labels included, and at most MaxPunycodeHost bytes.
func IsURL(s string, protocols ...string) bool {
	if s == "" || strings.TrimFunc(s, uni.IsSpace) != s || strings.ContainsFunc(s, breaksURL) {
		return false
	}
	if protocols == nil {
		protocols = []string{"http:", "https:"}
	}
	u, ok := whatwg.Parse(s)
	if !ok || u.Host == "" && u.Scheme != "file" {
		return false
	}
	allowed := slices.ContainsFunc(protocols, func(p string) bool { return strings.TrimSuffix(p, ":") == u.Scheme })
	return allowed && validPunycode(u)
}

// validPunycode checks the "xn--" labels of a domain. The host of another scheme is opaque.
func validPunycode(u *whatwg.URL) bool {
	if !strings.HasPrefix(u.Host, "xn--") && !strings.Contains(u.Host, ".xn--") {
		return true
	}
	switch u.Scheme {
	case "http", "https", "ws", "wss", "ftp", "file":
		return len(u.Host) <= MaxPunycodeHost && whatwg.ValidDomain(u.Host)
	}
	return true
}

// breaksURL reports a control character or a line or paragraph separator.
func breaksURL(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }

// IsUUID reports whether s is an RFC 9562 UUID of version 1 to 8, in either case.
func IsUUID(s string) bool {
	_, ok := version(s)
	return ok
}

// IsUUIDVersion reports whether s is a UUID of the given version.
func IsUUIDVersion(s string, wanted int) bool {
	got, ok := version(s)
	return ok && got == wanted
}

// hexDigit marks the ASCII hexadecimal digits.
var hexDigit = [256]bool{
	'0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true, '8': true, '9': true,
	'a': true, 'b': true, 'c': true, 'd': true, 'e': true, 'f': true,
	'A': true, 'B': true, 'C': true, 'D': true, 'E': true, 'F': true,
}

// version returns the version digit of a UUID.
func version(s string) (int, bool) {
	const length, versionAt, variantAt = 36, 14, 19
	if len(s) != length {
		return 0, false
	}
	for i := range length {
		switch c := s[i]; {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return 0, false
			}
		case i == versionAt:
			if c < '1' || c > '8' {
				return 0, false
			}
		case i == variantAt:
			switch c {
			case '8', '9', 'a', 'b', 'A', 'B':
			default:
				return 0, false
			}
		default:
			if !hexDigit[c] {
				return 0, false
			}
		}
	}
	return int(s[versionAt] - '0'), true
}

// IsValidLuhn reports whether s is a number with a valid Luhn check digit: 2 to 64 ASCII
// digits, where one space or one hyphen may stand between two digits.
func IsValidLuhn(s string) bool {
	digits, sum, double, separated := 0, 0, false, false
	for i := len(s) - 1; i >= 0; i-- {
		switch c := s[i]; {
		case c >= '0' && c <= '9' && digits < maxLuhnDigits:
			digit := int(c - '0')
			if double {
				digit *= 2
				if digit > 9 {
					digit -= 9
				}
			}
			digits, sum, double, separated = digits+1, sum+digit, !double, false
		case (c == ' ' || c == '-') && digits > 0 && !separated:
			separated = true
		default:
			return false
		}
	}
	return !separated && digits >= minLuhnDigits && sum%10 == 0
}
