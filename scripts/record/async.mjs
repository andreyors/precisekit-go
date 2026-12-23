// Records the timelines precisekit produces for retries, timers, limiters, the circuit
// breaker, polling, caches and streams. A fake clock replaces setTimeout and Date.now, so a
// recording does not depend on the speed of the machine. Times are microseconds from the
// start of a scenario; events of one instant are sorted, since their order is not promised.
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { pk, record, recordAsync, save } from "./lib.mjs";

const realImmediate = setImmediate;
const flush = () => new Promise((resolve) => realImmediate(resolve));
const BASE = 1_000_000_000; // microseconds; throttle treats a clock at zero as "never called"
let now = BASE;
let timers = [];
let sequence = 0;
let events = [];

const schedule = (at, fn) => {
  const timer = { at, sequence: sequence++, fn };
  timers.push(timer);
  return timer;
};
globalThis.setTimeout = (fn, ms) => {
  let delay = Number(ms);
  if (!(delay >= 1 && delay <= 2147483647)) delay = 1; // as Node does
  return schedule(now + Math.trunc(delay) * 1000, fn); // Node drops the fraction
};
globalThis.clearTimeout = (timer) => {
  timers = timers.filter((t) => t !== timer);
};
Date.now = () => Math.floor(now / 1000); // whole milliseconds, as the real one

const log = (text) => events.push(`${String(now - BASE).padStart(12, "0")} ${text}`);
const at = (us, fn) => schedule(BASE + us, fn);
const sleep = (us) => new Promise((resolve) => schedule(now + us, resolve));
const code = (e) => (typeof e?.code === "string" ? e.code : (e?.name ?? String(e)));

async function trace(setUp, spec) {
  now = BASE;
  timers = [];
  events = [];
  setUp(spec);
  await flush();
  while (timers.length) {
    timers.sort((a, b) => a.at - b.at || a.sequence - b.sequence);
    const timer = timers.shift();
    now = timer.at;
    timer.fn();
    await flush();
  }
  return events.sort();
}

// A seeded generator, so that a run records the same scenarios again.
let seed = 0x2f6e2b1;
const random = () => {
  seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
  return seed / 2 ** 32;
};
const int = (lo, hi) => lo + Math.floor(random() * (hi - lo + 1));
const chance = (p) => random() < p;
const list = (n, f) => Array.from({ length: n }, (_, i) => f(i));
// Distinct microsecond offsets keep timers of different origin from ever firing together.
const arrivals = (n, spread) => list(n, () => int(0, spread)).sort((a, b) => a - b).map((ms, i) => ms * 1000 + i + 1);

async function scenarios(name, count, make, setUp) {
  for (let i = 0; i < count; i++) {
    const spec = make(i);
    await recordAsync(name, (s) => trace(setUp, s), spec);
  }
}

await scenarios(
  "retry",
  300,
  () => ({
    retries: int(-1, 4),
    delay: chance(0.5) ? int(0, 5) * 10 : -1,
    factor: int(1, 3),
    outcomes: list(6, () => ({ us: int(0, 20) * 1000 + 1, ok: chance(0.3), abort: chance(0.05) })),
    stopAt: chance(0.2) ? int(0, 3) : -1,
    abortAt: chance(0.3) ? int(0, 150) * 1000 + 500 : 0,
  }),
  (s) => {
    const controller = new AbortController();
    if (s.abortAt) at(s.abortAt, () => controller.abort());
    let attempt = 0;
    pk.withRetry(
      async () => {
        const i = attempt++;
        const o = s.outcomes[i % s.outcomes.length];
        log(`attempt ${i}`);
        await sleep(o.us);
        if (o.abort) throw new DOMException("x", "AbortError");
        if (!o.ok) throw new Error(`fail ${i}`);
        return i;
      },
      {
        retryCount: s.retries,
        delay: s.delay >= 0 ? s.delay : pk.createBackoffDelay({ baseMs: 10, maxMs: 50, factor: s.factor }),
        shouldRetry: ({ count }) => count !== s.stopAt,
        signal: controller.signal,
      },
    ).then(
      (v) => log(`ok ${v}`),
      (e) => log(`error ${e.message.startsWith("fail") ? e.message : "AbortError"}`),
    );
  },
);

