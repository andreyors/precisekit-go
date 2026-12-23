// Package whatwg parses absolute URLs the way the WHATWG URL Standard and Node's
// `new URL` do. net/url differs from both, so it cannot stand in for them.
package whatwg

// URL is a parsed URL. Every component is stored as it is serialised.
type URL struct {
	Scheme   string  // lower case, without ":"
	Username string  // percent-encoded
	Password string  // percent-encoded
	Host     string  // serialised host; IPv6 in brackets; "" when absent or empty
	Port     string  // "" when absent or the default of the scheme
	Path     string  // percent-encoded
	Query    *string // without "?"; nil when absent
	Fragment *string // without "#"; nil when absent

	hasHost bool
}

// Parse reads an absolute URL. It reports false where `new URL(input)` throws.
func Parse(input string) (*URL, bool) { return nil, false }

// Href returns the serialised URL.
func (u *URL) Href() string { return "" }

// Origin returns the serialised origin, "null" for an opaque one.
func (u *URL) Origin() string { return "" }
