package text

import (
	"fmt"
	"slices"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// graphemes splits text into extended grapheme clusters.
func graphemes(text string) []string {
	out := make([]string, 0, len(text))
	for text != "" {
		size := uni.GraphemeLen(text)
		out = append(out, text[:size])
		text = text[size:]
	}
	return out
}

func checkLength(n int, name string) error {
	if n < 0 {
		return fmt.Errorf("%w: %s must be non-negative, received %d", errs.ErrOutOfRange, name, n)
	}
	return nil
}

// Reverse reverses text character by character, so emoji and accents stay whole.
func Reverse(text string) string {
	chars := graphemes(text)
	slices.Reverse(chars)
	return strings.Join(chars, "")
}

// FirstChar returns the first character of text, or "" when text is empty.
func FirstChar(text string) string { return text[:uni.GraphemeLen(text)] }

// LastChar returns the last character of text, or "" when text is empty.
func LastChar(text string) string {
	size := 0
	for rest := text; rest != ""; rest = rest[size:] {
		size = uni.GraphemeLen(rest)
	}
	return text[len(text)-size:]
}

// Truncate shortens text to at most maxLength characters, the ellipsis included. With
// preserveWords it cuts at the last white space where there is one.
func Truncate(text string, maxLength int, ellipsis string, preserveWords bool) (string, error) {
	if err := checkLength(maxLength, "maxLength"); err != nil {
		return "", err
	}
	chars := graphemes(text)
	if len(chars) <= maxLength {
		return text, nil
	}
	marker := graphemes(ellipsis)
	if len(marker) >= maxLength {
		return strings.Join(marker[:maxLength], ""), nil
	}
	length := maxLength - len(marker)
	prefix := strings.Join(chars[:length], "")
	if preserveWords {
		if strings.IndexFunc(chars[length], uni.IsSpace) < 0 {
			if space := strings.LastIndexFunc(prefix, uni.IsSpace); space >= 0 {
				prefix = prefix[:space]
			}
		}
		prefix = strings.TrimRightFunc(prefix, uni.IsSpace)
	}
	return prefix + ellipsis, nil
}

// Shorten keeps startLength characters from the beginning of text and endLength from its
// end, with separator between them. Text that would not get shorter is returned as is.
func Shorten(text string, startLength, endLength int, separator string) (string, error) {
	if err := checkLength(startLength, "startLength"); err != nil {
		return "", err
	}
	if err := checkLength(endLength, "endLength"); err != nil {
		return "", err
	}
	chars := graphemes(text)
	// Subtract instead of adding, so that large lengths cannot overflow.
	if startLength >= len(chars) || endLength >= len(chars)-startLength ||
		len(graphemes(separator)) >= len(chars)-startLength-endLength {
		return text, nil
	}
	return strings.Join(chars[:startLength], "") + separator + strings.Join(chars[len(chars)-endLength:], ""), nil
}

// Mask replaces every character of text with mask, except the first visibleStart and the
// last visibleEnd. It is for display, not for secure redaction.
func Mask(text string, visibleStart, visibleEnd int, mask string) (string, error) {
	if err := checkLength(visibleStart, "visibleStart"); err != nil {
		return "", err
	}
	if err := checkLength(visibleEnd, "visibleEnd"); err != nil {
		return "", err
	}
	if mask == "" || uni.GraphemeLen(mask) != len(mask) {
		return "", fmt.Errorf("%w: mask must contain exactly one character, received %q", errs.ErrInvalidArgValue, mask)
	}
	chars := graphemes(text)
	for i := visibleStart; i < len(chars)-visibleEnd; i++ {
		chars[i] = mask
	}
	return strings.Join(chars, ""), nil
}