// Backoff delays in whole nanoseconds, the precision of a Go duration.
const backoff = (baseMs, maxMs, factor, jitter, sample, count) =>
  Math.trunc(pk.createBackoffDelay({ baseMs, maxMs, factor, jitter, random: () => sample })({ count }) * 1e6);
for (const jitter of ["none", "full", "equal", "other"]) {
  for (const [base, max, factor, sample, count] of [
    [100, 30000, 2, 0, 0], [100, 30000, 2, 0.5, 3], [100, 1000, 2, 0.999999, 10], [0, 1000, 2, 0.5, 2000],
    [100, 30000, 2, 0.5, 5000], [1, 1, 1, 0.3, 7], [-1, 10, 2, 0, 0], [1, -1, 2, 0, 0], [1, 10, 0.5, 0, 0],
    [1, 10, NaN, 0, 0], [1, 10, Infinity, 0, 0], [1, 10, 2, 1, 1], [1, 10, 2, -0.5, 1], [1, 10, 2, NaN, 1], [1, 10, 2, 0.5, -1],
  ]) record("backoff", backoff, base, max, factor, jitter, sample, count);
}
for (let i = 0; i < 400; i++) {
  record("backoff", backoff, int(0, 500), int(0, 60000), 1 + int(0, 30) / 10, ["none", "full", "equal"][i % 3], random(), int(0, 40));
}

await scenarios(
  "wait",
  60,
  (i) => ({ us: i < 3 ? [0, 1000, 2147483648000][i] : int(0, 50) * 1000, abortAt: i % 2 ? int(0, 60) * 1000 + 500 : 0 }),
  (s) => {
    const controller = new AbortController();
    if (s.abortAt) at(s.abortAt, () => controller.abort());
    pk.wait(s.us / 1000, { signal: controller.signal }).then(() => log("done"), (e) => log(`error ${code(e)}`));
  },
);

await scenarios(
  "timeout",
  200,
  (i) => ({
    ms: i === 0 ? 2147483648 : i === 1 ? 0 : int(0, 40),
    us: int(0, 50) * 1000 + 300,
    ok: chance(0.6),
    abortAt: chance(0.3) ? int(0, 50) * 1000 + 600 : 0,
  }),
  (s) => {
    const controller = new AbortController();
    if (s.abortAt) at(s.abortAt, () => controller.abort());
    const work = sleep(s.us).then(() => {
      if (!s.ok) throw new Error("failed");
      return "value";
    });
    pk.withTimeout(work, s.ms, { signal: controller.signal }).then(
      (v) => log(`ok ${v}`),
      (e) => log(`error ${e.message === "failed" ? "failed" : code(e)}`),
    );
  },
);

const burst = () => {
  const times = arrivals(int(1, 8), 200);
  return times.map((us, i) => {
    const p = random();
    return { us, op: p < 0.8 ? "call" : p < 0.9 ? "cancel" : "flush", arg: i };
  });
};
for (const name of ["debounce", "throttle"]) {
  await scenarios(
    name,
    400,
    () => ({ wait: int(0, 6) * 10, leading: chance(0.5), trailing: chance(0.7), ops: burst() }),
    (s) => {
      const limited = pk[name]((x) => (log(`run ${x}`), x), s.wait, { leading: s.leading, trailing: s.trailing });
      for (const { us, op, arg } of s.ops) {
        at(us, () => {
          if (op === "cancel") limited.cancel();
          else if (op === "flush" && name === "debounce") log(`flush ${arg} = ${limited.flush()}`);
          else log(`call ${arg} = ${limited(arg)}`);
        });
      }
    },
  );
}

const tasks = (n, spread) =>
  arrivals(n, spread).map((us) => ({ us, run: int(0, 6) * 10000, fail: chance(0.2), abortAt: chance(0.15) ? int(0, spread + 40) * 1000 + 700 : 0 }));

// queued drives a limiter: call(task, work, signal) is its way to run work.
const queued = (s, call, state, clear) => {
  s.tasks.forEach((task, i) => {
    const controller = new AbortController();
    if (task.abortAt) at(task.abortAt + i, () => controller.abort());
    at(task.us, () => {
      call(
        task,
        async () => {
          log(`start ${i}`);
          await sleep(task.run);
          if (task.fail) throw new Error("failed");
        },
        controller.signal,
      ).then(
        () => log(`done ${i}`),
        (e) => log(`error ${i} ${e.message === "failed" ? "failed" : code(e)}`),
      );
      log(`arrive ${i} ${state()}`);
    });
  });
  if (s.clearAt) at(s.clearAt, () => log(`clear ${clear()}`));
};
const clearAt = (spread) => (chance(0.15) ? int(0, spread) * 1000 + 900 : 0);

