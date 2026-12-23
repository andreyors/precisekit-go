package security

import (
	"regexp"
)

// invisible reports controls and the characters that reorder text on screen.
func invisible(r rune) bool {
	var r0 bool
	return r0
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
	var r0 string
	return r0
}

func dotOrSpace(r rune) bool {
	var r0 bool
	return r0
}

func firstRunes(s string, n int) string {
	var r0 string
	return r0
}

// SanitizeFilename makes name usable as one file name on Windows, macOS and Linux.
func SanitizeFilename(name string, o FilenameOptions) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}
