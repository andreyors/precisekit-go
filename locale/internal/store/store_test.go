package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

func pack(body string) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Write([]byte(body))
	w.Close()
	return b.Bytes()
}

var good = pack("{}")

// fake replaces the index: aa-AA and bb-BB share a file, cc-CC has its own holding file.
func fake(t *testing.T, file []byte) {
	t.Helper()
	oldIndex, oldSums := index, sums
	index = []entry{{"aa-AA", "aa-AA.json.gz"}, {"bb-BB", "aa-AA.json.gz"}, {"cc-CC", "cc-CC.json.gz"}}
	sum := func(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
	sums = map[string]string{"aa-AA.json.gz": sum(good), "cc-CC.json.gz": sum(file)}
	SetSource(nil)
	t.Cleanup(func() { index, sums = oldIndex, oldSums; SetSource(nil) })
}

// server answers downloads and counts them; the cache is a fresh directory, returned.
func server(t *testing.T, handler http.HandlerFunc) (requests *atomic.Int32, cache string) {
	t.Helper()
	requests = new(atomic.Int32)
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		handler(w, r)
	}))
	cache = t.TempDir()
	oldURL, oldClient, oldDir := baseURL, client, userCacheDir
	baseURL, client = s.URL+"/data/", s.Client()
	client.Timeout = 5 * time.Second
	userCacheDir = func() (string, error) { return cache, nil }
	t.Cleanup(func() {
		s.Close()
		baseURL, client, userCacheDir = oldURL, oldClient, oldDir
	})
	return requests, cache
}

func serve(body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write(body) }
}

func cached(cache, name string) string { return filepath.Join(cache, "precisekit-go", dataTag, name) }

func get(t *testing.T, tag string) {
	t.Helper()
	l, err := Get(t.Context(), tag)
	if err != nil {
		t.Fatalf("Get(%q): %v", tag, err)
	}
	if l.Tag != tag {
		t.Errorf("Get(%q) has tag %q", tag, l.Tag)
	}
}

func unavailable(t *testing.T, tag string) error {
	t.Helper()
	_, err := Get(t.Context(), tag)
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("Get(%q) = %v, want ErrUnavailable", tag, err)
	}
	return err
}

func count(t *testing.T, requests *atomic.Int32, expected int32) {
	t.Helper()
	if got := requests.Load(); got != expected {
		t.Errorf("%d requests, want %d", got, expected)
	}
}

func receive[T any](t *testing.T, c <-chan T) T {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("nothing happened")
		panic("unreachable")
	}
}

func TestTags(t *testing.T) {
	t.Run("Given a tag in any ASCII case, When resolved, Then the canonical spelling comes back", func(t *testing.T) {
		for in, out := range map[string]string{"en-us": "en-US", "DE-DE": "de-DE", "ZH-hant-tw": "zh-Hant-TW", "vi": "vi", "es-419": "es-419"} {
			if got, ok := Resolve(in); !ok || got != out {
				t.Errorf("Resolve(%q) = %q, %v; want %q", in, got, ok, out)
			}
		}
	})
	t.Run("Given a tag that is not in the index, When resolved, Then it is refused", func(t *testing.T) {
		for _, tag := range []string{"", "xx", "en_US", "en-US ", "en-ZZ", "en-u-nu-arab", "e\u017f-ES", "../en-US", strings.Repeat("a", 1<<16)} {
			if got, ok := Resolve(tag); ok {
				t.Errorf("Resolve(%.20q) = %q", tag, got)
			}
		}
	})
	t.Run("Given the index, When listed, Then every locale appears once in a fresh list", func(t *testing.T) {
		tags := Tags()
		if len(tags) < 900 || !slices.Contains(tags, "vi-VN") {
			t.Fatalf("%d tags", len(tags))
		}
		sorted := slices.IsSortedFunc(tags, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
		if !sorted || len(slices.Compact(slices.Clone(tags))) != len(tags) {
			t.Error("tags are not sorted and distinct")
		}
		tags[0] = "changed"
		if Tags()[0] == "changed" {
			t.Error("the index can be changed through Tags")
		}
		for _, e := range index {
			if len(sums[e.file]) != 64 {
				t.Errorf("no sum for %s", e.file)
			}
		}
	})
	t.Run("Given a tag that is not in the index, When read, Then no source is asked", func(t *testing.T) {
		SetSource(func(context.Context, string) ([]byte, error) { t.Error("source asked"); return nil, nil })
		t.Cleanup(func() { SetSource(nil) })
		for _, tag := range []string{"", "xx-XX", "../../etc/passwd"} {
			if _, err := Get(t.Context(), tag); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("Get(%q) = %v", tag, err)
			}
		}
	})
}