await scenarios(
  "concurrency",
  300,
  () => ({ limit: int(1, 4), tasks: tasks(int(1, 10), 60), clearAt: clearAt(100) }),
  (s) => {
    const limiter = pk.createConcurrencyLimiter(s.limit);
    queued(s, (_, work, signal) => limiter(work, { signal }), () => `${limiter.activeCount} ${limiter.pendingCount}`, () => limiter.clear());
  },
);

await scenarios(
  "rate",
  300,
  () => ({ limit: int(1, 3), window: int(1, 6) * 10, queue: chance(0.3) ? int(0, 3) : -1, tasks: tasks(int(1, 10), 100), clearAt: clearAt(200) }),
  (s) => {
    const limiter = pk.createRateLimiter({ limit: s.limit, windowMs: s.window, ...(s.queue >= 0 && { maxQueue: s.queue }) });
    queued(s, (_, work, signal) => limiter(work, { signal }), () => `${limiter.pendingCount} ${limiter.remainingCount}`, () => limiter.clear());
  },
);

await scenarios(
  "bucket",
  300,
  () => {
    const capacity = int(1, 5);
    return {
      capacity,
      refill: int(1, 4),
      interval: int(1, 5) * 10,
      initial: int(0, capacity),
      queue: chance(0.3) ? int(0, 3) : -1,
      tasks: tasks(int(1, 10), 100).map((t) => ({ ...t, cost: int(1, capacity), tried: chance(0.2) })),
      clearAt: clearAt(200),
    };
  },
  (s) => {
    const bucket = pk.createTokenBucket({
      capacity: s.capacity, refillTokens: s.refill, refillIntervalMs: s.interval, initialTokens: s.initial,
      ...(s.queue >= 0 && { maxQueue: s.queue }),
    });
    const state = () => `${bucket.pendingCount} ${bucket.availableTokens.toFixed(6)}`;
    queued(
      s,
      (task, work, signal) => {
        if (task.tried && bucket.tryAcquire(task.cost)) return work();
        return bucket(work, { cost: task.cost, signal });
      },
      state,
      () => bucket.clear(),
    );
  },
);

await scenarios(
  "breaker",
  400,
  () => ({
    failures: int(1, 3),
    reset: int(1, 6) * 10,
    successes: int(1, 3),
    probes: int(1, 3),
    ops: arrivals(int(1, 14), 250).map((us) => {
      const p = random();
      const op = p < 0.75 ? "call" : p < 0.82 ? "trip" : p < 0.89 ? "reset" : "look";
      return { us, op, run: int(0, 4) * 10000, outcome: chance(0.5) ? "ok" : chance(0.85) ? "fail" : "abort" };
    }),
  }),
  (s) => {
    const breaker = pk.createCircuitBreaker({
      failureThreshold: s.failures, resetTimeoutMs: s.reset, successThreshold: s.successes, halfOpenMaxCalls: s.probes,
      onStateChange: ({ from, to }) => log(`change ${from} ${to}`),
    });
    const look = () => {
      const { state, failureCount, successCount, nextAttemptAt } = breaker.getSnapshot();
      return `${state} ${failureCount} ${successCount} ${nextAttemptAt === null ? 0 : Math.round(nextAttemptAt * 1000) - BASE}`;
    };
    s.ops.forEach(({ us, op, run, outcome }, i) => {
      at(us, () => {
        if (op === "trip") breaker.trip();
        else if (op === "reset") breaker.reset();
        else if (op === "call") {
          breaker(async () => {
            log(`start ${i}`);
            await sleep(run);
            if (outcome === "abort") throw new DOMException("x", "AbortError");
            if (outcome === "fail") throw new Error("failed");
          }).then(
            () => log(`done ${i} ${look()}`),
            (e) => log(`error ${i} ${e.message === "failed" ? "failed" : code(e)}`),
          );
          return;
        }
        log(`look ${i} ${look()}`);
      });
    });
  },
);

