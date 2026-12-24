package validate

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/text.jsonl"

// parity replays the calls whose first argument is a string; the Go API has no others.
func parity(t *testing.T, fn string, want int, call func(s string, rest []json.RawMessage) bool) {
	t.Helper()
	paritytest.Run(t, recording, fn, want, func(args []json.RawMessage) (any, error, bool) {
		s, ok := paritytest.StringArg(args[0])
		if !ok {
			return nil, nil, false
		}
		return call(s, args[1:]), nil, true
	})
}

func TestParity(t *testing.T) {
	t.Run("given the recorded addresses, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isEmail", 692, func(s string, _ []json.RawMessage) bool { return IsEmail(s) })
	})
	t.Run("given the recorded URLs, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isUrl", 426, func(s string, _ []json.RawMessage) bool { return IsURL(s) })
	})
	t.Run("given a list of protocols, when checked, then the verdicts agree", func(t *testing.T) {
		parity(t, "isUrlWith", 426, func(s string, rest []json.RawMessage) bool {
			var protocols []string
			if err := json.Unmarshal(rest[0], &protocols); err != nil {
				t.Fatal(err)
			}
			return IsURL(s, protocols...)
		})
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
		parity(t, "isValidLuhn", 780, func(s string, _ []json.RawMessage) bool { return IsValidLuhn(s) })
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
		{"given 64 digits, then the number is read", IsValidLuhn(strings.Repeat("0", 64)), true},
		{"given 65 digits, then it is rejected", IsValidLuhn(strings.Repeat("0", 65)), false},
		{"given 128 characters, then the number is read", IsValidLuhn("00" + strings.Repeat(" ", 126)), true},
		{"given 129 characters, then it is rejected", IsValidLuhn("00" + strings.Repeat(" ", 127)), false},
		{"given one digit, then it is rejected", IsValidLuhn("0 "), false},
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
