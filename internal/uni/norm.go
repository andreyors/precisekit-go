package uni

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Hangul syllables decompose and compose by arithmetic.
const (
	sBase, lBase, vBase, tBase = 0xAC00, 0x1100, 0x1161, 0x11A7
	lCount, vCount, tCount     = 19, 21, 28
	nCount                     = vCount * tCount
	sCount                     = lCount * nCount
)

// NFC returns s in Unicode Normalization Form C.
func NFC(s string) string { return normalize(s, class) }

// IDNANFC is NFC with the combining classes of the Unicode version of the IDNA tables, which
// orders the marks that version adds.
func IDNANFC(s string) string { return normalize(s, idnaClass) }

func normalize(s string, class func(rune) byte) string {
	// Text made of code points below the first combining mark is already in form C.
	i := firstFrom(s, 0x300)
	if i == len(s) {
		return s
	}
	// What follows can only compose with the code point right before it, a starter.
	_, size := utf8.DecodeLastRuneInString(s[:i])
	i -= size
	var buf [32]rune
	return encode(s[:i], compose(decompose(buf[:0], s[i:], class), class))
}

// NFD returns s in Unicode Normalization Form D.
func NFD(s string) string {
	// The first code point with a decomposition is U+00C0.
	i := firstFrom(s, 0xC0)
	if i == len(s) {
		return s
	}
	var buf [32]rune
	return encode(s[:i], decompose(buf[:0], s[i:], class))
}

// StripNFC returns NFC(strings.Map(drop, NFD(s))) for a drop that either keeps a code
// point or removes it: a byte that is not part of valid UTF-8 becomes U+FFFD.
func StripNFC(s string, drop func(rune) bool) string {
	var buf [64]rune
	runes := decompose(buf[:0], s, class)
	kept := runes[:0]
	for _, r := range runes {
		switch {
		case r < 0:
			kept = append(kept, utf8.RuneError)
		case !drop(r):
			kept = append(kept, r)
		}
	}
	// As in NFC, nothing below the first combining mark needs ordering or composing.
	for _, r := range kept {
		if r >= 0x300 || r < 0 {
			// Dropping a starter can bring together marks that are not in order yet.
			reorder(kept, class)
			return encode("", compose(kept, class))
		}
	}
	return encode("", kept)
}

// firstFrom is the index of the first code point of s not below limit, or len(s).
func firstFrom(s string, limit rune) int {
	for i := 0; i < len(s); {
		// ASCII, eight bytes at a time: the compiler merges the loads.
		if i+8 <= len(s) {
			b := s[i : i+8]
			if (b[0]|b[1]|b[2]|b[3]|b[4]|b[5]|b[6]|b[7])&utf8.RuneSelf == 0 {
				i += 8
				continue
			}
		}
		c := s[i]
		if c < utf8.RuneSelf {
			i++
			continue
		}
		// A two byte sequence, the accented letters of most text, is decoded here.
		if c >= 0xC2 && c < 0xE0 && i+1 < len(s) && s[i+1]&0xC0 == 0x80 {
			if rune(c&0x1F)<<6|rune(s[i+1]&0x3F) >= limit {
				return i
			}
			i += 2
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r >= limit {
			return i
		}
		i += size
	}
	return len(s)
}

// A byte that is not part of valid UTF-8 travels through the algorithms as -1-byte: a
// starter with no decomposition that composes with nothing.
func decompose(out []rune, s string, class func(rune) byte) []rune {
	out = slices.Grow(out, len(s))
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			out = append(out, rune(c))
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		switch d, ok := mapped(decompositionIndex, decompositionData, r); {
		case r == utf8.RuneError && size == 1:
			out = append(out, -1-rune(s[i]))
		case ok:
			for _, c := range d {
				out = append(out, c)
			}
		case r >= sBase && r < sBase+sCount:
			n := r - sBase
			out = append(out, lBase+n/nCount, vBase+n%nCount/tCount)
			if t := n % tCount; t != 0 {
				out = append(out, tBase+t)
			}
		default:
			out = append(out, r)
		}
		i += size
	}
	reorder(out, class)
	return out
}

func class(r rune) byte {
	if r < 0x300 {
		return 0
	}
	return property(cccTable, r)
}

// idnaClass adds to class the code points that the IDNA tables know and Unicode 17 does not.
func idnaClass(r rune) byte {
	if c := class(r); c != 0 {
		return c
	}
	return property(newClassTable, r)
}

// reorder sorts every run of non-starters by combining class, keeping the order of equals.
func reorder(runes []rune, class func(rune) byte) {
	for start := 0; start < len(runes); start++ {
		end := start
		for end < len(runes) && class(runes[end]) != 0 {
			end++
		}
		if end > start {
			slices.SortStableFunc(runes[start:end], func(a, b rune) int { return int(class(a)) - int(class(b)) })
			start = end
		}
	}
}

// compose applies the canonical composition algorithm to decomposed text, in place.
func compose(runes []rune, class func(rune) byte) []rune {
	out := runes[:0]
	starter := -1 // index in out of the last starter
	var last byte // class of the last code point kept after that starter
	for _, r := range runes {
		cc := class(r)
		// r is blocked from the starter when something between them has a class of
		// zero or at least its own.
		if starter >= 0 && (starter == len(out)-1 || last < cc) {
			if c, ok := composite(out[starter], r); ok {
				out[starter] = c
				continue
			}
		}
		if cc == 0 {
			starter = len(out)
		}
		last = cc
		out = append(out, r)
	}
	return out
}

func composite(a, b rune) (rune, bool) {
	switch {
	case a >= lBase && a < lBase+lCount && b >= vBase && b < vBase+vCount:
		return sBase + ((a-lBase)*vCount+b-vBase)*tCount, true
	case a >= sBase && a < sBase+sCount && (a-sBase)%tCount == 0 && b > tBase && b < tBase+tCount:
		return a + b - tBase, true
	}
	key := uint64(a)<<24 | uint64(b)
	i := record(compositionTable, 9, 6, key)
	if i < 0 || number(compositionTable[i*9:i*9+6]) != key {
		return 0, false
	}
	return rune(number(compositionTable[i*9+6 : i*9+9])), true
}

func encode(prefix string, runes []rune) string {
	var out strings.Builder
	size := len(prefix)
	for _, r := range runes {
		if r < 0 {
			size++
		} else {
			size += utf8.RuneLen(r)
		}
	}
	out.Grow(size)
	out.WriteString(prefix)
	for _, r := range runes {
		if r < 0 {
			out.WriteByte(byte(-1 - r))
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
