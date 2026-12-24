// Records precisekit's money functions for package money. Inputs are the literal arguments of
// upstream's tests, hand-picked edges that reach every branch, and seeded random cases.
import { createHash } from "node:crypto";
import { pk, record as recordRaw, save } from "./lib.mjs";

// digest replaces a string or bigint of more than 2000 characters by its length and hash, as
// internal/numarg.Digest does.
const digest = (v) => {
  const text = typeof v === "bigint" ? String(v) : v;
  if (typeof text !== "string" || text.length <= 2000) return v;
  return { digits: text.length, sha256: createHash("sha256").update(text).digest("hex") };
};
const shorten = (v) => {
  if (Array.isArray(v)) return v.map(shorten);
  if (v && typeof v === "object") return Object.fromEntries(Object.entries(v).map(([k, x]) => [k, shorten(x)]));
  return digest(v);
};
const record = (name, fn, ...args) => recordRaw(name, (...a) => shorten(fn(...a)), ...args);

// A long schedule is stored as the hash of its rows.
const loan = (...args) => {
  const result = pk.amortizeLoan(...args);
  if (result.schedule.length <= 24) return result;
  const rows = result.schedule.map((r) => `${r.period}|${r.payment}|${r.principal}|${r.interest}|${r.balance}\n`).join("");
  return { ...result, schedule: { rows: result.schedule.length, sha256: createHash("sha256").update(rows).digest("hex") } };
};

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

const MODES = ["up", "down", "ceil", "floor", "half-up", "half-down", "half-even"];
const SCALES = { USD: 2, THB: 2, VND: 0, JPY: 0, KWD: 3, BHD: 3, CLF: 4, XTK: 18, GEM: 0, PTS: 6 };
const options = (extra = {}) => {
  const currency = pick(["USD", "USD", "USD", "THB", "VND", "JPY", "KWD", "BHD", "CLF", "XTK", "GEM", "PTS"]);
  const o = { currency: random() < 0.1 ? currency.toLowerCase() : currency };
  if (["XTK", "GEM", "PTS"].includes(currency)) o.fractionDigits = SCALES[currency];
  if (random() < 0.55) o.roundingMode = pick(MODES);
  return { ...o, ...extra };
};
// An amount that mostly fits the currency's scale.
const amount = (o) => {
  const scale = SCALES[o.currency.toUpperCase()] ?? 2;
  const sign = pick(["", "", "", "-", "+"]);
  const whole = pick(["0", "1", digits(1 + below(3)), digits(1 + below(9)), digits(1 + below(28)), digits(31)]);
  const places = random() < 0.8 ? below(scale + 1) : scale + 1 + below(4);
  const text = sign + whole + (places ? "." + (random() < 0.15 ? "5".padEnd(places, "0") : digits(places)) : "");
  const form = below(20);
  if (form === 0) return BigInt(Math.trunc(Number(text)) || 0);
  if (form === 1) return Number(sign + digits(1 + below(6)) + "." + digits(1 + below(scale + 1)));
  if (form === 2) return (random() < 0.5 ? "-" : "") + digits(1 + below(5)) + "e" + pick(["", "-"]) + below(6);
  return text;
};
const factor = () =>
  pick([
    () => String(below(10)),
    () => "-" + below(100),
    () => digits(1 + below(3)) + "." + digits(1 + below(8)),
    () => "0." + digits(1 + below(20)),
    () => "0",
    () => below(1000) / 100,
    () => BigInt(below(1000)),
    () => digits(1 + below(4)) + "e-" + below(30),
  ])();
const rate = () =>
  pick([
    () => "0." + digits(1 + below(6)),
    () => "0.0" + below(10),
    () => "0.07",
    () => String(below(3)),
    () => 0.075,
    () => digits(1 + below(4)) + "." + digits(1 + below(10)),
  ])();

const usd = { currency: "USD" };
const vnd = { currency: "VND" };
const HUGE = "1".padEnd(1001, "0");
const BAD_AMOUNTS = [NaN, Infinity, "", " 1", "1,5", "abc", "0x10", "1e", "1.", ".5", "-0", "-0.00", "+0", "007", 0.1, -0, 1e21, 1e-7, 5e-324, 1e308, 10n ** 40n, HUGE, "1e999", "-1e999",
  "1e300000", "1e299999", "1e299997", "1e-300000", "-1e-300000", "1e300001", "1e-300001", "1".repeat(31), "1." + "0".repeat(19), "1." + "0".repeat(17) + "1", "0.000000000000000000000000000000000001"];
