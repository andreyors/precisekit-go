package whatwg

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// forbiddenHost are the forbidden host code points; a domain also forbids C0 controls,
// "%" and U+007F.
const forbiddenHost = "\x00\t\n\r #/:<>?@[\\]^|"

// maxUnicodeHost is the most bytes Node takes of a host that is not all ASCII.
const maxUnicodeHost = 16384

// parseHost returns the serialised host. opaque is true for schemes that are not special.
func parseHost(input string, opaque bool) (string, bool) {
	if strings.HasPrefix(input, "[") {
		inner, ok := strings.CutSuffix(input[1:], "]")
		if !ok {
			return "", false
		}
		address, ok := parseIPv6(inner)
		return formatIPv6(address), ok
	}
	if opaque {
		for i := range len(input) {
			if forbiddenOpaque.has(input[i]) && input[i] < utf8.RuneSelf {
				return "", false
			}
		}
		return encode(input, &controlSet), true
	}
	domain := percentDecode(input)
	// Node, unlike the URL Standard, takes a domain that is already ASCII as it is: its
	// "xn--" labels are not checked.
	ascii, ok := strings.ToLower(domain), true
	if !isASCII(domain) {
		if len(domain) > maxUnicodeHost {
			return "", false
		}
		ascii, ok = toASCII(strings.ToValidUTF8(domain, "\ufffd"))
	}
	if !ok || ascii == "" {
		return "", false
	}
	// The set holds every byte past ASCII as well, which stands for the controls past it.
	for i := range len(ascii) {
		if forbiddenDomain.has(ascii[i]) {
			return "", false
		}
	}
	if !endsInNumber(ascii) {
		return ascii, true
	}
	return parseIPv4(ascii)
}

var (
	forbiddenOpaque = newEncodeSet(encodeSet{}, forbiddenHost)
	forbiddenDomain = newEncodeSet(controlSet, forbiddenHost+"%")
)

func percentDecode(s string) string {
	if strings.IndexByte(s, '%') < 0 {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if b, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				out.WriteByte(byte(b))
				i += 2
				continue
			}
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

// endsInNumber reports whether the last label, not counting one trailing dot, is a
// decimal or hexadecimal number.
func endsInNumber(domain string) bool {
	domain = strings.TrimSuffix(domain, ".")
	last := domain[strings.LastIndexByte(domain, '.')+1:]
	if last != "" && strings.Trim(last, "0123456789") == "" {
		return true
	}
	hex, ok := strings.CutPrefix(last, "0x")
	return ok && strings.Trim(hex, "0123456789abcdef") == ""
}

// ipv4Number reads a decimal, 0x hexadecimal or 0 octal number; values past 32 bits are
// capped at 1<<32.
func ipv4Number(s string) (uint64, bool) {
	radix := 10
	switch {
	case s == "":
		return 0, false
	case strings.HasPrefix(s, "0x"):
		s, radix = s[2:], 16
	case len(s) > 1 && s[0] == '0':
		s, radix = s[1:], 8
	}
	var n uint64
	for i := range len(s) {
		d := strings.IndexByte("0123456789abcdef", s[i])
		if d < 0 || d >= radix {
			return 0, false
		}
		n = min(n*uint64(radix)+uint64(d), 1<<32)
	}
	return n, true
}

func parseIPv4(domain string) (string, bool) {
	rest := strings.TrimSuffix(domain, ".")
	count := strings.Count(rest, ".") + 1
	if count > 4 {
		return "", false
	}
	var address uint64
	for i := range count {
		var label string
		label, rest, _ = strings.Cut(rest, ".")
		n, ok := ipv4Number(label)
		switch {
		case !ok:
			return "", false
		case i < count-1:
			if n > 255 {
				return "", false
			}
			address |= n << (24 - 8*i)
		case n >= 1<<(8*(5-count)):
			return "", false
		default:
			address |= n
		}
	}
	var buf [len("255.255.255.255")]byte
	out := strconv.AppendUint(buf[:0], address>>24, 10)
	for shift := 16; shift >= 0; shift -= 8 {
		out = strconv.AppendUint(append(out, '.'), address>>shift&255, 10)
	}
	if string(out) == domain {
		return domain, true
	}
	return string(out), true
}

// parseIPv6 reads the text between the brackets. net/netip differs: it accepts zones.
func parseIPv6(s string) (address [8]uint16, ok bool) {
	head, tail, compressed := strings.Cut(s, "::")
	if strings.Contains(tail, "::") {
		return address, false
	}
	var front, back [8]uint16
	n, ok := ipv6Pieces(&front, head, !compressed)
	if !ok {
		return address, false
	}
	m, ok := ipv6Pieces(&back, tail, true)
	if !ok {
		return address, false
	}
	if !compressed && n+m != 8 || compressed && n+m > 7 {
		return address, false
	}
	copy(address[:], front[:n])
	copy(address[8-m:], back[:m])
	return address, true
}

// ipv6Pieces reads colon-separated pieces into pieces and returns how many there are; an
// IPv4 address may end the whole address. More than eight pieces fail.
func ipv6Pieces(pieces *[8]uint16, s string, atEnd bool) (count int, ok bool) {
	if s == "" {
		return 0, true
	}
	for more := true; more; {
		var part string
		part, s, more = strings.Cut(s, ":")
		if atEnd && !more && strings.Contains(part, ".") {
			high, low, ok := dotted(part)
			if !ok || count > 6 {
				return 0, false
			}
			pieces[count], pieces[count+1] = high, low
			return count + 2, true
		}
		if len(part) > 4 || count == 8 {
			return 0, false
		}
		n, err := strconv.ParseUint(part, 16, 16)
		if err != nil {
			return 0, false
		}
		pieces[count] = uint16(n)
		count++
	}
	return count, true
}

// dotted reads the two pieces of a dotted IPv4 ending: four decimal numbers without
// leading zeros.
func dotted(s string) (high, low uint16, ok bool) {
	if strings.Count(s, ".") != 3 {
		return 0, 0, false
	}
	var address uint32
	for range 4 {
		var number string
		number, s, _ = strings.Cut(s, ".")
		if len(number) > 1 && number[0] == '0' {
			return 0, 0, false
		}
		n, err := strconv.ParseUint(number, 10, 8)
		if err != nil {
			return 0, 0, false
		}
		address = address<<8 | uint32(n)
	}
	return uint16(address >> 16), uint16(address), true
}

// formatIPv6 writes the address in brackets and shortens the first longest run of two or
// more zero pieces to "::".
func formatIPv6(address [8]uint16) string {
	start, length := -1, 1
	for i := 0; i < 8; i++ {
		n := 0
		for i+n < 8 && address[i+n] == 0 {
			n++
		}
		if n > length {
			start, length = i, n
		}
	}
	var buf [41]byte
	out := append(buf[:0], '[')
	for i := 0; i < 8; i++ {
		if i == start {
			out = append(out, ':', ':')
			i += length - 1
			continue
		}
		if i > 0 && i != start+length {
			out = append(out, ':')
		}
		out = strconv.AppendUint(out, uint64(address[i]), 16)
	}
	return string(append(out, ']'))
}
