package validate

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/text.jsonl"

// strayLuhnSeparators are the recorded numbers that the original accepts with a separator
// that does not stand alone between two digits. IsValidLuhn refuses them.
var strayLuhnSeparators = []string{
	"0000000000000000000000000000000000000000000000000000000000000000" +
		"                                                                ",
	" 431083895120470", "- 21587199108-9-9", "-03916909404919", "-554", "141507 3753-86 ",
	"-9--4119186904145", "-562651456742182962", " 0390027126", "21121 ", "4-036-",
}

// parity replays the calls whose first argument is a string; the Go API has no others. The
// calls with a first argument in differs are left out, and every one of them must occur.
func parity(t *testing.T, fn string, want int, call func(s string, rest []json.RawMessage) bool, differs ...string) {
	t.Helper()
	excluded := map[string]bool{}
	paritytest.Run(t, recording, fn, want, func(args []json.RawMessage) (any, error, bool) {
		s, ok := paritytest.StringArg(args[0])
		if !ok {
			return nil, nil, false
		}
		if slices.Contains(differs, s) {
			excluded[s] = true
			return nil, nil, false
		}
		return call(s, args[1:]), nil, true
	})
	if len(excluded) != len(differs) {
		t.Errorf("%s: %d of %d excluded inputs were recorded", fn, len(excluded), len(differs))
	}
}

func TestParity(t *testing.T) {
	t.Run("given the recorded addresses, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isEmail", 692, func(s string, _ []json.RawMessage) bool { return IsEmail(s) })
	})
	t.Run("given the recorded URLs, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isUrl", 426, func(s string, _ []json.RawMessage) bool { return IsURL(s) })
	})
	t.Run("given a list of protocols, when checked, then the verdicts agree", func(t *testing.T) {
		// The original matches nothing with "http", for want of its colon. IsURL takes it
		// as "http:", so the addresses of that protocol are left out.
		bare := 0
		paritytest.Run(t, recording, "isUrlWith", 420, func(args []json.RawMessage) (any, error, bool) {
			s, ok := paritytest.StringArg(args[0])
			if !ok {
				return nil, nil, false
			}
			var protocols []string
			if err := json.Unmarshal(args[1], &protocols); err != nil {
				t.Fatal(err)
			}
			if slices.Equal(protocols, []string{"http"}) && IsURL(s, "http:") {
				bare++
				return nil, nil, false
			}
			return IsURL(s, protocols...), nil, true
		})
		if bare != 6 {
			t.Errorf("left out %d addresses, want 6", bare)
		}
	})
	t.Run("given the recorded identifiers, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isUuid", 670, func(s string, _ []json.RawMessage) bool { return IsUUID(s) })
	})
	t.Run("given a wanted version, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isUuidVersion", 670, func(s string, rest []json.RawMessage) bool {
			version, ok := paritytest.IntArg(rest[0])
			if !ok {
				t.Fatal("version is not an integer")
			}
			return IsUUIDVersion(s, version)
		})
	})
	t.Run("given the recorded numbers, when checked, then the verdicts agree", func(t *testing.T) {
		t.Log("stray separators: IsValidLuhn refuses what the original accepts")
		parity(t, "isValidLuhn", 769, func(s string, _ []json.RawMessage) bool { return IsValidLuhn(s) }, strayLuhnSeparators...)
	})
}

