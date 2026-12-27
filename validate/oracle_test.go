package validate

// The byte loops of IsEmail and IsUUID are compared with a plain reference of the same rules.

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/uni"
)

var referenceUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

func referenceEmail(s string) bool {
	local, domain, found := strings.Cut(s, "@")
	if !found || length(s) > maxEmail || strings.Contains(domain, "@") || strings.ContainsFunc(s, uni.IsSpace) {
		return false
	}
	labels := strings.Split(domain, ".")
	last := len(labels) - 1
	if local == "" || last < 1 || utf8.RuneCountInString(labels[last]) < 2 || length(local) > maxLocalPart {
		return false
	}
	for _, label := range labels {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
	}
	return !strings.HasPrefix(local, ".") && !strings.HasSuffix(local, ".") && !strings.Contains(local, "..")
}

func checkEmail(t *testing.T, s string) {
	t.Helper()
	if got, want := IsEmail(s), referenceEmail(s); got != want {
		t.Errorf("IsEmail(%q) = %v, want %v", s, got, want)
	}
}

func checkUUID(t *testing.T, s string) {
	t.Helper()
	// The regexp reads runes, and a byte above 0x7f never matches its classes.
	if got, want := IsUUID(s), referenceUUID.MatchString(s); got != want {
		t.Errorf("IsUUID(%q) = %v, want %v", s, got, want)
	}
}

// Every byte and the runes that are spaces or nearly so, at every place of a valid value.
func TestAgainstReference(t *testing.T) {
	pieces := []string{"", "é", "ß", "€", "😀", "\u0085", "\u00a0", "\u1680", "\u180e", "\u2000", "\u200b",
		"\u2028", "\u2029", "\u202f", "\u205f", "\u3000", "\ufeff", "\ufffd", "\xc2", "\xe2\x80", "\xed\xa0\x80", "..", ".-", "-.", "@@"}
	for b := range 256 {
		pieces = append(pieces, string([]byte{byte(b)}))
	}
	const address, id = "ab.c@d-e.fg", "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	for _, piece := range pieces {
		for i := range len(address) + 1 {
			checkEmail(t, address[:i]+piece+address[i:])
			if i < len(address) {
				checkEmail(t, address[:i]+piece+address[i+1:])
			}
		}
		for i := range len(id) {
			checkUUID(t, id[:i]+piece+id[i+1:])
		}
	}
	// Both limits, with characters of one to four bytes and with invalid ones.
	for _, unit := range []string{"a", "é", "€", "😀", "\xff"} {
		for n := range 260 {
			part := strings.Repeat(unit, n)
			checkEmail(t, part+"@b.co")
			checkEmail(t, "a@"+part+".co")
			checkEmail(t, "a@b."+part)
		}
	}
}

func FuzzAgainstReference(f *testing.F) {
	f.Add("first.last+tag@mail.example.co.th")
	f.Add("f47ac10b-58cc-4372-a567-0e02b2c3d479")
	f.Add("é \xff@b.\u00a0co")
	f.Fuzz(func(t *testing.T, s string) {
		checkEmail(t, s)
		checkUUID(t, s)
	})
}
