package uni

import (
	"slices"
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
func NFC(s string) string {
	// Text made of code points below the first combining mark is already in form C.
	if below(s, 0x300) {
		return s
	}
	return encode(compose(decompose(s, class), class))
}

// IDNANFC is NFC with the combining classes of the Unicode version of the IDNA tables, which
// orders the marks that version adds.
func IDNANFC(s string) string {
	if below(s, 0x300) {
		return s
	}
	return encode(compose(decompose(s, idnaClass), idnaClass))
}

// NFD returns s in Unicode Normalization Form D.
func NFD(s string) string {
	// The first code point with a decomposition is U+00C0.
	if below(s, 0xC0) {
		return s
	}
	return encode(decompose(s, class))
}

func below(s string, limit rune) bool {
	for _, r := range s {
		if r >= limit {
			return false
		}
	}
	return true
}

// A byte that is not part of valid UTF-8 travels through the algorithms as -1-byte: a
// starter with no decomposition that composes with nothing.
func decompose(s string, class func(rune) byte) []rune {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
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
	case a < 0 || b < 0:
		return 0, false
	}
	key := uint64(a)<<24 | uint64(b)
	i := record(compositionTable, 9, 6, key)
	if i < 0 || number(compositionTable[i*9:i*9+6]) != key {
		return 0, false
	}
	return rune(number(compositionTable[i*9+6 : i*9+9])), true
}

func encode(runes []rune) string {
	out := make([]byte, 0, len(runes))
	for _, r := range runes {
		if r < 0 {
			out = append(out, byte(-1-r))
		} else {
			out = utf8.AppendRune(out, r)
		}
	}
	return string(out)
}
