package text

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/uni"
)

// The patterns are compiled on first use, so that importing the package costs nothing.
var (
	lowerThenUpper = pattern(`([\p{Ll}\p{N}])(\p{Lu})`)
	acronymThenCap = pattern(`(\p{Lu}+)(\p{Lu}\p{Ll})`)
	separators     = pattern(`[^\p{L}\p{M}\p{N}]+`)
	letterRuns     = pattern(`\p{L}[\p{L}\p{M}]*(?:['’]\p{L}[\p{L}\p{M}]*)*`)
)

func pattern(expr string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(expr) })
}

// words splits text on separators and camelCase or acronym boundaries and lowers each word.
func words(text string) []string {
	text = lowerThenUpper().ReplaceAllString(text, "${1} ${2}")
	text = acronymThenCap().ReplaceAllString(text, "${1} ${2}")
	out := separators().Split(text, -1)
	if out[0] == "" {
		out = out[1:]
	}
	if len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	for i, word := range out {
		out[i] = uni.ToLower(word)
	}
	return out
}

// upperFirst upper-cases the first code point of word.
func upperFirst(word string) string {
	_, size := utf8.DecodeRuneInString(word)
	return uni.ToUpper(word[:size]) + word[size:]
}

func capitalized(words []string) []string {
	for i, word := range words {
		words[i] = upperFirst(word)
	}
	return words
}

// CamelCase turns "hello world" into "helloWorld".
func CamelCase(text string) string {
	parts := words(text)
	if len(parts) > 1 {
		capitalized(parts[1:])
	}
	return strings.Join(parts, "")
}

// PascalCase turns "hello world" into "HelloWorld".
func PascalCase(text string) string { return strings.Join(capitalized(words(text)), "") }

// KebabCase turns "Hello World" into "hello-world".
func KebabCase(text string) string { return strings.Join(words(text), "-") }

// SnakeCase turns "Hello World" into "hello_world".
func SnakeCase(text string) string { return strings.Join(words(text), "_") }

// TitleCase turns "hello-world" into "Hello World".
func TitleCase(text string) string { return strings.Join(capitalized(words(text)), " ") }

// Title capitalizes every run of letters and keeps punctuation and spacing. An apostrophe
// inside a word does not start a new one; hyphens, underscores and digits do.
func Title(text string) string {
	return letterRuns().ReplaceAllStringFunc(text, func(word string) string {
		return upperFirst(uni.ToLower(word))
	})
}

// Capitalize upper-cases the first character and leaves the rest unchanged.
func Capitalize(text string) string {
	size := uni.GraphemeLen(text)
	return uni.ToUpper(text[:size]) + text[size:]
}
