package whatwg

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// punyEncodeReference and punyDecodeReference are the quadratic algorithms that punyEncode
// and punyDecode replace on long labels.
func punyEncodeReference(label string) (string, bool) {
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
		if int(next-n) > (math.MaxInt32-delta)/(done+1) {
			return "", false
		}
		delta += int(next-n) * (done + 1)
		n = next
		for _, r := range runes {
			if r < n {
				if delta == math.MaxInt32 {
					return "", false
				}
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
	return out.String(), true
}

func punyDecodeReference(s string) (string, bool) {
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
			if d > (math.MaxInt32-i)/weight {
				return "", false
			}
			i += d * weight
			t := max(tMin, min(tMax, k-bias))
			if d < t {
				break
			}
			weight *= base - t
		}
		bias = adapt(i-old, len(out)+1, old == 0)
		n += i / (len(out) + 1)
		i %= len(out) + 1
		if !utf8.ValidRune(rune(n)) {
			return "", false
		}
		out = slices.Insert(out, i, rune(n))
		i++
	}
	return string(out), true
}

// randomLabel draws from a pool of the given number of code points, so that both the number
// of distinct ones and their repetition vary, and adds some invalid UTF-8.
func randomLabel(r *rand.Rand, length, pool int) string {
	points := make([]rune, pool)
	for i := range points {
		switch r.IntN(4) {
		case 0:
			points[i] = rune(r.IntN(initialN))
		case 1:
			points[i] = rune(initialN + r.IntN(200))
		case 2:
			points[i] = rune(r.IntN(0x3000))
		default:
			points[i] = rune(r.IntN(utf8.MaxRune + 1))
		}
	}
	var label []byte
	for range length {
		if r.IntN(100) == 0 {
			label = append(label, 0xff)
		}
		label = utf8.AppendRune(label, points[r.IntN(pool)])
	}
	return string(label)
}

func checkEncode(t *testing.T, label string) {
	t.Helper()
	want, wantOK := punyEncodeReference(label)
	if got, ok := punyEncode(label); got != want || ok != wantOK {
		t.Fatalf("punyEncode(%q) = %q, %v, want %q, %v", label, got, ok, want, wantOK)
	}
}

func checkDecode(t *testing.T, encoded string) {
	t.Helper()
	want, wantOK := punyDecodeReference(encoded)
	if got, ok := punyDecode(encoded); got != want || ok != wantOK {
		t.Fatalf("punyDecode(%q) = %q, %v, want %q, %v", encoded, got, ok, want, wantOK)
	}
}

func TestPunycodeMatchesTheQuadraticAlgorithms(t *testing.T) {
	t.Run("given random labels around the size limits, when encoded and decoded, then the results are the same", func(t *testing.T) {
		r := rand.New(rand.NewPCG(1, 2))
		for range 3000 {
			label := randomLabel(r, r.IntN(4*shortLabel), 1+r.IntN(3*fewDistinct))
			checkEncode(t, label)
			encoded, _ := punyEncodeReference(label)
			checkDecode(t, encoded)
			if encoded != "" {
				checkDecode(t, encoded[:r.IntN(len(encoded))])
			}
		}
	})
	t.Run("given deltas around 2^31-1 in a long label of many code points, when encoded, then the same ones overflow", func(t *testing.T) {
		var distinct []rune
		for i := range fewDistinct + 1 {
			distinct = append(distinct, rune(0x100+i))
		}
		const length = 12374
		for _, many := range []string{string(distinct), "\u00e9"} {
			rest := many + strings.Repeat("a", length-1-utf8.RuneCountInString(many))
			// The last code point whose delta still fits is near this one.
			previous, _ := utf8.DecodeLastRuneInString(many)
			near := previous + rune(math.MaxInt32/length)
			overflowed := map[bool]bool{}
			for last := near - 2; last <= near+3; last++ {
				// First, the jump to the code point overflows; last, also the count up to it.
				for _, label := range []string{string(last) + rest, rest + string(last)} {
					checkEncode(t, label)
					_, ok := punyEncode(label)
					overflowed[!ok] = true
				}
			}
			if len(overflowed) != 2 {
				t.Fatalf("only one side of the limit: %v", overflowed)
			}
		}
	})
	t.Run("given more code points than are inserted one by one, when decoded, then the results are the same", func(t *testing.T) {
		r := rand.New(rand.NewPCG(3, 4))
		for _, length := range []int{shortDecoded - 1, shortDecoded, shortDecoded + 1, shortDecoded + 2, 3 * shortDecoded} {
			encoded, ok := punyEncode(randomLabel(r, length, 500))
			if !ok {
				t.Fatalf("length %d overflows", length)
			}
			checkDecode(t, encoded)
			checkDecode(t, encoded+"a")
			checkDecode(t, encoded+"b")
			// Every digit is a whole delta while the bias is high, so these insert at many places.
			checkDecode(t, encoded+strings.Repeat("abcdefgh", length/8))
		}
		checkDecode(t, strings.Repeat("a", 3*shortDecoded))
		checkDecode(t, strings.Repeat("x-", shortDecoded)+strings.Repeat("ba", shortDecoded))
	})
}

