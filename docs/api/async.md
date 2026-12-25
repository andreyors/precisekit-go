# API map: async

Upstream: precisekit 1.3.3 (6867b6a), `modules/function/{index,concurrent,resilience,stream}.ts`,
`entries/async.ts` and `modules/runtime`.

Throughout, `AbortSignal` is replaced by `context.Context`, and `getAbortError(signal)` by
`context.Cause(ctx)`.

## modules/function/index

| Upstream | Go |
|---|---|
| `wait` | `timing.Wait` |
| `withTimeout`, `WithTimeoutOptions` | `timing.Timeout`; `message` skipped: wrap the returned `errs.ErrTimeout` |
| `debounce`, `DebounceOptions`, `Debounced` | `timing.NewDebouncer`, `timing.DebounceOptions`, `timing.DefaultDebounceOptions`, `timing.Debouncer` (`Call`, `Flush`, `Cancel`) |
| `throttle`, `ThrottleOptions`, `Throttled` | `timing.NewThrottler`, `timing.ThrottleOptions`, `timing.DefaultThrottleOptions`, `timing.Throttler` (`Call`, `Cancel`) |
| `withRetry`, `WithRetryParameters`, `WithRetryOptions` | `retry.Do`, `retry.Options`, `retry.Defaults`, `retry.Fixed`, `retry.Delay` |
| `createBackoffDelay`, `BackoffDelayOptions` | `retry.NewBackoff`, `retry.Backoff`, `retry.DefaultBackoff`, `retry.Jitter` |
| `memoize`, `MemoizeOptions`, `Memoized` | `memo.NewCache`, `memo.Cache`; `resolver` skipped: the caller passes the key |
| `once` | replaced by `sync.OnceValue` |
| `getAbortError`, `isAbortError` | replaced by `context.Cause` and `errors.Is(err, context.Canceled)` |
| `ErrorType`, `AbortErrorType`, `WithRetryErrorType` | skipped: Go has `error` |

## modules/function/concurrent

| Upstream | Go |
|---|---|
| `mapConcurrent`, `ConcurrentOptions` | `parallel.Map` |
| `mapSettledConcurrent` | `parallel.MapSettled`, `parallel.Result` |
| `batchAsync`, `BatchAsyncOptions` | `parallel.Batch` (`concurrency` is explicit; upstream defaults to 1) |
| `createConcurrencyLimiter`, `ConcurrencyLimiter`, `ConcurrencyLimitOptions` | `limit.NewConcurrency`, `limit.Concurrency` (`Do`, `Active`, `Pending`, `Clear`) |

## modules/function/resilience

| Upstream | Go |
|---|---|
| `dedupeAsync`, `DedupeAsyncOptions`, `DedupedAsync` | `memo.Group`; `key` skipped: the caller passes the key |
| `createRateLimiter`, `RateLimiterOptions`, `RateLimitCallOptions`, `RateLimiter` | `limit.NewRate`, `limit.RateOptions`, `limit.DefaultRateOptions`, `limit.Rate`, `limit.Unbounded` |
| `memoizeAsync`, `MemoizeAsyncOptions`, `MemoizedAsync` | `memo.NewAsyncCache`, `memo.AsyncCache`, `memo.Unbounded`, `memo.Forever`; `resolver` skipped as above |
| `pollUntil`, `PollUntilOptions`, `PollContext` | `poll.Until`, `poll.Options`, `poll.Defaults`, `poll.Forever`, `poll.Unbounded`; `validate` is replaced by the `done` result of the operation |
| `createCircuitBreaker`, `CircuitBreakerOptions`, `CircuitBreakerCallOptions`, `CircuitBreakerSnapshot`, `CircuitBreakerState`, `CircuitBreaker` | `breaker.New`, `breaker.Options`, `breaker.Defaults`, `breaker.Snapshot`, `breaker.State`, `breaker.Change`, `breaker.Breaker`; `now` skipped: `testing/synctest` controls the clock |
| `withFallback`, `WithFallbackOptions` | `retry.Fallback`, `retry.FallbackOptions`; a constant fallback value is a function that returns it |

## modules/function/stream

| Upstream | Go |
|---|---|
| `mapAsyncIterable`, `MapAsyncIterableOptions` | `stream.Map`; `ordered: false` is `stream.MapUnordered` |
| `batchAsyncIterable`, `BatchAsyncIterableOptions` | `stream.Batch` |
| `createTokenBucket`, `TokenBucketOptions`, `TokenBucketCallOptions`, `TokenBucket` | `limit.NewBucket`, `limit.BucketOptions`, `limit.DefaultBucketOptions`, `limit.Bucket` (`Do`, `TryAcquire`, `Available`, `Pending`, `Clear`); `now` skipped as above |
| synchronous iterable as a source | `stream.Values` |

## entries/async

| Upstream | Go |
|---|---|
| re-exports of `modules/function` | as above |
| `tryAsync`, `TryResult` | skipped: Go returns errors |
| `hasErrorCode`, `getErrorCode`, `getErrorArgument`, `PreciseKitErrorCode` | replaced by the sentinels of `errs` with `errors.Is` |

