package uni

import (
	"iter"
	"unicode"
	"unicode/utf8"
)

// Word_Break values, in the order the generator numbers them.
const (
	wbOther = iota
	wbCR
	wbLF
	wbNewline
	wbExtend
	wbZWJ
	wbRegional
	wbFormat
	wbKatakana
	wbHebrew
	wbALetter
	wbSingleQuote
	wbDoubleQuote
	wbMidNumLet
	wbMidLetter
	wbMidNum
	wbNumeric
	wbExtendNumLet
	wbSpace
	wbEnd    // no code point: the start or the end of the text
	wbHangul // a precomposed Hangul syllable, which ICU keeps apart from other letters
)

// WordSegments splits s at the word boundaries of UAX #29 and reports for each segment
// whether it holds a letter or a number.
func WordSegments(s string) iter.Seq2[string, bool] {
	return func(yield func(string, bool) bool) {
		start, wordLike, ideograph := 0, false, false
		// previous and last are the classes of the two code points before i, not counting
		// those WB4 attaches to them; raw is the class of the code point just before i.
		previous, last, raw := byte(wbEnd), byte(wbEnd), byte(wbEnd)
		regional := 0
		for i := 0; i < len(s); {
			r, size := utf8.DecodeRuneInString(s[i:])
			class := wordClass(r)
			attaches := (class == wbExtend || class == wbZWJ || class == wbFormat) &&
				last != wbEnd && !isBreak(last)
			if i > 0 && !attaches && wordBreak(previous, last, raw, class, r, s[i+size:], regional) {
				if !yield(s[start:i], wordLike || ideograph) {
					return
				}
				start, wordLike, ideograph = i, false, false
			}
			// ICU forgets the word status when a mark follows a joiner, a Hangul syllable or a
			// Hebrew letter with its apostrophe, and when an emoji is joined on.
			if attaches && (last == wbExtendNumLet || last == wbHangul || previous == wbHebrew && last == wbSingleQuote) {
				wordLike = false
			}
			if i > start && raw == wbZWJ && property(graphemeTable, r)&pictographic != 0 {
				wordLike, ideograph = false, false
			}
			if !attaches {
				ideograph = false // a join replaces the status of an ideographic mark before it
				// Two joiners such as "__" count as a word, a single one does not.
				wordLike = wordLike || i > start && last == wbExtendNumLet && class == wbExtendNumLet
				previous, last = last, class
				if class == wbRegional {
					regional++
				} else {
					regional = 0
				}
			}
			switch class {
			case wbALetter, wbHebrew, wbNumeric, wbKatakana, wbHangul:
				wordLike = true
			}
			// No ideograph is below U+3000.
			ideograph = ideograph || r >= 0x3000 && unicode.Is(unicode.Ideographic, r)
			raw = class
			i += size
		}
		if s != "" {
			yield(s[start:], wordLike || ideograph)
		}
	}
}

func isBreak(class byte) bool { return class == wbCR || class == wbLF || class == wbNewline }

func isLetter(class byte) bool { return class == wbALetter || class == wbHebrew }

func isMidLetter(class byte) bool {
	return class == wbMidLetter || class == wbMidNumLet || class == wbSingleQuote
}

func isMidNumber(class byte) bool {
	return class == wbMidNum || class == wbMidNumLet || class == wbSingleQuote
}

// asciiWordClass is the part of wordTable that most text needs.
var asciiWordClass = func() (classes [utf8.RuneSelf]byte) {
	for r := range classes {
		classes[r] = property(wordTable, rune(r))
	}
	return classes
}()

// wordClass is the Word_Break value of r, with the Hangul syllables apart.
func wordClass(r rune) byte {
	if uint32(r) < utf8.RuneSelf {
		return asciiWordClass[r]
	}
	if r >= sBase && r < sBase+sCount {
		return wbHangul // only joins with the syllable right before it
	}
	return property(wordTable, r)
}

// following returns the class of the first code point of s that WB4 does not skip.
func following(s string) byte {
	for _, r := range s {
		if class := wordClass(r); class != wbExtend && class != wbZWJ && class != wbFormat {
			return class
		}
	}
	return wbEnd
}

// wordBreak reports whether there is a boundary before the code point r of the given class.
// rest is the text after r, and regional the number of regional indicators that end just
// before it.
func wordBreak(previous, last, raw, class byte, r rune, rest string, regional int) bool {
	switch {
	case raw == wbCR && class == wbLF: // WB3
		return false
	case raw == wbHangul && class == wbHangul,
		raw == wbZWJ && property(graphemeTable, r)&pictographic != 0, // WB3c
		raw == wbSpace && class == wbSpace:                           // WB3d
		return false
	case isLetter(last) && (isLetter(class) || class == wbNumeric), // WB5, WB9
		isLetter(last) && isMidLetter(class) && isLetter(following(rest)),                                                // WB6
		isLetter(previous) && isMidLetter(last) && isLetter(class),                                                       // WB7
		last == wbHebrew && class == wbSingleQuote,                                                                       // WB7a
		last == wbHebrew && class == wbDoubleQuote && following(rest) == wbHebrew,                                        // WB7b
		previous == wbHebrew && last == wbDoubleQuote && class == wbHebrew,                                               // WB7c
		last == wbNumeric && (class == wbNumeric || isLetter(class)),                                                     // WB8, WB10
		previous == wbNumeric && isMidNumber(last) && class == wbNumeric,                                                 // WB11
		last == wbNumeric && isMidNumber(class) && following(rest) == wbNumeric,                                          // WB12
		last == wbKatakana && class == wbKatakana,                                                                        // WB13
		class == wbExtendNumLet && (isLetter(last) || last == wbNumeric || last == wbKatakana || last == wbExtendNumLet), // WB13a
		last == wbExtendNumLet && (isLetter(class) || class == wbNumeric || class == wbKatakana),                         // WB13b
		class == wbRegional && regional%2 == 1:                                                                           // WB15, WB16
		return false
	}
	return true // WB999
}
