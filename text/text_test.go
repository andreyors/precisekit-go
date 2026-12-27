package text

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/text.jsonl"

func decode(t *testing.T, args []json.RawMessage, into ...any) {
	t.Helper()
	for i, v := range into {
		if err := json.Unmarshal(args[i], v); err != nil {
			t.Fatal(err)
		}
	}
}

// clampInt turns a recorded length that no 32-bit int holds into the largest int, which is as
// much longer than any string.
func clampInt(n int64) int { return int(min(max(n, math.MinInt), math.MaxInt)) }

// inputs is how many strings the recorder passes to each function.
const inputs = 565

func TestStringFunctionParity(t *testing.T) {
	functions := map[string]func(string) string{
		"camelCase": CamelCase, "pascalCase": PascalCase, "kebabCase": KebabCase, "snakeCase": SnakeCase,
		"titleCase": TitleCase, "title": Title, "capitalize": Capitalize,
		"strip": Strip, "lstrip": LStrip, "rstrip": RStrip, "normalizeWhitespace": NormalizeWhitespace,
		"removeDiacritics": RemoveDiacritics, "slugify": Slugify,
		"escapeHtml": EscapeHTML, "unescapeHtml": UnescapeHTML,
		"reverseText": Reverse, "firstChar": FirstChar, "lastChar": LastChar,
	}
	for name, fn := range functions {
		t.Run("given the recorded strings, when passed to "+name+", then the results agree", func(t *testing.T) {
			paritytest.Run(t, recording, name, inputs, func(args []json.RawMessage) (any, error, bool) {
				var text string
				decode(t, args, &text)
				return fn(text), nil, true
			})
		})
	}
}

func TestLengthLimitedParity(t *testing.T) {
	t.Run("given the recorded strings, when truncated, then the results agree", func(t *testing.T) {
		paritytest.Run(t, recording, "truncateText", inputs+2, func(args []json.RawMessage) (any, error, bool) {
			var text, ellipsis string
			var maxLength int
			var preserveWords bool
			decode(t, args, &text, &maxLength, &ellipsis, &preserveWords)
			got, err := Truncate(text, maxLength, ellipsis, preserveWords)
			return got, err, true
		})
	})
	t.Run("given the recorded strings, when shortened, then the results agree", func(t *testing.T) {
		paritytest.Run(t, recording, "shortenString", inputs+5, func(args []json.RawMessage) (any, error, bool) {
			var text, separator string
			var start, end int64
			decode(t, args, &text, &start, &end, &separator)
			got, err := Shorten(text, clampInt(start), clampInt(end), separator)
			return got, err, true
		})
	})
	t.Run("given the recorded strings, when masked, then the results agree", func(t *testing.T) {
		paritytest.Run(t, recording, "maskString", inputs+5, func(args []json.RawMessage) (any, error, bool) {
			var text, mask string
			var start, end int64
			decode(t, args, &text, &start, &end, &mask)
			got, err := Mask(text, clampInt(start), clampInt(end), mask)
			return got, err, true
		})
	})
}

func TestLimits(t *testing.T) {
	t.Run("given a negative length, when truncating, shortening or masking, then it is out of range", func(t *testing.T) {
		_, truncated := Truncate("abc", -1, "...", false)
		_, start := Shorten("abc", -1, 0, "")
		_, end := Shorten("abc", 0, -1, "")
		_, visibleStart := Mask("abc", -1, 0, "*")
		_, visibleEnd := Mask("abc", 0, -1, "*")
		for _, err := range []error{truncated, start, end, visibleStart, visibleEnd} {
			if !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("error = %v", err)
			}
		}
	})
	t.Run("given a mask that is not one character, when masking, then it is refused", func(t *testing.T) {
		for _, mask := range []string{"", "**"} {
			if _, err := Mask("abc", 0, 0, mask); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("Mask(%q) error = %v", mask, err)
			}
		}
	})
	t.Run("given the largest lengths, when shortening or masking, then nothing overflows", func(t *testing.T) {
		const huge = int(^uint(0) >> 1)
		if got, err := Shorten("abc", huge, huge, "..."); got != "abc" || err != nil {
			t.Errorf("Shorten = %q, %v", got, err)
		}
		if got, err := Mask("abc", 0, huge, "*"); got != "abc" || err != nil {
			t.Errorf("Mask = %q, %v", got, err)
		}
		if got, err := Truncate("abc", huge, "...", true); got != "abc" || err != nil {
			t.Errorf("Truncate = %q, %v", got, err)
		}
	})
}

func TestDiacriticRanges(t *testing.T) {
	t.Run("given the ends of each block of accents, when removed, then only its marks go", func(t *testing.T) {
		for _, mark := range []rune{
			0x0300, 0x0301, 0x036f, 0x1ab0, 0x1ab1, 0x1aff, 0x1dc0, 0x1dc1, 0x1dff,
			0x20d0, 0x20d1, 0x20ff, 0xfe20, 0xfe21, 0xfe2f,
		} {
			if got := RemoveDiacritics("x" + string(mark)); got != "x" {
				t.Errorf("mark %U is kept: %+q", mark, got)
			}
		}
		for _, next := range []rune{0x0370, 0x1b00, 0x2100, 0xfe30} {
			if got := RemoveDiacritics("x" + string(next)); got != "x"+string(next) {
				t.Errorf("%U is not kept: %+q", next, got)
			}
		}
	})
}

func TestTransliteratedLetters(t *testing.T) {
	t.Run("given letters that do not decompose, then each is spelled in ASCII", func(t *testing.T) {
		const letters = "đ ð Đ Ð ø Ø ł Ł ħ Ħ ı ß ẞ æ Æ œ Œ þ Þ"
		const want = "d d D D o O l L h H i ss SS ae AE oe OE th Th"
		if got := RemoveDiacritics(letters); got != want {
			t.Errorf("RemoveDiacritics = %q, want %q", got, want)
		}
	})
}

func TestClustersAroundASCII(t *testing.T) {
	t.Run("given ASCII next to characters that join it, when masked and truncated, then clusters stay whole", func(t *testing.T) {
		// CR LF, a combining mark, ZWJ, a variation selector, Prepend and a spacing mark.
		for _, cluster := range []string{"\r\n", "e\u0301", "a\u200d", "1\ufe0f", "\u0600a", "a\u0903", "é\u0308", "©\u200d😀", "\u00ad"} {
			s := "xé" + cluster + "ü y"
			if got, err := Mask(s, 2, 3, "*"); err != nil || got != "xé*ü y" {
				t.Errorf("Mask(%+q) = %+q, %v", s, got, err)
			}
			if got, err := Truncate(s, 3, "", false); err != nil || got != "xé"+cluster {
				t.Errorf("Truncate(%+q) = %+q, %v", s, got, err)
			}
		}
	})
}