func TestLimits(t *testing.T) {
	cases := []struct {
		scenario string
		got      bool
		want     bool
	}{
		{"given an address of 254 code units, then it is accepted", IsEmail("a@" + strings.Repeat("b", 249) + ".co"), true},
		{"given an address of 255 code units, then it is rejected", IsEmail("a@" + strings.Repeat("b", 250) + ".co"), false},
		{"given astral letters, then each counts as two units", IsEmail("a@" + strings.Repeat("\U0001F600", 125) + ".co"), false},
		{"given no protocol list, then https is allowed", IsURL("https://example.com"), true},
		{"given an empty protocol list, then nothing is allowed", IsURL("https://example.com", []string{}...), false},
		{"given a protocol without its colon, then it is allowed", IsURL("https://example.com", "https"), true},
		{"given a shorter protocol without its colon, then https is rejected", IsURL("https://example.com", "http"), false},
		{"given a file URL and its protocol without the colon, then it is allowed", IsURL("file:///p", "file"), true},
		{"given both spellings in one list, then either is allowed", IsURL("https://example.com", "ftp:", "https"), true},
		{"given an empty protocol, then nothing is allowed", IsURL("https://example.com", ""), false},
		{"given a colon alone, then nothing is allowed", IsURL("https://example.com", ":"), false},
		{"given two colons, then nothing is allowed", IsURL("https://example.com", "https::"), false},
		{"given a protocol in capitals, then nothing is allowed", IsURL("https://example.com", "HTTPS"), false},
		{"given a longer protocol, then http is rejected", IsURL("http://example.com", "https"), false},
		{"given 64 digits, then the number is read", IsValidLuhn(strings.Repeat("0", 64)), true},
		{"given 65 digits, then it is rejected", IsValidLuhn(strings.Repeat("0", 65)), false},
		{"given 64 separated digits, then the number is read", IsValidLuhn("0" + strings.Repeat(" 0", 63)), true},
		{"given 65 separated digits, then it is rejected", IsValidLuhn("0" + strings.Repeat(" 0", 64)), false},
		{"given one digit, then it is rejected", IsValidLuhn("0"), false},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestEmailHyphens(t *testing.T) {
	cases := []struct {
		scenario string
		got      bool
		want     bool
	}{
		{"given a label ending in a hyphen, then it is rejected", IsEmail("a@b-.co"), false},
		{"given an inner label ending in a hyphen, then it is rejected", IsEmail("a@b.c-.de"), false},
		{"given a last label ending in a hyphen, then it is rejected", IsEmail("a@b.co-"), false},
		{"given a later label starting with a hyphen, then it is rejected", IsEmail("a@b.-co"), false},
		{"given an inner label starting with a hyphen, then it is rejected", IsEmail("a@b.-c.de"), false},
		{"given hyphens inside labels, then it is accepted", IsEmail("a-@b-c.x--y.co"), true},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestURLControls(t *testing.T) {
	cases := []struct {
		scenario string
		got      bool
		want     bool
	}{
		{"given a tab inside, then it is rejected", IsURL("https://exa\tmple.com"), false},
		{"given a line feed inside, then it is rejected", IsURL("https://example.com/a\nb"), false},
		{"given a carriage return in the scheme, then it is rejected", IsURL("ht\rtps://example.com"), false},
		{"given a control before, then it is rejected", IsURL("\x1ahttps://example.com"), false},
		{"given a control after, then it is rejected", IsURL("https://example.com\x00"), false},
		{"given a delete character, then it is rejected", IsURL("https://example.com/\x7f"), false},
		{"given a C1 control, then it is rejected", IsURL("https://example.com/\u0085"), false},
		{"given a line separator, then it is rejected", IsURL("https://example.com/a\u2028b"), false},
		{"given a paragraph separator, then it is rejected", IsURL("https://example.com/a\u2029b"), false},
		{"given an encoded tab, then it is accepted", IsURL("https://example.com/%09"), true},
		{"given a space in the path, then it is accepted", IsURL("https://example.com/a b"), true},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestURLPunycode(t *testing.T) {
	cases := []struct {
		scenario string
		got      bool
		want     bool
	}{
		{"given an xn-- label that does not decode, then it is rejected", IsURL("http://xn--a"), false},
		{"given an empty xn-- label, then it is rejected", IsURL("http://xn--"), false},
		{"given a broken inner label, then it is rejected", IsURL("https://a.xn--a.com"), false},
		{"given an upper-case prefix, then it is rejected", IsURL("http://XN--A"), false},
		{"given an encoded prefix, then it is rejected", IsURL("http://%78n--a"), false},
		{"given a label of ASCII only, then it is rejected", IsURL("http://xn--abc-"), false},
		{"given a broken file host, then it is rejected", IsURL("file://xn--a/p", "file:"), false},
		{"given valid Punycode, then it is accepted", IsURL("https://xn--bcher-kva.de"), true},
		{"given an opaque host, then its labels are not read", IsURL("foo://xn--a", "foo:"), true},
		{"given xn--a outside the host, then it is accepted", IsURL("https://xn--a@example.com/xn--a"), true},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestPunycodeHostLimit(t *testing.T) {
	const label, documented = "xn--bcher-kva.", 65536
	longest := "http://" + label + strings.Repeat("a", documented-len(label))
	if !IsURL(longest) {
		t.Error("a host of 65536 bytes is rejected")
	}
	if IsURL(longest + "a") {
		t.Error("a host of 65537 bytes is accepted")
	}
	if !IsURL("http://" + strings.Repeat("a", documented+1)) {
		t.Error("a long host without xn-- labels is rejected")
	}
}

func TestLuhnSeparators(t *testing.T) {
	cases := []struct {
		scenario string
		got      bool
		want     bool
	}{
		{"given one space or hyphen between digits, then it is accepted", IsValidLuhn("4539 1488-0343 6467"), true},
		{"given a leading separator, then it is rejected", IsValidLuhn(" 0390027126"), false},
		{"given a trailing separator, then it is rejected", IsValidLuhn("4-036-"), false},
		{"given two separators together, then it is rejected", IsValidLuhn("0  0"), false},
		{"given two different separators together, then it is rejected", IsValidLuhn("0 -0"), false},
		{"given separators only around zeros, then it is rejected", IsValidLuhn("- 0 0 -"), false},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}
