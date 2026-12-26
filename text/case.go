package text

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/fit"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// kind is what the case functions need to know about a code point.
type kind byte

const (
	separator     kind = iota // not a letter, mark or number
	lowerOrNumber             // Ll or a number
	upper                     // Lu
	letter                    // any other letter
	mark
)

func kindOf(r rune) kind {
	if r < utf8.RuneSelf {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return lowerOrNumber
		case r >= 'A' && r <= 'Z':
			return upper
		}
		return separator
	}
	switch {
	case unicode.IsLetter(r):
		switch {
		case unicode.Is(unicode.Ll, r):
			return lowerOrNumber
		case unicode.Is(unicode.Lu, r):
			return upper
		}
		return letter
	case unicode.IsNumber(r):
		return lowerOrNumber
	case unicode.IsMark(r):
		return mark
	}
	return separator
}

// nextWord returns the bounds of the first word of text at or after from, or -1, -1. Words
// end at separators and at camelCase or acronym boundaries.
func nextWord(text string, from int) (start, end int) {
	start = -1
	previous := separator
	for i := from; i < len(text); {
		r, size := rune(text[i]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(text[i:])
		}
		k := kindOf(r)
		switch {
		case k == separator:
			if start >= 0 {
				return start, i
			}
		case start < 0:
			start = i
		case k == upper && previous == lowerOrNumber:
			return start, i
		case k == upper && previous == upper:
			// The last capital of an acronym starts the word that follows it.
			if next, _ := utf8.DecodeRuneInString(text[i+size:]); unicode.Is(unicode.Ll, next) {
				return start, i
			}
		}
		previous = k
		i += size
	}
	if start < 0 {
		return -1, -1
	}
	return start, len(text)
}

// writeCapitalized writes word in lower case with its first code point upper-cased.
func writeCapitalized(out *strings.Builder, word string) {
	if c := word[0]; c < utf8.RuneSelf {
		if c-'a' < 26 {
			c -= 'a' - 'A'
		}
		out.WriteByte(c)
		uni.WriteLower(out, word, 1)
		return
	}
	_, size := utf8.DecodeRuneInString(word)
	// Lower-casing can give more than one code point, and only the first is upper-cased.
	low := uni.ToLower(word[:size])
	_, first := utf8.DecodeRuneInString(low)
	out.WriteString(uni.ToUpper(low[:first]))
	out.WriteString(low[first:])
	uni.WriteLower(out, word, size)
}

// joinWords puts glue between the words of text in lower case, and capitalizes every word
// from the one numbered capitalizeFrom on.
func joinWords(text, glue string, capitalizeFrom int) string {
	var out strings.Builder
	out.Grow(len(text))
	start, end := nextWord(text, 0)
	for n := 0; start >= 0; n++ {
		if n > 0 {
			out.WriteString(glue)
		}
		if n >= capitalizeFrom {
			writeCapitalized(&out, text[start:end])
		} else {
			uni.WriteLower(&out, text[start:end], 0)
		}
		start, end = nextWord(text, end)
	}
	return fit.String(&out)
}

// never is a word number that no text reaches.
const never = int(^uint(0) >> 1)

// CamelCase turns "hello world" into "helloWorld".
func CamelCase(text string) string { return joinWords(text, "", 1) }

// PascalCase turns "hello world" into "HelloWorld".
func PascalCase(text string) string { return joinWords(text, "", 0) }

// KebabCase turns "Hello World" into "hello-world".
func KebabCase(text string) string { return joinWords(text, "-", never) }

// SnakeCase turns "Hello World" into "hello_world".
func SnakeCase(text string) string { return joinWords(text, "_", never) }

// TitleCase turns "hello-world" into "Hello World".
func TitleCase(text string) string { return joinWords(text, " ", 0) }

// letterRunEnd returns where the run of letters and marks that starts with a letter at
// start ends. An apostrophe between two letters belongs to the run.
func letterRunEnd(text string, start int) int {
	i := start
	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == '\'' || r == '’' {
			next, n := utf8.DecodeRuneInString(text[i+size:])
			if !unicode.IsLetter(next) {
				return i
			}
			size += n
		} else if !unicode.IsLetter(r) && !unicode.IsMark(r) {
			return i
		}
		i += size
	}
	return i
}

// Title capitalizes every run of letters and keeps punctuation and spacing. An apostrophe
// inside a word does not start a new one; hyphens, underscores and digits do.
func Title(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	done := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !unicode.IsLetter(r) {
			i += size
			continue
		}
		end := letterRunEnd(text, i)
		out.WriteString(text[done:i])
		writeCapitalized(&out, text[i:end])
		done, i = end, end
	}
	out.WriteString(text[done:])
	return out.String()
}

// Capitalize upper-cases the first character and leaves the rest unchanged.
func Capitalize(text string) string {
	size := uni.GraphemeLen(text)
	first := uni.ToUpper(text[:size])
	if first == text[:size] {
		return text
	}
	return first + text[size:]
}
