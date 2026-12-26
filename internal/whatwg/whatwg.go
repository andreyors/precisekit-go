// Package whatwg parses absolute URLs the way the WHATWG URL Standard and Node's
// `new URL` do. net/url differs from both, so it cannot stand in for them.
package whatwg

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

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

// defaultPort is the port of a special scheme that needs no mention; file has none.
func defaultPort(scheme string) (port string, special bool) {
	switch scheme {
	case "ftp":
		return "21", true
	case "file":
		return "", true
	case "http", "ws":
		return "80", true
	case "https", "wss":
		return "443", true
	}
	return "", false
}

func isSpecial(scheme string) bool {
	_, ok := defaultPort(scheme)
	return ok
}

// parsed holds a URL together with what its optional components point to.
type parsed struct {
	URL
	query, fragment string
}

// Parse reads an absolute URL. It reports false where `new URL(input)` throws.
func Parse(input string) (*URL, bool) {
	input = trimControls(strings.ToValidUTF8(input, "\ufffd"))
	input = removeTabsAndNewlines(input)
	scheme, rest, ok := strings.Cut(input, ":")
	if !ok || !validScheme(scheme) {
		return nil, false
	}
	p := &parsed{URL: URL{Scheme: strings.ToLower(scheme)}}
	u := &p.URL
	special := isSpecial(u.Scheme)
	if before, fragment, ok := strings.Cut(rest, "#"); ok {
		rest = before
		p.fragment = encode(fragment, &fragmentSet)
		u.Fragment = &p.fragment
	}
	if before, query, ok := strings.Cut(rest, "?"); ok {
		rest = before
		set := &querySet
		if special {
			set = &specialQuerySet
		}
		p.query = encode(query, set)
		u.Query = &p.query
	}
	// "\" separates like "/" in special URLs.
	if special && strings.IndexByte(rest, '\\') >= 0 {
		rest = strings.ReplaceAll(rest, `\`, "/")
	}
	switch {
	case u.Scheme == "file":
		ok = u.parseFile(rest)
	case special:
		ok = u.parseAuthority(strings.TrimLeft(rest, "/"))
	case strings.HasPrefix(rest, "//"):
		ok = u.parseAuthority(rest[2:])
	case strings.HasPrefix(rest, "/"):
		u.setPath(rest[1:])
		ok = true
	default:
		// An opaque path. A space that precedes "?" or "#" is encoded, so that it survives.
		u.Path = encode(rest, &controlSet)
		if strings.HasSuffix(u.Path, " ") && (u.Query != nil || u.Fragment != nil) {
			u.Path = u.Path[:len(u.Path)-1] + "%20"
		}
		ok = true
	}
	return u, ok
}

// trimControls removes C0 controls and spaces from both ends.
func trimControls(s string) string {
	for s != "" && s[0] <= ' ' {
		s = s[1:]
	}
	for s != "" && s[len(s)-1] <= ' ' {
		s = s[:len(s)-1]
	}
	return s
}

func removeTabsAndNewlines(s string) string {
	n := 0
	for i := range len(s) {
		if c := s[i]; c == '\t' || c == '\n' || c == '\r' {
			n++
		}
	}
	if n == 0 {
		return s
	}
	var out strings.Builder
	out.Grow(len(s) - n)
	for i := range len(s) {
		if c := s[i]; c != '\t' && c != '\n' && c != '\r' {
			out.WriteByte(c)
		}
	}
	return out.String()
}

func validScheme(s string) bool {
	for i, r := range s {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
		if !letter && (i == 0 || !(r >= '0' && r <= '9' || r == '+' || r == '-' || r == '.')) {
			return false
		}
	}
	return s != ""
}

// parseAuthority reads "user:password@host:port/path", the text after "//".
func (u *URL) parseAuthority(rest string) bool {
	authority, path, hasPath := strings.Cut(rest, "/")
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		username, password, _ := strings.Cut(authority[:at], ":")
		u.Username, u.Password = encode(username, &userinfoSet), encode(password, &userinfoSet)
		authority = authority[at+1:]
		if authority == "" {
			return false
		}
	}
	host, port, hasPort := cutPort(authority)
	if host == "" && (isSpecial(u.Scheme) || hasPort) {
		return false
	}
	u.hasHost = true
	if host != "" {
		parsed, ok := parseHost(host, !isSpecial(u.Scheme))
		if !ok {
			return false
		}
		u.Host = parsed
	}
	if port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil {
			return false
		}
		// A port without leading zeros is its own canonical form.
		value := port
		if port[0] == '0' {
			value = strconv.FormatUint(n, 10)
		}
		if standard, _ := defaultPort(u.Scheme); value != standard {
			u.Port = value
		}
	}
	if hasPath || isSpecial(u.Scheme) {
		u.setPath(path)
	}
	return true
}

// cutPort splits at the first ":" outside brackets.
func cutPort(s string) (host, port string, found bool) {
	bracket := false
	for i := range len(s) {
		switch s[i] {
		case '[':
			bracket = true
		case ']':
			bracket = false
		case ':':
			if !bracket {
				return s[:i], s[i+1:], true
			}
		}
	}
	return s, "", false
}

// isDrive reports a Windows drive letter such as "C:" or "c|".
func isDrive(s string) bool {
	return len(s) == 2 && (s[0]|0x20 >= 'a' && s[0]|0x20 <= 'z') && (s[1] == ':' || s[1] == '|')
}

// parseFile reads what follows "file:".
func (u *URL) parseFile(rest string) bool {
	u.hasHost = true
	after, ok := strings.CutPrefix(rest, "//")
	if !ok {
		u.setPath(strings.TrimPrefix(rest, "/"))
		return true
	}
	host, path, _ := strings.Cut(after, "/")
	if isDrive(host) {
		u.setPath(after)
		return true
	}
	u.setPath(path)
	if host == "" {
		return true
	}
	parsed, ok := parseHost(host, false)
	if parsed != "localhost" {
		u.Host = parsed
	}
	return ok
}

// dots returns 1 for a "." segment, 2 for a ".." segment, and 0 for any other; "%2e"
// stands for a dot.
func dots(part string) int {
	n := 0
	for part != "" && n < 3 {
		switch {
		case part[0] == '.':
			part = part[1:]
		case len(part) >= 3 && part[0] == '%' && part[1] == '2' && part[2]|0x20 == 'e':
			part = part[3:]
		default:
			return 0
		}
		n++
	}
	if part != "" || n > 2 {
		return 0
	}
	return n
}

// setPath normalises the segments after the leading "/", resolving dot segments.
func (u *URL) setPath(path string) {
	file := u.Scheme == "file"
	// out holds "/" and a segment, for each segment.
	var stack [128]byte
	out := stack[:0]
	segments := 0
	for rest, more := path, true; more; {
		var part string
		part, rest, more = strings.Cut(rest, "/")
		switch dots(part) {
		case 2:
			// The drive letter of a file URL stays.
			if segments > 0 && !(file && segments == 1 && isDrive(string(out[1:])) && out[2] == ':') {
				out = out[:bytes.LastIndexByte(out, '/')]
				segments--
			}
			if !more {
				out = append(out, '/')
				segments++
			}
		case 1:
			if !more {
				out = append(out, '/')
				segments++
			}
		default:
			out = append(out, '/')
			if file && segments == 0 && isDrive(part) {
				out = append(out, part[0], ':')
			} else {
				out = appendEncoded(out, part, &pathSet)
			}
			segments++
		}
	}
	// The last part always leaves a segment.
	if len(out) == len(path)+1 && string(out[1:]) == path {
		u.Path = "/" + path
		return
	}
	u.Path = string(out)
}

// encodeSet is a percent-encode set of the URL Standard: a bit for every ASCII byte in it.
// Every byte past ASCII is in all of them.
type encodeSet [2]uint64

func newEncodeSet(base encodeSet, more string) encodeSet {
	for i := range len(more) {
		base[more[i]>>6] |= 1 << (more[i] & 63)
	}
	return base
}

func (s *encodeSet) has(c byte) bool { return c >= utf8.RuneSelf || s[c>>6]&(1<<(c&63)) != 0 }

var (
	controlSet      = encodeSet{1<<32 - 1, 1 << 63} // C0 controls and U+007F
	fragmentSet     = newEncodeSet(controlSet, " \"<>`")
	querySet        = newEncodeSet(controlSet, " \"#<>")
	specialQuerySet = newEncodeSet(querySet, "'")
	pathSet         = newEncodeSet(querySet, "?^`{}")
	userinfoSet     = newEncodeSet(pathSet, "/:;=@[\\]|")
)

const upperHex = "0123456789ABCDEF"

// appendEncoded appends s, valid UTF-8, with the bytes of set percent-encoded.
func appendEncoded(out []byte, s string, set *encodeSet) []byte {
	for i := range len(s) {
		if c := s[i]; set.has(c) {
			out = append(out, '%', upperHex[c>>4], upperHex[c&15])
		} else {
			out = append(out, c)
		}
	}
	return out
}

// encode percent-encodes the bytes of s, valid UTF-8, that are in set.
func encode(s string, set *encodeSet) string {
	n := 0
	for i := range len(s) {
		if set.has(s[i]) {
			n++
		}
	}
	if n == 0 {
		return s
	}
	var out strings.Builder
	out.Grow(len(s) + 2*n)
	for i := range len(s) {
		if c := s[i]; set.has(c) {
			out.WriteByte('%')
			out.WriteByte(upperHex[c>>4])
			out.WriteByte(upperHex[c&15])
		} else {
			out.WriteByte(c)
		}
	}
	return out.String()
}

// Href returns the serialised URL.
func (u *URL) Href() string {
	var b strings.Builder
	size := len(u.Scheme) + len(u.Username) + len(u.Password) + len(u.Host) + len(u.Port) + len(u.Path) + len("://:@:?#")
	if u.Query != nil {
		size += len(*u.Query)
	}
	if u.Fragment != nil {
		size += len(*u.Fragment)
	}
	b.Grow(size)
	b.WriteString(u.Scheme)
	b.WriteByte(':')
	switch {
	case u.hasHost:
		b.WriteString("//")
		if u.Username != "" || u.Password != "" {
			b.WriteString(u.Username)
			if u.Password != "" {
				b.WriteByte(':')
				b.WriteString(u.Password)
			}
			b.WriteByte('@')
		}
		b.WriteString(u.Host)
		if u.Port != "" {
			b.WriteByte(':')
			b.WriteString(u.Port)
		}
	case strings.HasPrefix(u.Path, "//"):
		b.WriteString("/.")
	}
	b.WriteString(u.Path)
	if u.Query != nil {
		b.WriteByte('?')
		b.WriteString(*u.Query)
	}
	if u.Fragment != nil {
		b.WriteByte('#')
		b.WriteString(*u.Fragment)
	}
	return b.String()
}

// Origin returns the serialised origin, "null" for an opaque one.
func (u *URL) Origin() string {
	if u.Scheme == "blob" {
		if inner, ok := Parse(u.Path); ok && (inner.Scheme == "http" || inner.Scheme == "https") {
			return inner.Origin()
		}
		return "null"
	}
	if !isSpecial(u.Scheme) || u.Scheme == "file" {
		return "null"
	}
	if u.Port != "" {
		return u.Scheme + "://" + u.Host + ":" + u.Port
	}
	return u.Scheme + "://" + u.Host
}
