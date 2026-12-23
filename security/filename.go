package security

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// invisible reports controls and the characters that reorder text on screen.
func invisible(r rune) bool {
	return r <= 0x1f || r == 0x7f || r == 0x061c || r == 0x200e || r == 0x200f ||
		r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
}

const forbidden = `<>:"/\|?*`

var reservedName = regexp.MustCompile(`^(?i:CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(?:\.|$)`)

// FilenameOptions configures SanitizeFilename.
type FilenameOptions struct {
	// Replacement takes the place of a forbidden character; nil means "_". As upstream
	// does, "$&", "$$", "$`" and "$'" in it are expanded as by String.prototype.replace.
	Replacement *string
	// Fallback is the name used when nothing is left; "" means "file".
	Fallback string
	// MaxLength is the limit in code points; 0 means 255.
	MaxLength int
}

// substitute replaces every forbidden character as JavaScript's replace does.
func substitute(s, replacement string) string {
	var out strings.Builder
	for i, r := range s {
		if !strings.ContainsRune(forbidden, r) {
			out.WriteRune(r)
			continue
		}
		// Every forbidden character is one byte.
		patterns := strings.NewReplacer("$$", "$", "$&", s[i:i+1], "$`", s[:i], "$'", s[i+1:])
		out.WriteString(patterns.Replace(replacement))
	}
	return out.String()
}

func dotOrSpace(r rune) bool { return r == '.' || uni.IsSpace(r) }

func firstRunes(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

// SanitizeFilename makes name usable as one file name on Windows, macOS and Linux.
func SanitizeFilename(name string, o FilenameOptions) (string, error) {
	replacement, fallback, maxLength := "_", o.Fallback, o.MaxLength
	if o.Replacement != nil {
		replacement = *o.Replacement
	}
	if fallback == "" {
		fallback = "file"
	}
	if maxLength == 0 {
		maxLength = 255
	}
	unsafe := func(s string) bool { return strings.ContainsFunc(s, invisible) || strings.ContainsAny(s, forbidden) }
	switch {
	case unsafe(replacement):
		return "", fmt.Errorf("%w: unsafe replacement %q", errs.ErrInvalidArgValue, replacement)
	case strings.TrimFunc(fallback, uni.IsSpace) == "" || unsafe(fallback):
		return "", fmt.Errorf("%w: unsafe fallback %q", errs.ErrInvalidArgValue, fallback)
	case maxLength < 0:
		return "", fmt.Errorf("%w: MaxLength must be positive, received %d", errs.ErrOutOfRange, maxLength)
	}

	visible := strings.Map(func(r rune) rune {
		if invisible(r) {
			return -1
		}
		return r
	}, jsdata.DecodeUTF8(name))
	var spaced strings.Builder
	space := false
	for _, r := range substitute(visible, replacement) {
		if !uni.IsSpace(r) {
			spaced.WriteRune(r)
		} else if !space {
			spaced.WriteByte(' ')
		}
		space = uni.IsSpace(r)
	}
	cleaned := strings.TrimFunc(spaced.String(), dotOrSpace)

	if cleaned == "" {
		cleaned = fallback
	}
	if reservedName.MatchString(cleaned) {
		prefix := replacement
		if prefix == "" {
			prefix = "_"
		}
		cleaned = prefix + cleaned
	}
	if utf8.RuneCountInString(cleaned) <= maxLength {
		return cleaned, nil
	}
	// Shorten the stem and keep the extension when both still fit.
	if dot := strings.LastIndexByte(cleaned, '.'); dot > 0 && dot < len(cleaned)-1 {
		extension := cleaned[dot:]
		if n := utf8.RuneCountInString(extension); n < maxLength {
			if stem := strings.TrimRightFunc(firstRunes(cleaned[:dot], maxLength-n), dotOrSpace); stem != "" {
				return stem + extension, nil
			}
		}
	}
	if short := strings.TrimRightFunc(firstRunes(cleaned, maxLength), dotOrSpace); short != "" {
		return short, nil
	}
	return firstRunes(fallback, maxLength), nil
}
