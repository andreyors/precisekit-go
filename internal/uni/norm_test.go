package uni

import (
	"bufio"
	"compress/gzip"
	"os"
	"strconv"
	"strings"
	"testing"
)

// lines calls fn with every data line of a vendored Unicode test file, without comments.
func lines(t testing.TB, name string, fn func(line string)) {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	s := bufio.NewScanner(z)
	for s.Scan() {
		line, _, _ := strings.Cut(s.Text(), "#")
		if line = strings.TrimSpace(line); line != "" {
			fn(line)
		}
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
}

func fromHex(t testing.TB, field string) string {
	var b strings.Builder
	for _, h := range strings.Fields(field) {
		n, err := strconv.ParseUint(h, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteRune(rune(n))
	}
	return b.String()
}

func TestNormalizationConformance(t *testing.T) {
	t.Run("given the official test file, when normalised, then every column agrees", func(t *testing.T) {
		part, listed, rows, failed := "", map[rune]bool{}, 0, 0
		lines(t, "NormalizationTest.txt.gz", func(line string) {
			if strings.HasPrefix(line, "@") {
				part = line
				return
			}
			fields := strings.Split(line, ";")
			var c [5]string
			for i := range c {
				c[i] = fromHex(t, fields[i])
			}
			if part == "@Part1" {
				listed[[]rune(c[0])[0]] = true
			}
			rows++
			for i, in := range c {
				nfc, nfd := c[1], c[2]
				if i >= 3 {
					nfc, nfd = c[3], c[4]
				}
				if got := NFC(in); got != nfc {
					failed++
					if failed < 5 {
						t.Errorf("NFC(%+q) = %+q, want %+q", in, got, nfc)
					}
				}
				if got := NFD(in); got != nfd {
					failed++
					if failed < 5 {
						t.Errorf("NFD(%+q) = %+q, want %+q", in, got, nfd)
					}
				}
			}
		})
		if rows < 19000 || failed > 0 {
			t.Errorf("%d rows, %d failures", rows, failed)
		}
		for r := range rune(0x110000) {
			s := string(r)
			if !listed[r] && (NFC(s) != s || NFD(s) != s) {
				t.Fatalf("%U is not in part 1 but changes: NFC %+q, NFD %+q", r, NFC(s), NFD(s))
			}
		}
	})
	t.Run("given code points just past the Hangul ranges, when composed, then they stay apart", func(t *testing.T) {
		for _, in := range []string{"\u1113\u1161", "\u1100\u1176", "\ud7a4\u11a8", "\uac00\u11a7", "\uac00\u11c3"} {
			if got := NFC(in); got != in {
				t.Errorf("NFC(%+q) = %+q", in, got)
			}
		}
	})
	t.Run("given a NUL before marks, when composed, then it is kept", func(t *testing.T) {
		if got, want := NFC("\x00e\u0301"), "\x00\u00e9"; got != want {
			t.Errorf("NFC = %+q, want %+q", got, want)
		}
	})
	t.Run("given marks, when composed for IDNA, then old and new classes order them", func(t *testing.T) {
		for in, want := range map[string]string{
			"e\u0300":             "\u00e8",
			"e\u0301":             "\u00e9",
			"a\u0301\u0334":       "\u00e1\u0334",
			"a\u0301\u0323":       "\u1ea1\u0301",
			"a\u05c9\u05c8":       "a\u05c8\u05c9",
			"a\u1ade\u0301\u0323": "\u1ea1\u1ade\u0301",
		} {
			if got := IDNANFC(in); got != want {
				t.Errorf("IDNANFC(%+q) = %+q, want %+q", in, got, want)
			}
		}
	})
	t.Run("given bytes that are not UTF-8, when normalised, then they are kept", func(t *testing.T) {
		in := "e\xff\u0301\xed\xa0\x80A\u030a"
		if got, want := NFC(in), "e\xff\u0301\xed\xa0\x80\u00c5"; got != want {
			t.Errorf("NFC = %+q, want %+q", got, want)
		}
		if got, want := NFD("\u00e9\x80\u00c5"), "e\u0301\x80A\u030a"; got != want {
			t.Errorf("NFD = %+q, want %+q", got, want)
		}
	})
}
