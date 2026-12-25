package data

// ZoneData holds the time zone names of a locale.
type ZoneData struct {
	OffsetDigits string // the ten digits of the offset names; empty for ASCII
	// OffsetPatterns is indexed by short or long, positive or negative, and whole hours, with
	// minutes or with seconds; {h}, {m} and {s} stand for the numbers.
	OffsetPatterns [2][2][3]string
	// Names holds the short, long, short generic and long generic name of each index of
	// Period.Offsets; "" stands for the offset name.
	Names [][4]string
}