func FuzzPunycode(f *testing.F) {
	f.Add("münchen", "mnchen-3ya", uint8(0))
	f.Add("a\xffb", "a-", uint8(1))
	f.Add("日本語テキスト", "wgv71a119e", uint8(2))
	f.Fuzz(func(t *testing.T, label, encoded string, repeat uint8) {
		// Repetition reaches the long paths, which the engine rarely grows an input to.
		if repeat%4 != 0 {
			var long strings.Builder
			for i := range rune(repeat) {
				for _, r := range label {
					long.WriteRune(r + i*i%97)
				}
				if long.Len() > 4096 {
					break
				}
			}
			label = long.String()
		}
		checkEncode(t, label)
		checkDecode(t, encoded)
		out, _ := punyEncodeReference(label)
		checkDecode(t, out)
	})
}

func BenchmarkPunycode(b *testing.B) {
	// distinct has n code points that all differ.
	distinct := func(n int) string {
		points := make([]rune, n)
		for i := range points {
			points[i] = 0x4e00 + rune(i)
		}
		return string(points)
	}
	// labels are of about 1, 10 and 100 bytes, and longer ones that a hostile host holds.
	var labels []struct{ name, label string }
	add := func(name, label string) {
		labels = append(labels, struct{ name, label string }{name, label})
	}
	add("empty", "")
	for _, unit := range []struct{ name, s string }{{"ascii", "a"}, {"thai", "ภาษาไทย"}, {"emoji", "👩🏽"}, {"flags", "🇹🇭"}} {
		for _, size := range []int{1, 10, 100} {
			runes := []rune(strings.Repeat(unit.s, size))
			count := max(1, size/utf8.RuneLen(runes[0]))
			add(unit.name+strconv.Itoa(size), string(runes[:count]))
		}
	}
	add("distinct65", distinct(65))
	add("distinct600", distinct(600))
	add("distinct5400", distinct(5400))
	add("distinct16000", distinct(16000))
	add("repeated5400", strings.Repeat("汉", 5400))
	add("mixed64x5400", strings.Repeat(distinct(64), 84))

	run := func(name, input string, f func(string) (string, bool)) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f(input)
			}
		})
	}
	for _, c := range labels {
		encoded, ok := punyEncode(c.label)
		if !ok {
			b.Fatal(c.name)
		}
		run("encode/"+c.name, c.label, punyEncode)
		run("decode/"+c.name, encoded, punyDecode)
	}
	// Each code point goes before the earlier ones, which moves all of them.
	for _, n := range []int{19000, 65000} {
		var encoded []byte
		bias, length, position := initialBias, 0, 0
		for len(encoded) < n {
			length++
			delta := (length - position) % length
			q := delta
			for k := base; ; k += base {
				t := max(tMin, min(tMax, k-bias))
				if q < t {
					break
				}
				encoded = append(encoded, digit(t+(q-t)%(base-t)))
				q = (q - t) / (base - t)
			}
			encoded = append(encoded, digit(q))
			bias = adapt(delta, length, length == 1)
			position = 1
		}
		run("decode/front"+strconv.Itoa(n), string(encoded), punyDecode)
	}
	// The whole check that validate.IsURL makes of an "xn--" host.
	for _, n := range []int{10, 100, 5400, 16000} {
		encoded, _ := punyEncode(distinct(n))
		run("domain/distinct"+strconv.Itoa(n), "xn--"+encoded+".example", func(host string) (string, bool) {
			return "", ValidDomain(host)
		})
	}
}
