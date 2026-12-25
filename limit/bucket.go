package limit

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// BucketOptions configures a Bucket. Start from DefaultBucketOptions: a zero InitialTokens
// or MaxQueue is not replaced by its default. With InitialTokens zero the bucket starts
// empty, so the first call waits for the refill. With MaxQueue zero nobody waits: a Do that
// cannot start at once returns an error.
type BucketOptions struct {
	Capacity       float64       // the most tokens the bucket holds
	RefillTokens   float64       // tokens added in each RefillInterval
	RefillInterval time.Duration // refill is continuous, at this rate
	InitialTokens  float64       // between zero and Capacity
	MaxQueue       int           // the most callers waiting; Unbounded for no limit
}

// DefaultBucketOptions describes a bucket that starts full, with an unbounded queue.
func DefaultBucketOptions(capacity, refillTokens float64, interval time.Duration) BucketOptions {
	return BucketOptions{Capacity: capacity, RefillTokens: refillTokens, RefillInterval: interval, InitialTokens: capacity, MaxQueue: Unbounded}
}

// Bucket is a token bucket: each function costs tokens, which flow back over time.
type Bucket struct {
	mu       sync.Mutex
	options  BucketOptions
	tokens   float64
	refilled time.Time
	queue    queue
	timer    *time.Timer // set while the head of the queue waits for tokens
}

// slack forgives the rounding error of the refill sums.
const slack = 1e-12

// NewBucket returns a token bucket.
func NewBucket(options BucketOptions) (*Bucket, error) {
	// Each field is checked whole before the next, so the first bad one is reported.
	for _, check := range []struct {
		name    string
		value   float64
		inRange bool
	}{
		{"Capacity", options.Capacity, options.Capacity > 0},
		{"RefillTokens", options.RefillTokens, options.RefillTokens > 0},
		{"RefillInterval", 0, options.RefillInterval > 0},
		{"InitialTokens", options.InitialTokens, options.InitialTokens >= 0 && options.InitialTokens <= options.Capacity},
		{"MaxQueue", 0, options.MaxQueue >= 0},
	} {
		if err := finite(check.value); err != nil {
			return nil, err
		}
		if !check.inRange {
			return nil, fmt.Errorf("%w: invalid %s in %+v", errs.ErrOutOfRange, check.name, options)
		}
	}
	return &Bucket{options: options, tokens: options.InitialTokens, refilled: jstimer.Now()}, nil
}

func finite(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: %v is not a finite number", errs.ErrInvalidNumber, v)
	}
	return nil
}

func (b *Bucket) checkCost(cost float64) error {
	if err := finite(cost); err != nil {
		return err
	}
	if cost <= 0 || cost > b.options.Capacity {
		return fmt.Errorf("%w: cost must be above 0 and at most %v, received %v", errs.ErrOutOfRange, b.options.Capacity, cost)
	}
	return nil
}

// Do waits for cost tokens, runs fn and returns its error. If ctx is cancelled while Do
// waits, it returns the cause without running fn. A full queue is errs.ErrOutOfRange.
func (b *Bucket) Do(ctx context.Context, cost float64, fn func() error) error {
	if err := b.checkCost(cost); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	b.mu.Lock()
	b.refill()
	if len(b.queue) == 0 && b.take(cost) {
		b.mu.Unlock()
		return fn()
	}
	if len(b.queue) >= b.options.MaxQueue {
		b.mu.Unlock()
		return fmt.Errorf("%w: token bucket queue is full (MaxQueue %d)", errs.ErrOutOfRange, b.options.MaxQueue)
	}
	w := newWaiter(ctx, cost)
	b.queue = append(b.queue, w)
	b.schedule()
	b.mu.Unlock()
	// A cheaper caller behind the one that left may be able to start now.
	if err := await(&b.mu, &b.queue, w, b.schedule); err != nil {
		return err
	}
	return fn()
}

// TryAcquire takes cost tokens if they are there and nobody waits, and reports whether it
// did.
func (b *Bucket) TryAcquire(cost float64) (bool, error) {
	if err := b.checkCost(cost); err != nil {
		return false, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	return len(b.queue) == 0 && b.take(cost), nil
}

func (b *Bucket) take(cost float64) bool {
	if b.tokens+slack < cost {
		return false
	}
	b.tokens = max(0, b.tokens-cost)
	return true
}

func (b *Bucket) refill() {
	now := jstimer.Now()
	if elapsed := jstimer.Between(b.refilled, now); elapsed > 0 {
		intervals := float64(elapsed) / float64(b.options.RefillInterval)
		b.tokens = min(b.options.Capacity, b.tokens+float64(intervals*b.options.RefillTokens)) // float64 forbids a fused multiply-add
		b.refilled = now
	}
}

// schedule starts the waiters that can pay and sets the timer for the next one.
func (b *Bucket) schedule() {
	b.stopTimer()
	b.refill()
	for len(b.queue) > 0 {
		if b.queue.rejected() {
			continue
		}
		if !b.take(b.queue[0].cost) {
			break
		}
		b.queue.pop().ready <- nil
	}
	if len(b.queue) == 0 {
		return
	}
	// Whole milliseconds, at least one and at most the longest timer of the original.
	needed := b.queue[0].cost - b.tokens
	ms := math.Ceil(needed / b.options.RefillTokens * (float64(b.options.RefillInterval) / float64(time.Millisecond)))
	wait := time.Duration(min(max(1, ms), math.MaxInt32)) * time.Millisecond
	b.timer = time.AfterFunc(wait, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.schedule()
	})
}

func (b *Bucket) stopTimer() {
	if b.timer != nil {
		b.timer.Stop()
		b.timer = nil
	}
}

// Available returns the number of tokens in the bucket now.
func (b *Bucket) Available() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	return b.tokens
}

// Pending returns the number of callers waiting.
func (b *Bucket) Pending() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.queue)
}

// Clear turns away every waiting caller with reason, context.Canceled when nil, and returns
// how many there were.
func (b *Bucket) Clear(reason error) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stopTimer()
	return b.queue.clear(reason)
}
