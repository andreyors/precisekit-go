package timing_test

// Random calls, pauses, flushes and cancels checked against a model of Debouncer and
// against the promises of Throttler.

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/timing"
)

// pause is an odd number of microseconds, so that it never ends at the instant a timer of
// whole milliseconds fires.
func pause(script *tracetest.Script) time.Duration {
	return time.Duration(2*script.Int(128)+1) * 101 * time.Microsecond
}

func FuzzDebouncer(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{5, 1, 0, 0, 3, 1, 0, 3, 100, 3, 100, 0})
	f.Add([]byte{5, 0, 0, 0, 2, 0, 1, 0, 3, 100})
	f.Add([]byte{5, 3, 0, 0, 0, 0, 3, 127, 0, 0})
	f.Add([]byte{5, 2, 0, 0, 0, 0, 3, 127})
	f.Add([]byte{5, 0, 0, 2, 1})
	reached := fuzztest.RequireKinds(f, "leading", "trailing", "flushed", "cancelled")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			wait := time.Duration(1+script.Int(10)) * time.Millisecond
			options := []timing.DebounceOptions{{Trailing: true}, {Leading: true}, {Leading: true, Trailing: true}}[script.Int(3)]
			// A timer goroutine appends to got after the test has read it, and the race
			// detector sees no order between the two without a lock.
			var mu sync.Mutex
			var got, want []int
			calls := func() []int {
				mu.Lock()
				defer mu.Unlock()
				return slices.Clone(got)
			}
			d, err := timing.NewDebouncer(func(n int) int {
				mu.Lock()
				defer mu.Unlock()
				got = append(got, n)
				return n
			}, wait, options)
			if err != nil {
				t.Fatal(err)
			}
			var deadline time.Time // zero when no burst is open
			pending, next := 0, 0  // zero when no argument waits
			run := func() {
				if pending != 0 {
					want = append(want, pending)
					pending = 0
				}
			}
			elapse := func() {
				if deadline.IsZero() || time.Now().Before(deadline) {
					return
				}
				deadline = time.Time{}
				if options.Trailing {
					if pending != 0 {
						reached("trailing")
					}
					run()
				} else {
					pending = 0
				}
			}
			for script.More() {
				var result int
				var ran, called bool
				switch script.Int(4) {
				case 0, 1:
					next++
					starts := deadline.IsZero()
					pending, deadline = next, time.Now().Add(wait)
					if options.Leading && starts {
						run()
						reached("leading")
					}
					result, ran = d.Call(next)
					called = true
				case 2:
					if script.Int(2) == 0 {
						if !deadline.IsZero() {
							deadline = time.Time{}
							run()
							reached("flushed")
						}
						result, ran = d.Flush()
						called = true
					} else {
						deadline, pending = time.Time{}, 0
						d.Cancel()
						reached("cancelled")
					}
				case 3:
					time.Sleep(pause(&script))
					synctest.Wait()
					elapse()
				}
				if !slices.Equal(calls(), want) {
					t.Fatalf("ran %v, want %v", calls(), want)
				}
				if called && (ran != (len(want) > 0) || ran && result != want[len(want)-1]) {
					t.Fatalf("result %d, %v after %v", result, ran, want)
				}
			}
			time.Sleep(time.Second)
			synctest.Wait()
			elapse()
			if !slices.Equal(calls(), want) {
				t.Fatalf("at the end ran %v, want %v", calls(), want)
			}
		})
	})
}

func FuzzThrottler(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{5, 0, 0, 0, 0, 0, 0, 0, 3, 100, 0, 0})
	f.Add([]byte{5, 1, 0, 0, 0, 0, 3, 100, 0, 0, 2, 0})
	f.Add([]byte{5, 2, 0, 0, 0, 0, 3, 1, 0, 0})
	reached := fuzztest.RequireKinds(f, "cancelled", "both edges", "leading only", "trailing only", "latest delivered")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			wait := time.Duration(1+script.Int(10)) * time.Millisecond
			options := []timing.ThrottleOptions{{Leading: true, Trailing: true}, {Leading: true}, {Trailing: true}}[script.Int(3)]
			var mu sync.Mutex // as above
			var args []int
			var at []time.Time
			fresh := map[int]bool{} // the runs that are the first after a Cancel
			th, err := timing.NewThrottler(func(n int) int {
				mu.Lock()
				defer mu.Unlock()
				args, at = append(args, n), append(at, time.Now())
				return n
			}, wait, options)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case options.Leading && options.Trailing:
				reached("both edges")
			case options.Leading:
				reached("leading only")
			default:
				reached("trailing only")
			}
			next, dropped := 0, false
			for script.More() {
				switch script.Int(4) {
				case 0, 1:
					next++
					dropped = false
					th.Call(next)
				case 2:
					th.Cancel()
					mu.Lock()
					fresh[len(at)], dropped = true, true
					mu.Unlock()
					reached("cancelled")
				case 3:
					time.Sleep(pause(&script))
					synctest.Wait()
				}
			}
			time.Sleep(time.Second)
			synctest.Wait()
			mu.Lock()
			defer mu.Unlock()
			for i := 1; i < len(at); i++ {
				if args[i] <= args[i-1] {
					t.Fatalf("arguments %v are repeated or out of order", args)
				}
				// Cancel starts a fresh interval, so only runs on the same side of it are spaced.
				// Spacing is in the whole milliseconds the Throttler counts, as the original's is.
				if at[i].Truncate(time.Millisecond).Sub(at[i-1].Truncate(time.Millisecond)) < wait && !fresh[i] {
					t.Fatalf("runs %v apart, wait %v", at[i].Sub(at[i-1]), wait)
				}
			}
			if options.Trailing && next > 0 && !dropped {
				if len(args) == 0 || args[len(args)-1] != next {
					t.Fatalf("the latest argument %d was not delivered: %v", next, args)
				}
				reached("latest delivered")
			}
		})
	})
}
