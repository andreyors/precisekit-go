// The cardinal plural rules of CLDR, one function per behaviour, mirrored by plural.go. A
// locale gets the name of the rule that agrees with its Intl.PluralRules on every sample.
//
// The operands are those of CLDR: i the integer digits, v the count of visible fraction
// digits, f those digits, t them without trailing zeros and e the compact exponent.

const within = (x, low, high) => x >= low && x <= high;
const oneOf = (x, ...list) => list.includes(x);
// n% are the conditions on n, which hold for integers only.
const isN = (o, low, high = low) => o.t === 0 && within(o.i, low, high);
const nMod = (o, mod) => (o.t === 0 ? o.i % mod : -1);
const million = (o) => (o.e === 0 && o.i !== 0 && o.i % 1e6 === 0 && o.v === 0) || !within(o.e, 0, 5);
const first = (...pairs) => pairs.find((p) => p[1])?.[0] ?? "other";

const slavic = (o, x) => ({
  one: x % 10 === 1 && x % 100 !== 11,
  few: within(x % 10, 2, 4) && !within(x % 100, 12, 14),
});

export const RULES = {
  other: () => "other",
  one: (o) => first(["one", o.i === 1 && o.v === 0]),
  n1: (o) => first(["one", isN(o, 1)]),
  i0n1: (o) => first(["one", o.i === 0 || isN(o, 1)]),
  i01: (o) => first(["one", o.i <= 1]),
  pt: (o) => first(["one", o.i <= 1], ["many", million(o)]),
  fr: (o) => first(["one", o.i <= 1], ["many", million(o)]),
  it: (o) => first(["one", o.i === 1 && o.v === 0], ["many", million(o)]),
  es: (o) => first(["one", isN(o, 1)], ["many", million(o)]),
  n01: (o) => first(["one", isN(o, 0, 1)]),
  da: (o) => first(["one", isN(o, 1) || (o.t !== 0 && o.i <= 1)]),
  is: (o) => first(["one", (o.t === 0 && o.i % 10 === 1 && o.i % 100 !== 11) || (o.t % 10 === 1 && o.t % 100 !== 11)]),
  mk: (o) => first(["one", (o.v === 0 && o.i % 10 === 1 && o.i % 100 !== 11) || (o.f % 10 === 1 && o.f % 100 !== 11)]),
  fil: (o) => first(["one", (o.v === 0 && (within(o.i, 1, 3) || !oneOf(o.i % 10, 4, 6, 9))) || (o.v !== 0 && !oneOf(o.f % 10, 4, 6, 9))]),
  si: (o) => first(["one", isN(o, 0, 1) || (o.i === 0 && o.f === 1)]),
  tzm: (o) => first(["one", isN(o, 0, 1) || isN(o, 11, 99)]),
  lv: (o) =>
    first(
      ["zero", nMod(o, 10) === 0 || within(nMod(o, 100), 11, 19) || (o.v === 2 && within(o.f % 100, 11, 19))],
      ["one", (nMod(o, 10) === 1 && nMod(o, 100) !== 11) || (o.v === 2 && o.f % 10 === 1 && o.f % 100 !== 11) || (o.v !== 2 && o.f % 10 === 1)],
    ),
  lag: (o) => first(["zero", isN(o, 0)], ["one", o.i <= 1]),
  blo: (o) => first(["zero", isN(o, 0)], ["one", isN(o, 1)]),
  he: (o) => first(["one", (o.i === 1 && o.v === 0) || (o.i === 0 && o.v !== 0)], ["two", o.i === 2 && o.v === 0]),
  se: (o) => first(["one", isN(o, 1)], ["two", isN(o, 2)]),
  shi: (o) => first(["one", o.i === 0 || isN(o, 1)], ["few", isN(o, 2, 10)]),
  ro: (o) => first(["one", o.i === 1 && o.v === 0], ["few", o.v !== 0 || isN(o, 0) || (!isN(o, 1) && within(nMod(o, 100), 1, 19))]),
  sr: (o) => {
    const i = slavic(o, o.i);
    const f = slavic(o, o.f);
    return first(["one", (o.v === 0 && i.one) || f.one], ["few", (o.v === 0 && i.few) || f.few]);
  },
  gd: (o) => first(["one", isN(o, 1) || isN(o, 11)], ["two", isN(o, 2) || isN(o, 12)], ["few", isN(o, 3, 10) || isN(o, 13, 19)]),
  sl: (o) =>
    first(["one", o.v === 0 && o.i % 100 === 1], ["two", o.v === 0 && o.i % 100 === 2], ["few", (o.v === 0 && within(o.i % 100, 3, 4)) || o.v !== 0]),
  dsb: (o) =>
    first(
      ["one", (o.v === 0 && o.i % 100 === 1) || o.f % 100 === 1],
      ["two", (o.v === 0 && o.i % 100 === 2) || o.f % 100 === 2],
      ["few", (o.v === 0 && within(o.i % 100, 3, 4)) || within(o.f % 100, 3, 4)],
    ),
  cs: (o) => first(["one", o.i === 1 && o.v === 0], ["few", within(o.i, 2, 4) && o.v === 0], ["many", o.v !== 0]),
  pl: (o) => {
    const few = o.v === 0 && slavic(o, o.i).few;
    return first(["one", o.i === 1 && o.v === 0], ["few", few], ["many", o.v === 0 && !few]);
  },
  be: (o) =>
    first(
      ["one", nMod(o, 10) === 1 && nMod(o, 100) !== 11],
      ["few", within(nMod(o, 10), 2, 4) && !within(nMod(o, 100), 12, 14)],
      ["many", nMod(o, 10) === 0 || within(nMod(o, 10), 5, 9) || within(nMod(o, 100), 11, 14)],
    ),
  lt: (o) =>
    first(
      ["one", nMod(o, 10) === 1 && !within(nMod(o, 100), 11, 19)],
      ["few", within(nMod(o, 10), 2, 9) && !within(nMod(o, 100), 11, 19)],
      ["many", o.f !== 0],
    ),
  ru: (o) => {
    const i = slavic(o, o.i);
    return first(["one", o.v === 0 && i.one], ["few", o.v === 0 && i.few], ["many", o.v === 0]);
  },
  br: (o) =>
    first(
      ["one", nMod(o, 10) === 1 && !oneOf(nMod(o, 100), 11, 71, 91)],
      ["two", nMod(o, 10) === 2 && !oneOf(nMod(o, 100), 12, 72, 92)],
      ["few", (within(nMod(o, 10), 3, 4) || nMod(o, 10) === 9) && !within(nMod(o, 100), 10, 19) && !within(nMod(o, 100), 70, 79) && !within(nMod(o, 100), 90, 99)],
      ["many", o.i !== 0 && nMod(o, 1e6) === 0],
    ),
  mt: (o) =>
    first(["one", isN(o, 1)], ["two", isN(o, 2)], ["few", isN(o, 0) || within(nMod(o, 100), 3, 10)], ["many", within(nMod(o, 100), 11, 19)]),
  ga: (o) => first(["one", isN(o, 1)], ["two", isN(o, 2)], ["few", isN(o, 3, 6)], ["many", isN(o, 7, 10)]),
  gv: (o) =>
    first(
      ["one", o.v === 0 && o.i % 10 === 1],
      ["two", o.v === 0 && o.i % 10 === 2],
      ["few", o.v === 0 && oneOf(o.i % 100, 0, 20, 40, 60, 80)],
      ["many", o.v !== 0],
    ),
  kw: (o) => {
    const hundred = nMod(o, 100);
    const big = nMod(o, 100000);
    return first(
      ["zero", isN(o, 0)],
      ["one", isN(o, 1)],
      [
        "two",
        oneOf(hundred, 2, 22, 42, 62, 82) ||
          (nMod(o, 1000) === 0 && (within(big, 1000, 20000) || oneOf(big, 40000, 60000, 80000))) ||
          (o.i !== 0 && nMod(o, 1e6) === 100000),
      ],
      ["few", oneOf(hundred, 3, 23, 43, 63, 83)],
      ["many", !isN(o, 1) && oneOf(hundred, 1, 21, 41, 61, 81)],
    );
  },
  ar: (o) =>
    first(["zero", isN(o, 0)], ["one", isN(o, 1)], ["two", isN(o, 2)], ["few", within(nMod(o, 100), 3, 10)], ["many", within(nMod(o, 100), 11, 99)]),
  cy: (o) => first(["zero", isN(o, 0)], ["one", isN(o, 1)], ["two", isN(o, 2)], ["few", isN(o, 3)], ["many", isN(o, 6)]),
};

