package limit_test

import (
	"context"
	"math/rand/v2"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/limit"
)

func nothing() error { return nil }

func serialAndParallel(b *testing.B, name string, op func()) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			op()
		}
	})
	b.Run(name+"/parallel", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				op()
			}
		})
	})
}

func BenchmarkConcurrency(b *testing.B) {
	ctx := context.Background()
	free, err := limit.NewConcurrency(1 << 20)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "free", func() { _ = free.Do(ctx, nothing) })
	full, err := limit.NewConcurrency(2)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "contended", func() { _ = full.Do(ctx, nothing) })
}

func BenchmarkRate(b *testing.B) {
	ctx := context.Background()
	// A short window keeps the list of starts small and moving.
	rate, err := limit.NewRate(limit.DefaultRateOptions(1<<30, time.Millisecond))
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "Do", func() { _ = rate.Do(ctx, nothing) })
}

func BenchmarkBucket(b *testing.B) {
	ctx := context.Background()
	bucket, err := limit.NewBucket(limit.DefaultBucketOptions(1e12, 1e12, time.Second))
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "Do", func() { _ = bucket.Do(ctx, 1, nothing) })
	serialAndParallel(b, "TryAcquire", func() { _, _ = bucket.TryAcquire(1) })
}

func BenchmarkNewBucket(b *testing.B) {
	options := limit.DefaultBucketOptions(10, 1, time.Second)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = limit.NewBucket(options)
	}
}

// BenchmarkStatus reads and clears limiters with nobody waiting.
func BenchmarkStatus(b *testing.B) {
	concurrency, err := limit.NewConcurrency(1)
	if err != nil {
		b.Fatal(err)
	}
	rate, err := limit.NewRate(limit.DefaultRateOptions(10, time.Hour))
	if err != nil {
		b.Fatal(err)
	}
	bucket, err := limit.NewBucket(limit.DefaultBucketOptions(10, 1, time.Second))
	if err != nil {
		b.Fatal(err)
	}
	for _, c := range []struct {
		name string
		op   func()
	}{
		{"Concurrency/Active", func() { _ = concurrency.Active() }},
		{"Concurrency/Pending", func() { _ = concurrency.Pending() }},
		{"Concurrency/Clear", func() { _ = concurrency.Clear(nil) }},
		{"Rate/Remaining", func() { _ = rate.Remaining() }},
		{"Rate/Pending", func() { _ = rate.Pending() }},
		{"Rate/Clear", func() { _ = rate.Clear(nil) }},
		{"Bucket/Available", func() { _ = bucket.Available() }},
		{"Bucket/Pending", func() { _ = bucket.Pending() }},
		{"Bucket/Clear", func() { _ = bucket.Clear(nil) }},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c.op()
			}
		})
	}
}

// leaving is a context that is cancelled as soon as a queued caller looks at Done, so Do
// joins the queue and leaves it again on the calling goroutine.
type leaving struct {
	context.Context
	done chan struct{}
	err  error
}

func (c *leaving) Err() error { return c.err }

func (c *leaving) Done() <-chan struct{} {
	c.err = context.Canceled
	return c.done
}

// fullLimiters returns limiters that make every further caller wait.
func fullLimiters(b *testing.B) []fullLimiter {
	b.Helper()
	concurrency, err := limit.NewConcurrency(1)
	if err != nil {
		b.Fatal(err)
	}
	release := make(chan struct{})
	b.Cleanup(func() { close(release) })
	go concurrency.Do(context.Background(), func() error { <-release; return nil })
	for concurrency.Active() != 1 {
		runtime.Gosched()
	}
	rate, err := limit.NewRate(limit.DefaultRateOptions(1, time.Hour))
	if err != nil {
		b.Fatal(err)
	}
	_ = rate.Do(context.Background(), nothing)
	bucket, err := limit.NewBucket(limit.DefaultBucketOptions(1, 1, time.Hour))
	if err != nil {
		b.Fatal(err)
	}
	_ = bucket.Do(context.Background(), 1, nothing)
	return []fullLimiter{
		{"Concurrency", concurrency.Do, concurrency.Pending, concurrency.Clear},
		{"Rate", rate.Do, rate.Pending, rate.Clear},
		{"Bucket", func(ctx context.Context, fn func() error) error { return bucket.Do(ctx, 1, fn) }, bucket.Pending, bucket.Clear},
	}
}

type fullLimiter struct {
	name    string
	do      func(context.Context, func() error) error
	pending func() int
	clear   func(error) int
}

// join starts a caller and returns once it is queued behind n others.
func (l fullLimiter) join(ctx context.Context, n int, left chan<- struct{}) {
	go func() {
		_ = l.do(ctx, nothing)
		left <- struct{}{}
	}()
	for l.pending() != n+1 {
		runtime.Gosched()
	}
}

// BenchmarkCancelLast has one caller join a queue of the given length and leave it again.
func BenchmarkCancelLast(b *testing.B) {
	for _, n := range []int{1, 10, 1000} {
		for _, l := range fullLimiters(b) {
			b.Run(l.name+"/queued="+strconv.Itoa(n), func(b *testing.B) {
				left := make(chan struct{}, n)
				for i := range n - 1 {
					l.join(context.Background(), i, left)
				}
				ctx := &leaving{Context: context.Background(), done: make(chan struct{})}
				close(ctx.done)
				b.ReportAllocs()
				for b.Loop() {
					ctx.err = nil
					_ = l.do(ctx, nothing)
				}
				l.clear(nil)
				for range n - 1 {
					<-left
				}
			})
		}
	}
}

// BenchmarkCancelAll cancels every queued caller, one at a time in random order, as
// per-request deadlines do. Only the cancellations are timed.
func BenchmarkCancelAll(b *testing.B) {
	for _, n := range []int{1, 10, 1000, 100000} {
		for _, l := range fullLimiters(b) {
			b.Run(l.name+"/queued="+strconv.Itoa(n), func(b *testing.B) {
				left := make(chan struct{})
				cancels := make([]context.CancelFunc, n)
				random := rand.New(rand.NewPCG(1, 2))
				for b.Loop() {
					b.StopTimer()
					for i := range n {
						ctx, cancel := context.WithCancel(context.Background())
						cancels[i] = cancel
						l.join(ctx, i, left)
					}
					order := random.Perm(n)
					b.StartTimer()
					for _, i := range order {
						cancels[i]()
						<-left
					}
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/waiter")
			})
		}
	}
}