await scenarios(
  "poll",
  400,
  () => ({
    interval: int(0, 4) * 10,
    grow: chance(0.3),
    timeout: chance(0.6) ? int(1, 120) : 0,
    max: chance(0.4) ? int(1, 5) : 0,
    attempts: list(8, () => ({ us: chance(0.3) ? 0 : int(0, 30) * 1000 + 1, done: chance(0.15), fail: chance(0.05) })),
    abortAt: chance(0.2) ? int(0, 100) * 1000 + 500 : 0,
  }),
  (s) => {
    const controller = new AbortController();
    if (s.abortAt) at(s.abortAt, () => controller.abort());
    pk.pollUntil(
      async ({ attempt }) => {
        const a = s.attempts[attempt % s.attempts.length];
        log(`attempt ${attempt}`);
        if (a.us) await sleep(a.us);
        if (a.fail || attempt > 20) throw new Error("failed");
        return a.done ? `value ${attempt}` : "";
      },
      {
        intervalMs: s.grow ? ({ attempt }) => s.interval * (attempt + 1) : s.interval,
        ...(s.timeout && { timeoutMs: s.timeout }),
        ...(s.max && { maxAttempts: s.max }),
        signal: controller.signal,
      },
    ).then(
      (v) => log(`ok ${v}`),
      (e) => log(`error ${e.message === "failed" ? "failed" : code(e)}`),
    );
  },
);

const lookups = (extra) =>
  arrivals(int(1, 14), 120).map((us) => {
    const p = random();
    return { us, op: p < 0.85 ? "get" : p < 0.95 ? extra : "clear", key: "abcd"[int(0, 3)], run: int(0, 3) * 10000, fail: chance(0.2) };
  });
const loads = (s, get, size, drop, clear) => {
  s.ops.forEach(({ us, op, key, run, fail }, i) => {
    at(us, () => {
      if (op === "delete") log(`delete ${i} ${drop(key)}`);
      else if (op === "clear") clear();
      else {
        get(key, async () => {
          log(`load ${i} ${key}`);
          await sleep(run);
          if (fail) throw new Error("failed");
          return i;
        }).then((v) => log(`got ${i} ${v}`), () => log(`error ${i}`));
      }
      log(`size ${i} ${size()}`);
    });
  });
};

await scenarios(
  "asyncCache",
  300,
  () => ({ max: chance(0.7) ? int(1, 3) : 0, ttl: chance(0.7) ? int(1, 8) * 10 : 0, ops: lookups("delete") }),
  (s) => {
    let load;
    const cached = pk.memoizeAsync((key) => load(), { ...(s.max && { maxSize: s.max }), ...(s.ttl && { ttlMs: s.ttl }) });
    loads(s, (key, fn) => ((load = fn), cached(key)), () => cached.size, (key) => cached.delete(key), () => cached.clear());
  },
);

await scenarios(
  "dedupe",
  200,
  () => ({ ops: lookups("get") }),
  (s) => {
    let load;
    const shared = pk.dedupeAsync((key) => load());
    loads(s, (key, fn) => ((load = fn), shared(key)), () => shared.inFlightCount, null, () => shared.clear());
  },
);

// memoize: a key per step; a negative key makes the load fail, "clear" empties the cache.
const memoized = (max, keys) => {
  let calls = 0;
  const memo = pk.memoize((key) => {
    if (key < 0) throw new Error("failed");
    return ++calls;
  }, max ? { maxSize: max } : {});
  return keys.map((key) => {
    try {
      if (key === 0) return (memo.clear(), `cleared ${memo.cache.size}`);
      return `${memo(key)} ${memo.cache.size}`;
    } catch {
      return "failed";
    }
  });
};
for (let i = 0; i < 300; i++) record("memo", memoized, int(0, 3), list(int(1, 20), () => int(-1, 6)));

