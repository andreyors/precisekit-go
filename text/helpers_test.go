package text

// words lists the words the case functions see, in lower case.
func words(text string) []string {
	out := []string{}
	for start, end := nextWord(text, 0); start >= 0; start, end = nextWord(text, end) {
		out = append(out, KebabCase(text[start:end]))
	}
	return out
}

// graphemes splits text into extended grapheme clusters.
func graphemes(text string) []string {
	out := []string{}
	for start := 0; start < len(text); {
		end, _ := skip(text, start, 1)
		out = append(out, text[start:end])
		start = end
	}
	return out
}