func TestBuiltIn(t *testing.T) {
	t.Run("Given a built-in locale, When read, Then neither disk nor network is touched", func(t *testing.T) {
		requests, _ := server(t, serve(nil))
		userCacheDir = func() (string, error) { t.Error("cache used"); return "", fs.ErrNotExist }
		for _, source := range []Source{nil, func(context.Context, string) ([]byte, error) { t.Error("source asked"); return nil, fs.ErrNotExist }} {
			SetSource(source)
			for _, tag := range []string{"en-US", "de-DE", "th-TH"} {
				get(t, tag)
			}
		}
		SetSource(nil)
		count(t, requests, 0)
	})
	t.Run("Given the files the values were made from, When hashed and decoded, Then they are what the index names and the values hold", func(t *testing.T) {
		source := Verified(func(_ context.Context, name string) ([]byte, error) { return os.ReadFile("builtin/" + name) })
		files, err := filepath.Glob("builtin/*.json.gz")
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(files))
		for i, file := range files {
			names[i] = filepath.Base(file)
			raw, err := source(t.Context(), names[i])
			if err != nil {
				t.Fatal(err)
			}
			r, err := gzip.NewReader(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			text, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			want, err := data.Decode(text)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(builtin(names[i]), want) {
				t.Errorf("builtin.go differs from %s: run node pack.mjs in locale/gen", file)
			}
		}
		if want := []string{"de-DE.json.gz", "en-US.json.gz", "th-TH.json.gz"}; !slices.Equal(names, want) {
			t.Errorf("built-in files %v, want %v", names, want)
		}
	})
}

func TestDownload(t *testing.T) {
	t.Run("Given an empty cache, When read twice and again after a restart, Then one download serves all", func(t *testing.T) {
		fake(t, good)
		var path atomic.Value
		requests, cache := server(t, func(w http.ResponseWriter, r *http.Request) { path.Store(r.URL.Path); w.Write(good) })
		get(t, "aa-AA")
		get(t, "aa-AA")
		SetSource(nil) // forget what was decoded, as a new process would
		get(t, "aa-AA")
		count(t, requests, 1)
		if path.Load() != "/data/aa-AA.json.gz" {
			t.Errorf("path %v", path.Load())
		}
		if got, err := os.ReadFile(cached(cache, "aa-AA.json.gz")); !bytes.Equal(got, good) {
			t.Errorf("cache holds %d bytes, %v", len(got), err)
		}
		if names, _ := os.ReadDir(filepath.Dir(cached(cache, "x"))); len(names) != 1 {
			t.Errorf("%d files in the cache", len(names))
		}
	})
	t.Run("Given locales that share a file, When read, Then it is downloaded once and each keeps its tag", func(t *testing.T) {
		fake(t, good)
		requests, _ := server(t, serve(good))
		get(t, "aa-AA")
		get(t, "bb-BB")
		get(t, "aa-AA")
		count(t, requests, 1)
	})
	t.Run("Given a corrupt cache entry, When read, Then it is downloaded again and repaired", func(t *testing.T) {
		fake(t, good)
		requests, cache := server(t, serve(good))
		path := cached(cache, "aa-AA.json.gz")
		for i, corrupt := range [][]byte{nil, []byte("junk"), pack(`{"Tag":"evil"}`), make([]byte, maxFile+1)} {
			os.MkdirAll(filepath.Dir(path), 0o700)
			os.WriteFile(path, corrupt, 0o600)
			SetSource(nil)
			get(t, "aa-AA")
			count(t, requests, int32(i+1))
			if got, _ := os.ReadFile(path); !bytes.Equal(got, good) {
				t.Errorf("case %d: the cache was not repaired", i)
			}
		}
	})
	t.Run("Given a server that fails, When it recovers, Then the failure was not remembered", func(t *testing.T) {
		for name, bad := range map[string]http.HandlerFunc{
			"other bytes": serve(pack(`{"Tag":"evil"}`)),
			"not found":   func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound); w.Write(good) },
			"too large":   serve(make([]byte, maxFile+1)),
			"cut short": func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "1000")
				w.Write(good)
			},
		} {
			t.Run(name, func(t *testing.T) {
				fake(t, good)
				var healthy atomic.Bool
				requests, cache := server(t, func(w http.ResponseWriter, r *http.Request) {
					if healthy.Load() {
						w.Write(good)
						return
					}
					bad(w, r)
				})
				unavailable(t, "aa-AA")
				if _, err := os.Stat(cached(cache, "aa-AA.json.gz")); err == nil {
					t.Error("bad bytes were cached")
				}
				healthy.Store(true)
				get(t, "aa-AA")
				count(t, requests, 2)
			})
		}
	})
	t.Run("Given a server that never answers, When read, Then the client gives up", func(t *testing.T) {
		fake(t, good)
		release := make(chan struct{})
		server(t, func(http.ResponseWriter, *http.Request) { <-release })
		t.Cleanup(func() { close(release) })
		client.Timeout = 50 * time.Millisecond
		start := time.Now()
		unavailable(t, "aa-AA")
		if time.Since(start) > 2*time.Second {
			t.Error("no timeout")
		}
	})
	t.Run("Given a cache that cannot be used, When read, Then the data is still served", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file")
		os.WriteFile(file, nil, 0o600)
		for name, dir := range map[string]func() (string, error){
			"no directory": func() (string, error) { return "", fs.ErrNotExist },
			"not writable": func() (string, error) { return file, nil },
		} {
			t.Run(name, func(t *testing.T) {
				fake(t, good)
				requests, _ := server(t, serve(good))
				userCacheDir = dir
				get(t, "aa-AA")
				count(t, requests, 1)
			})
		}
	})
}