// The mapping functions: which items run when, and what comes out. The time of a failure is
// not recorded: the port waits for the running calls before it returns.
for (const name of ["mapConcurrent", "mapSettled", "batch"]) {
  await scenarios(
    name,
    250,
    () => ({
      limit: int(1, 4),
      size: int(1, 4),
      items: list(int(0, 9), (i) => ({ us: int(0, 5) * 10000 + i + 1, fail: chance(0.12) })),
      abortAt: chance(0.2) ? int(0, 100) * 1000 + 500 : 0,
    }),
    (s) => {
      const controller = new AbortController();
      if (s.abortAt) at(s.abortAt, () => controller.abort());
      const work = async (i, items) => {
        log(`start ${i}`);
        await sleep(items[0].us);
        log(`end ${i}`);
        if (items.some((x) => x.fail)) throw new Error(`failed ${i}`);
        return i;
      };
      const options = { concurrency: s.limit, signal: controller.signal };
      let batch = 0;
      const promise =
        name === "batch"
          ? pk.batchAsync(s.items, (part) => work(batch++, part), { batchSize: s.size, ...options })
          : (name === "mapSettled" ? pk.mapSettledConcurrent : pk.mapConcurrent)(s.items, (item, i) => work(i, [item]), options);
      const outcome = (text) => events.push(`result ${text}`);
      promise.then(
        (values) => outcome(values.map((v) => (name !== "mapSettled" ? v : v.status === "fulfilled" ? v.value : v.reason.message)).join(",")),
        (e) => outcome(e.message.startsWith("failed") ? e.message : "AbortError"),
      );
    },
  );
}

await scenarios(
  "mapStream",
  500,
  () => ({
    limit: int(1, 4),
    ordered: chance(0.5),
    items: list(int(0, 8), (i) => ({ wait: chance(0.6) ? 0 : int(1, 3) * 10000 + 100, us: int(0, 5) * 10000 + int(1, 40) * 97 + i + 1, fail: chance(0.1) })),
    sourceFails: chance(0.15),
    consume: chance(0.5) ? 0 : int(1, 3) * 10000 + 50,
    stopAfter: chance(0.15) ? int(1, 4) : 0,
    abortAt: chance(0.2) ? int(0, 100) * 1000 + 500 : 0,
  }),
  (s) => {
    const controller = new AbortController();
    if (s.abortAt) at(s.abortAt, () => controller.abort());
    async function* source() {
      for (let i = 0; i < s.items.length; i++) {
        if (s.items[i].wait) await sleep(s.items[i].wait);
        log(`pull ${i}`);
        yield i;
      }
      if (s.sourceFails) {
        // A later instant: how a failure and the results ready in the same instant are
        // ordered depends on the microtasks of the original.
        await sleep(10_200);
        throw new Error("source");
      }
    }
    let stopped = "";
    (async () => {
      let n = 0;
      for await (const v of pk.mapAsyncIterable(
        source(),
        async (i) => {
          log(`start ${i}`);
          await sleep(s.items[i].us);
          if (s.items[i].fail) throw new Error(`failed ${i}`);
          return i;
        },
        { concurrency: s.limit, ordered: s.ordered, signal: controller.signal },
      )) {
        log(`yield ${n++} ${v}`);
        if (n === s.stopAfter) {
          stopped = String(now - BASE).padStart(12, "0");
          break;
        }
        if (s.consume) await sleep(s.consume);
      }
    })().then(
      () => {
        // What the reader still does in the instant in which the consumer stops depends on
        // the microtasks of the original, so it is not compared.
        if (stopped) events = events.filter((e) => !e.startsWith(`${stopped} pull`) && !e.startsWith(`${stopped} start`));
        log("end");
      },
      (e) => log(`error ${e.message.startsWith("failed") || e.message === "source" ? e.message : "AbortError"}`),
    );
  },
);

const batches = async (items, size, fails) => {
  async function* source() {
    yield* items;
    if (fails) throw Object.assign(new Error("source"), { code: "ERR_INVALID_FORMAT" });
  }
  const seen = [];
  try {
    for await (const batch of pk.batchAsyncIterable(source(), { batchSize: size })) seen.push(batch.join(","));
  } catch {
    seen.push("error");
  }
  return seen;
};
for (let i = 0; i < 300; i++) {
  await recordAsync("batchStream", batches, list(int(0, 12), () => int(0, 9)), int(1, 5), chance(0.2));
}