const OPTIONS = [
  usd, { currency: "usd" }, { currency: "UsD" }, { currency: "US" }, { currency: "USDD" }, { currency: "XXX" }, { currency: "XAU" }, { currency: "" }, { currency: "ABC" }, { currency: "us1" },
  { currency: "ßp" }, { currency: "uſd" }, { currency: "ﬆn" }, { currency: "ﬁm" }, { currency: "ﬂl" }, { currency: "cﬀ" }, { currency: "ﬅn" }, { currency: "ﬃ" }, { currency: "ﬄ" },
  { currency: "ABC", fractionDigits: 0 }, { currency: "abc", fractionDigits: 18 }, { currency: "ßx", fractionDigits: 2 }, { currency: "ABC", fractionDigits: -1 }, { currency: "ABC", fractionDigits: 19 },
  { currency: "AB", fractionDigits: 2 }, { currency: "AB1", fractionDigits: 2 }, { currency: "ABCD", fractionDigits: 2 }, { currency: "USD", fractionDigits: 2 }, { currency: "USD", fractionDigits: 3 },
  { currency: "JPY", fractionDigits: 0 }, { currency: "JPY", fractionDigits: 2 }, { currency: "USD", roundingMode: "nearest" }, { currency: "NOPE", roundingMode: "up" }, { currency: "ZZ", fractionDigits: 40 },
  { currency: 5 }, {},
];

// Every supported currency and its scale.
const all = pk.getSupportedCurrencies ? pk.getSupportedCurrencies() : Intl.supportedValuesOf("currency");
for (const code of new Set([...all, ...Intl.supportedValuesOf("currency")])) {
  record("toMinorUnits", pk.toMinorUnits, "1", { currency: code });
  record("fromMinorUnits", pk.fromMinorUnits, -7n, { currency: code });
  for (const locale of ["en-US", "vi-VN", "th-TH"]) record("formatMoney", pk.formatMoney, "-1234567.8", { currency: code, locale, roundingMode: "half-up" });
}

for (const o of OPTIONS) {
  record("toMinorUnits", pk.toMinorUnits, "12", o);
  record("fromMinorUnits", pk.fromMinorUnits, 1234n, o);
  record("addMoney", pk.addMoney, "1", "2", o);
  record("formatMoney", pk.formatMoney, "12", o);
}

for (const a of BAD_AMOUNTS) {
  for (const o of [usd, vnd, { currency: "USD", roundingMode: "up" }, { currency: "USD", roundingMode: "half-even" }]) {
    record("toMinorUnits", pk.toMinorUnits, a, o);
  }
  record("isPositiveMoney", pk.isPositiveMoney, a, { currency: "KWD", roundingMode: "ceil" });
  record("formatMoney", pk.formatMoney, a, { currency: "THB", locale: "th-TH", roundingMode: "floor" });
}
// Every mode on ties and near ties, both signs, down to values far below a minor unit.
for (const mode of [undefined, ...MODES]) {
  for (const v of ["1.005", "1.015", "1.025", "-1.005", "-1.015", "1.0050001", "1.0049999", "0.005", "-0.005", "0.0001", "-0.0001", "0.00000000000000000000000000000000000000000001", "-1e-50", "2.675"]) {
    record("toMinorUnits", pk.toMinorUnits, v, { currency: "USD", roundingMode: mode });
    record("roundMoney", pk.roundMoney, v, { currency: "USD", roundingMode: mode });
  }
  for (const v of ["0.5", "1.5", "2.5", "-0.5", "-1.5", "-2.5"]) record("toMinorUnits", pk.toMinorUnits, v, { currency: "VND", roundingMode: mode });
}
for (const v of [0n, 1n, -1n, 5n, 99n, 100n, 101n, -100n, 12345n, 9007199254740991n, 9007199254740992n, -9007199254740993n, 10n ** 100n, -(10n ** 100n), "0", "-0", "+5", "000123", "-000", "1.5", "1e3", "", "12a", 5, 1.5, null]) {
  for (const o of [usd, vnd, { currency: "KWD" }, { currency: "XTK", fractionDigits: 18 }]) record("fromMinorUnits", pk.fromMinorUnits, v, o);
}

