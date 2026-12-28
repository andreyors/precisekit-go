package uni

import "unicode/utf8"

// Grapheme_Cluster_Break values, in the order the generator numbers them.
const (
	gbOther = iota
	gbCR
	gbLF
	gbControl
	gbExtend
	gbZWJ
	gbRegional
	gbPrepend
	gbSpacingMark
	gbL
	gbV
	gbT
	gbLV
	gbLVT
)

// Indic_Conjunct_Break values.
const (
	incbNone = iota
	incbConsonant
	incbExtend
	incbLinker
)

const pictographic = 1 << 6

// GraphemeLen returns the length in bytes of the first extended grapheme cluster of s,
// following UAX #29. It is 0 only for an empty string.
func GraphemeLen(s string) int {
	if s == "" {
		return 0
	}
	// The commonest case of shortLen, tested first: a call of one ASCII character is
	// measurably slower through its result.
	if c := s[0]; c >= ' ' && c < 0x7f && (len(s) == 1 || s[1] < 0xcc) {
		return 1
	}
	if n := shortLen(s); n > 0 {
		return n
	}
	return ruleLen(s)
}

// SkipGraphemes returns the length in bytes of the first n grapheme clusters of s, and how
// many there are: fewer than n when s ends first.
func SkipGraphemes(s string, n int) (end, count int) {
	for ; count < n && end < len(s); count++ {
		rest := s[end:]
		size := shortLen(rest)
		if size == 0 {
			size = ruleLen(rest)
		}
		end += size
	}
	return end, count
}

// LastGraphemeLen reads a string of up to shortText bytes from its start: that is no
// slower than looking for a boundary from its end, and often faster. It also gives up the
// search after maxBack bytes, so that one huge cluster is not read twice.
const (
	shortText = 32
	maxBack   = 64
)

// LastGraphemeLen returns the length in bytes of the last cluster of s, or 0 for an empty
// string. In a long string it mostly reads only the end.
func LastGraphemeLen(s string) int {
	i := 0
	if len(s) > shortText {
		i = anchor(s)
	}
	n := 0
	for ; i < len(s); i += n {
		n = GraphemeLen(s[i:])
	}
	return n
}

// anchor returns a boundary of s, which is not empty, at or before the start of its last
// cluster. It walks back to two code points that the rules separate whatever precedes
// them, and returns 0 when it finds none near the end.
func anchor(s string) int {
	r, size := utf8.DecodeLastRuneInString(s)
	i, next := len(s)-size, property(graphemeTable, r)
	for i > 0 && len(s)-i <= maxBack {
		r, size := utf8.DecodeLastRuneInString(s[:i])
		prev := property(graphemeTable, r)
		switch {
		case prev&0x0f == gbRegional && next&0x0f == gbRegional:
			// GB12, GB13 pair a run of indicators from its start: count those before i.
			count := 1
			for endsInRegional(s[:i-4*count]) {
				count++
			}
			if count%2 == 0 {
				return i
			}
			i -= 4
			if count > 1 {
				return i
			}
			next = prev
			continue
		// GB9c and GB11 look further back than prev.
		case next>>4&3 == incbConsonant && (prev>>4&3 == incbExtend || prev>>4&3 == incbLinker):
		case next&pictographic != 0 && prev&0x0f == gbZWJ:
		default:
			var state cluster
			state.add(prev)
			if state.breaksBefore(next) {
				return i
			}
		}
		i, next = i-size, prev
	}
	return 0
}

// endsInRegional reports whether s ends in a regional indicator, U+1F1E6 to U+1F1FF.
func endsInRegional(s string) bool {
	n := len(s)
	return n >= 4 && s[n-4:n-1] == "\xf0\x9f\x87" && s[n-1] >= 0xa6 && s[n-1] <= 0xbf
}

// shortLen returns the length of the first cluster of s, which is not empty, when its bytes
// alone decide it: printable ASCII or U+0080 to U+02FF, followed by no byte of 0xcc or
// more. No code point below U+0300 extends a cluster or is Prepend, and 0xcc is the first
// byte of U+0300. It returns 0 when the rules have to decide.
func shortLen(s string) int {
	if c := s[0]; c >= ' ' && c < 0x7f {
		if len(s) == 1 || s[1] < 0xcc {
			return 1
		}
	} else if c >= 0xc2 && c < 0xcc && len(s) > 1 && s[1]&0xc0 == 0x80 && (len(s) == 2 || s[2] < 0xcc) {
		return 2
	}
	return 0
}

// ruleLen is GraphemeLen of a string that is not empty, by the rules.
func ruleLen(s string) int {
	r, n := utf8.DecodeRuneInString(s)
	var state cluster
	state.add(property(graphemeTable, r))
	for n < len(s) {
		r, size := utf8.DecodeRuneInString(s[n:])
		next := property(graphemeTable, r)
		if state.breaksBefore(next) {
			break
		}
		state.add(next)
		n += size
	}
	return n
}

// cluster is what the rules remember about the code points already in a cluster.
type cluster struct {
	last     byte // Grapheme_Cluster_Break of the last code point
	regional int  // length of the trailing run of regional indicators
	emoji    int  // 1 after pictographic Extend*, 2 after a following ZWJ
	conjunct int  // 1 after consonant [extend linker]*, 2 once a linker was seen
}

func (c *cluster) add(value byte) {
	gb := value & 0x0f
	c.last = gb
	if gb == gbRegional {
		c.regional++
	} else {
		c.regional = 0
	}
	switch {
	case value&pictographic != 0:
		c.emoji = 1
	case c.emoji == 1 && gb == gbExtend:
	case c.emoji == 1 && gb == gbZWJ:
		c.emoji = 2
	default:
		c.emoji = 0
	}
	switch incb := value >> 4 & 3; {
	case incb == incbConsonant:
		c.conjunct = 1
	case incb == incbLinker && c.conjunct != 0:
		c.conjunct = 2
	case incb != incbExtend:
		c.conjunct = 0
	}
}

func (c *cluster) breaksBefore(value byte) bool {
	gb := value & 0x0f
	switch {
	case c.last == gbCR && gb == gbLF: // GB3
		return false
	case c.last >= gbCR && c.last <= gbControl, gb >= gbCR && gb <= gbControl: // GB4, GB5
		return true
	case c.last == gbL && (gb == gbL || gb == gbV || gb == gbLV || gb == gbLVT), // GB6
		(c.last == gbLV || c.last == gbV) && (gb == gbV || gb == gbT), // GB7
		(c.last == gbLVT || c.last == gbT) && gb == gbT,               // GB8
		gb == gbExtend || gb == gbZWJ || gb == gbSpacingMark,          // GB9, GB9a
		c.last == gbPrepend,                            // GB9b
		c.conjunct == 2 && value>>4&3 == incbConsonant, // GB9c
		c.emoji == 2 && value&pictographic != 0,        // GB11
		gb == gbRegional && c.regional%2 == 1:          // GB12, GB13
		return false
	}
	return true // GB999
}
