package text

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// skip returns the offset in text that follows the n grapheme clusters after offset from,
// and how many there were: fewer than n when the text ends first.
func skip(text string, from, n int) (end, count int) {
	end, count = uni.SkipGraphemes(text[from:], n)
	return from + end, count
}

func checkLength(n int, name string) error {
	if n < 0 {
		return fmt.Errorf("%w: %s must be non-negative, received %d", errs.ErrOutOfRange, name, n)
	}
	return nil
}

// Reverse reverses text character by character, so emoji and accents stay whole.
func Reverse(text string) string {
	out := make([]byte, len(text))
	for rest := text; rest != ""; {
		size := uni.GraphemeLen(rest)
		copy(out[len(rest)-size:], rest[:size])
		rest = rest[size:]
	}
	return string(out)
}

// FirstChar returns the first character of text, or "" when text is empty. It shares memory
// with text, as in package strings.
func FirstChar(text string) string { return text[:uni.GraphemeLen(text)] }

// LastChar returns the last character of text, or "" when text is empty. It shares memory
// with text, as in package strings.
func LastChar(text string) string {
	// There is a boundary between ASCII and printable ASCII that follows it.
	if n := len(text); n > 0 && text[n-1] >= ' ' && text[n-1] < 0x7f && (n == 1 || text[n-2] < utf8.RuneSelf) {
		return text[n-1:]
	}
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
	// A character takes at least one byte.
	if len(text) <= maxLength {
		return text, nil
	}
	if end, _ := skip(text, 0, maxLength); end == len(text) {
		return text, nil
	}
	cut, marked := skip(ellipsis, 0, maxLength)
	if marked >= maxLength {
		if cut < len(ellipsis) {
			return strings.Clone(ellipsis[:cut]), nil
		}
		return ellipsis, nil
	}
	end, _ := skip(text, 0, maxLength-marked)
	prefix := text[:end]
	if preserveWords {
		if next, _ := skip(text, end, 1); strings.IndexFunc(text[end:next], uni.IsSpace) < 0 {
			if space := strings.LastIndexFunc(prefix, uni.IsSpace); space >= 0 {
				prefix = prefix[:space]
			}
		}
		prefix = strings.TrimRightFunc(prefix, uni.IsSpace)
	}
	if ellipsis == "" {
		// Concatenation would hand out the slice, and with it the whole of text.
		return strings.Clone(prefix), nil
	}
	return prefix + ellipsis, nil
}

// shortRest is the number of bytes up to which looking for a boundary from the end costs
// more than reading all of it.
const shortRest = 128

// tailStart returns where the last n characters of text begin, but not before head, which
// is where one begins. It reads text from the end, in pieces that start where a character
// starts whatever precedes it, so that no byte is split into characters twice from the back.
func tailStart(text string, head, n int) int {
	if n >= len(text)-head {
		return head
	}
	for end := len(text); n > 0; {
		from := head
		// Look back a few bytes for every character still missing.
		if end-head > shortRest && n < (end-head)/8 {
			from += uni.LastBoundary(text[head:], end-head-8*n)
		}
		_, count := uni.SkipGraphemes(text[from:end], math.MaxInt)
		if count >= n {
			start, _ := skip(text, from, count-n)
			return start
		}
		if from == head {
			return head
		}
		end, n = from, n-count
	}
	return len(text)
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
	// A character takes at least one byte. Subtract, so that large lengths cannot overflow.
	if endLength >= len(text)-startLength {
		return text, nil
	}
	head, _ := skip(text, 0, startLength)
	if head == len(text) {
		return text, nil
	}
	tail := tailStart(text, head, endLength)
	// The text gets shorter only when more characters are left out than separator has.
	_, n := skip(separator, 0, math.MaxInt)
	if end, _ := skip(text[:tail], head, n); end == tail {
		return text, nil
	}
	out := text[:head] + separator + text[tail:]
	if separator == "" && (head == 0 || tail == len(text)) {
		// Nothing was joined, so out is still a slice of text.
		out = strings.Clone(out)
	}
	return out, nil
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
	_, length := skip(text, 0, math.MaxInt)
	masked := length - visibleEnd - visibleStart
	if visibleStart >= length-visibleEnd {
		return text, nil
	}
	head, _ := skip(text, 0, visibleStart)
	tail, _ := skip(text, head, masked)
	var out strings.Builder
	out.Grow(head + masked*len(mask) + len(text) - tail)
	out.WriteString(text[:head])
	for range masked {
		out.WriteString(mask)
	}
	out.WriteString(text[tail:])
	return out.String(), nil
}