for (let i = 0; i < 700; i++) {
  const o = options();
  const a = amount(o);
  const b = random() < 0.15 ? a : amount(o);
  record("toMinorUnits", pk.toMinorUnits, a, o);
  record("fromMinorUnits", pk.fromMinorUnits, (random() < 0.5 ? -1n : 1n) * BigInt(digits(1 + below(25))), o);
  record("addMoney", pk.addMoney, a, b, o);
  record("subtractMoney", pk.subtractMoney, a, b, o);
  record("compareMoney", pk.compareMoney, a, b, o);
  record("multiplyMoney", pk.multiplyMoney, a, factor(), o);
  record("absMoney", pk.absMoney, a, o);
  record("negateMoney", pk.negateMoney, a, o);
  record("isZeroMoney", pk.isZeroMoney, random() < 0.2 ? pick(["0", "0.00", "-0.000"]) : a, o);
  record("isPositiveMoney", pk.isPositiveMoney, a, o);
  record("isNegativeMoney", pk.isNegativeMoney, a, o);
  record("percentageOfMoney", pk.percentageOfMoney, a, factor(), o);
  record("roundMoney", pk.roundMoney, a, { ...o, roundingMode: o.roundingMode ?? pick(MODES) });
  record("formatMoney", pk.formatMoney, a, { ...o, roundingMode: o.roundingMode ?? "half-even", locale: pick([undefined, "en-US", "vi-VN", "th-TH", "en-us"]) });
}
record("roundMoney", pk.roundMoney, "1", usd);
record("roundMoney", pk.roundMoney, "1", { currency: "NOPE" });
record("multiplyMoney", pk.multiplyMoney, "1e299997", "1000", usd);
record("addMoney", pk.addMoney, "5e299997", "5e299997", usd);
record("subtractMoney", pk.subtractMoney, "-5e299997", "5e299997", usd);
record("negateMoney", pk.negateMoney, "0", usd);
record("negateMoney", pk.negateMoney, "-0", usd);

// Lists.
for (let i = 0; i < 500; i++) {
  const o = options();
  const list = Array.from({ length: below(7) }, () => amount(o));
  record("sumMoney", pk.sumMoney, list, o);
  record("minMoney", pk.minMoney, list, o);
  record("maxMoney", pk.maxMoney, list, o);
}
for (const list of [[], ["1"], ["x", "1"], ["1", "x"], ["1.005", "x"], ["5e299997", "5e299997"], ["5e299997", "5e299997", "-5e299997"], ["10.00", "2.50", "7.25"], ["1.10", "2.20", "3.30"]]) {
  for (const [name, fn] of [["sumMoney", pk.sumMoney], ["minMoney", pk.minMoney], ["maxMoney", pk.maxMoney]]) record(name, fn, list, usd);
}

// Allocation and splitting.
const weight = () => pick([() => String(below(4)), () => below(100), () => BigInt(below(1000)), () => "0." + digits(1 + below(5)), () => digits(1 + below(30)), () => "1", () => digits(1 + below(3)) + "e-" + below(25)])();
for (let i = 0; i < 900; i++) {
  const o = options();
  const ratios = Array.from({ length: 1 + below(random() < 0.1 ? 40 : 8) }, weight);
  record("allocateMoney", pk.allocateMoney, amount(o), ratios, o);
}
for (const [a, ratios] of [
  ["10", [1, 1, 1]], ["-10", [1, 1, 1]], ["0", [1, 2]], ["0.05", [3, 7]], ["100", [0, 1]], ["100", [0, 0]], ["100", []], ["100", [-1, 2]], ["100", ["-0", 1]], ["100", ["x"]], ["100", [-1, "x"]],
  ["100", ["1e300000", "1e-300000"]], ["100", ["1e-300000", "2e-300000"]], ["0.01", [1, 1, 1]], ["-0.02", [1, 1, 1]], ["1", ["0.1", "0.20", "0.700"]], ["x", [1]], ["1e299999", [1, 1]],
]) record("allocateMoney", pk.allocateMoney, a, ratios, usd);
for (let i = 0; i < 600; i++) {
  const o = options();
  record("splitMoney", pk.splitMoney, amount(o), 1 + below(random() < 0.1 ? 300 : 12), o);
}
for (const parts of [0, -1, 1, 2, 3, 7, 1000001, 1.5, NaN, Infinity]) {
  for (const a of ["10.00", "-10.00", "0", "0.02", "-0.02"]) record("splitMoney", pk.splitMoney, a, parts, usd);
}
record("splitMoney", pk.splitMoney, "1.005", 0, usd);
record("splitMoney", pk.splitMoney, "1.005", 2, usd);

