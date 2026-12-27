package memo_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"runtime"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/memo"
)

const recording = "testdata/parity/async.jsonl"

var errBoom = errors.New("boom")

// counter returns a load that counts its calls.
func counter(calls *int) func() (int, error) {
	return func() (int, error) { *calls++; return *calls, nil }
}

func TestCache(t *testing.T) {
	cache := func(t *testing.T, maxSize int) *memo.Cache[string, int] {
		c, err := memo.NewCache[string, int](maxSize)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	t.Run("given a known key, when asked again, then load is not called", func(t *testing.T) {
		c, calls := cache(t, memo.Unbounded), 0
		for range 2 {
			if v, err := c.Get("a", counter(&calls)); v != 1 || err != nil {
				t.Errorf("Get = %d, %v", v, err)
			}
		}
	})
	t.Run("given a full cache, when a key is added, then the first added goes, however recently read", func(t *testing.T) {
		c, calls := cache(t, 2), 0
		for _, key := range []string{"a", "b", "a", "c"} {
			c.Get(key, counter(&calls))
		}
		if c.Len() != 2 {
			t.Errorf("Len = %d", c.Len())
		}
		if v, _ := c.Get("a", counter(&calls)); v != 4 {
			t.Errorf("a = %d, want a new load", v)
		}
	})
	t.Run("given a failing load, when asked again, then it loads again", func(t *testing.T) {
		c, calls := cache(t, 1), 0
		if v, err := c.Get("a", func() (int, error) { return 9, errBoom }); v != 0 || err != errBoom {
			t.Errorf("Get = %d, %v", v, err)
		}
		if v, _ := c.Get("a", counter(&calls)); v != 1 {
			t.Errorf("Get = %d", v)
		}
	})
	t.Run("given a load that uses the cache, when it runs, then there is no deadlock", func(t *testing.T) {
		c := cache(t, 4)
		v, _ := c.Get("a", func() (int, error) {
			return c.Get("b", func() (int, error) { return 2, nil })
		})
		if v != 2 || c.Len() != 2 {
			t.Errorf("Get = %d, Len = %d", v, c.Len())
		}
	})
	t.Run("given a key, when deleted or cleared, then it is gone", func(t *testing.T) {
		c, calls := cache(t, 4), 0
		c.Get("a", counter(&calls))
		c.Get("b", counter(&calls))
		if !c.Delete("a") || c.Delete("a") || c.Len() != 1 {
			t.Errorf("Delete: Len = %d", c.Len())
		}
		c.Clear()
		if c.Len() != 0 {
			t.Errorf("Len after Clear = %d", c.Len())
		}
		c.Get("c", counter(&calls))
		if c.Len() != 1 {
			t.Errorf("Len = %d", c.Len())
		}
	})
	t.Run("given a NaN key or no room, when used, then it is refused", func(t *testing.T) {
		c, _ := memo.NewCache[float64, int](1)
		if _, err := c.Get(math.NaN(), func() (int, error) { return 1, nil }); !errors.Is(err, errs.ErrInvalidArgValue) || c.Len() != 0 {
			t.Errorf("Get = %v", err)
		}
		if _, err := memo.NewCache[int, int](0); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("NewCache = %v", err)
		}
	})
}

type loader = func(context.Context) (int, error)

// getter is what Group and AsyncCache share.
type getter[K comparable] func(context.Context, K, loader) (int, error)

