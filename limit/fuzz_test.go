package limit_test

// Random sequences of operations checked against a simple model of each limiter. Every run
// is a synctest bubble, which fails if a goroutine is left behind.

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/limit"
)

var errCleared = errors.New("cleared")

// call is one caller of a limiter. started and ended are atomic: a timer of the limiter can
// let a caller go on after the test has read them, and the race detector sees no order
// between the two otherwise.
type call struct {
	cancel  context.CancelFunc
	release chan struct{}
	started atomic.Bool
	ended   atomic.Int32 // how often Do returned
	err     error
	cost    float64
}

func begin(t *testing.T, do func(context.Context, func() error) error) *call {
	ctx, cancel := context.WithCancel(t.Context())
	c := &call{cancel: cancel, release: make(chan struct{})}
	go func() {
		err := do(ctx, func() error {
			c.started.Store(true)
			<-c.release
			return nil
		})
		c.err = err
		c.ended.Add(1)
	}()
	synctest.Wait()
	return c
}

func seeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 0, 0, 0, 0, 0, 2, 1, 1, 0, 3, 0, 4, 9})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 2, 0})
	f.Add([]byte{2, 1, 0, 0, 0, 0, 0, 0, 4, 40, 0, 0, 4, 40, 1, 0, 1, 0, 1, 0})
	f.Add([]byte{0, 0, 0, 0, 0, 2, 0, 0, 0, 4, 5, 3, 0})
}

func FuzzConcurrency(f *testing.F) {
	seeds(f)
	reached := fuzztest.RequireKinds(f, "queued", "cancelled", "cleared", "finished")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			n := 1 + script.Int(3)
			l, err := limit.NewConcurrency(n)
			if err != nil {
				t.Fatal(err)
			}
			var all, running, waiting []*call
			fill := func() {
				for len(running) < n && len(waiting) > 0 {
					running, waiting = append(running, waiting[0]), waiting[1:]
				}
			}
			check := func() {
				t.Helper()
				synctest.Wait()
				if l.Active() != len(running) || l.Pending() != len(waiting) || len(running) > n {
					t.Fatalf("active %d, pending %d; want %d, %d", l.Active(), l.Pending(), len(running), len(waiting))
				}
				for _, c := range running {
					if !c.started.Load() || c.ended.Load() != 0 {
						t.Fatal("a call that should run does not")
					}
				}
				for _, c := range waiting {
					if c.started.Load() || c.ended.Load() != 0 {
						t.Fatal("a call that should wait does not")
					}
				}
			}
			for script.More() {
				switch script.Int(5) {
				case 0, 1:
					c := begin(t, l.Do)
					all = append(all, c)
					if len(running) < n {
						running = append(running, c)
					} else {
						reached("queued")
						waiting = append(waiting, c)
					}
				case 2:
					if len(running) > 0 {
						i := script.Int(len(running))
						c := running[i]
						running = slices.Delete(running, i, i+1)
						fill()
						close(c.release)
						check()
						if c.err != nil || c.ended.Load() != 1 {
							t.Fatalf("a finished call returned %v", c.err)
						}
						reached("finished")
					}
				case 3:
					if len(waiting) > 0 {
						i := script.Int(len(waiting))
						c := waiting[i]
						waiting = slices.Delete(waiting, i, i+1)
						c.cancel()
						check()
						if c.started.Load() || !errors.Is(c.err, context.Canceled) {
							t.Fatalf("a cancelled call returned %v", c.err)
						}
						reached("cancelled")
					}
				case 4:
					if got := l.Clear(errCleared); got != len(waiting) {
						t.Fatalf("Clear = %d, want %d", got, len(waiting))
					}
					synctest.Wait()
					for _, c := range waiting {
						if c.started.Load() || c.err != errCleared {
							t.Fatalf("a cleared call returned %v", c.err)
						}
						reached("cleared")
					}
					waiting = nil
				}
				check()
			}
			for len(running) > 0 {
				c := running[0]
				running = running[1:]
				fill()
				close(c.release)
				check()
			}
			for _, c := range all {
				if c.ended.Load() != 1 {
					t.Fatalf("a call returned %d times", c.ended.Load())
				}
				c.cancel()
			}
		})
	})
}

