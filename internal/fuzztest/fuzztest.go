// Package fuzztest holds helpers for fuzz targets.
package fuzztest

import (
	"flag"
	"testing"
)

// RequireKinds returns a function that records a kind of input. A plain test run, which
// replays the seed corpus, fails when one of the kinds never occurred.
func RequireKinds(f *testing.F, kinds ...string) (reached func(kind string)) {
	seen := map[string]bool{}
	f.Cleanup(func() {
		if flag.Lookup("test.fuzz").Value.String() != "" {
			return
		}
		for _, kind := range kinds {
			if !seen[kind] {
				f.Errorf("the seed corpus never reached %q", kind)
			}
		}
	})
	return func(kind string) { seen[kind] = true }
}
