// Package security checks redirect targets and relative paths, cleans file names and
// removes secrets from URLs before they are logged. For constant-time comparison use
// crypto/subtle.
package security

import ()

// RedirectOptions says where a redirect may lead. The zero value allows only paths.
type RedirectOptions struct {
	// AllowedOrigins are http or https origins, such as "https://example.com".
	AllowedOrigins []string
	// DisallowRelative rejects paths such as "/home".
	DisallowRelative bool
}

// hidden reports the characters that browsers drop, fold or read as something else.
func hidden(r rune) bool {
	var r0 bool
	return r0
}

// ambiguousEscape finds an encoded control, "/", "\" or "%".
func ambiguousEscape(s string) bool {
	var r0 bool
	return r0
}

// IsSafeRedirectURL reports whether value is a path on the current site or an http or
// https URL with one of the allowed origins. Anything doubtful is false.
func IsSafeRedirectURL(value string, o RedirectOptions) bool {
	var r0 bool
	return r0
}

// SafeRedirectTarget returns value if it is a safe redirect and fallback otherwise. An
// unsafe fallback is an error.
func SafeRedirectTarget(value, fallback string, o RedirectOptions) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}
