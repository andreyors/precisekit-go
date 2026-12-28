package whatwg

import (
	"math"
	"math/bits"
	"slices"
	"strings"
	"unicode/utf8"
)

// Punycode parameters of RFC 3492.
const (
	base, tMin, tMax      = 36, 1, 26
	skew, damp            = 38, 700
	initialBias, initialN = 72, 128
)

func adapt(delta, points int, first bool) int {
	if first {
		delta /= damp
	} else {
		delta /= 2
	}
	delta += delta / points
	k := 0
	for delta > (base-tMin)*tMax/2 {
		delta /= base - tMin
		k += base
	}
	return k + (base-tMin+1)*delta/(delta+skew)
}

// Labels up to these sizes are encoded by rereading them for every distinct code point, which
// is quadratic but needs no memory; larger ones are sorted first.
const (
	shortLabel  = 64
	fewDistinct = 64
)

// shortDecoded bounds the code points punyDecode moves to insert one. From the first insertion
// that would move more, it records them all and applies them together, so that a long label is
// not quadratic.
const shortDecoded = 4096

func punyEncode(label string) (string, bool) {
	runes := []rune(label)
	var out strings.Builder
	for _, r := range runes {
		if r < initialN {
			out.WriteRune(r)
		}
	}
	basic := out.Len()
	if basic > 0 {
		out.WriteByte('-')
	}
	var ok bool
	if len(runes) > shortLabel && manyDistinct(runes) {
		ok = encodeSorted(&out, runes, basic)
	} else {
		ok = encodeScanning(&out, runes, basic)
	}
	if !ok {
		return "", false
	}
	return out.String(), true
}

// manyDistinct reports more than fewDistinct different code points past ASCII.
func manyDistinct(runes []rune) bool {
	var seen [fewDistinct]rune
	count := 0
	for _, r := range runes {
		if r < initialN || slices.Contains(seen[:count], r) {
			continue
		}
		if count == fewDistinct {
			return true
		}
		seen[count] = r
		count++
	}
	return false
}

// encodeScanning writes the code points past ASCII after the basic ones, of which there are
// basic. It takes time in proportion to the length times the number of distinct code points.
func encodeScanning(out *strings.Builder, runes []rune, basic int) bool {
	n, delta, bias := rune(initialN), 0, initialBias
	for done := basic; done < len(runes); {
		next := rune(utf8.MaxRune)
		for _, r := range runes {
			if r >= n {
				next = min(next, r)
			}
		}
		// A delta past 2^31-1 fails, as in Node.
		if int(next-n) > (math.MaxInt32-delta)/(done+1) {
			return false
		}
		delta += int(next-n) * (done + 1)
		n = next
		for _, r := range runes {
			if r < n {
				if delta == math.MaxInt32 {
					return false
				}
				delta++
			}
			if r != n {
				continue
			}
			writeDelta(out, delta, bias)
			bias = adapt(delta, done+1, done == basic)
			delta = 0
			done++
		}
		delta++
		n++
	}
	return true
}

// encodeSorted writes what encodeScanning writes, in O(n log n): it visits the code points in
// order of value and position, and a Fenwick tree counts those already handled before a
// position.
func encodeSorted(out *strings.Builder, runes []rune, basic int) bool {
	tree := make([]int32, len(runes)+1)
	handle := func(i int) {
		for i++; i < len(tree); i += i & -i {
			tree[i]++
		}
	}
	// Each key is a code point above its position.
	keys := make([]uint64, 0, len(runes)-basic)
	for i, r := range runes {
		if r < initialN {
			handle(i)
		} else {
			keys = append(keys, uint64(r)<<32|uint64(i))
		}
	}
	slices.Sort(keys)
	n, delta, bias, done := rune(initialN), 0, initialBias, basic
	for first := 0; first < len(keys); {
		next := rune(keys[first] >> 32)
		if int(next-n) > (math.MaxInt32-delta)/(done+1) {
			return false
		}
		delta += int(next-n) * (done + 1)
		n = next
		// The tree does not change until every position of n is written.
		end, before := first, 0
		for ; end < len(keys) && rune(keys[end]>>32) == n; end++ {
			count := 0
			for i := int(uint32(keys[end])); i > 0; i &= i - 1 {
				count += int(tree[i])
			}
			if count-before > math.MaxInt32-delta {
				return false
			}
			delta += count - before
			before = count
			writeDelta(out, delta, bias)
			bias = adapt(delta, done+1, done == basic)
			delta = 0
			done++
		}
		// The handled code points after the last position of n, all of them older than n.
		delta += done - (end - first) - before + 1
		for ; first < end; first++ {
			handle(int(uint32(keys[first])))
		}
		n++
	}
	return true
}

