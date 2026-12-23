// Records precisekit's decimal, math and number-conversion functions for packages decimal and
// numeric. Inputs are the literal arguments found in upstream's tests, hand-picked edges and
// seeded random cases. Decimal's methods are not exported by the package, so they are bundled
// from upstream's source with the clone's own esbuild.
import { createRequire } from "node:module";
import { createHash } from "node:crypto";
import { mkdtempSync, readFileSync, readdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { pk, record as save1, save } from "./lib.mjs";

const upstream = process.env.PRECISEKIT;
const require = createRequire(resolve(upstream, "package.json"));
const bundleDir = mkdtempSync(join(tmpdir(), "precisekit-"));
require("esbuild").buildSync({
  entryPoints: [resolve(upstream, "src/utils/decimal.ts")],
  outfile: join(bundleDir, "decimal.cjs"),
  bundle: true,
  format: "cjs",
});
const { Decimal } = require(join(bundleDir, "decimal.cjs"));
rmSync(bundleDir, { recursive: true });

// Seeded random numbers (mulberry32), so a rerun records the same calls.
let state = 0x6867b6a;
const random = () => {
  state = (state + 0x6d2b79f5) | 0;
  let t = Math.imul(state ^ (state >>> 15), 1 | state);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const below = (n) => Math.floor(random() * n);
const pick = (list) => list[below(list.length)];
const digits = (n) => Array.from({ length: n }, () => below(10)).join("");

const text = () => {
  if (random() < 0.08) return pick(["0", "-0", "1", "-1", "0.5", "-0.5", "2.5", "1.005", "100", "0.1"]);
  const sign = pick(["", "", "-", "+"]);
  const whole = pick([digits(1 + below(3)), digits(1 + below(20)), digits(1 + below(45)), "0"]);
  const fraction = pick(["", "", "." + digits(1 + below(4)), "." + digits(1 + below(30)), ".", "." + "0".repeat(below(12)) + digits(2)]);
  const exponent = random() < 0.15 ? pick(["e", "E"]) + pick(["", "-", "+"]) + below(40) : "";
  return sign + (random() < 0.05 ? "" : whole) + fraction + exponent;
};
const float = () =>
  pick([
    () => below(2000) - 1000,
    () => (below(2_000_000) - 1_000_000) / 100,
    () => (random() - 0.5) * 10 ** (below(50) - 20),
    () => Number.MAX_SAFE_INTEGER - below(3),
    () => -(2 ** (50 + below(10))),
    () => pick([0, -0, 0.1, 0.2, 0.3, 1.005, 1e308, -1e308, 5e-324, 1.7976931348623157e308, 1e21, 1e-7, 2 ** 53, 1 / 3]),
  ])();
const big = () => (random() < 0.5 ? -1n : 1n) * BigInt(digits(pick([1, 3, 18, 40, 120])) || "0");
const anyValue = () => pick([text, text, float, big])();
const BAD = [NaN, Infinity, -Infinity, "", " ", "abc", "1,5", " 1", "1 ", "0x10", "1e", "e5", ".", "+", "-", "--1", "1.2.3", "١", "1_000", "Infinity", "NaN", "1e+", "5-"];
const HUGE = [
  "1e300000", "-1e300000", "9.9e300000", "1e300001", "1e-300000", "1e-300001", "0.1e-300000", "10e300000",
  "0e999999999999999999999", "1e999999999999999999999", "1e-999999999999999999999", "-0.0", "-0e5", "+0", "007", "1.", ".5", "-.5e-3",
  "000000000000000000000000000001.5000000000000000000000000",
];

// Literal calls in upstream's tests.
const testSources = readdirSync(resolve(upstream, "src/__tests__")).map((f) => readFileSync(resolve(upstream, "src/__tests__", f), "utf8"));
function fromTests(name) {
  const calls = [];
  const seen = new Set();
  for (const source of testSources) {
    for (const match of source.matchAll(new RegExp(`(?<![\\w.])${name}\\(`, "g"))) {
      let depth = 1;
      let i = match.index + match[0].length;
      for (; i < source.length && depth > 0; i++) {
        if ("([{".includes(source[i])) depth++;
        else if (")]}".includes(source[i])) depth--;
      }
      const inside = source.slice(match.index + match[0].length, i - 1).replace(/ as [\w[\] |]+/g, "");
      if (seen.has(inside) || inside.length > 400) continue;
      seen.add(inside);
      try {
        calls.push(new Function(`"use strict"; return [${inside}];`)());
      } catch {
        // not a literal call
      }
    }
  }
  return calls;
}

// Results of hundreds of thousands of digits are stored as their length and hash.
const digest = (v) => ((typeof v === "string" || typeof v === "bigint") && String(v).length > 2000 ? { digits: String(v).length, sha256: createHash("sha256").update(String(v)).digest("hex") } : v);
const record = (name, fn, ...args) => save1(name, (...a) => digest(fn(...a)), ...args);

// A call whose arguments are too long to store is not recorded.
const short = (v) => (typeof v === "string" || typeof v === "bigint" ? String(v).length < 2000 : Array.isArray(v) ? v.length < 200 && v.every(short) : true);
const plain = (v) => v === null || ["string", "number", "bigint", "boolean", "undefined"].includes(typeof v) || (Array.isArray(v) ? v.every(plain) : Object.getPrototypeOf(v) === Object.prototype && Object.values(v).every(plain));
function tested(name, fn = pk[name]) {
  for (const args of fromTests(name)) if (args.every(plain) && args.every(short)) record(name, fn, ...args);
}
function many(name, n, gen, fn = pk[name]) {
  for (let i = 0; i < n; i++) record(name, fn, ...gen(i));
}
function each(name, list, fn = pk[name]) {
  for (const args of list) record(name, fn, ...args);
}

const precision = () => pick([undefined, undefined, 1, 2, 5, 40, 60]);
const withPrecision = (args) => {
  const p = precision();
  return p === undefined ? args : [...args, { precision: p }];
};
const pair = () => {
  const kind = below(6);
  if (kind === 0) return [float(), float()];
  if (kind === 1) return [big(), big()];
  if (kind === 2) return [pick(BAD), anyValue()];
  if (kind === 3) return [anyValue(), pick(BAD)];
  return [anyValue(), anyValue()];
};
const edgePairs = [
  [0.1, 0.2], [0.3, 0.1], [0.1, 3], [-0, -0], [-0, 0], [0, -0], [5, 0], [5, -0], ["5", "-0"], [5n, 0n], [-6, 3], [-6n, 3n], ["-6", "3"], ["-0", "-0"], ["-0", "0"],
  [1e308, 1e308], [1e-200, 1e-200], [1e200, 1e200], [5e-324, 2], [Number.MAX_SAFE_INTEGER, 1], [Number.MAX_SAFE_INTEGER, 2], [123456, 1], [123456, 2],
  ["1e-300000", "0.1"], ["1e300000", "10"], ["1e300000", "1e300000"], ["1e-300000", "1e-300000"], ["1e-300000", "-0.9e-300000"], ["9e300000", "9e300000"],
];

for (const name of ["summary", "subtract", "multiply", "modulo", "compareNumbers"]) {
  tested(name);
  each(name, edgePairs);
  many(name, 500, pair);
}
tested("divide");
each("divide", edgePairs);
each("divide", [[1, 3, { precision: 0 }], [1, 3, { precision: 10001 }], [1, 3, { precision: 10000 }], [1, 3, { precision: 1.5 }], ["1", "3", { precision: -1 }], [1, 8, {}], ["1e-300000", "1e10"], ["1e300000", "1e-10"]]);
many("divide", 600, () => withPrecision(pair()));
// Every rounding mode of the method money uses.
for (let mode = 0; mode <= 6; mode++) {
  const quo = (a, b, p, m) => new Decimal(a).div(b, p, m).toFixed();
  each("quo", [["1", "3", 5, mode], ["-1", "3", 5, mode], ["25", "10", 1, mode], ["-25", "10", 1, mode], ["35", "10", 1, mode], ["0", "7", 3, mode], ["-0", "7", 3, mode], ["1", "8", 2, mode], ["250001", "100000", 1, mode]], quo);
  many("quo", 100, () => [plainText(), nonZeroText(), 1 + below(pick([3, 12, 45])), mode], quo);
}
function plainText() {
  return `${pick(["", "-"])}${digits(1 + below(24))}${pick(["", "." + digits(1 + below(10))])}`;
}
function nonZeroText() {
  const v = plainText();
  return /[1-9]/.test(v) ? v : pick(["3", "-7", "8", "0.125"]);
}

const MODES = ["half-up", "half-down", "half-even", "up", "down", "ceil", "floor"];
tested("round");
for (const mode of MODES) {
  each("round", ["2.5", "-2.5", "3.5", "1.45", "-1.45", "0.005", "-0.005", "0.0001", "-0.0001", "-0", "0", "99.995", "2.50001", "1234.5"].flatMap((v) => [[v, 0, mode], [v, 1, mode], [v, 2, mode]]));
  each("round", [[2.5, 0, mode], [-2.5, 0, mode], [1.005, 2, mode], [-0.001, 2, mode], [5n, 2, mode]]);
}
each("round", [["1.5"], [1.5], ["1", -1], ["1", 300001], ["1", 1.5], ["1", 2, "nearest"], ["1", 2, "toString"], ["abc", 2], [NaN], [1n << 996578n, 0], ["9".repeat(5) + ".5", 0], ["1e-300000", 300000, "up"], ["0.5", 300000]]);
many("round", 800, () => [pick([text, float, big, () => pick(BAD)])(), below(pick([1, 3, 12, 40])), pick(MODES)]);

const integerText = () => pick([String(below(21) - 10), String(below(200) - 100), "1", "-1", "0"]);
const powerPair = () =>
  pick([
    () => [below(21) - 10, below(41) - 20],
    () => [(below(400) - 200) / 8, below(25) - 12],
    () => [BigInt(below(2001) - 1000), BigInt(below(60) - 3)],
    () => [plainText(), integerText()],
    () => [plainText(), pick(["100", "-100", "1000", "257", "64"])],
    () => [pick(["1.0000000001", "0.9999999999", "-1.00001", "1.000000000000000000001", "3", "1.05"]), pick(["1000", "-1000", "4096", "360", "-360", "100000"])],
    () => [anyValue(), pick(["0", "1", "2", "-2", "3", "0.5", "1.5", "-1.5"])],
  ])();
tested("power");
each("power", [
  [0, 0], [0, 5], [0, -1], ["-0", 3], ["-0", 4], [1, 1e9], [-1, 1e9], [-1, 1e9 + 1], [-1n, 3n], [2n, -1n], ["2", "-1"], [2, 0.5], [2, -2], [10n, 299999n], [10n, 300000n], [2n, 996577n], [2n, 996578n],
  [10, 400], [10, -400], ["10", "300001"], ["10", "-300001"], ["0.1", "300001"], ["0.1", "-300001"], ["2", "1000000000"], ["0.5", "1000000000"], [2, 1023], [2, 1024], [2, -1074], [2, -1075], [1e-200, 2],
  ["1.0000000000000000000000001", "1e400"], ["1.0000000000000000000000001", "1e30"], ["1.000000000000000000000001", "100000000000000000000"], ["1.5", "3", { precision: 2 }], ["2.5", "2", { precision: 2 }], ["15", "2", { precision: 1 }], [15, 2, { precision: 1 }],
  ["0.5", "-996000"], ["1.5", "-1000"], ["123.456", "-7", { precision: 5 }], [abcPrecision(), 2, { precision: 0 }],
]);
function abcPrecision() {
  return "1.5";
}
many("power", 900, () => withPrecision(powerPair()));
// Method-level powers with precision, as money uses them.
many("pow", 250, () => [`${pick(["1.", "0.", "-1."])}${digits(1 + below(14))}`, below(pick([10, 100, 1200])), pick([1, 3, 10, 40, 80])], (b, n, p) => new Decimal(b).pow(n, p).toFixed());
many("pow", 150, () => [plainText(), below(40) - 10, pick([1, 3, 10, 40])], (b, n, p) => new Decimal(b).pow(n, p).toFixed());
many("pow", 100, () => [plainText(), below(30), undefined], (b, n) => new Decimal(b).pow(n).toFixed());
each("pow", [["2", -1, undefined], ["0", -1, 5], ["-0", -3, 5], ["0", 0, 5], ["-0", 3, 5]], (b, n, p) => new Decimal(b).pow(n, p).toFixed());

tested("sqrt");
each("sqrt", [[0], [-0], ["-0"], [0n], [-1], ["-1e-30"], [4], [2], ["2", { precision: 10 }], [2n, { precision: 1 }], ["1e300000"], ["1e-300000"], ["1e-299999"], ["99999999999999999999999999", { precision: 3 }], ["1.00000000000000000000000000000000000000000001", { precision: 5 }], ["x"], [4, { precision: 0 }], ["6.25", { precision: 1 }], ["12.25", { precision: 2 }]]);
many("sqrt", 700, () => withPrecision([pick([text, text, () => text().replace("-", ""), () => Math.abs(float()), () => BigInt(digits(1 + below(60))) ** 2n, () => pick(BAD)])()]));

for (const name of ["abs", "sign", "isNumeric", "toDecimalString", "percentToRate", "rateToPercent", "basisPointsToRate", "rateToBasisPoints", "safeToDecimalString"]) {
  tested(name);
  each(name, [...BAD, ...HUGE, 0, -0, 0n, 5e-324, 1.7976931348623157e308, -1e-7, 1e21, 123456789012345.67, (1n << 996578n) - 1n, -(1n << 996578n), 1n << 996578n].filter(short).map((v) => [v]));
  many(name, 300, () => [anyValue()]);
}
// Numbers go through their shortest decimal text, so record plenty of odd doubles.
many("toDecimalString", 600, () => {
  const bytes = new DataView(new ArrayBuffer(8));
  bytes.setUint32(0, below(2 ** 32));
  bytes.setUint32(4, below(2 ** 32));
  return [bytes.getFloat64(0)];
});
// Text to double, with its overflow and underflow errors.
const number = (v) => {
  const d = new Decimal(v).toNumber();
  if (!Number.isFinite(d)) throw Object.assign(new RangeError("over"), { code: "ERR_OVERFLOW" });
  if (d === 0 && !new Decimal(v).isZero()) throw Object.assign(new RangeError("under"), { code: "ERR_UNDERFLOW" });
  return d === 0 ? 0 : d;
};
each("float64", ["1e308", "1.7976931348623157e308", "1.7976931348623159e308", "2e308", "-2e308", "5e-324", "2e-324", "3e-324", "1e-400", "-1e-400", "-0", "0." + "0".repeat(20) + "1", "9007199254740993", "1." + "0".repeat(900) + "1", "0.1000000000000000055511151231257827021181583404541015625", "1" + "0".repeat(1500) + "e-1490", "2.4703282292062327e-324", "2.4703282292062328e-324"].map((v) => [v]), number);
many("float64", 400, () => [`${pick(["", "-"])}${digits(1 + below(30))}e${below(700) - 360}`], number);

tested("percentage");
each("percentage", [[25, 200], ["25", "200"], [1, 0], ["1", "0"], [1n, 0n], [1n, 3n], [0, 5], ["1e-300000", "1e10"], ["1e300000", "1"], [1, 3, { precision: 0 }]]);
many("percentage", 500, () => withPrecision(pair()));
tested("percentageChange");
each("percentageChange", [[100, 125], [0, 1], ["-0", 1], [-50, 25], ["1", "1"], ["1e300000", "-1e300000"], ["1e-300000", "1e-300000"], [1, 3, { precision: 0 }], ["1", "1.000000000000000000000000000000000000000000001"]]);
many("percentageChange", 500, () => withPrecision(pair()));
tested("clamp");
each("clamp", [[5, 1, 3], [0, 1, 3], [2, 1, 3], [2, 3, 1], [-0, -1, 1], [5n, 1n, 3n], [0n, 1n, 3n], [2n, 1n, 3n], [2n, 3n, 1n], ["5", 1, 3n], [1, "x", 3], ["0.50", "0", "1"]]);
many("clamp", 500, () => pick([() => [float(), float(), float()], () => [big(), big(), big()], () => [anyValue(), anyValue(), anyValue()], () => { const [a, b, c] = [anyValue(), anyValue(), anyValue()]; return [c, a, a]; }])());

const list = (gen) => Array.from({ length: below(pick([1, 2, 5, 9, 30])) }, gen);
const numbers = () => [list(pick([float, () => below(100) - 50, () => (below(2000) - 1000) / 10, () => pick([1e308, -1e308, 0.1, -0, 5e-324, 2 ** 53])]))];
const mixed = () => [list(pick([anyValue, text, big, float, () => pick([1, "2", 3n, -0, "-0"])]))];
const badList = [[[1, NaN]], [[Infinity]], [[1, 2, "3"]], [[0.5, 0.25, -Infinity]], [[2 ** 53, 1, NaN]]];
const edgeNumbers = [[[]], [[-0]], [[-0, -0]], [[0.1, 0.2]], [[0.1, 0.2, 0.3]], [[1e308, 1e308, -1e308]], [[1e308, 1e308]], [[5e-324, 5e-324]], [[5e-324, -0]], [[3, 1, 2]], [[4, 1, 3, 2]], [[Number.MAX_SAFE_INTEGER, Number.MAX_SAFE_INTEGER]], [[1, 2, 4]], [[5e-324, 0, 0]]];
for (const name of ["sumValueInArray", "averageValueInArray", "median"]) {
  tested(name);
  each(name, [...edgeNumbers, ...badList]);
  many(name, 350, name === "averageValueInArray" ? () => withPrecision(numbers()) : numbers);
}
const edgeMixed = [...edgeNumbers, [["0.1", "0.2", 10n ** 30n]], [["abc"]], [[1, "x", 2]], [["1e300000", "-1e300000"]], [["9e300000", "9e300000", "-9e300000"]], [["1e-300000", "1e-300000"]], [["1e-300000", "0"]], [["-1.5e-300000", "1.4e-300000"]], [["2", "02.0", 2n]]];
for (const name of ["sumBig", "averageBig", "medianBig", "minBig", "maxBig"]) {
  tested(name);
  each(name, edgeMixed);
  many(name, 300, name === "averageBig" ? () => withPrecision(mixed()) : mixed);
}

// randomInt takes the draws of its source as an argument, so that Go can replay them.
const replay = (draws) => {
  let i = 0;
  return () => draws[i++ % draws.length];
};
const randomInt = (min, max, draws) => pk.randomInt(min, max, replay(draws));
const draws = () => Array.from({ length: 1 + below(8) }, () => pick([random, random, () => 0, () => 0.9999999999999999, () => 0.5])());
each(
  "randomInt",
  [
    [1, 6], [6, 6], [6, 1], [-(2 ** 52), 2 ** 52], [-(2 ** 52), 2 ** 52 - 1], [0, 2 ** 53 - 1], [1n, 6n], [6n, 1n], [0n, 2n ** 32n - 1n], [0n, 2n ** 32n], [0n, 2n ** 64n], [-(2n ** 80n), 2n ** 80n], [0n, 2n ** 33n + 5n], [0n, 2n ** 996578n],
  ].map((b) => [...b, [0.1, 0.7, 0.999999, 0]]),
  randomInt,
);
each("randomInt", [[1, 6, [1]], [1, 6, [-0.1]], [1, 6, [NaN]], [1n, 6n, [1.5]], [0n, 2n ** 80n, [0.5, 2]]], randomInt);
// Every draw above the span: rejection gives up and takes the remainder.
each("randomInt", [[0n, 2n ** 33n, [0.9999999999999999]], [5n, 2n ** 70n + 5n, [0.999999]]], randomInt);
many("randomInt", 250, () => [below(2000) - 1000, below(100000) + 1000, draws()], randomInt);
many("randomInt", 400, () => {
  const min = big();
  return [min, min + BigInt(digits(pick([1, 9, 10, 25, 80])) || "0"), draws()];
}, randomInt);

// gcd and lcm with fractions. Bigint pairs and safe integers are recorded for package numeric.
const fraction = () => pick([() => `${pick(["", "-"])}${below(1000)}.${digits(1 + below(5))}`, () => (below(4000) - 2000) / 8, () => (below(100000) - 50000) / 1000, text, () => below(100) - 50, () => String(below(1000))])();
for (const name of ["gcd", "lcm"]) {
  tested(name);
  each(name, [
    [0.5, 0.25], ["0.5", "0.25"], [0, 0.5], ["-0", "-0"], [1.5, -2.5], [2n, "0.4"], ["1e-1000", "1"], ["1e-1001", "1"], [1e-7, 3], [1e300, 0.1], [1e300, 3e299], [1e308, 1.5], ["1e300000", "0.5"], ["1e300000", "1"],
    ["1e300000", "3"], ["abc", 1], [1.5, NaN], [1e200, "1e200"], [2 ** 60, 2 ** 55], [2 ** 60, 3], [5e-324, 1],
  ]);
  many(name, 700, () => [fraction(), fraction()]);
}

const conversions = [...BAD, ...HUGE, "  12  ", "\ufeff12\u00a0", "\u008512", "\t-3.5\n", "9007199254740991", "9007199254740993", "-9007199254740991", "-9007199254740992", "1e400", "-1e400", "1e-400", "0e-400", "-0", "+5", "+0005", "1.0", "1e3", "12.5", "9007199254740993.5", "1e21", "  ", "1e15", "1e16"];
for (const name of ["toNumber", "safeToNumber", "safeToInteger", "safeToBigInt", "safeToDecimalString"]) {
  tested(name);
  each(name, [...conversions, 0n, 5n, -9007199254740991n, -9007199254740992n, 9007199254740991n, 9007199254740992n].map((v) => [v]));
  many(name, 300, () => [pick([text, text, integerText, () => " " + text() + pick([" ", "", "\n", "x"]), () => digits(14 + below(5)), () => pick(BAD)])()]);
}

save("decimal/testdata/parity/decimal.jsonl");
