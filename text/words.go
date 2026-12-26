package text

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// needsDictionary reports whether the words of r's script can only be found with a
// dictionary, which this module does not have.
func needsDictionary(r rune) bool {
	if r < 0x0e00 {
		return false // the first of these scripts is Thai
	}
	switch r {
	case 'ー', 0xff70, 0xff9e, 0xff9f: // Japanese marks of the common script
		return true
	}
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		unicode.In(r, unicode.L, unicode.M) && unicode.In(r, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
}

// CountWords counts the words of text by Unicode word boundaries, so punctuation and
// emoji are not counted. It refuses Thai, Lao, Khmer, Burmese, Chinese and Japanese text,
// whose words cannot be found without a dictionary.
func CountWords(text string) (int, error) {
	if i := strings.IndexFunc(text, needsDictionary); i >= 0 {
		return 0, fmt.Errorf("%w: cannot count words of this script: %.20q", errs.ErrInvalidArgValue, text[i:])
	}
	count := 0
	for _, wordLike := range uni.WordSegments(text) {
		if wordLike {
			count++
		}
	}
	return count, nil
}