// Tax, discount, proration, conversion.
for (let i = 0; i < 700; i++) {
  const o = options({ mode: pick(["inclusive", "exclusive"]) });
  record("calculateTax", pk.calculateTax, amount(o), rate(), o);
}
for (const [a, r, mode] of [["100", "0.08", "exclusive"], ["108", "0.08", "inclusive"], ["100", "-0.01", "exclusive"], ["100", "-0", "inclusive"], ["100", "0", "inclusive"], ["100", "0.1", "other"], ["100", "0.1", undefined], ["100", "x", "exclusive"], ["x", "0.1", "other"], ["1e299997", "1000", "exclusive"], ["100", "1e-300000", "inclusive"], ["100", "1e300000", "inclusive"]]) {
  record("calculateTax", pk.calculateTax, a, r, { currency: "USD", mode });
}
for (let i = 0; i < 700; i++) {
  const o = options();
  const a = amount(o);
  const type = pick(["fixed", "percentage"]);
  const value = type === "fixed" ? (random() < 0.2 ? a : amount(o)) : pick([String(below(101)), "0." + digits(3), "99." + digits(9), "100", "101", "-1"]);
  record("applyDiscount", pk.applyDiscount, a, { type, value }, o);
}
for (const [a, discount, o] of [
  ["100", { type: "percentage", value: "15" }, usd], ["100", { type: "fixed", value: "100" }, usd], ["100", { type: "fixed", value: "100.001" }, usd], ["100", { type: "fixed", value: "100.001" }, { currency: "USD", roundingMode: "down" }],
  ["0.01", { type: "fixed", value: "0.009" }, { currency: "USD", roundingMode: "up" }], ["1.005", { type: "fixed", value: "1.005" }, { currency: "USD", roundingMode: "down" }], ["1", { type: "percentage", value: "100.01" }, usd],
  ["1", { type: "percentage", value: "-0" }, usd], ["-1", { type: "fixed", value: "0" }, usd], ["-0", { type: "fixed", value: "0" }, usd], ["-0.001", { type: "fixed", value: "0" }, { currency: "USD", roundingMode: "down" }],
  ["1", { type: "other", value: "1" }, usd], ["1", { type: "fixed", value: "x" }, usd], ["0.005", { type: "percentage", value: "100" }, { currency: "USD", roundingMode: "up" }], ["0.005", { type: "percentage", value: "100" }, { currency: "USD", roundingMode: "half-down" }],
  ["0.01", { type: "percentage", value: "50" }, usd], ["0.03", { type: "percentage", value: "50" }, usd], ["0.01", { type: "percentage", value: "50" }, { currency: "USD", roundingMode: "half-up" }],
]) record("applyDiscount", pk.applyDiscount, a, discount, o);
for (let i = 0; i < 600; i++) {
  const o = options();
  const total = pick(["30", "31", "365", "1", "7", "0.5", String(1 + below(1000))]);
  record("prorateMoney", pk.prorateMoney, amount(o), pick([String(below(400)), total, "0", "0." + digits(4), below(30)]), total, o);
}
for (const [used, total] of [["10", "30"], ["-1", "30"], ["-0", "30"], ["1", "0"], ["1", "-30"], ["-1", "0"], ["x", "1"], ["1", "x"], ["40", "30"], ["1e-300000", "1e300000"]]) {
  record("prorateMoney", pk.prorateMoney, "30.00", used, total, usd);
}
const fx = () => pick(["25450", "0.000039", "1", "1.1", "150.25", digits(1 + below(5)) + "." + digits(1 + below(10)), 36.5, 3n, "1e-8", "1e6"]);
for (let i = 0; i < 700; i++) {
  const from = options();
  const to = options();
  record("convertMoney", pk.convertMoney, amount(from), fx(), {
    from: from.currency, to: to.currency, roundingMode: from.roundingMode, fromFractionDigits: from.fractionDigits, toFractionDigits: to.fractionDigits,
  });
}
for (const [a, r, o] of [
  ["100.00", "25450", { from: "USD", to: "VND" }], ["1", "0", { from: "USD", to: "VND" }], ["1", "-1", { from: "USD", to: "VND" }], ["1", "x", { from: "USD", to: "VND" }], ["1", "1", { from: "NOPE", to: "VND" }],
  ["1", "1", { from: "USD", to: "NOPE" }], ["1", "1", { from: "USD" }], ["1.005", "1", { from: "USD", to: "VND" }], ["1", "1e299999", { from: "USD", to: "VND" }], ["1", "1e300000", { from: "USD", to: "USD" }],
  ["1", "1", { from: "USD", to: "USD", roundingMode: "nearest" }], ["1", "1", { from: "USD", to: "USD", fromFractionDigits: 3 }], ["1", "1", { from: "USD", to: "USD", toFractionDigits: 3 }],
]) record("convertMoney", pk.convertMoney, a, r, o);

