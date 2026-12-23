package retry

import (
	"time"
)

// Jitter is how a backoff delay is randomised.
type Jitter int

// The jitter strategies.
const (
	NoJitter    Jitter = iota // the capped delay itself
	FullJitter                // between zero and the capped delay
	EqualJitter               // between half of the capped delay and all of it
)

// Backoff describes delays that grow exponentially up to a cap.
type Backoff struct {
	Base   time.Duration  // the delay before the first retry
	Max    time.Duration  // the cap
	Factor float64        // the growth for each retry, at least 1
	Jitter Jitter         // jittered delays are whole milliseconds
	Random func() float64 // returns a number in [0, 1); nil uses math/rand
}

// DefaultBackoff doubles from 100 ms up to 30 s without jitter.
func DefaultBackoff() Backoff {
	var r0_ Backoff
	return r0_
}

// NewBackoff checks b and returns its Delay.
func NewBackoff(b Backoff) (Delay, error) {
	var r0_ Delay = func(int, error) (time.Duration, error) { return 0, nil }
	var r1_ error
	return r0_, r1_
}

// delay works in floating-point milliseconds, as the original does.
func (b Backoff) delay(count int, _ error) (time.Duration, error) {
	var r0_ time.Duration
	var r1_ error
	return r0_, r1_
}

func milliseconds(d time.Duration) float64 {
	var r0_ float64
	return r0_
}
