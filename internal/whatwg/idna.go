package whatwg

import (
	"strings"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/uni"
)

// toASCII is UTS #46 ToASCII as the URL Standard calls it: nontransitional, with the Bidi
// and joiner checks, without the hyphen, STD3 and DNS length checks.
func toASCII(domain string) (string, bool) {
	var mapped strings.Builder
	mapped.Grow(len(domain))
	for _, r := range domain {
		switch status, to := uni.IDNA(r); status {
		case uni.IDNADisallowed:
			return "", false
		case uni.IDNAMapped:
			mapped.WriteString(to)
		case uni.IDNAValid:
			mapped.WriteRune(r)
		}
	}
	labels := strings.Split(uni.IDNANFC(mapped.String()), ".")
	bidi := false
	for i, label := range labels {
		if rest, ok := strings.CutPrefix(label, "xn--"); ok {
			decoded, ok := punyDecode(rest)
			if !ok || isASCII(decoded) {
				return "", false
			}
			label, labels[i] = decoded, decoded
		}
		if !validLabel(label) {
			return "", false
		}
		bidi = bidi || strings.ContainsFunc(label, func(r rune) bool {
			// No code point before Hebrew reads from the right.
			if r < 0x590 {
				return false
			}
			class := uni.Bidi(r)
			return class == uni.BidiR || class == uni.BidiAL || class == uni.BidiAN
		})
	}
	for i, label := range labels {
		if bidi && !validBidi(label) {
			return "", false
		}
		if !isASCII(label) {
			encoded, ok := punyEncode(label)
			if !ok {
				return "", false
			}
			labels[i] = "xn--" + encoded
		}
	}
	return strings.Join(labels, "."), true
}

// ValidDomain reports whether every label of a serialised domain passes UTS #46, "xn--"
// labels included. Parse does not check an ASCII domain, because Node does not. The time
// grows with the square of the length, so the caller bounds it.
func ValidDomain(domain string) bool {
	_, ok := toASCII(domain)
	return ok
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// validLabel applies the validity criteria of UTS #46 to a mapped or decoded label.
func validLabel(label string) bool {
	if strings.HasPrefix(label, "xn--") || uni.IDNANFC(label) != label {
		return false
	}
	for i, r := range label {
		if status, _ := uni.IDNA(r); status != uni.IDNAValid {
			return false
		}
		if i == 0 && uni.IsMark(r) {
			return false
		}
		// CheckJoiners: the ContextJ rules of RFC 5892.
		if r == '\u200c' || r == '\u200d' {
			previous, size := utf8.DecodeLastRuneInString(label[:i])
			virama := size > 0 && uni.CombiningClass(previous) == 9
			if !virama && (r == '\u200d' || !joinsBoth(label[:i], label[i+utf8.RuneLen(r):])) {
				return false
			}
		}
	}
	return true
}

// joinsBoth reports the context a ZERO WIDTH NON-JOINER needs without a virama: a
// left-joining character before it and a right-joining one after it, skipping transparent
// ones.
func joinsBoth(before, after string) bool {
	var left byte = 'T'
	for left == 'T' && before != "" {
		r, size := utf8.DecodeLastRuneInString(before)
		left, before = uni.Joining(r), before[:len(before)-size]
	}
	if left != 'L' && left != 'D' {
		return false
	}
	for _, r := range after {
		if t := uni.Joining(r); t != 'T' {
			return t == 'R' || t == 'D'
		}
	}
	return false
}

// validBidi applies the six conditions of RFC 5893 to one label.
func validBidi(label string) bool {
	if label == "" {
		return true
	}
	first, _ := utf8.DecodeRuneInString(label)
	lead := uni.Bidi(first)
	rtl := lead == uni.BidiR || lead == uni.BidiAL
	if !rtl && lead != uni.BidiL {
		return false
	}
	european, arabic := false, false
	end := lead // the class of the last code point that is not a mark
	for _, r := range label {
		class := uni.Bidi(r)
		switch class {
		case uni.BidiES, uni.BidiCS, uni.BidiET, uni.BidiON, uni.BidiBN, uni.BidiNSM:
		case uni.BidiEN:
			european = true
		case uni.BidiAN:
			arabic = true
			if !rtl {
				return false
			}
		case uni.BidiR, uni.BidiAL:
			if !rtl {
				return false
			}
		case uni.BidiL:
			if rtl {
				return false
			}
		default:
			return false
		}
		if class != uni.BidiNSM {
			end = class
		}
	}
	switch end {
	case uni.BidiEN:
		return !(european && arabic)
	case uni.BidiL:
		return !rtl
	case uni.BidiR, uni.BidiAL, uni.BidiAN:
		return rtl && !(european && arabic)
	}
	return false
}