// Formatting.
for (let i = 0; i < 1500; i++) {
  const o = options({ locale: pick(["en-US", "vi-VN", "th-TH"]) });
  o.roundingMode ??= "half-even";
  if (random() < 0.6) o.currencyDisplay = pick(["symbol", "narrowSymbol", "code", "name"]);
  if (random() < 0.5) o.currencySign = pick(["standard", "accounting"]);
  if (random() < 0.4) o.useGrouping = pick([true, false, "always", "auto", "min2"]);
  record("formatMoney", pk.formatMoney, random() < 0.1 ? pick(["0", "-0", "1", "-1", "1000", "-9999.5"]) : amount(o), o);
}
for (const o of [{ currencyDisplay: "nope" }, { currencySign: "nope" }, { locale: "" }, { locale: "xx" }, { useGrouping: "nope" }]) record("formatMoney", pk.formatMoney, "1", { currency: "USD", ...o });
record("formatMoney", pk.formatMoney, "1.005", { currency: "USD", currencyDisplay: "nope" });

// Compound interest and loans.
const loanRate = () => pick(["0", "0.05", "0.06", "0.12", "1", "0.0" + digits(3), "0." + digits(12), "2.5", "1e-30", "1e-49", "1e-50", "1e-51", "1e-200000", "10", "100", 0.07, "-0", "0.00"]);
for (let i = 0; i < 700; i++) {
  const o = options();
  if (random() < 0.7) o.compoundsPerYear = pick([1, 2, 4, 12, 52, 365, 366]);
  const years = pick([String(below(40)), "0.5", "0.25", "1", "1.5", "2", 3, "10"]);
  record("compoundInterest", pk.compoundInterest, amount(o).toString().replace(/^-/, ""), loanRate(), years, o);
}
for (const [p, r, y, o] of [
  ["1000.00", "0.05", "2", { currency: "USD", compoundsPerYear: 12 }], ["100", "0.05", "0", usd], ["0", "0.05", "1", usd], ["100", "0", "1", usd], ["-1", "0.05", "1", usd], ["100", "-0.05", "1", usd], ["100", "0.05", "-1", usd], ["100", "0.05", "-0", usd],
  ["100", "0.05", "0.3", usd], ["100", "0.05", "10000", usd], ["100", "0.05", "10001", usd], ["100", "0.05", "1e300000", { currency: "USD", compoundsPerYear: 366 }], ["100", "1e-100", "1e-100000", usd], ["x", "0.05", "1", usd], ["100", "x", "1", usd], ["100", "0.05", "x", usd],
  ["100", "1e200000", 2, usd], ["100", "1e100", "1000", usd], ["100", "1e30", "10000", usd], ["100", "1e40", "10000", usd], ["1e200000", "1e100", "1000", usd], ["1e299997", "1", "10", usd], ["1e299000", "1e-60", "10", usd], ["100", "1e-200000", 1, { currency: "USD", roundingMode: "ceil" }],
  ["100", "1e-60", "10000", { currency: "USD", roundingMode: "up" }], ["1e299997", "1e-60", "10000", usd], ["1e60", "1e-51", "100", usd], ["1e60", "3e-51", "7", { currency: "USD", compoundsPerYear: 4 }],
  ["100", "0.05", "1", { currency: "USD", compoundsPerYear: 0 }], ["100", "0.05", "1", { currency: "USD", compoundsPerYear: 367 }], ["100", "0.05", "1", { currency: "USD", compoundsPerYear: -1 }], ["100", "0.05", "1", { currency: "USD", compoundsPerYear: 1.5 }],
  ["100", "0.05", "1", { currency: "USD", compoundsPerYear: NaN }], ["x", "0.05", "1", { currency: "USD", compoundsPerYear: 0 }], ["-1", "-1", "-1", usd], ["100", "-1", "-1", usd], ["100", "0.0000001", "10000", { currency: "VND", roundingMode: "floor" }],
]) record("compoundInterest", pk.compoundInterest, p, r, y, o);
for (let i = 0; i < 500; i++) {
  const o = options();
  const months = random() < 0.85 ? 1 + below(24) : pick([36, 60, 120, 360, 1200]);
  record("amortizeLoan", loan, amount(o).toString().replace(/^-/, ""), loanRate(), months, o);
}
for (const [p, r, m, o] of [
  ["1000.00", "0.06", 12, usd], ["100", "0", 3, usd], ["0", "0.06", 3, usd], ["0", "0.06", 30, usd], ["0.01", "0", 5, usd], ["0.05", "0", 3, { currency: "USD", roundingMode: "up" }], ["0.05", "10", 6, usd], ["1", "100", 5, { currency: "USD", roundingMode: "down" }],
  ["100", "0.06", 0, usd], ["100", "0.06", 1201, usd], ["100", "0.06", 1.5, usd], ["100", "0.06", NaN, usd], ["-1", "0.06", 3, usd], ["100", "-0.06", 3, usd], ["x", "0.06", 3, usd], ["100", "x", 3, usd], ["x", "x", 0, usd], ["0", "-1", 3, usd],
  ["100", "1e200000", 12, usd], ["100", "1e100", 1200, usd], ["100", "1e30", 1200, usd], ["1e299997", "12", 2, usd], ["100", "1e300000", 1, usd], ["100", "1e-200000", 12, usd], ["100", "1e-200000", 3, { currency: "USD", roundingMode: "up" }],
  ["1e60", "1e-51", 24, usd], ["1e60", "1e-50", 24, usd], ["100.00", "-0", 4, usd], ["1e299997", "0", 3, usd], ["250000.00", "0.0725", 360, usd], ["10000000", "0.089", 240, vnd],
]) record("amortizeLoan", loan, p, r, m, o);

