package locale

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// loads counts what a Load asks of its source.
type loads struct {
	mu                       sync.Mutex
	asked                    []string
	running, most, cancelled int
}

// serve sets a source that answers a file after delay(name) with the error answer(name).
func serve(delay func(string) time.Duration, answer func(string) error) *loads {
	l := &loads{}
	store.SetSource(func(ctx context.Context, name string) ([]byte, error) {
		l.mu.Lock()
		l.asked = append(l.asked, name)
		l.running++
		l.most = max(l.most, l.running)
		l.mu.Unlock()
		defer func() {
			l.mu.Lock()
			l.running--
			l.mu.Unlock()
		}()
		select {
		case <-time.After(delay(name)):
		case <-ctx.Done():
			l.mu.Lock()
			l.cancelled++
			l.mu.Unlock()
			return nil, ctx.Err()
		}
		if err := answer(name); err != nil {
			return nil, err
		}
		return emptyData(), nil
	})
	return l
}

func second(string) time.Duration { return time.Second }
func succeed(string) error        { return nil }

// manyTags returns n locales with a data file each, none of it built in.
func manyTags(t *testing.T, n int) []string {
	t.Helper()
	files := map[string]bool{}
	store.SetSource(func(_ context.Context, name string) ([]byte, error) {
		files[name] = true
		return emptyData(), nil
	})
	var tags []string
	for _, tag := range Supported() {
		before := len(files)
		if err := Load(t.Context(), tag); err != nil {
			t.Fatal(err)
		}
		if len(files) > before {
			if tags = append(tags, tag); len(tags) == n {
				return tags
			}
		}
	}
	t.Fatalf("only %d files", len(tags))
	return nil
}

func file(tag string) string {
	var asked string
	store.SetSource(func(_ context.Context, name string) ([]byte, error) {
		asked = name
		return emptyData(), nil
	})
	_, _ = localeData(tag)
	return asked
}

func TestLoadInParallel(t *testing.T) {
	t.Cleanup(useTestData)
	tags := manyTags(t, 50)
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = file(tag)
	}

	for _, n := range []int{1, 3, 16, 20, 50} {
		t.Run(fmt.Sprintf("Given %d cold locales, When loaded, Then 16 are fetched at a time", n), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l := serve(second, succeed)
				start := time.Now()
				if err := Load(t.Context(), tags[:n]...); err != nil {
					t.Fatal(err)
				}
				rounds := time.Duration((n + 15) / 16)
				if took := time.Since(start); took != rounds*time.Second || l.most != min(n, 16) || len(l.asked) != n {
					t.Errorf("took %v, %d at once, %d asked", took, l.most, len(l.asked))
				}
			})
		})
	}
	t.Run("Given a tag named twice, When loaded, Then it is fetched once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := serve(second, succeed)
			if err := Load(t.Context(), "fr-FR", "ja-JP", "FR-fr", "en-US", "ja-JP"); err != nil {
				t.Fatal(err)
			}
			if len(l.asked) != 2 {
				t.Errorf("asked %v", l.asked)
			}
		})
	})
	t.Run("Given two failures, When a later one comes first, Then the error is that of the earlier tag", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			early, late := errors.New("early"), errors.New("late")
			l := serve(func(name string) time.Duration {
				switch name {
				case names[5]:
					return 2 * time.Second
				case names[9]:
					return time.Second / 2
				}
				return time.Second
			}, func(name string) error {
				switch name {
				case names[5]:
					return early
				case names[9]:
					return late
				}
				return nil
			})
			start := time.Now()
			err := Load(t.Context(), tags...)
			want := fmt.Sprintf("locale: data of %q: %v: early", tags[5], ErrDataUnavailable)
			if !errors.Is(err, early) || !errors.Is(err, ErrDataUnavailable) || err.Error() != want {
				t.Errorf("%v, want %s", err, want)
			}
			// Nothing starts after a failure, and what runs for later tags is cancelled.
			if took := time.Since(start); took != 2*time.Second || len(l.asked) != 16 || l.cancelled != 6 || l.running != 0 {
				t.Errorf("took %v, asked %d, cancelled %d, running %d", took, len(l.asked), l.cancelled, l.running)
			}
		})
	})
	t.Run("Given a failed load, When the tags are loaded again, Then they are fetched again", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			dropped := errors.New("connection reset")
			serve(second, func(name string) error {
				if name == names[1] {
					return dropped
				}
				return nil
			})
			wantErr(t, Load(t.Context(), tags[:20]...), dropped)
			source := serve(second, succeed)
			if err := Load(t.Context(), tags[:20]...); err != nil || len(source.asked) != 20 {
				t.Errorf("%v, asked %d", err, len(source.asked))
			}
		})
	})
	t.Run("Given a context that ends, When loading, Then the first tag not read reports it", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := serve(second, succeed)
			ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
			defer cancel()
			start := time.Now()
			err := Load(ctx, tags...)
			wantErr(t, err, context.DeadlineExceeded)
			want := fmt.Sprintf("locale: data of %q: %v: %v", tags[16], ErrDataUnavailable, context.DeadlineExceeded)
			if err.Error() != want {
				t.Errorf("%v, want %s", err, want)
			}
			if took := time.Since(start); took != 1500*time.Millisecond || len(l.asked) != 32 || l.running != 0 {
				t.Errorf("took %v, asked %d, running %d", took, len(l.asked), l.running)
			}
		})
	})
	t.Run("Given a source that ignores the context, When it has ended, Then every tag is still read", func(t *testing.T) {
		store.SetSource(func(context.Context, string) ([]byte, error) { return emptyData(), nil })
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := Load(ctx, tags[:20]...); err != nil {
			t.Error(err)
		}
	})
	t.Run("Given a source that panics, When loaded, Then the caller can recover it", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			serve(second, func(name string) error {
				if slices.Index(names, name) == 2 {
					panic("broken")
				}
				return nil
			})
			defer func() {
				if got := recover(); got != "broken" {
					t.Errorf("recovered %v", got)
				}
			}()
			_ = Load(t.Context(), tags[:3]...)
			t.Error("returned")
		})
	})
	t.Run("Given a source that ends its goroutine, When loaded, Then the caller's ends too", func(t *testing.T) {
		serve(func(string) time.Duration { return 0 }, func(string) error {
			runtime.Goexit()
			return nil
		})
		done := make(chan bool)
		go func() {
			returned := false
			defer func() { done <- returned }()
			_ = Load(context.Background(), tags[:3]...)
			returned = true
		}()
		if <-done {
			t.Error("returned")
		}
	})
}
