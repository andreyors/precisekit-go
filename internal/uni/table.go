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

// key3 is number of the three bytes of s at i, without the loop.
func key3(s string, i int) uint32 {
	s = s[i : i+3]
	return uint32(s[0])<<16 | uint32(s[1])<<8 | uint32(s[2])
}

// find is record for the common tables of 7-byte records with 3-byte keys.
func find(table string, key uint32) int {
	lo, hi := 0, len(table)/7
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if key3(table, mid*7) <= key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo - 1
}

// property returns the value of r in a table of ranges, or 0.
func property(table string, r rune) byte {
	i := find(table, uint32(r))
	if i < 0 || key3(table, i*7+3) < uint32(r) {
		return 0
	}
	return table[i*7+6]
}

// mapped returns the string that r maps to in a table of 3-byte keys, 3-byte offsets
// and 1-byte lengths.
func mapped(index, data string, r rune) (string, bool) {
	i := find(index, uint32(r))
	if i < 0 || key3(index, i*7) != uint32(r) {
		return "", false
	}
	offset := key3(index, i*7+3)
	return data[offset : offset+uint32(index[i*7+6])], true
}
