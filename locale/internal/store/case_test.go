package store

import (
	"context"
	"sync"
	"testing"
	"unicode"
)

// swapCase spells a tag with the case of the letters that mask selects inverted.
func swapCase(tag string, mask int) string {
	b := []rune(tag)
	for i, r := range b {
		if mask&(1<<(i%8)) == 0 {
			continue
		}
		if unicode.IsUpper(r) {
			b[i] = unicode.ToLower(r)
		} else {
			b[i] = unicode.ToUpper(r)
		}
	}
	return string(b)
}

func TestOtherSpellings(t *testing.T) {
	t.Run("Given loaded data, When asked in any spelling, Then it is the same data", func(t *testing.T) {
		fake(t, good)
		SetSource(func(context.Context, string) ([]byte, error) { return good, nil })
		for _, tag := range []string{"aa-AA", "bb-BB", "cc-CC"} {
			want, err := Get(t.Context(), tag)
			if err != nil {
				t.Fatal(err)
			}
			for mask := range 256 {
				spelled := swapCase(tag, mask)
				if got, err := Get(t.Context(), spelled); got != want || err != nil {
					t.Fatalf("Get(%q) = %p, %v, want %p", spelled, got, err, want)
				}
			}
		}
	})
	t.Run("Given loaded data and a held lock, When asked in another spelling, Then it does not wait", func(t *testing.T) {
		get(t, "en-US")
		mu.Lock()
		defer mu.Unlock()
		done := make(chan error, 1)
		go func() { _, err := Get(context.Background(), "EN-us"); done <- err }()
		if err := receive(t, done); err != nil {
			t.Error(err)
		}
	})
	t.Run("Given readers of another spelling, When the source changes, Then older data is forgotten", func(t *testing.T) {
		fake(t, good)
		source := func(context.Context, string) ([]byte, error) { return good, nil }
		SetSource(source)
		stop := make(chan struct{})
		var wg sync.WaitGroup
		defer wg.Wait()
		defer close(stop)
		for range 8 {
			wg.Go(func() {
				for {
					select {
					case <-stop:
						return
					default:
					}
					if l, err := Get(context.Background(), "AA-aa"); err != nil || l.Tag != "aa-AA" {
						t.Errorf("Get = %v, %v", l, err)
						return
					}
				}
			})
		}
		old, err := Get(t.Context(), "Aa-aA")
		for range 200 {
			SetSource(source)
			fresh, freshErr := Get(t.Context(), "Aa-aA")
			if err != nil || freshErr != nil || fresh == old {
				t.Fatalf("Get after SetSource = %p (before %p), %v, %v", fresh, old, err, freshErr)
			}
			old = fresh
		}
	})
}

func BenchmarkGet(b *testing.B) {
	for _, tag := range []string{"en-US", "en-us"} {
		b.Run(tag, func(b *testing.B) {
			if _, err := Get(b.Context(), tag); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.RunParallel(func(p *testing.PB) {
				for p.Next() {
					_, _ = Get(context.Background(), tag)
				}
			})
		})
	}
}
