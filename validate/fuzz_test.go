package validate

// Properties of the validators. The values are built from the fuzz bytes, so that valid and
// invalid ones both occur.

import (
	"encoding/hex"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// separatedDigits is a number with single separators between its digits.
var separatedDigits = regexp.MustCompile(`^[0-9]([ -]?[0-9])*$`)

// letters builds a non-empty word from bytes.
func letters(data []byte, alphabet string) string {
	out := []byte{alphabet[0]}
	for _, b := range data {
		out = append(out, alphabet[int(b)%len(alphabet)])
	}
	return string(out)
}

func FuzzLuhn(f *testing.F) {
	f.Add([]byte{}, 0, "x")
	f.Add([]byte{7, 9, 9, 2, 7, 3, 9, 8, 7, 1}, 3, "4532-0151")
	f.Add([]byte(strings.Repeat("1", 70)), 5, "0 0")
	reached := fuzztest.RequireKinds(f, "too short", "valid", "too long")
	f.Fuzz(func(t *testing.T, data []byte, at int, raw string) {
		digits := letters(data, "0123456789")[1:]
		valid := 0
		for check := range 10 {
			number := digits + string(rune('0'+check))
			if IsValidLuhn(number) {
				valid++
				i := max(at%len(number), -at%len(number))
				if i > 0 {
					spaced, doubled := number[:i]+"-"+number[i:], number[:i]+" -"+number[i:]
					if !IsValidLuhn(spaced) || IsValidLuhn(doubled) {
						t.Errorf("IsValidLuhn around %q", spaced)
					}
				}
			}
		}
		switch n := len(digits) + 1; {
		case n < minLuhnDigits:
			reached("too short")
			if valid != 0 {
				t.Errorf("%d digits accepted", n)
			}
		case n > maxLuhnDigits:
			reached("too long")
			if valid != 0 {
				t.Errorf("%d digits accepted", n)
			}
		default:
			reached("valid")
			if valid != 1 {
				t.Errorf("%q has %d check digits", digits, valid)
			}
		}
		if IsValidLuhn(raw) && !separatedDigits.MatchString(raw) {
			t.Errorf("IsValidLuhn(%q) = true", raw)
		}
	})
}

func FuzzEmail(f *testing.F) {
	f.Add([]byte("local"), []byte("domain"), []byte("co"), "a@b.co")
	f.Add([]byte{}, []byte{}, []byte{}, "a b@c.de")
	reached := fuzztest.RequireKinds(f, "built", "raw accepted", "raw rejected")
	f.Fuzz(func(t *testing.T, local, domain, tld []byte, raw string) {
		const alphabet = "abcXYZ019é+_"
		built := letters(local, alphabet) + "@" + letters(domain, alphabet) + "." + letters(append(tld, 0), alphabet)
		if length(built) <= maxEmail && len(local) < maxLocalPart {
			reached("built")
			if !IsEmail(built) || IsEmail(built+" ") || IsEmail("@"+built) || IsEmail("."+built) {
				t.Errorf("IsEmail around %q", built)
			}
		}
		if !IsEmail(raw) {
			reached("raw rejected")
			return
		}
		reached("raw accepted")
		if strings.Count(raw, "@") != 1 || strings.ContainsAny(raw, " \t\n\r") || length(raw) > maxEmail {
			t.Errorf("IsEmail(%q) = true", raw)
		}
	})
}

func FuzzUUID(f *testing.F) {
	f.Add([]byte("0123456789abcdef"), 4, "123e4567-e89b-12d3-a456-426614174000")
	f.Add([]byte{}, 9, "no")
	reached := fuzztest.RequireKinds(f, "built", "raw accepted", "raw rejected")
	f.Fuzz(func(t *testing.T, data []byte, version int, raw string) {
		id := make([]byte, 16)
		copy(id, data)
		wanted := 1 + max(version%8, -version%8)
		id[6] = byte(wanted)<<4 | id[6]&0x0f
		id[8] = 0x80 | id[8]&0x3f
		digits := hex.EncodeToString(id)
		built := digits[:8] + "-" + digits[8:12] + "-" + digits[12:16] + "-" + digits[16:20] + "-" + digits[20:]
		reached("built")
		if !IsUUID(built) || !IsUUIDVersion(strings.ToUpper(built), wanted) || IsUUIDVersion(built, version) != (version == wanted) {
			t.Errorf("UUID %q of version %d, asked for %d", built, wanted, version)
		}
		if !IsUUID(raw) {
			reached("raw rejected")
			return
		}
		reached("raw accepted")
		if _, err := hex.DecodeString(strings.ReplaceAll(raw, "-", "")); err != nil || len(raw) != 36 {
			t.Errorf("IsUUID(%q) = true", raw)
		}
	})
}

func FuzzURL(f *testing.F) {
	f.Add([]byte("example"), "https://example.com")
	f.Add([]byte{}, " x:")
	reached := fuzztest.RequireKinds(f, "built", "raw accepted", "raw rejected")
	f.Fuzz(func(t *testing.T, host []byte, raw string) {
		built := "https://a" + letters(host, "abcdefgh") + ".example/p"
		reached("built")
		if !IsURL(built) || IsURL(built, "http:") || IsURL(" "+built) || IsURL(built+"\n") {
			t.Errorf("IsURL around %q", built)
		}
		if !IsURL(raw) {
			reached("raw rejected")
			return
		}
		reached("raw accepted")
		scheme, _, _ := strings.Cut(strings.ToLower(raw), ":")
		if scheme != "http" && scheme != "https" || strings.ContainsFunc(raw, unicode.IsControl) {
			t.Errorf("IsURL(%q) = true", raw)
		}
	})
}
