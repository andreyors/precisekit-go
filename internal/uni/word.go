package uni

import "iter"

// WordSegments splits s at the word boundaries of UAX #29 and reports for each segment
// whether it holds a letter or a number.
func WordSegments(s string) iter.Seq2[string, bool] {
	return func(func(string, bool) bool) {}
}