// The scoped helper.
const helper = (name) => (defaults, ...args) => pk.createMoneyHelper(defaults)[name](...args);
for (let i = 0; i < 100; i++) {
  const o = options({ locale: pick(["en-US", "vi-VN", "th-TH"]) });
  const a = amount(o);
  const b = amount(o);
  record("helper.toMinorUnits", helper("toMinorUnits"), o, a);
  record("helper.fromMinorUnits", helper("fromMinorUnits"), o, 12345n);
  record("helper.add", helper("add"), o, a, b);
  record("helper.subtract", helper("subtract"), o, a, b);
  record("helper.sum", helper("sum"), o, [a, b]);
  record("helper.compare", helper("compare"), o, a, b);
  record("helper.multiply", helper("multiply"), o, a, "1.5");
  record("helper.allocate", helper("allocate"), o, a, [1, 2, 3]);
  record("helper.split", helper("split"), o, a, 3);
  record("helper.prorate", helper("prorate"), o, a, "1", "3");
  record("helper.percentageOf", helper("percentageOf"), o, a, "7");
  record("helper.calculateTax", helper("calculateTax"), o, a, "0.07", "inclusive");
  record("helper.applyDiscount", helper("applyDiscount"), o, a, { type: "percentage", value: "10" });
  record("helper.abs", helper("abs"), o, a);
  record("helper.negate", helper("negate"), o, a);
  record("helper.min", helper("min"), o, [a, b]);
  record("helper.max", helper("max"), o, [a, b]);
  record("helper.isZero", helper("isZero"), o, a);
  record("helper.isPositive", helper("isPositive"), o, a);
  record("helper.isNegative", helper("isNegative"), o, a);
  record("helper.convert", helper("convert"), o, a, "2.5", "THB");
  record("helper.round", helper("round"), o, a);
  record("helper.format", helper("format"), o, a);
}
for (const o of [{ currency: "NOPE" }, { currency: "USD", roundingMode: "nope" }, { currency: "abc", fractionDigits: 2 }, { currency: "ßp" }]) record("helper.add", helper("add"), o, "1", "2");

save("money/testdata/parity/money.jsonl");