// writeDelta writes delta as a variable-length integer of RFC 3492.
func writeDelta(out *strings.Builder, delta, bias int) {
	q := delta
	for k := base; ; k += base {
		t := max(tMin, min(tMax, k-bias))
		if q < t {
			break
		}
		out.WriteByte(digit(t + (q-t)%(base-t)))
		q = (q - t) / (base - t)
	}
	out.WriteByte(digit(q))
}

func digit(d int) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}

func punyDecode(s string) (string, bool) {
	if !isASCII(s) {
		return "", false
	}
	var out []rune
	if last := strings.LastIndexByte(s, '-'); last > 0 {
		out, s = []rune(s[:last]), s[last+1:]
	}
	n, i, bias := initialN, 0, initialBias
	// Each late insertion is a position above its code point.
	var late []uint64
	for s != "" {
		old, weight := i, 1
		for k := base; ; k += base {
			if s == "" {
				return "", false
			}
			c := s[0]
			s = s[1:]
			var d int
			switch {
			case c >= '0' && c <= '9':
				d = int(c-'0') + 26
			case c >= 'a' && c <= 'z':
				d = int(c - 'a')
			case c >= 'A' && c <= 'Z':
				d = int(c - 'A')
			default:
				return "", false
			}
			// Checked before the arithmetic, so that a 32-bit int cannot wrap either.
			if d > (math.MaxInt32-i)/weight {
				return "", false
			}
			i += d * weight
			t := max(tMin, min(tMax, k-bias))
			if d < t {
				break
			}
			// The weight needs no check: the bias never passes 198, and up to there the delta
			// overflows before the weight does.
			weight *= base - t
		}
		length := len(out) + len(late) + 1
		bias = adapt(i-old, length, old == 0)
		n += i / length
		i %= length
		if !utf8.ValidRune(rune(n)) {
			return "", false
		}
		if late == nil && len(out)-i < shortDecoded {
			out = slices.Insert(out, i, rune(n))
		} else {
			late = append(late, uint64(i)<<32|uint64(n))
		}
		i++
	}
	if late != nil {
		out = insertAll(out, late)
	}
	return string(out), true
}

// insertAll returns out after the insertions of late, in their order. It places the last one
// first: its position counts the slots that no later insertion took, which a Fenwick tree
// finds. The code points of out fill the rest.
func insertAll(out []rune, late []uint64) []rune {
	all := make([]rune, len(out)+len(late))
	free := make([]int32, len(all)+1)
	for i := 1; i < len(free); i++ {
		free[i] = int32(i & -i)
	}
	top := 1 << (bits.Len(uint(len(all))) - 1)
	for _, insertion := range slices.Backward(late) {
		slot, skip := 0, int32(insertion>>32)
		for step := top; step > 0; step >>= 1 {
			if next := slot + step; next < len(free) && free[next] <= skip {
				slot, skip = next, skip-free[next]
			}
		}
		all[slot] = rune(uint32(insertion))
		for i := slot + 1; i < len(free); i += i & -i {
			free[i]--
		}
	}
	// An inserted code point is never 0.
	at := 0
	for _, r := range out {
		for all[at] != 0 {
			at++
		}
		all[at] = r
		at++
	}
	return all
}
