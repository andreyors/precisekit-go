package locale

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf16"
)

// checkLength compares checkText with the definition: the UTF-16 length of the whole text.
func checkLength(t *testing.T, name, text string) {
	t.Helper()
	got := ""
	if err := checkText(text, "en-US"); err != nil {
		got = err.Error()
	}
	want := ""
	if len(utf16.Encode([]rune(text))) > maxInput {
		want = outOfRange("localized input is too long").Error()
	}
	if got != want {
		t.Errorf("%s (%d bytes): got %q, want %q", name, len(text), got, want)
	}
}

func TestCheckTextLengthBoundary(t *testing.T) {
	for _, c := range []struct {
		name, unit string
		units      int // UTF-16 units of unit
	}{
		{"ASCII", "1", 1},
		{"two-byte", "é", 1},
		{"three-byte", "๑", 1},
		{"astral", "𝟙", 2},
		{"invalid byte", "\xff", 1},
		{"truncated rune", "\xe0\xb9", 2},
		{"encoded surrogate", "\xed\xa0\x80", 3},
	} {
		full := strings.Repeat(c.unit, maxInput/c.units)
		full += strings.Repeat("1", maxInput%c.units) // exactly maxInput units
		checkLength(t, c.name+" one below", full[:len(full)-1])
		checkLength(t, c.name+" at", full)
		checkLength(t, c.name+" one above", full+"1")
		checkLength(t, c.name+" one above, first", "1"+full)
	}
	for _, n := range []int{3*maxInput - 1, 3 * maxInput, 3*maxInput + 1} {
		checkLength(t, "bytes around three per unit", strings.Repeat("1", n))
		checkLength(t, "three-byte runes around three bytes per unit", strings.Repeat("๑", n/3)+strings.Repeat("1", n%3))
	}
}

func TestCheckTextLengthRandom(t *testing.T) {
	pieces := []string{"1", ",", "é", "๑", "\ufffd", "𝟙", "\x80", "\xc0", "\xe0\xb9", "\xf0\x9d\x9f", "\xed\xa0\x80"}
	r := rand.New(rand.NewPCG(1, 2))
	for range 30 {
		// A few pieces per text, so that the byte length per unit varies between texts.
		mix := []string{pieces[r.IntN(len(pieces))], pieces[r.IntN(len(pieces))]}
		target := maxInput - 8 + r.IntN(17)
		var b strings.Builder
		for units := 0; units < target; {
			piece := mix[r.IntN(len(mix))]
			b.WriteString(piece)
			units += len(utf16.Encode([]rune(piece)))
		}
		checkLength(t, strings.Join(mix, "+"), b.String())
	}
}