func TestDecoding(t *testing.T) {
	for name, file := range map[string][]byte{
		"empty":       {},
		"not gzip":    []byte("{}"),
		"cut short":   good[:len(good)-4],
		"not JSON":    pack("{"),
		"wrong JSON":  pack(`[1]`),
		"trailing":    pack("{}{"),
		"too large":   make([]byte, maxFile+1),
		"a gzip bomb": pack("{}" + strings.Repeat(" ", maxData)),
	} {
		t.Run("Given a file that is "+name+", When read, Then the data is unavailable", func(t *testing.T) {
			fake(t, good)
			SetSource(func(context.Context, string) ([]byte, error) { return file, nil })
			unavailable(t, "aa-AA")
		})
	}
}

func TestSource(t *testing.T) {
	t.Run("Given a source that fails, When it recovers, Then the cause is wrapped and not remembered", func(t *testing.T) {
		fake(t, good)
		cause := errors.New("mirror down")
		SetSource(func(context.Context, string) ([]byte, error) { return nil, cause })
		if _, err := Get(t.Context(), "aa-AA"); !errors.Is(err, cause) || !errors.Is(err, ErrUnavailable) {
			t.Errorf("got %v", err)
		}
		fail := true
		SetSource(func(context.Context, string) ([]byte, error) {
			if fail {
				fail = false
				panic("broken source")
			}
			return good, nil
		})
		func() {
			defer func() { recover() }()
			Get(t.Context(), "aa-AA")
		}()
		get(t, "aa-AA")
	})
	t.Run("Given a verified source, When it returns other bytes or an unknown file, Then they are refused", func(t *testing.T) {
		fake(t, good)
		file := good
		source := Verified(func(context.Context, string) ([]byte, error) { return file, nil })
		if got, err := source(t.Context(), "aa-AA.json.gz"); err != nil || !bytes.Equal(got, good) {
			t.Errorf("got %d bytes, %v", len(got), err)
		}
		if _, err := source(t.Context(), "zz.json.gz"); err == nil {
			t.Error("unknown file accepted")
		}
		file = pack(`{"Tag":"evil"}`)
		if _, err := source(t.Context(), "aa-AA.json.gz"); err == nil {
			t.Error("other bytes accepted")
		}
	})
}

func TestConcurrentUse(t *testing.T) {
	t.Run("Given many first uses at once, When the data arrives, Then it was downloaded once", func(t *testing.T) {
		fake(t, good)
		entered, release := make(chan struct{}, 100), make(chan struct{})
		requests, _ := server(t, func(w http.ResponseWriter, _ *http.Request) {
			entered <- struct{}{}
			<-release
			w.Write(good)
		})
		var wg sync.WaitGroup
		results := make(chan error, 40)
		for i := range 40 {
			wg.Go(func() {
				_, err := Get(context.Background(), []string{"aa-AA", "bb-BB"}[i%2])
				results <- err
			})
		}
		defer wg.Wait()
		defer close(release)
		receive(t, entered)
		time.Sleep(20 * time.Millisecond)
		release <- struct{}{}
		for range 40 {
			if err := receive(t, results); err != nil {
				t.Fatal(err)
			}
		}
		count(t, requests, 1)
	})
	t.Run("Given a slow load, When a waiter gives up, Then it returns at once", func(t *testing.T) {
		fake(t, good)
		entered, release := make(chan struct{}, 1), make(chan struct{})
		SetSource(func(context.Context, string) ([]byte, error) {
			entered <- struct{}{}
			<-release
			return good, nil
		})
		first := make(chan error, 1)
		go func() { _, err := Get(context.Background(), "aa-AA"); first <- err }()
		receive(t, entered)
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer cancel()
		second := make(chan error, 1)
		go func() { _, err := Get(ctx, "aa-AA"); second <- err }()
		err := receive(t, second)
		close(release)
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrUnavailable) {
			t.Errorf("got %v", err)
		}
		if err := receive(t, first); err != nil {
			t.Error(err)
		}
	})
	t.Run("Given the first caller gives up, When another still waits, Then it loads the data itself", func(t *testing.T) {
		fake(t, good)
		entered := make(chan struct{}, 2)
		var calls atomic.Int32
		SetSource(func(ctx context.Context, _ string) ([]byte, error) {
			entered <- struct{}{}
			if calls.Add(1) == 1 {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			return good, nil
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		first, second := make(chan error, 1), make(chan error, 1)
		go func() { _, err := Get(ctx, "aa-AA"); first <- err }()
		receive(t, entered)
		waiting, stop := context.WithTimeout(t.Context(), time.Second)
		defer stop()
		go func() { _, err := Get(waiting, "aa-AA"); second <- err }()
		time.Sleep(20 * time.Millisecond)
		cancel()
		if err := receive(t, first); !errors.Is(err, context.Canceled) {
			t.Errorf("first: %v", err)
		}
		if err := receive(t, second); err != nil {
			t.Errorf("second: %v", err)
		}
	})
}
