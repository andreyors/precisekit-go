package whatwg

import (
	"math"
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

func punyEncode(label string) string {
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
	n, delta, bias := rune(initialN), 0, initialBias
	for done := basic; done < len(runes); {
		next := rune(utf8.MaxRune)
		for _, r := range runes {
			if r >= n {
				next = min(next, r)
			}
		}
		delta += int(next-n) * (done + 1)
		n = next
		for _, r := range runes {
			if r < n {
				delta++
			}
			if r != n {
				continue
			}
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
			bias = adapt(delta, done+1, done == basic)
			delta = 0
			done++
		}
		delta++
		n++
	}
	return out.String()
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
			i += d * weight
			t := max(tMin, min(tMax, k-bias))
			if i > math.MaxInt32 {
				return "", false
			}
			if d < t {
				break
			}
			weight *= base - t
			if weight > math.MaxInt32 {
				return "", false
			}
		}
		bias = adapt(i-old, len(out)+1, old == 0)
		n += i / (len(out) + 1)
		i %= len(out) + 1
		if !utf8.ValidRune(rune(n)) || n > utf8.MaxRune {
			return "", false
		}
		out = slices.Insert(out, i, rune(n))
		i++
	}
	return string(out), true
}
