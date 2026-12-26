package data

// ZoneData holds the time zone names of a locale.
type ZoneData struct {
	OffsetDigits string // the ten digits of the offset names; empty for ASCII
	// OffsetPatterns is indexed by short or long, positive or negative, and whole hours, with
	// minutes or with seconds; {h}, {m} and {s} stand for the numbers.
	OffsetPatterns [2][2][3]string
	// A file has one row of names for each index of Period.Offsets: the short, long, short
	// generic and long generic name, "" standing for the offset name. A row is kept as the
	// places of its names in Texts, which holds each once and "" first.
	Rows  [][4]uint16
	Texts []string
}

// Name is the name of an index of Period.Offsets in a column, 0 to 3.
func (z *ZoneData) Name(index, column int) string { return z.Texts[z.Rows[index][column]] }
