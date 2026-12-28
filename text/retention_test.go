package text_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/heaptest"
	"github.com/andreyors/precisekit-go/text"
)

// short checks that transform gives want, and that the result does not keep its half
// megabyte of input.
func short(t *testing.T, name, want string, input func() string, transform func(string) string) {
	t.Helper()
	held := heaptest.Held(func() any {
		got := transform(input())
		if got != want {
			t.Fatalf("%s = %.40q, want %q", name, got, want)
		}
		return got
	})
	if held > 64<<10 {
		t.Errorf("%s: the result keeps %d bytes", name, held)
	}
}

func TestShortResults(t *testing.T) {
	const size = 1 << 19
	long := func(head, fill, tail string) func() string {
		return func() string { return head + strings.Repeat(fill, size) + tail }
	}
	t.Run("given long text, when truncated or shortened to one of its parts, then only that part is kept", func(t *testing.T) {
		truncate := func(ellipsis string, words bool) func(string) string {
			return func(s string) string {
				got, _ := text.Truncate(s, 5, ellipsis, words)
				return got
			}
		}
		shorten := func(start, end int) func(string) string {
			return func(s string) string {
				got, _ := text.Shorten(s, start, end, "")
				return got
			}
		}
		short(t, "Truncate", "abcde", long("abcde", "x", ""), truncate("", false))
		short(t, "Truncate at a word", "ab", long("ab cd", "x", ""), truncate("", true))
		short(t, "Truncate to the ellipsis", "12345", long("12345", ".", ""), func(s string) string {
			got, _ := text.Truncate("abcdefgh", 5, s, false)
			return got
		})
		short(t, "Shorten to the beginning", "abcde", long("abcde", "x", ""), shorten(5, 0))
		short(t, "Shorten to the end", "vwxyz", long("", "x", "vwxyz"), shorten(0, 5))
	})
	t.Run("given text of mostly separators, when rewritten, then no spare storage is kept", func(t *testing.T) {
		short(t, "CamelCase", "abCd", long("ab cd", " ", ""), text.CamelCase)
		short(t, "PascalCase", "AbCd", long("ab cd", ".", ""), text.PascalCase)
		short(t, "KebabCase", "ab-cd", long("ab cd", "-", ""), text.KebabCase)
		short(t, "SnakeCase", "ab_cd", long("ab cd", "-", ""), text.SnakeCase)
		short(t, "TitleCase", "Ab Cd", long("ab cd", "_", ""), text.TitleCase)
		short(t, "Slugify", "ab-cd", long("ab cd", "&", ""), text.Slugify)
		short(t, "NormalizeWhitespace", "ab cd", long("ab cd", " ", ""), text.NormalizeWhitespace)
	})
	t.Run("given text of mostly entities, when unescaped, then no spare storage is kept", func(t *testing.T) {
		long := func() string { return strings.Repeat("&quot;", size/6) }
		short(t, "UnescapeHTML", strings.Repeat(`"`, size/6), long, text.UnescapeHTML)
	})
}
