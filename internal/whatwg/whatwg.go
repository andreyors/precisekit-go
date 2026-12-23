// Package whatwg parses absolute URLs the way the WHATWG URL Standard and Node's
// `new URL` do. net/url differs from both, so it cannot stand in for them.
package whatwg

import (
	"slices"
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

// defaultPorts lists the special schemes; file has no port.
var defaultPorts = map[string]string{"ftp": "21", "file": "", "http": "80", "https": "443", "ws": "80", "wss": "443"}

func isSpecial(scheme string) bool {
	_, ok := defaultPorts[scheme]
	return ok
}

// Parse reads an absolute URL. It reports false where `new URL(input)` throws.
func Parse(input string) (*URL, bool) {
	input = strings.TrimFunc(strings.ToValidUTF8(input, "\ufffd"), func(r rune) bool { return r <= ' ' })
	input = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(input)
	scheme, rest, ok := strings.Cut(input, ":")
	if !ok || !validScheme(scheme) {
		return nil, false
	}
	u := &URL{Scheme: strings.ToLower(scheme)}
	if before, fragment, ok := strings.Cut(rest, "#"); ok {
		rest = before
		encoded := encode(fragment, inFragmentSet)
		u.Fragment = &encoded
	}
	if before, query, ok := strings.Cut(rest, "?"); ok {
		rest = before
		set := inQuerySet
		if isSpecial(u.Scheme) {
			set = inSpecialQuerySet
		}
		encoded := encode(query, set)
		u.Query = &encoded
	}
	// "\" separates like "/" in special URLs.
	if isSpecial(u.Scheme) {
		rest = strings.ReplaceAll(rest, `\`, "/")
	}
	switch {
	case u.Scheme == "file":
		ok = u.parseFile(rest)
	case isSpecial(u.Scheme):
		ok = u.parseAuthority(strings.TrimLeft(rest, "/"))
	case strings.HasPrefix(rest, "//"):
		ok = u.parseAuthority(rest[2:])
	case strings.HasPrefix(rest, "/"):
		u.setPath(rest[1:])
		ok = true
	default:
		// An opaque path. A space that precedes "?" or "#" is encoded, so that it survives.
		u.Path = encode(rest, isControl)
		if strings.HasSuffix(u.Path, " ") && (u.Query != nil || u.Fragment != nil) {
			u.Path = u.Path[:len(u.Path)-1] + "%20"
		}
		ok = true
	}
	return u, ok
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
		u.Username, u.Password = encode(username, inUserinfoSet), encode(password, inUserinfoSet)
		authority = authority[at+1:]
		if authority == "" {
			return false
		}
	}
	host, port, hasPort := cutPort(authority)
	if host == "" && (isSpecial(u.Scheme) || hasPort || u.Username != "" || u.Password != "") {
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
		if value := strconv.FormatUint(n, 10); value != defaultPorts[u.Scheme] {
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

// setPath normalises the segments after the leading "/", resolving dot segments.
func (u *URL) setPath(path string) {
	var segments []string
	parts := strings.Split(path, "/")
	for i, part := range parts {
		last := i == len(parts)-1
		switch strings.ReplaceAll(strings.ToLower(part), "%2e", ".") {
		case "..":
			// The drive letter of a file URL stays.
			if n := len(segments); n > 0 && !(u.Scheme == "file" && n == 1 && isDrive(segments[0]) && segments[0][1] == ':') {
				segments = segments[:n-1]
			}
			if last {
				segments = append(segments, "")
			}
		case ".":
			if last {
				segments = append(segments, "")
			}
		default:
			if u.Scheme == "file" && len(segments) == 0 && isDrive(part) {
				part = part[:1] + ":"
			}
			segments = append(segments, encode(part, inPathSet))
		}
	}
	u.Path = ""
	if len(segments) > 0 {
		u.Path = "/" + strings.Join(segments, "/")
	}
}

// The percent-encode sets of the URL Standard.
func inFragmentSet(r rune) bool     { return isControl(r) || strings.ContainsRune(" \"<>`", r) }
func inQuerySet(r rune) bool        { return isControl(r) || strings.ContainsRune(" \"#<>", r) }
func inSpecialQuerySet(r rune) bool { return inQuerySet(r) || r == '\'' }
func inPathSet(r rune) bool         { return inQuerySet(r) || strings.ContainsRune("?^`{}", r) }
func inUserinfoSet(r rune) bool     { return inPathSet(r) || strings.ContainsRune("/:;=@[\\]|", r) }

// encode percent-encodes the UTF-8 bytes of the code points in set.
func encode(s string, set func(rune) bool) string {
	if !strings.ContainsFunc(s, set) {
		return s
	}
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	var buf [utf8.UTFMax]byte
	for _, r := range s {
		if !set(r) {
			out.WriteRune(r)
			continue
		}
		for _, b := range buf[:utf8.EncodeRune(buf[:], r)] {
			out.Write([]byte{'%', hex[b>>4], hex[b&15]})
		}
	}
	return out.String()
}

// Href returns the serialised URL.
func (u *URL) Href() string {
	var b strings.Builder
	b.WriteString(u.Scheme + ":")
	switch {
	case u.hasHost:
		b.WriteString("//")
		if u.Username != "" || u.Password != "" {
			b.WriteString(u.Username)
			if u.Password != "" {
				b.WriteString(":" + u.Password)
			}
			b.WriteString("@")
		}
		b.WriteString(u.Host)
		if u.Port != "" {
			b.WriteString(":" + u.Port)
		}
	case strings.HasPrefix(u.Path, "//"):
		b.WriteString("/.")
	}
	b.WriteString(u.Path)
	if u.Query != nil {
		b.WriteString("?" + *u.Query)
	}
	if u.Fragment != nil {
		b.WriteString("#" + *u.Fragment)
	}
	return b.String()
}

// Origin returns the serialised origin, "null" for an opaque one.
func (u *URL) Origin() string {
	if u.Scheme == "blob" {
		if inner, ok := Parse(u.Path); ok && slices.Contains([]string{"http", "https"}, inner.Scheme) {
			return inner.Origin()
		}
		return "null"
	}
	if !isSpecial(u.Scheme) || u.Scheme == "file" {
		return "null"
	}
	origin := u.Scheme + "://" + u.Host
	if u.Port != "" {
		origin += ":" + u.Port
	}
	return origin
}
