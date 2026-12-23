package text

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

// dictionaryScript reports text whose words Node finds with a dictionary.
func dictionaryScript(text string) bool {
	return strings.IndexFunc(text, func(r rune) bool {
		return r == 'ー' || r == 0xff70 || r == 0xff9e || r == 0xff9f ||
			unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
			unicode.In(r, unicode.L, unicode.M) && unicode.In(r, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
	}) >= 0
}

func TestCountWords(t *testing.T) {
	t.Run("given the recorded strings without dictionary scripts, when counted, then the results agree", func(t *testing.T) {
		paritytest.Run(t, recording, "countWords", 419, func(args []json.RawMessage) (any, error, bool) {
			var text string
			decode(t, args, &text)
			if dictionaryScript(text) {
				return nil, nil, false
			}
			got, err := CountWords(text)
			return got, err, true
		})
	})
	t.Run("given a script that needs a dictionary, when counted, then an error is returned", func(t *testing.T) {
		for _, text := range []string{"ภาษาไทย", "ລາວ", "ខ្មែរ", "မြန်မာ", "中文", "かな", "カタカナ", "a ー", "ｱｲｳ", "\uff70", "\uff9e", "\uff9f"} {
			if n, err := CountWords(text); n != 0 || !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("CountWords(%q) = %d, %v", text, n, err)
			}
		}
	})
}
