package security_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/heaptest"
	"github.com/andreyors/precisekit-go/security"
)

func TestShortFilenames(t *testing.T) {
	const size = 1 << 19
	empty := ""
	for _, c := range []struct {
		name, fill, want string
		options          security.FilenameOptions
	}{
		{"given a long run of white space, when sanitized, then no spare storage is kept",
			" ", "ab cd", security.FilenameOptions{}},
		{"given many forbidden characters and an empty replacement, when sanitized, then no spare storage is kept",
			"/", "abcd", security.FilenameOptions{Replacement: &empty}},
	} {
		t.Run(c.name, func(t *testing.T) {
			held := heaptest.Held(func() any {
				got, err := security.SanitizeFilename("ab"+strings.Repeat(c.fill, size)+"cd", c.options)
				if err != nil || got != c.want {
					t.Fatalf("%.40q, %v, want %q", got, err, c.want)
				}
				return got
			})
			if held > 64<<10 {
				t.Errorf("the result keeps %d bytes", held)
			}
		})
	}
}

func TestCleanFilenameStorage(t *testing.T) {
	const size = 1 << 19
	t.Run("given a clean name cut from a large string, when sanitized, then the string is not kept", func(t *testing.T) {
		held := heaptest.Held(func() any {
			name, _, _ := strings.Cut("report.pdf/"+strings.Repeat("x", size), "/")
			got, err := security.SanitizeFilename(name, security.FilenameOptions{})
			if err != nil || got != "report.pdf" {
				t.Fatalf("%.40q, %v", got, err)
			}
			return got
		})
		if held > 64<<10 {
			t.Errorf("the result keeps %d bytes", held)
		}
	})
}

func TestIllFormedReplacement(t *testing.T) {
	t.Run("given a replacement that is not UTF-8, when two follow each other, then their bytes are read together", func(t *testing.T) {
		replacement := "\x80\xda"
		got, err := security.SanitizeFilename("a//b", security.FilenameOptions{Replacement: &replacement})
		if want := "a\ufffd\u0680\ufffdb"; err != nil || got != want {
			t.Fatalf("%+q, %v, want %+q", got, err, want)
		}
	})
}
