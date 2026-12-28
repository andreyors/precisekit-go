package store

import "testing"

// The first read of a built-in locale: SetSource forgets what was read.
func BenchmarkFirstUse(b *testing.B) {
	for _, tag := range []string{"en-US", "de-DE", "th-TH"} {
		b.Run(tag, func(b *testing.B) {
			b.ReportAllocs()
			b.Cleanup(func() { SetSource(nil) })
			for b.Loop() {
				SetSource(nil)
				if _, err := Get(b.Context(), tag); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
