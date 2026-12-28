package locale

import (
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

// wholeNumber must read what SetString reads, up to the longest digits newScaled accepts.
func TestWholeNumberReadsAsSetString(t *testing.T) {
	const longest = decimal.MaxExponent + 1
	texts := []string{
		"0",
		strings.Repeat("9", 1000),
		strings.Repeat("9", 1001),
		"1" + strings.Repeat("0", 1000),
		strings.Repeat("9", longest),
		"1" + strings.Repeat("0", longest-1),
		strings.Repeat("7", longest/2) + strings.Repeat("0", longest-longest/2),
	}
	random := rand.New(rand.NewPCG(1, 2))
	for range 50 {
		digits := make([]byte, 1001+random.IntN(3000))
		for i := range digits {
			digits[i] = byte('0' + random.IntN(10))
		}
		digits[0] = byte('1' + random.IntN(9))
		for i := len(digits) - random.IntN(len(digits)); i < len(digits); i += 1 + random.IntN(2) {
			digits[i] = '0'
		}
		texts = append(texts, string(digits))
	}
	for _, text := range texts {
		expected, ok := new(big.Int).SetString(text, 10)
		if !ok {
			t.Fatalf("SetString refused %.40q", text)
		}
		if got := wholeNumber(new(big.Int), text); got.Cmp(expected) != 0 {
			t.Errorf("wholeNumber(%.40q), %d digits: differs from SetString", text, len(text))
		}
	}
}