// checkFlight checks the sharing of a call in flight.
func checkFlight(t *testing.T, make1 func(t *testing.T) getter[float64]) {
	slow := func(calls *int, err error) loader {
		return func(ctx context.Context) (int, error) {
			*calls++
			time.Sleep(time.Second)
			if ctx.Err() != nil {
				return 0, ctx.Err()
			}
			return *calls, err
		}
	}
	t.Run("given a call in flight, when the same key is asked, then both get its result", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			get, calls := make1(t), 0
			results := make(chan error, 2)
			for range 2 {
				go func() {
					v, err := get(t.Context(), 1, slow(&calls, errBoom))
					if v != 1 {
						t.Errorf("value = %d", v)
					}
					results <- err
				}()
				synctest.Wait()
			}
			for range 2 {
				if err := <-results; err != errBoom {
					t.Errorf("err = %v", err)
				}
			}
			if v, _ := get(t.Context(), 1, slow(&calls, nil)); v != 2 {
				t.Errorf("after a failure = %d, want a new load", v)
			}
		})
	})
	t.Run("given a waiter that gives up, when the call ends, then the others still get it", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			get, calls := make1(t), 0
			ctx, cancel := context.WithCancelCause(t.Context())
			time.AfterFunc(time.Millisecond, func() { cancel(errBoom) })
			if _, err := get(ctx, 1, slow(&calls, nil)); err != errBoom {
				t.Errorf("err = %v", err)
			}
			if v, err := get(t.Context(), 1, slow(&calls, nil)); v != 1 || err != nil {
				t.Errorf("Get = %d, %v", v, err)
			}
			if _, err := get(ctx, 2, slow(&calls, nil)); err != errBoom || calls != 1 {
				t.Errorf("Get on a cancelled context = %v, %d calls", err, calls)
			}
		})
	})
	t.Run("given a NaN key, when asked, then it is refused", func(t *testing.T) {
		if _, err := make1(t)(t.Context(), math.NaN(), nil); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestGroup(t *testing.T) {
	checkFlight(t, func(*testing.T) getter[float64] { return new(memo.Group[float64, int]).Do })
	quick := func(v int) loader {
		return func(context.Context) (int, error) { time.Sleep(time.Duration(v) * time.Second); return v, nil }
	}
	t.Run("given a settled call, when asked again, then it loads again", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var g memo.Group[string, int]
			for _, want := range []int{1, 2} {
				if v, _ := g.Do(t.Context(), "a", quick(want)); v != want || g.InFlight() != 0 {
					t.Errorf("Do = %d with %d in flight", v, g.InFlight())
				}
			}
		})
	})
	t.Run("given a cleared call, when it lands, then it leaves its successor in place", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var g memo.Group[string, int]
			go g.Do(t.Context(), "a", quick(1))
			synctest.Wait()
			g.Clear()
			if g.InFlight() != 0 {
				t.Errorf("InFlight after Clear = %d", g.InFlight())
			}
			go g.Do(t.Context(), "a", quick(3))
			time.Sleep(2 * time.Second)
			if g.InFlight() != 1 {
				t.Errorf("InFlight = %d, want the successor", g.InFlight())
			}
			time.Sleep(2 * time.Second)
		})
	})
}

func TestAsyncCache(t *testing.T) {
	cache := func(t *testing.T, maxSize int, ttl time.Duration) *memo.AsyncCache[float64, int] {
		c, err := memo.NewAsyncCache[float64, int](maxSize, ttl)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	checkFlight(t, func(t *testing.T) getter[float64] { return cache(t, memo.Unbounded, memo.Forever).Get })
	load := func(calls *int) loader {
		return func(context.Context) (int, error) { *calls++; return *calls, nil }
	}
	t.Run("given a ttl, when it has passed, then the value is loaded again", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, calls := cache(t, 4, time.Second), 0
			for _, step := range []struct {
				sleep time.Duration
				want  int
			}{{0, 1}, {999 * time.Millisecond, 1}, {time.Millisecond, 2}} {
				time.Sleep(step.sleep)
				if v, _ := c.Get(t.Context(), 1, load(&calls)); v != step.want {
					t.Errorf("after %v: %d, want %d", step.sleep, v, step.want)
				}
			}
		})
	})
	t.Run("given a full cache, when a key is added, then the one used longest ago goes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, calls := cache(t, 2, memo.Forever), 0
			for _, key := range []float64{1, 2, 1, 3} {
				c.Get(t.Context(), key, load(&calls))
			}
			if v, _ := c.Get(t.Context(), 1, load(&calls)); v != 1 || c.Len() != 2 {
				t.Errorf("kept = %d, Len = %d", v, c.Len())
			}
			if !c.Delete(1) || c.Delete(1) {
				t.Error("Delete")
			}
			c.Clear()
			if c.Len() != 0 {
				t.Errorf("Len = %d", c.Len())
			}
		})
	})
	t.Run("given bad limits, when made, then they are refused", func(t *testing.T) {
		for _, bad := range []struct {
			size int
			ttl  time.Duration
		}{{0, time.Second}, {1, 0}} {
			if _, err := memo.NewAsyncCache[int, int](bad.size, bad.ttl); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("NewAsyncCache(%d, %v) = %v", bad.size, bad.ttl, err)
			}
		}
	})
}

type op struct {
	Us, Run int
	Op, Key string
	Fail    bool
}

type spec struct {
	Max, TTL int
	Ops      []op
}

// cached is what the recorded scenarios drive.
type cached struct {
	get    getter[string]
	size   func() int
	remove func(string) bool
	clear  func()
}

func play(tr *tracetest.Trace, s spec, c cached) {
	for i, o := range s.Ops {
		tr.At(o.Us, func() {
			// A load that takes no time still ends after the size is noted, as in the original.
			noted := make(chan struct{})
			switch o.Op {
			case "delete":
				tr.Log("delete %d %v", i, c.remove(o.Key))
			case "clear":
				c.clear()
			default:
				go func() {
					v, err := c.get(context.Background(), o.Key, func(context.Context) (int, error) {
						tr.Log("load %d %s", i, o.Key)
						if o.Run == 0 {
							<-noted
						}
						time.Sleep(time.Duration(o.Run) * time.Microsecond)
						if o.Fail {
							return 0, tracetest.ErrFailed
						}
						return i, nil
					})
					if err != nil {
						tr.Log("error %d", i)
						return
					}
					tr.Log("got %d %d", i, v)
				}()
				synctest.Wait()
			}
			tr.Log("size %d %d", i, c.size())
			close(noted)
		})
	}
}

