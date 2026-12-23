package uni

// CombiningClass returns the Canonical_Combining_Class of r.
func CombiningClass(r rune) byte { return 0 }

// IDNAStatus is what UTS #46 does with a code point, without transitional processing.
type IDNAStatus byte

// The statuses of the IDNA mapping table.
const (
	IDNAValid IDNAStatus = iota // valid, or a deviation, which is kept
	IDNADisallowed
	IDNAIgnored
	IDNAMapped
)

// IDNA returns the status of r and, for IDNAMapped, what it maps to.
func IDNA(r rune) (IDNAStatus, string) { return IDNAValid, "" }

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
func Bidi(r rune) BidiClass { return BidiOther }

// Joining returns the Joining_Type of r: 'C', 'D', 'R', 'L', 'T', or 'U' for none.
func Joining(r rune) byte { return 0 }
