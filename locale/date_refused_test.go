package locale

import (
	"cmp"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

// firstRefusal is the plain rule of FormatDate: the first token that is not one, else the first
// token that was not allowed.
func firstRefusal(pattern string, options DateOptions) error {
	var refused error
	pattern = expand(pattern)
	for at := 0; at < len(pattern); {
		end := nextToken(pattern, at, false)
		piece := pattern[at:end]
		at = end
		switch {
		case !isWord(piece[0]) || piece[0] <= '9' || piece[0] == '_':
		case strings.IndexByte("GyYuRQqMLwIdDEeciabBhHKkmsSXxOztT", piece[0]) < 0:
			return badOption("format token", piece[:1])
		case !options.UseAdditionalWeekYearTokens && (piece == "YY" || piece == "YYYY"):
			refused = cmp.Or(refused, badOption("format token (use y for years, or allow week years)", piece))
		case !options.UseAdditionalDayOfYearTokens && (piece == "D" || piece == "DD"):
			refused = cmp.Or(refused, badOption("format token (use d for days, or allow days of the year)", piece))
		}
	}
	return refused
}

func TestFormatDateReportsTheFirstRefusal(t *testing.T) {
	at := time.Date(2026, 12, 28, 11, 22, 33, 0, time.UTC)
	check := func(pattern string, options DateOptions) {
		t.Helper()
		want := firstRefusal(pattern, options)
		got, err := FormatDate(at, pattern, options)
		if want == nil && err == nil {
			return
		}
		if want == nil || err == nil || err.Error() != want.Error() || got != "" {
			t.Fatalf("FormatDate(%q, %+v) = %q, %v; want error %v", pattern, options, got, err, want)
		}
	}
	pieces := []string{"D", "DD", "DDD", "Y", "YY", "YYYY", "YYYYY", "Do", "Yo", "y", "d", "P", "p", "n", "j", "'", "''", "-", " ", "é"}
	random := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		var pattern strings.Builder
		for range random.IntN(12) {
			pattern.WriteString(pieces[random.IntN(len(pieces))])
		}
		check(pattern.String(), DateOptions{
			UseAdditionalWeekYearTokens:  random.IntN(2) == 0,
			UseAdditionalDayOfYearTokens: random.IntN(2) == 0,
		})
	}
	for _, pattern := range []string{"", "D YY", "YY D", "D-YY-n", "n D", "'D' YY", strings.Repeat("D-", 1000) + "n"} {
		check(pattern, DateOptions{})
	}
}
