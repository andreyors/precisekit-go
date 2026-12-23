package uni

// record returns the index of the last record of the given width whose leading key of
// keyWidth bytes is at most key, or -1.
func record(table string, width, keyWidth int, key uint64) int {
	lo, hi := 0, len(table)/width
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if number(table[mid*width:mid*width+keyWidth]) <= key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo - 1
}

func number(s string) (n uint64) {
	for i := range len(s) {
		n = n<<8 | uint64(s[i])
	}
	return n
}

// property returns the value of r in a table of ranges, or 0.
func property(table string, r rune) byte {
	i := record(table, 7, 3, uint64(r))
	if i < 0 || number(table[i*7+3:i*7+6]) < uint64(r) {
		return 0
	}
	return table[i*7+6]
}

// mapped returns the string that r maps to in a table of 3-byte keys, 3-byte offsets
// and 1-byte lengths.
func mapped(index, data string, r rune) (string, bool) {
	i := record(index, 7, 3, uint64(r))
	if i < 0 || number(index[i*7:i*7+3]) != uint64(r) {
		return "", false
	}
	offset := number(index[i*7+3 : i*7+6])
	return data[offset : offset+uint64(index[i*7+6])], true
}
