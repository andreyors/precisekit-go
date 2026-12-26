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
	// There is a boundary between printable ASCII and any ASCII that follows it.
	if c := s[0]; c >= ' ' && c < 0x7f && (len(s) == 1 || s[1] < utf8.RuneSelf) {
		return 1
	}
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
