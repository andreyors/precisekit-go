package uni

import (
	"slices"
	"strings"
	"testing"
)

func words(s string) (got []string, like []bool) {
	for segment, wordLike := range WordSegments(s) {
		got, like = append(got, segment), append(like, wordLike)
	}
	return got, like
}

func TestWordConformance(t *testing.T) {
	t.Run("given the official test file, when split, then every segment agrees", func(t *testing.T) {
		rows, failed := 0, 0
		lines(t, "WordBreakTest.txt.gz", func(line string) {
			want := clusters(t, line)
			rows++
			if got, _ := words(strings.Join(want, "")); !slices.Equal(got, want) {
				if failed++; failed < 10 {
					t.Errorf("%s: got %+q, want %+q", line, got, want)
				}
			}
		})
		if rows < 1800 || failed > 0 {
			t.Errorf("%d rows, %d failures", rows, failed)
		}
	})
	t.Run("given words, spaces, marks and stray bytes, when split, then only letters and numbers make words", func(t *testing.T) {
		got, like := words("\u0301can't 3.14 __ a_1 \xff!")
		wantText := []string{"\u0301", "can't", " ", "3.14", " ", "__", " ", "a_1", " ", "\xff", "!"}
		wantLike := []bool{false, true, false, true, false, true, false, true, false, false, false}
		if !slices.Equal(got, wantText) || !slices.Equal(like, wantLike) {
			t.Errorf("got %+q %v", got, like)
		}
	})
	t.Run("given a lone joiner or letters that only a dictionary could split, when split, then words are as in Node", func(t *testing.T) {
		got, like := words("_ \u1950.\u1951\u1980 \u19da")
		wantText := []string{"_", " ", "\u1950.\u1951\u1980", " ", "\u19da"}
		wantLike := []bool{false, false, true, false, true}
		if !slices.Equal(got, wantText) || !slices.Equal(like, wantLike) {
			t.Errorf("got %+q %v", got, like)
		}
	})
	t.Run("given Hangul syllables and ideographs, when split, then they join as in Node", func(t *testing.T) {
		got, like := words("\uac00\uac01a_\uac00\u0301\uac00\u3006\u3006")
		wantText := []string{"\uac00\uac01", "a_", "\uac00\u0301", "\uac00", "\u3006", "\u3006"}
		wantLike := []bool{true, true, false, true, true, true}
		if !slices.Equal(got, wantText) || !slices.Equal(like, wantLike) {
			t.Errorf("got %+q %v", got, like)
		}
	})
	t.Run("given a reader that stops early, when split, then nothing more is produced", func(t *testing.T) {
		seen := 0
		for range WordSegments("a b c") {
			seen++
			break
		}
		if seen != 1 {
			t.Errorf("%d segments", seen)
		}
	})
}

func TestMarkAfterTwoHebrewLetters(t *testing.T) {
	t.Run("given two Hebrew letters and a point, when split, then they are one word", func(t *testing.T) {
		got, like := words("\u05d0\u05d1\u05b0")
		if !slices.Equal(got, []string{"\u05d0\u05d1\u05b0"}) || !slices.Equal(like, []bool{true}) {
			t.Errorf("got %+q %v", got, like)
		}
	})
}
