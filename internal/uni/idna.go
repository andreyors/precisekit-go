package uni

import "unicode/utf8"

// CombiningClass returns the Canonical_Combining_Class of r.
func CombiningClass(r rune) byte { return class(r) }

// IsMark reports whether r has the general category Mark, as of the Unicode version of the
// IDNA tables.
func IsMark(r rune) bool { return property(markTable, r) != 0 }

// IDNAStatus is what UTS #46 does with a code point, without transitional processing.
type IDNAStatus byte

// The statuses of the IDNA mapping table.
const (
	IDNAValid IDNAStatus = iota // valid, or a deviation, which is kept
	IDNADisallowed
	IDNAIgnored
	IDNAMapped
)

// asciiIDNA is the status of the ASCII code points.
var asciiIDNA = func() (statuses [utf8.RuneSelf]IDNAStatus) {
	for r := range statuses {
		statuses[r] = IDNAStatus(property(idnaTable, rune(r)))
	}
	return statuses
}()

// IDNA returns the status of r and, for IDNAMapped, what it maps to.
func IDNA(r rune) (IDNAStatus, string) {
	if uint32(r) < utf8.RuneSelf && asciiIDNA[r] != IDNAMapped {
		return asciiIDNA[r], ""
	}
	status := IDNAStatus(property(idnaTable, r))
	if status != IDNAMapped {
		return status, ""
	}
	to, _ := mapped(idnaMappingIndex, idnaMappingData, r)
	return status, to
}

// BidiClass is the Bidi_Class of a code point, as far as the IDNA Bidi rule tells them apart.
type BidiClass byte

// The classes RFC 5893 names; every other class is BidiOther.
const (
	BidiOther BidiClass = iota
	BidiL
	BidiR
	BidiAL
	BidiAN
	BidiEN
	BidiES
	BidiCS
	BidiET
	BidiON
	BidiBN
	BidiNSM
)

// Bidi returns the class of r. Unassigned code points are BidiOther.
func Bidi(r rune) BidiClass { return BidiClass(property(bidiTable, r)) }

// Joining returns the Joining_Type of r: 'C', 'D', 'R', 'L', 'T', or 'U' for none.
func Joining(r rune) byte {
	if t := property(joiningTable, r); t != 0 {
		return t
	}
	return 'U'
}