## modules/runtime

| Upstream | Go |
|---|---|
| `isBrowser`, `hasDOM`, `isWebWorker`, `isNode`, `isClient`, `isServer` | skipped: they tell JavaScript hosts apart, and a Go program has none of them (`runtime.GOOS` and `runtime.GOARCH` describe the build target) |

## Upstream behaviour kept

1. Intervals are counted on a clock of whole milliseconds, as `Date.now` is: throttle,
   the rate limiter, the token bucket, the breaker, `poll.Until` and `memo.AsyncCache` do not
   see time within one millisecond.
   A timer drops the fraction of a millisecond (10.9 ms waits 10 ms). One shorter than
   1 ms, including zero, waits 1 ms.
2. `memo.AsyncCache` counts the life of a result from the start of the call, not from its
   end: a call slower than the lifetime is expired when it arrives.
3. `memo.Cache` forgets the key added first, while `memo.AsyncCache` forgets the key used
   longest ago.
4. `poll.Until` with a timeout does not make a last attempt when the next pause reaches the
   deadline: it waits out the time and fails.
5. Running out of `MaxAttempts` in `poll.Until` is `errs.ErrAttemptsExhausted` and a full
   `limit.Rate` or `limit.Bucket` queue is `errs.ErrQueueFull`; upstream reports both as out of
   range. An `errs.ErrTimeout` is also a `context.DeadlineExceeded`.

## Fixed upstream bugs

1. A timer longer than 2^31-1 ms (about 24.8 days) waits the time asked for. Upstream
   fires it after 1 ms, so a very long `Wait`, `Timeout`, debounce or throttle ended almost
   at once. Parity leaves out the one recorded `wait` call and the one `timeout` call that
   ask for such a timer.
2. A backoff with `Base` 0 stays 0. Upstream gives `Max` once `Factor^count` overflows a
   float64. Parity leaves out the three recorded calls that reach that.
3. `timing.NewDebouncer` and `NewThrottler` refuse options with neither `Leading` nor
   `Trailing` (`errs.ErrInvalidArgValue`). Upstream accepts them and never calls the
   function. Parity leaves out the 57 recorded debounce and 64 throttle scenarios that ask
   for that.

## Differences from upstream

1. `parallel.Map`, `MapSettled` and `Batch` cancel the context of the running calls on the
   first failure or cancellation and **wait for them** to return. Upstream rejects at once
   and leaves them running. A call that ignores its context delays the return.
2. `stream.Map` and `MapUnordered` also wait for the running calls and for the source when
   the sequence ends, except after cancellation. A failure is therefore reported later than
   upstream reports it.
3. `timing.Timeout` and `poll.Until` cancel the context of an operation they give up on.
   Upstream cannot stop a promise.
4. A shared call (`memo.Group`, `memo.AsyncCache`) keeps running when one caller's context
   is cancelled; upstream has no per-caller cancellation here.
5. `Infinity` has no counterpart for durations and counts. The longest `time.Duration` and
   `math.MaxInt` stand for "no limit" where upstream allows it.
6. Fractions, NaN and infinities that upstream rejects in integer options cannot be written
   in Go.
7. With a fractional backoff `Factor`, a delay can differ from upstream by 1 ns, because
   `math.Pow` differs from JavaScript in the last bit.
8. Cache keys that are not equal to themselves (a NaN) are rejected. Upstream's `Map`
   matches NaN to NaN.

9. `stream.Batch` reads its source in its own goroutine, so that cancellation is seen while
   the source blocks, as upstream does. A panic in the source therefore cannot be recovered
   by the consumer, as with `stream.Map`.
10. `breaker.Options.OnStateChange` is called once at a time, in the order of the changes. A
    change made while it runs (from inside it, or by another goroutine) is delivered after
    it returns, and the call that made the change may return first. Upstream calls it at
    once, nested.
11. A callback or source that ends its goroutine (`runtime.Goexit`, `t.FailNow`) instead of
    returning fails with `errs.ErrNoResult`, which has no upstream code: a shared load in
    `memo`, a call of `parallel.Map` or `Batch` (in `MapSettled`, that item only, and the
    rest still run), a call or the source of `stream.Map` and `MapUnordered`, and the source
    of `stream.Batch`. JavaScript has no counterpart.

## Not covered

- Parity compares 6,057 recorded calls. 282 are left out: 156 recorded invalid calls with
  arguments the Go API cannot express, and 126 that show the fixed upstream bugs.
- Timelines are recorded on a fake clock. Events of the same instant are compared as a set,
  so their order is not checked.
- In `stream.Map`, what the reader still pulls in the instant the consumer stops is not
  compared, and the time of a failure in `parallel` is not recorded.
- Fuzzed timings are whole milliseconds chosen so that a cancellation or a deadline never
  ties with another timer. Behaviour at exact ties is covered only by the recorded cases.
- Real clocks, scheduler load and calls from inside a callback are only partly exercised.
