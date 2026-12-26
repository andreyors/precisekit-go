package timezone

import (
	"regexp"
	"strconv"
	"testing"
)

// The patterns that the hand-written readers replaced, kept as their specification.
var (
	offsetName = regexp.MustCompile(`^([+-])([01]\d|2[0-3])(?::?([0-5]\d))?$`)
	wallText   = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2})(?::(\d{2})(?:\.(\d{1,3}))?)?)?$`)
)

func sameText(t *testing.T, s string) {
	t.Helper()
	seconds, ok := offsetSeconds(s)
	m := offsetName.FindStringSubmatch(s)
	if ok != (m != nil) {
		t.Fatalf("offsetSeconds(%q) reads it: %v", s, ok)
	}
	if m != nil {
		hours, _ := strconv.Atoi(m[2])
		minutes, _ := strconv.Atoi(m[3])
		want := hours*3600 + minutes*60
		if m[1] == "-" {
			want = -want
		}
		if seconds != want {
			t.Fatalf("offsetSeconds(%q) = %d, want %d", s, seconds, want)
		}
	}
	v, ok := wallFields(s)
	m = wallText.FindStringSubmatch(s)
	if ok != (m != nil) {
		t.Fatalf("wallFields(%q) reads it: %v", s, ok)
	}
	if m == nil {
		return
	}
	var want [7]int
	if m[7] != "" {
		m[7] = (m[7] + "00")[:3]
	}
	for i := range want {
		want[i], _ = strconv.Atoi(m[i+1])
	}
	if v != want {
		t.Fatalf("wallFields(%q) = %v, want %v", s, v, want)
	}
}

func TestReadersAgainstPatterns(t *testing.T) {
	t.Run("given every change of one byte and every cut of a full text, then the readers agree with the patterns", func(t *testing.T) {
		for _, full := range []string{"2024-06-15T12:34:56.789", "+23:59", "-0700"} {
			for n := range len(full) + 1 {
				sameText(t, full[:n])
				sameText(t, full[:n]+"0")
				for _, c := range []string{"", "0", "3", "6", "T", " ", "-", "+", ":", ".", "x", "\n"} {
					if n < len(full) {
						sameText(t, full[:n]+c+full[n+1:])
						sameText(t, full[:n]+c+full[n:])
					}
				}
			}
		}
	})
}

func FuzzReaders(f *testing.F) {
	for _, s := range []string{"2024-06-15 12:34:56.7", "0000-00-00T00:00", "+07:00", "-23"} {
		f.Add(s)
	}
	f.Fuzz(sameText)
}