// What each constructor or call rejects.
const invalid = async (kind, a, b) => {
  const nothing = () => {};
  switch (kind) {
    case "concurrency": pk.createConcurrencyLimiter(a); break;
    case "map": await pk.mapConcurrent([], nothing, { concurrency: a }); break;
    case "mapSettled": await pk.mapSettledConcurrent([], nothing, { concurrency: a }); break;
    case "batch": await pk.batchAsync([], nothing, { batchSize: a, concurrency: b }); break;
    case "mapStream": pk.mapAsyncIterable([], nothing, { concurrency: a }); break;
    case "batchStream": pk.batchAsyncIterable([], { batchSize: a }); break;
    case "rate": pk.createRateLimiter({ limit: a, windowMs: b }); break;
    case "rateQueue": pk.createRateLimiter({ limit: 1, windowMs: 1, maxQueue: a }); break;
    case "bucket": pk.createTokenBucket({ capacity: a, refillTokens: b, refillIntervalMs: 1 }); break;
    case "bucketInterval": pk.createTokenBucket({ capacity: 1, refillTokens: 1, refillIntervalMs: a }); break;
    case "bucketInitial": pk.createTokenBucket({ capacity: a, refillTokens: 1, refillIntervalMs: 1, initialTokens: b }); break;
    case "bucketQueue": pk.createTokenBucket({ capacity: 1, refillTokens: 1, refillIntervalMs: 1, maxQueue: a }); break;
    case "cost": pk.createTokenBucket({ capacity: a, refillTokens: 1, refillIntervalMs: 1 }).tryAcquire(b); break;
    case "failures": pk.createCircuitBreaker({ failureThreshold: a }); break;
    case "reset": pk.createCircuitBreaker({ resetTimeoutMs: a }); break;
    case "successes": pk.createCircuitBreaker({ successThreshold: a }); break;
    case "probes": pk.createCircuitBreaker({ halfOpenMaxCalls: a }); break;
    case "memo": pk.memoize(nothing, { maxSize: a }); break;
    case "asyncCache": pk.memoizeAsync(nothing, { maxSize: a, ttlMs: b }); break;
    case "poll": await pk.pollUntil(() => true, { timeoutMs: a, maxAttempts: b }); break;
    case "interval": await pk.pollUntil(() => false, { intervalMs: a, maxAttempts: 2 }); break;
    case "debounce": pk.debounce(nothing, a); break;
    case "throttle": pk.throttle(nothing, a); break;
    case "wait": await pk.wait(a); break;
    case "timeout": await pk.withTimeout(Promise.resolve(), a); break;
    default: throw new Error(kind);
  }
  return "accepted";
};
// Nothing drives the fake clock here: a timer of an accepted call fires at once.
globalThis.setTimeout = (fn, ms) => realImmediate(() => ((now += 1000 * (Number(ms) || 1)), fn()));
globalThis.clearTimeout = clearImmediate;
const numbers = [-1, 0, 0.5, 1, 2, NaN, Infinity];
for (const kind of ["concurrency", "map", "mapSettled", "mapStream", "batchStream", "rateQueue", "bucketInterval", "bucketQueue", "failures", "reset", "successes", "probes", "memo", "interval", "debounce", "throttle", "wait", "timeout"]) {
  for (const a of numbers) await recordAsync("invalid", invalid, kind, a, 1);
}
for (const kind of ["batch", "rate", "bucket", "bucketInitial", "cost", "asyncCache", "poll"]) {
  for (const a of numbers) for (const b of numbers) await recordAsync("invalid", invalid, kind, a, b);
}

// One file for each Go package. "invalid" lines go by their first argument.
const packages = {
  timing: ["wait timeout debounce throttle", "debounce throttle wait timeout"],
  retry: ["retry backoff", ""],
  breaker: ["breaker", "failures reset successes probes"],
  limit: ["concurrency rate bucket", "concurrency rate rateQueue bucket bucketInterval bucketInitial bucketQueue cost"],
  poll: ["poll", "poll interval"],
  memo: ["asyncCache dedupe memo", "memo asyncCache"],
  parallel: ["mapConcurrent mapSettled batch", "map mapSettled batch"],
  stream: ["mapStream batchStream", "mapStream batchStream"],
};
const whole = "parity.jsonl.tmp";
save(whole);
const root = resolve(import.meta.dirname, "../..");
const [meta, ...calls] = readFileSync(resolve(root, whole), "utf8").trimEnd().split("\n");
for (const [name, [own, kinds]] of Object.entries(packages)) {
  const mine = calls.filter((line) => {
    const { fn, args } = JSON.parse(line);
    return fn === "invalid" ? kinds.split(" ").includes(args[0]) : own.split(" ").includes(fn);
  });
  const dir = resolve(root, name, "testdata/parity");
  mkdirSync(dir, { recursive: true });
  writeFileSync(resolve(dir, "async.jsonl"), [meta, ...mine].join("\n") + "\n");
  console.log(`${mine.length} calls -> ${name}`);
}
rmSync(resolve(root, whole));
