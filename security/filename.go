package security

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fit"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// invisible reports controls and the characters that reorder text on screen.
func invisible(r rune) bool {
	return r <= 0x1f || r == 0x7f || r == 0x061c || r == 0x200e || r == 0x200f ||
		r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
}

const forbidden = `<>:"/\|?*`

// reserved reports whether name is a device name of Windows, with or without an extension.
func reserved(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	if len(stem) != 3 && len(stem) != 4 {
		return false
	}
	// Setting this bit lowers an ASCII capital and makes no other byte a letter.
	switch string([]byte{stem[0] | 0x20, stem[1] | 0x20, stem[2] | 0x20}) {
	case "con", "prn", "aux", "nul":
		return len(stem) == 3
	case "com", "lpt":
		return len(stem) == 4 && stem[3] >= '1' && stem[3] <= '9'
	}
	return false
}

// FilenameOptions configures SanitizeFilename.
type FilenameOptions struct {
	// Replacement takes the place of a forbidden character; nil means "_". It is written
	// as given.
	Replacement *string
	// Fallback is the name used when nothing is left; "" means "file".
	Fallback string
	// MaxLength is the limit in code points; 0 means 255.
	MaxLength int
}

// cleaner builds a file name: forbidden characters are replaced and every run of white
// space becomes one space.
type cleaner struct {
	out   strings.Builder
	space bool
}

func (c *cleaner) write(r rune) {
	space := uni.IsSpace(r)
	if !space {
		c.out.WriteRune(r)
	} else if !c.space {
		c.out.WriteByte(' ')
	}
	c.space = space
}

// clean drops the invisible characters of name, puts replacement in the place of every
// forbidden one and folds white space.
func clean(name, replacement string) string {
	space := false
	changed := strings.IndexFunc(name, func(r rune) bool {
		if invisible(r) || strings.ContainsRune(forbidden, r) {
			return true
		}
		previous := space
		space = uni.IsSpace(r)
		return space && (previous || r != ' ')
	})
	if changed < 0 {
		// Copied, as name may be a slice of a much larger string.
		return strings.Clone(name)
	}
	var c cleaner
	c.out.Grow(len(name))
	// An ill-formed replacement has to be read together with what follows it, as its bytes
	// can make one character with those of the next.
	whole := utf8.ValidString(replacement)
	var joined strings.Builder
	for _, r := range name {
		switch {
		case invisible(r):
		case strings.ContainsRune(forbidden, r):
			if !whole {
				joined.WriteString(replacement)
				continue
			}
			for _, r := range replacement {
				c.write(r)
			}
		case !whole:
			joined.WriteRune(r)
		default:
			c.write(r)
		}
	}
	for _, r := range joined.String() {
		c.write(r)
	}
	return fit.String(&c.out)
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

	full := clean(jsdata.DecodeUTF8(name), replacement)
	cleaned := strings.TrimFunc(full, dotOrSpace)
	// Copied when most of it was trimmed away, as a slice would keep all of it.
	if len(cleaned) < len(full)/2 {
		cleaned = strings.Clone(cleaned)
	}

	if cleaned == "" {
		cleaned = fallback
	}
	if reserved(cleaned) {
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
		// Copied, as a slice would keep all of the long name; so is the fallback below.
		return strings.Clone(short), nil
	}
	return strings.Clone(firstRunes(fallback, maxLength)), nil
}
