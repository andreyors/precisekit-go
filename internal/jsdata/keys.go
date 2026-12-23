package jsdata

import (
	"cmp"
	"slices"
)

const maxIndex = 1<<32 - 2

// Index reads a canonical decimal number: "0" or digits without a leading zero. Numbers
// past every array index are reported as some number past it.
func Index(key string) (int64, bool) {
	if key == "" || len(key) > 1 && key[0] == '0' {
		return 0, false
	}
	n := int64(0)
	for i := range len(key) {
		c := key[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = min(n*10+int64(c-'0'), maxIndex+1)
	}
	return n, true
}

// Keys lists the keys of m as JavaScript walks an object whose keys were added in sorted
// order: array indexes first, by value, then the rest by UTF-16 units.
func Keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b string) int {
		x, aIndex := Index(a)
		y, bIndex := Index(b)
		aIndex = aIndex && x <= maxIndex
		bIndex = bIndex && y <= maxIndex
		switch {
		case aIndex && bIndex:
			return cmp.Compare(x, y)
		case aIndex:
			return -1
		case bIndex:
			return 1
		}
		return Compare(a, b)
	})
	return out
}
