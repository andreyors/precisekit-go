package memo_test

// Random sequences of operations checked against a simple model of each cache. Every run is
// a synctest bubble, which fails if a goroutine is left behind.

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/memo"
)

var errLoad = errors.New("load")

type held struct {
	key, value int
	at         time.Time
}

func find(items []held, key int) int {
	return slices.IndexFunc(items, func(h held) bool { return h.key == key })
}

// FuzzCache runs a Cache and an AsyncCache against two ordered lists: the first forgets the
// key added first, the second the key used longest ago and any that has grown too old.
func FuzzCache(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 4, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 2, 0, 0, 0, 1, 0})
	f.Add([]byte{0, 4, 0, 0, 1, 1, 0, 2, 3, 9, 0, 0, 0, 4, 0, 0})
	f.Add([]byte{2, 9, 0, 1, 0, 1, 1, 0})
	f.Add([]byte{0, 0, 0, 0, 3, 0, 5, 0, 0})
	reached := fuzztest.RequireKinds(f, "hit", "miss", "evicted", "expired", "failed", "deleted")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			maxSize := 1 + script.Int(3)
			ttl := time.Duration(1+script.Int(10)) * time.Millisecond
			first, err := memo.NewCache[int, int](maxSize)
			if err != nil {
				t.Fatal(err)
			}
			recent, err := memo.NewAsyncCache[int, int](maxSize, ttl)
			if err != nil {
				t.Fatal(err)
			}
			var added, used []held
			next := 0
			for script.More() {
				op, key := script.Int(5), script.Int(5)
				switch op {
				case 0, 1:
					fail := op == 1
					next++
					load := func() (int, error) {
						if fail {
							return 0, errLoad
						}
						return next, nil
					}
					check := func(name string, got int, err error, i int, items []held) bool {
						t.Helper()
						switch {
						case i >= 0:
							reached("hit")
							if err != nil || got != items[i].value {
								t.Fatalf("%s hit = %d, %v, want %d", name, got, err, items[i].value)
							}
						case fail:
							reached("failed")
							if err != errLoad {
								t.Fatalf("%s failure = %v", name, err)
							}
						default:
							reached("miss")
							if err != nil || got != next {
								t.Fatalf("%s miss = %d, %v, want %d", name, got, err, next)
							}
							return true
						}
						return false
					}

					got, err := first.Get(key, load)
					i := find(added, key)
					if check("Cache", got, err, i, added) {
						added = append(added, held{key: key, value: next})
						if len(added) > maxSize {
							added = added[1:]
							reached("evicted")
						}
					}

					i = find(used, key)
					if i >= 0 && time.Since(used[i].at) >= ttl {
						used = slices.Delete(used, i, i+1)
						i = -1
						reached("expired")
					}
					got, err = recent.Get(t.Context(), key, func(context.Context) (int, error) { return load() })
					synctest.Wait()
					if check("AsyncCache", got, err, i, used) {
						used = append(used, held{key: key, value: next, at: time.Now()})
						if len(used) > maxSize {
							used = used[1:]
						}
					} else if i >= 0 {
						hit := used[i]
						used = append(slices.Delete(used, i, i+1), hit)
					} else if len(used) == maxSize {
						used = used[1:] // the call that failed had already taken a place
					}
				case 2:
					i, j := find(added, key), find(used, key)
					if first.Delete(key) != (i >= 0) || recent.Delete(key) != (j >= 0) {
						t.Fatalf("Delete(%d) disagrees", key)
					}
					if i >= 0 {
						added = slices.Delete(added, i, i+1)
						reached("deleted")
					}
					if j >= 0 {
						used = slices.Delete(used, j, j+1)
					}
				case 3:
					time.Sleep(time.Duration(script.Int(12)) * time.Millisecond)
				case 4:
					first.Clear()
					recent.Clear()
					added, used = nil, nil
				}
				if first.Len() != len(added) || recent.Len() != len(used) {
					t.Fatalf("Len = %d, %d, want %d, %d", first.Len(), recent.Len(), len(added), len(used))
				}
			}
		})
	})
}

type shared struct {
	release chan int
	callers []*caller
	landed  bool
}

type caller struct {
	cancel context.CancelFunc
	got    int
	err    error
	done   bool
}

// FuzzGroup checks that callers of one key share a call, that each gets its result exactly
// once, and that a caller can leave without stopping the call.
func FuzzGroup(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 0, 0, 1, 2, 0, 1, 0})
	f.Add([]byte{0, 0, 3, 0, 0, 0, 1, 0, 1, 0})
	reached := fuzztest.RequireKinds(f, "new call", "shared", "left", "cleared", "landed")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			var group memo.Group[int, int]
			flying := map[int]*shared{}
			var all []*shared
			var waiting []*caller
			value := 0
			land := func(s *shared) {
				value++
				s.landed = true
				s.release <- value
				synctest.Wait()
				for _, c := range s.callers {
					if !c.done {
						t.Fatal("a caller was not given the result")
					}
					if c.err == nil && c.got != value {
						t.Fatalf("got %d, want %d", c.got, value)
					}
				}
				reached("landed")
			}
			for script.More() {
				switch script.Int(4) {
				case 0:
					key := script.Int(3)
					s := flying[key]
					fresh := s == nil
					if fresh {
						s = &shared{release: make(chan int)}
						flying[key], all = s, append(all, s)
						reached("new call")
					} else {
						reached("shared")
					}
					ctx, cancel := context.WithCancel(t.Context())
					c := &caller{cancel: cancel}
					s.callers, waiting = append(s.callers, c), append(waiting, c)
					started := false
					go func() {
						c.got, c.err = group.Do(ctx, key, func(context.Context) (int, error) {
							started = true
							return <-s.release, nil
						})
						c.done = true
					}()
					synctest.Wait()
					if started != fresh {
						t.Fatalf("load started %v, want %v", started, fresh)
					}
				case 1:
					key := script.Int(3)
					if s := flying[key]; s != nil {
						delete(flying, key)
						land(s)
					}
				case 2:
					if len(waiting) > 0 {
						c := waiting[script.Int(len(waiting))]
						if !c.done {
							c.cancel()
							synctest.Wait()
							if !c.done || !errors.Is(c.err, context.Canceled) {
								t.Fatalf("a caller that left got %v", c.err)
							}
							reached("left")
						}
					}
				case 3:
					group.Clear()
					clear(flying)
					reached("cleared")
				}
				synctest.Wait()
				if group.InFlight() != len(flying) {
					t.Fatalf("InFlight = %d, want %d", group.InFlight(), len(flying))
				}
			}
			for _, s := range all {
				if !s.landed {
					land(s)
				}
			}
			for _, c := range waiting {
				c.cancel()
			}
		})
	})
}