// operands reads a plain decimal such as "1.50".
export const operands = (text) => {
  const [whole, fraction = ""] = text.replace("-", "").split(".");
  return { i: Number(whole), v: fraction.length, f: Number(fraction || 0), t: Number(fraction.replace(/0+$/, "") || 0), e: 0 };
};

// SAMPLES are decimals, written with the fraction digits that are to be visible.
export const SAMPLES = (() => {
  const list = [];
  for (let n = 0; n <= 1100; n++) list.push(String(n));
  for (let n = 1; n <= 12; n++) for (const k of [1, 2, 3, 11, 21, 40, 100, 1000]) list.push(String(k * 10 ** n), String(k * 10 ** n + 1), String(k * 10 ** n + 2));
  for (let n = 0; n <= 250; n++) list.push((n / 10).toFixed(1));
  for (let n = 0; n <= 350; n++) list.push((n / 100).toFixed(2));
  for (const n of [1000, 1000000, 100000]) list.push(`${n}.0`, `${n}.5`, `${n}.00`);
  return list;
})();

export function pluralRule(tag) {
  const rules = new Map();
  const select = (text) => {
    const v = operands(text).v;
    if (!rules.has(v)) rules.set(v, new Intl.PluralRules(tag, { minimumFractionDigits: v, maximumFractionDigits: v }));
    return rules.get(v).select(text);
  };
  const want = SAMPLES.map(select);
  const name = Object.keys(RULES).find((id) => SAMPLES.every((s, k) => RULES[id](operands(s)) === want[k]));
  if (name) return name;
  const near = Object.keys(RULES).map((id) => [id, SAMPLES.filter((s, k) => RULES[id](operands(s)) !== want[k])]);
  near.sort((a, b) => a[1].length - b[1].length);
  const [id, wrong] = near[0];
  throw new Error(`${tag}: no plural rule matches; ${id} is wrong for ${wrong.slice(0, 8).map((s) => `${s}=${select(s)}`)}`);
}
