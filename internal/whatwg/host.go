package whatwg

import (
	"strconv"
	"strings"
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
		return "[" + formatIPv6(address) + "]", ok
	}
	if opaque {
		if strings.ContainsAny(input, forbiddenHost) {
			return "", false
		}
		return encode(input, isControl), true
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
	if !ok || ascii == "" || strings.ContainsAny(ascii, forbiddenHost+"%") || strings.ContainsFunc(ascii, isControl) {
		return "", false
	}
	if !endsInNumber(ascii) {
		return ascii, true
	}
	return parseIPv4(ascii)
}

func isControl(r rune) bool { return r < 0x20 || r >= 0x7f }

func percentDecode(s string) string {
	var out strings.Builder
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
	labels := strings.Split(strings.TrimSuffix(domain, "."), ".")
	last := labels[len(labels)-1]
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
	labels := strings.Split(strings.TrimSuffix(domain, "."), ".")
	if len(labels) > 4 {
		return "", false
	}
	var address uint64
	for i, label := range labels {
		n, ok := ipv4Number(label)
		switch {
		case !ok:
			return "", false
		case i < len(labels)-1:
			if n > 255 {
				return "", false
			}
			address |= n << (24 - 8*i)
		case n >= 1<<(8*(5-len(labels))):
			return "", false
		default:
			address |= n
		}
	}
	return strconv.Itoa(int(address>>24)) + "." + strconv.Itoa(int(address>>16&255)) + "." +
		strconv.Itoa(int(address>>8&255)) + "." + strconv.Itoa(int(address&255)), true
}

// parseIPv6 reads the text between the brackets. net/netip differs: it accepts zones.
func parseIPv6(s string) (address [8]uint16, ok bool) {
	head, tail, compressed := strings.Cut(s, "::")
	if strings.Contains(tail, "::") {
		return address, false
	}
	front, ok := ipv6Pieces(head, !compressed)
	if !ok {
		return address, false
	}
	back, ok := ipv6Pieces(tail, true)
	if !ok {
		return address, false
	}
	n := len(front) + len(back)
	if !compressed && n != 8 || compressed && n > 7 {
		return address, false
	}
	copy(address[:], front)
	copy(address[8-len(back):], back)
	return address, true
}

// ipv6Pieces reads colon-separated pieces; an IPv4 address may end the whole address.
func ipv6Pieces(s string, atEnd bool) (pieces []uint16, ok bool) {
	if s == "" {
		return nil, true
	}
	parts := strings.Split(s, ":")
	for i, part := range parts {
		if atEnd && i == len(parts)-1 && strings.Contains(part, ".") {
			return appendDotted(pieces, part)
		}
		n, err := strconv.ParseUint(part, 16, 16)
		if err != nil || len(part) > 4 {
			return nil, false
		}
		pieces = append(pieces, uint16(n))
	}
	return pieces, true
}

// appendDotted adds the two pieces of a dotted IPv4 ending: four decimal numbers without
// leading zeros.
func appendDotted(pieces []uint16, s string) ([]uint16, bool) {
	numbers := strings.Split(s, ".")
	if len(numbers) != 4 {
		return nil, false
	}
	var address uint32
	for _, number := range numbers {
		n, err := strconv.ParseUint(number, 10, 8)
		if err != nil || len(number) > 1 && number[0] == '0' {
			return nil, false
		}
		address = address<<8 | uint32(n)
	}
	return append(pieces, uint16(address>>16), uint16(address)), true
}

// formatIPv6 shortens the first longest run of two or more zero pieces to "::".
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
	pieces := func(part []uint16) string {
		text := make([]string, len(part))
		for i, piece := range part {
			text[i] = strconv.FormatUint(uint64(piece), 16)
		}
		return strings.Join(text, ":")
	}
	if start < 0 {
		return pieces(address[:])
	}
	return pieces(address[:start]) + "::" + pieces(address[start+length:])
}