func FuzzRate(f *testing.F) {
	seeds(f)
	reached := fuzztest.RequireKinds(f, "queued", "full", "cancelled", "cleared", "released by time")
	f.Add([]byte{0, 2, 1, 0, 0, 0, 0, 0, 0, 4, 50})
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			options := limit.RateOptions{Limit: 1 + script.Int(3), Window: time.Duration(1+script.Int(20)) * time.Millisecond, MaxQueue: 1 + script.Int(4)}
			l, err := limit.NewRate(options)
			if err != nil {
				t.Fatal(err)
			}
			var all, waiting, started []*call
			var starts []time.Time
			recent := func() (n int) {
				for _, at := range starts {
					if time.Since(at) < options.Window {
						n++
					}
				}
				return n
			}
			start := func(c *call) {
				started = append(started, c)
				starts = append(starts, time.Now())
			}
			check := func() {
				t.Helper()
				synctest.Wait()
				for len(waiting) > 0 && recent() < options.Limit {
					start(waiting[0])
					waiting = waiting[1:]
					reached("released by time")
				}
				if l.Pending() != len(waiting) || l.Remaining() != options.Limit-recent() {
					t.Fatalf("pending %d, remaining %d; want %d, %d", l.Pending(), l.Remaining(), len(waiting), options.Limit-recent())
				}
				for _, c := range started {
					if !c.started.Load() {
						t.Fatal("a call that should have started has not")
					}
				}
				for _, c := range waiting {
					if c.started.Load() || c.ended.Load() != 0 {
						t.Fatal("a call started before the window had room")
					}
				}
			}
			for script.More() {
				switch script.Int(5) {
				case 0, 1:
					room := len(waiting) == 0 && recent() < options.Limit
					c := begin(t, l.Do)
					all = append(all, c)
					switch {
					case room:
						start(c)
					case len(waiting) >= options.MaxQueue:
						if c.ended.Load() != 1 || c.err == nil {
							t.Fatal("a full queue accepted a call")
						}
						reached("full")
					default:
						waiting = append(waiting, c)
						reached("queued")
					}
				case 2:
					if len(waiting) > 0 {
						i := script.Int(len(waiting))
						c := waiting[i]
						waiting = slices.Delete(waiting, i, i+1)
						c.cancel()
						synctest.Wait()
						if c.started.Load() || !errors.Is(c.err, context.Canceled) {
							t.Fatalf("a cancelled call returned %v", c.err)
						}
						reached("cancelled")
					}
				case 3:
					if got := l.Clear(errCleared); got != len(waiting) {
						t.Fatalf("Clear = %d, want %d", got, len(waiting))
					}
					if len(waiting) > 0 {
						reached("cleared")
					}
					waiting = nil
				case 4:
					// One millisecond at a time, so that the model sees each release.
					for range script.Int(60) {
						time.Sleep(time.Millisecond)
						check()
					}
				}
				check()
			}
			for len(waiting) > 0 {
				time.Sleep(time.Millisecond)
				check()
			}
			for _, c := range all {
				if c.started.Load() {
					close(c.release)
				}
			}
			synctest.Wait()
			for _, c := range all {
				if c.ended.Load() != 1 {
					t.Fatalf("a call returned %d times", c.ended.Load())
				}
				c.cancel()
			}
		})
	})
}

func FuzzBucket(f *testing.F) {
	seeds(f)
	reached := fuzztest.RequireKinds(f, "queued", "cancelled", "cleared", "tried", "refused")
	f.Add([]byte{0, 0, 9, 1, 0, 1, 0, 0, 3})
	f.Add([]byte{3, 1, 9, 0, 3, 0, 3, 2, 0, 2, 3, 5, 50, 0, 1, 2, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			capacity := float64(1 + script.Int(4))
			options := limit.DefaultBucketOptions(capacity, float64(1+script.Int(4))/2, time.Duration(1+script.Int(10))*time.Millisecond)
			l, err := limit.NewBucket(options)
			if err != nil {
				t.Fatal(err)
			}
			begun := time.Now()
			var all, order []*call // order holds the callers not yet seen to start
			spent := 0.0
			check := func() {
				t.Helper()
				synctest.Wait()
				// Callers start in the order they arrived: no started call follows a waiting one.
				waiting := order[:0]
				for _, c := range order {
					switch {
					case c.started.Load():
						if len(waiting) > 0 {
							t.Fatal("a call overtook an earlier one")
						}
						spent += c.cost
					case c.ended.Load() == 0:
						waiting = append(waiting, c)
					}
				}
				order = waiting
				flowed := capacity + float64(time.Since(begun))/float64(options.RefillInterval)*options.RefillTokens
				available := l.Available()
				if available < 0 || available > capacity || spent+available > flowed+1e-6 {
					t.Fatalf("spent %v and %v left of %v", spent, available, flowed)
				}
				if l.Pending() != len(order) {
					t.Fatalf("pending %d, want %d", l.Pending(), len(order))
				}
			}
			for script.More() {
				cost := float64(1+script.Int(2*int(capacity))) / 2
				switch script.Int(5) {
				case 0:
					c := begin(t, func(ctx context.Context, fn func() error) error { return l.Do(ctx, cost, fn) })
					c.cost = cost
					all, order = append(all, c), append(order, c)
					if !c.started.Load() {
						reached("queued")
					}
				case 1:
					// A shortfall of rounding size is forgiven, as in the original.
					free := len(order) == 0 && l.Available()+1e-12 >= cost
					ok, err := l.TryAcquire(cost)
					if err != nil || ok != free {
						t.Fatalf("TryAcquire(%v) = %v, %v; want %v", cost, ok, err, free)
					}
					if ok {
						spent += cost
						reached("tried")
					} else {
						reached("refused")
					}
				case 2:
					if len(order) > 0 {
						i := script.Int(len(order))
						order[i].cancel()
						reached("cancelled")
					}
				case 3:
					if got := l.Clear(errCleared); got != len(order) {
						t.Fatalf("Clear = %d, want %d", got, len(order))
					}
					if len(order) > 0 {
						reached("cleared")
					}
				case 4:
					time.Sleep(time.Duration(script.Int(100)) * time.Millisecond)
				}
				check()
			}
			time.Sleep(time.Hour)
			check()
			if len(order) != 0 {
				t.Fatalf("%d callers never started", len(order))
			}
			for _, c := range all {
				if c.started.Load() {
					close(c.release)
				}
			}
			synctest.Wait()
			for _, c := range all {
				if c.ended.Load() != 1 {
					t.Fatalf("a call returned %d times", c.ended.Load())
				}
				c.cancel()
			}
		})
	})
}