func TestAsyncCacheParity(t *testing.T) {
	tracetest.Run(t, recording, "asyncCache", 300, func(tr *tracetest.Trace, s spec) {
		if s.Max == 0 {
			s.Max = memo.Unbounded
		}
		ttl := memo.Forever
		if s.TTL != 0 {
			ttl = time.Duration(s.TTL) * time.Millisecond
		}
		c, err := memo.NewAsyncCache[string, int](s.Max, ttl)
		if err != nil {
			t.Error(err)
			return
		}
		play(tr, s, cached{c.Get, c.Len, c.Delete, c.Clear})
	})
}

func TestGroupParity(t *testing.T) {
	tracetest.Run(t, recording, "dedupe", 200, func(tr *tracetest.Trace, s spec) {
		var g memo.Group[string, int]
		play(tr, s, cached{get: g.Do, size: g.InFlight, clear: g.Clear})
	})
}

func TestCacheParity(t *testing.T) {
	paritytest.Run(t, recording, "memo", 300, func(args []json.RawMessage) (any, error, bool) {
		var maxSize int
		var keys []int
		if err := errors.Join(json.Unmarshal(args[0], &maxSize), json.Unmarshal(args[1], &keys)); err != nil {
			return nil, err, true
		}
		if maxSize == 0 {
			maxSize = memo.Unbounded
		}
		c, err := memo.NewCache[int, int](maxSize)
		if err != nil {
			return nil, err, true
		}
		calls, seen := 0, []string{}
		for _, key := range keys {
			if key == 0 {
				c.Clear()
				seen = append(seen, fmt.Sprintf("cleared %d", c.Len()))
				continue
			}
			v, err := c.Get(key, func() (int, error) {
				if key < 0 {
					return 0, errBoom
				}
				calls++
				return calls, nil
			})
			if err != nil {
				seen = append(seen, "failed")
				continue
			}
			seen = append(seen, fmt.Sprintf("%d %d", v, c.Len()))
		}
		return seen, nil, true
	})
}

func TestInvalidParity(t *testing.T) {
	tracetest.Invalid(t, recording, 35, func(kind string, a, b json.RawMessage) (error, bool) {
		n, whole := tracetest.Int(a)
		if !whole {
			return nil, false
		}
		var err error
		switch kind {
		case "memo":
			_, err = memo.NewCache[int, int](n)
		case "asyncCache":
			ttl, ok := tracetest.Millis(b)
			if !ok {
				return nil, false
			}
			_, err = memo.NewAsyncCache[int, int](n, ttl)
		}
		return err, true
	})
}

func TestLoadThatExits(t *testing.T) {
	exit := func(context.Context) (int, error) { runtime.Goexit(); return 0, nil }
	load := func(context.Context) (int, error) { return 1, nil }
	cache, err := memo.NewAsyncCache[string, int](memo.Unbounded, memo.Forever)
	if err != nil {
		t.Fatal(err)
	}
	var group memo.Group[string, int]
	for name, get := range map[string]func(context.Context, string, func(context.Context) (int, error)) (int, error){
		"group": group.Do, "cache": cache.Get,
	} {
		synctest.Test(t, func(t *testing.T) {
			if v, err := get(t.Context(), name, exit); err == nil {
				t.Errorf("%s: load that exits returned %d, nil", name, v)
			}
			synctest.Wait()
			if v, err := get(t.Context(), name, load); v != 1 || err != nil {
				t.Errorf("%s: next call = %d, %v, want a new load", name, v, err)
			}
		})
	}
}

// A load that fills its own key leaves a value behind, which the outer load then replaces.
func TestCacheReplacesAValueWhereItStands(t *testing.T) {
	c, err := memo.NewCache[string, int](2)
	if err != nil {
		t.Fatal(err)
	}
	get := func(key string, value int) int {
		got, err := c.Get(key, func() (int, error) { return value, nil })
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	got, err := c.Get("a", func() (int, error) {
		get("a", 1)
		get("b", 2)
		return 3, nil
	})
	if err != nil || got != 3 || c.Len() != 2 {
		t.Fatalf("Get = %d, %v, Len = %d", got, err, c.Len())
	}
	if got := get("a", 0); got != 3 {
		t.Errorf("a = %d, want the value of the outer load", got)
	}
	get("c", 4) // a is still the oldest, so it makes room
	if got := get("b", 0); got != 2 {
		t.Errorf("b = %d, want it kept", got)
	}
	if got := get("a", 5); got != 5 {
		t.Errorf("a = %d, want it evicted and loaded again", got)
	}
}
