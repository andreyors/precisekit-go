// numbers(tag) is the data.NumberData of a locale, read from the Intl of Node. Run directly to
// write the tables that do not depend on the locale:
// PRECISEKIT=/path/to/precisekit node numbers.mjs
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { pluralRule } from "./plurals.mjs";
import "./tags.mjs";

const must = (ok, message) => {
  if (!ok) throw new Error(message);
};
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("");
const english = new Intl.DisplayNames("en", { type: "currency" });
const listed = new Set(Intl.supportedValuesOf("currency"));
// The codes that have a name or a symbol.
const CODES = letters
  .flatMap((a) => letters.flatMap((b) => letters.map((c) => a + b + c)))
  .filter((c) => listed.has(c) || english.of(c) !== c);

const DISPLAYS = ["short", "narrow", "long"];
const UNITS = Intl.supportedValuesOf("unit");

const NUMBER = new Set(["integer", "group", "decimal", "fraction", "exponentSeparator", "exponentMinusSign", "exponentInteger", "nan", "infinity"]);
// render writes parts with the number as NUM and the currency as CUR, private-use characters:
// "#" and "¤" are themselves texts of some units and currencies.
const NUM = "\uE000";
const CUR = "\uE001";
const render = (parts) => {
  let out = "";
  let numbered = false;
  for (const p of parts) {
    if (NUMBER.has(p.type)) {
      if (!numbered) out += NUM;
      numbered = true;
      continue;
    }
    must(!/[\uE000\uE001]/.test(p.value), `reserved character in ${JSON.stringify(p)}`);
    out += p.type === "currency" ? CUR : p.value;
  }
  return out;
};

// Values that between them reach every plural category, as Intl shows them.
const POOL = "1 0 2 3 4 5 6 7 8 10 11 12 19 20 21 22 23 25 31 81 100 101 102 103 111 1000 100000 1000000 0.5 1.5 2.5 0.1 1.1 10.5 21.1 0.02".split(" ");

export function numbers(tag) {
  const cache = new Map();
  const nf = (options = {}) => {
    const key = JSON.stringify(options);
    if (!cache.has(key)) cache.set(key, new Intl.NumberFormat(tag, options));
    return cache.get(key);
  };
  const parts = (options, n) => nf(options).formatToParts(n);
  const draw = (options, n) => render(parts(options, n));

  // The name display of some locales shows the symbol before the number besides the name
  // after it: split takes that lead from the parts.
  const split = (all) => {
    const from = all.findIndex((p) => p.type === "currency");
    const number = all.findIndex((p) => NUMBER.has(p.type));
    if (from < 0 || from > number || all.filter((p) => p.type === "currency").length < 2) return { lead: "", rest: all };
    return { lead: all.slice(from, number).map((p) => p.value).join(""), rest: [...all.slice(0, from), ...all.slice(number)] };
  };

  const data = {};
  const zero = nf().format(0);
  must([...zero].length === 1 && nf({ useGrouping: false }).format(9876543210) === [..."9876543210"].map((d) => String.fromCodePoint(zero.codePointAt(0) + +d)).join(""), `${tag}: digits`);
  if (zero !== "0") data.Zero = zero;
  data.Plural = pluralRule(tag);
  const latin = (text) => [...text].map((c) => String(c.codePointAt(0) - zero.codePointAt(0))).join("");

  // ------------------------------------------------------------ separators and grouping

  const symbols = (style, percent = false) => {
    const at = (n) => (percent ? n / 100 : n);
    const fixed = { ...style, minimumFractionDigits: 1, maximumFractionDigits: 1 };
    const long = parts({ ...fixed, useGrouping: "always" }, percent ? 12345678.9 / 100 : 12345678.9);
    const value = (type) => long.find((p) => p.type === type).value;
    const sizes = long.filter((p) => p.type === "integer").map((p) => [...p.value].length);
    const primary = sizes.at(-1);
    const secondary = sizes.at(-2);
    const least = (useGrouping) => {
      const options = useGrouping ? { ...fixed, useGrouping } : fixed;
      for (let min = 1; min < 6; min++) if (parts(options, at(10 ** (primary + min - 1))).some((p) => p.type === "group")) return min;
      throw new Error(`${tag}: no grouping`);
    };
    const minimum = least();
    must(least("always") === 1 && least("min2") === Math.max(2, minimum), `${tag}: minimum grouping ${minimum} ${least("always")} ${least("min2")}`);
    const out = {};
    if (value("decimal") !== ".") out.Decimal = value("decimal");
    if (value("group") !== ",") out.Group = value("group");
    if (primary !== 3) out.Primary = primary;
    if (secondary !== primary) out.Secondary = secondary;
    if (minimum !== 1) out.Minimum = minimum;
    return out;
  };
  data.Decimal = symbols({});
  const styles = {
    Percent: symbols({ style: "percent" }, true),
    Money: symbols({ style: "currency", currency: "USD" }),
    Accounting: symbols({ style: "currency", currency: "USD", currencySign: "accounting" }),
    Name: symbols({ style: "currency", currency: "USD", currencyDisplay: "name" }),
  };
  for (const [name, value] of Object.entries(styles)) if (!same(value, data.Decimal)) data[name] = value;

  // ------------------------------------------------------------ signs

  const negative = draw({}, -1);
  const plus = draw({ signDisplay: "always" }, 1);
  if (negative !== `-${NUM}`) data.Negative = negative;
  if (plus !== `+${NUM}`) data.Plus = plus;
  const signed = (positive, sign) => positive.replace(NUM, sign === "-" ? negative : plus);

  const exponent = (n) => {
    const all = parts({ notation: "scientific" }, n);
    const from = all.findIndex((p) => p.type === "exponentSeparator");
    const to = all.findIndex((p) => p.type === "exponentInteger");
    must(to === all.length - 1 && all.slice(from, to).every((p) => p.type !== "integer"), `${tag}: exponent`);
    return all.slice(from, to).map((p) => p.value).join("");
  };
  if (exponent(12345) !== "E") data.Exponent = exponent(12345);
  if (exponent(0.00012345) !== "E-") data.NegativeExponent = exponent(0.00012345);

  // signedPattern is [positive, negative, plus], with "" where the sign goes on the number.
  const signedPattern = (options, one) => {
    const positive = draw(options, one);
    const minus = draw(options, -one);
    const always = draw({ ...options, signDisplay: "always" }, one);
    return [positive, minus === signed(positive, "-") ? "" : minus, always === signed(positive, "+") ? "" : always];
  };
  data.PercentPattern = signedPattern({ style: "percent" }, 0.01);

  // ------------------------------------------------------------ plural forms

  const rules = new Map();
  const category = (text) => {
    const v = (text.split(".")[1] ?? "").length;
    if (!rules.has(v)) rules.set(v, new Intl.PluralRules(tag, { minimumFractionDigits: v, maximumFractionDigits: v }));
    return rules.get(v).select(Number(text));
  };
  const reps = [];
  const seen = {};
  for (const value of POOL) {
    const c = category(value);
    seen[c] = (seen[c] ?? 0) + 1;
    if (seen[c] <= 3 || value === "1") reps.push(value);
  }

  // forms reduces observations {sign, cat, one, text} to data.Forms.
  const forms = (observed, what) => {
    const lookup = (out, o) => {
      for (const key of o.one ? ["=1", o.cat, "other"] : [o.cat, "other"]) {
        if (o.sign && out[o.sign + key] !== undefined) return out[o.sign + key];
        if (out[key] !== undefined) return o.sign ? signed(out[key], o.sign) : out[key];
      }
    };
    const unsigned = observed.filter((o) => !o.sign);
    const count = new Map();
    for (const o of unsigned) if (o.cat === "other") count.set(o.text, (count.get(o.text) ?? 0) + 1);
    const out = { other: [...count].sort((a, b) => b[1] - a[1])[0]?.[0] ?? unsigned.at(-1).text };
    for (const o of unsigned) if (!o.one && lookup(out, o) !== o.text) out[o.cat] = o.text;
    for (const o of unsigned)
      if (o.one && lookup(out, o) !== o.text) out[unsigned.some((x) => !x.one && x.cat === o.cat) ? "=1" : o.cat] = o.text;
    for (const o of observed) if (o.sign && lookup(out, o) !== o.text) out[o.sign + (o.one && out["=1"] !== undefined ? "=1" : o.cat)] = o.text;
    const holds = () => observed.every((o) => lookup(out, o) === o.text);
    for (const o of observed)
      must(lookup(out, o) === o.text, `${tag}: ${what}: ${o.sign}${o.cat}${o.one ? " (1)" : ""} is ${JSON.stringify(o.text)}, forms ${JSON.stringify(out)}`);
    for (const key of Object.keys(out)) {
      if (key === "other") continue;
      const value = out[key];
      delete out[key];
      if (!holds()) out[key] = value;
    }
    return out;
  };

  // observe formats each value, and the first of each category with a minus and a plus too. Zero
  // has no plus sign, so it does not stand for its category.
  const observe = (options, values, text = draw) => {
    const out = [];
    const signs = new Set();
    for (const value of values) {
      const cat = category(value);
      const one = value === "1";
      out.push({ sign: "", cat, one, text: text(options, Number(value)) });
      if (signs.has(cat) && !one) continue;
      if (value !== "0") signs.add(cat);
      out.push({ sign: "-", cat, one, text: text(options, -Number(value)) });
      if (value !== "0") out.push({ sign: "+", cat, one, text: text({ ...options, signDisplay: "always" }, Number(value)) });
    }
    return out;
  };

  // ------------------------------------------------------------ currencies

  const display = new Intl.DisplayNames(tag, { type: "currency" });
  const currencies = {};
  const entries = [];
  const named = { style: "currency", currencyDisplay: "name", minimumFractionDigits: 0, maximumFractionDigits: 2 };
  const text = new Map();
  for (const code of CODES) {
    const options = (currencyDisplay, currencySign = "standard") => ({ style: "currency", currency: code, currencyDisplay, currencySign });
    const currency = {};
    for (const kind of ["symbol", "narrowSymbol", "code"]) {
      const formatter = new Intl.NumberFormat(tag, options(kind));
      const symbol = formatter.formatToParts(0).find((p) => p.type === "currency").value;
      text.set(`${code} ${kind}`, symbol);
      for (const sign of ["standard", "accounting"]) entries.push({ code, kind, sign, symbol, options: options(kind, sign) });
    }
    must(text.get(`${code} code`) === code, `${tag}: code of ${code}`);
    const symbol = text.get(`${code} symbol`);
    const narrow = text.get(`${code} narrowSymbol`);
    if (symbol !== code) currency.Symbol = symbol;
    if (narrow !== symbol) currency.Narrow = narrow;
    const name = display.of(code);
    if (name !== code) currency.Name = name;
    const formatter = new Intl.NumberFormat(tag, { ...named, currency: code });
    const names = reps.map((value) => ({ sign: "", cat: category(value), one: value === "1", text: formatter.formatToParts(Number(value)).findLast((p) => p.type === "currency").value }));
    // Without plural forms the name after a number is Name, or the code.
    if (names.some((o) => o.text !== (currency.Name ?? code))) currency.Plural = forms(names, `name of ${code}`);
    const { lead, rest } = split(formatter.formatToParts(1234567.5));
    if (lead) currency.Lead = lead;
    const usual = data.Name ?? data.Decimal;
    const separator = (type, fallback) => (rest.find((p) => p.type === type)?.value ?? fallback) === fallback;
    if (!separator("group", usual.Group ?? ",") || !separator("decimal", usual.Decimal ?? ".")) currency.Separators = symbols({ ...named, currency: code });
    if (Object.keys(currency).length) currencies[code] = currency;
  }

  // The patterns of the currencies: with a symbol, with letters next to the number, and the
  // currencies that differ from those.
  const spaced = (c) => !/[\p{S}\p{Z}]/u.test(c);
  for (const entry of entries) entry.pattern = signedPattern(entry.options, 1);
  const common = (list, fallback) => {
    const count = new Map();
    for (const e of list) {
      const key = JSON.stringify(e.pattern);
      count.set(key, (count.get(key) ?? 0) + 1);
    }
    return count.size ? JSON.parse([...count].sort((a, b) => b[1] - a[1])[0][0]) : fallback;
  };
  const kinds = ["standard", "accounting"].map((sign) => {
    const list = entries.filter((e) => e.sign === sign);
    const byCode = common(list.filter((e) => e.kind === "code"));
    const plain = common(
      list.filter((e) => !spaced([...e.symbol][0]) && !spaced([...e.symbol].at(-1))),
      byCode,
    );
    const first = plain[0].indexOf(CUR) < plain[0].indexOf(NUM);
    const letter = (e) => spaced(first ? [...e.symbol].at(-1) : [...e.symbol][0]);
    const alpha = common(list.filter(letter), plain);
    return { plain, alpha, letter };
  });
  data.Currency = kinds.map((k) => k.plain);
  if (!same(data.Currency, kinds.map((k) => k.alpha))) data.Alpha = kinds.map((k) => k.alpha);
  const overrides = {};
  const separators = new Map();
  for (const { code, kind, sign, symbol, options, pattern } of entries) {
    const style = kinds[sign === "standard" ? 0 : 1];
    const expected = style.letter({ symbol }) ? style.alpha : style.plain;
    // A currency may bring separators of its own, such as "$" for the escudo.
    const key = `${code} ${symbol} ${sign}`;
    if (!separators.has(key)) separators.set(key, symbols(options));
    const own = separators.get(key);
    const usual = (sign === "standard" ? data.Money : data.Accounting) ?? data.Decimal;
    if (same(pattern, expected) && same(own, usual)) continue;
    overrides[`${code} ${kind} ${sign}`] = same(own, usual) ? { Pattern: pattern } : { Pattern: pattern, Symbols: own };
  }
  if (Object.keys(overrides).length) data.Overrides = overrides;

  data.CurrencyName = forms(observe({ ...named, currency: "USD" }, reps, (o, n) => render(split(parts(o, n)).rest)), "currency name");

  // ------------------------------------------------------------ compact

  const compact = (options, what) => {
    const rows = [];
    for (let magnitude = 3; magnitude <= 20; magnitude++) {
      const values = [];
      for (let k = 10; k < 100; k++) values.push(k * 10 ** (magnitude - 1));
      for (const k of [100, 101, 102, 103, 104, 106, 109, 111, 121, 125]) values.push(k * 10 ** (magnitude - 2));
      const shown = values.map((value) => {
        const all = parts(options, value);
        const digits = all.filter((p) => ["integer", "decimal", "fraction"].includes(p.type)).map((p) => (p.type === "decimal" ? "." : latin(p.value))).join("");
        return { value, digits, text: render(all) };
      });
      const exponents = new Set(shown.filter((s) => s.digits && Number(s.digits) !== 0).map((s) => Math.round(Math.log10(s.value / Number(s.digits)))));
      // Rounding to two digits moves the logarithm by less than a half.
      must(exponents.size === 1, `${tag}: ${what} 1e${magnitude}: exponents ${[...exponents]}`);
      const [power] = exponents;
      const observed = [];
      const signs = new Set();
      for (const s of shown) {
        // A pattern without digits stands for the value rounded as compact rounds it.
        const whole = s.value / 10 ** power;
        const scaled = s.digits || String(whole < 100 ? Number(whole.toPrecision(2)) : Math.round(whole));
        const o = { sign: "", cat: category(scaled), one: scaled === "1", text: s.text };
        observed.push(o);
        if (signs.has(o.cat) && !o.one) continue;
        signs.add(o.cat);
        observed.push({ ...o, sign: "-", text: draw(options, -s.value) });
        observed.push({ ...o, sign: "+", text: draw({ ...options, signDisplay: "always" }, s.value) });
      }
      // Fractions may take plural categories that no whole number of the row does.
      const tenth = 10 ** (magnitude - power);
      const mantissas = tenth === 1 ? [1.1, 1.4, 1.5, 2.5, 5.5] : [tenth + 4, ...[1, 1.5, 2, 2.5, 5].map((k) => k * tenth + 0.5)];
      for (const mantissa of mantissas) {
        const value = mantissa * 10 ** power;
        const fractional = { ...options, maximumFractionDigits: 1 };
        const all = parts(fractional, value);
        const digits = all.filter((p) => ["integer", "decimal", "fraction"].includes(p.type)).map((p) => (p.type === "decimal" ? "." : latin(p.value))).join("");
        if (!digits) continue;
        const o = { sign: "", cat: category(digits), one: digits === "1", text: render(all) };
        observed.push(o);
        if (signs.has(o.cat)) continue;
        signs.add(o.cat);
        observed.push({ ...o, sign: "-", text: draw(fractional, -value) });
        observed.push({ ...o, sign: "+", text: draw({ ...fractional, signDisplay: "always" }, value) });
      }
      // Without a sample of its own, "other" would hold the form of another category.
      const reachable = Array.from({ length: Math.min(9 * tenth, 200) }, (_, i) => tenth + i).flatMap((n) => [`${n}`, `${n}.5`]);
      must(observed.some((o) => o.cat === "other") || !reachable.some((text) => category(text) === "other"), `${tag}: ${what} 1e${magnitude}: no sample of "other"`);
      const row = {};
      if (power) row.Exponent = power;
      row.Forms = forms(observed, `${what} 1e${magnitude}`);
      rows.push(row);
    }
    // The last row stands for every larger magnitude.
    while (rows.length > 1 && same(rows.at(-1), rows.at(-2))) rows.pop();
    return rows;
  };
  // A row that reads as the number in full holds nothing.
  const bare = (rows, full) => rows.map((row) => (!row.Exponent && same(row.Forms, full) ? {} : row));
  const asForms = ([positive, minus, always]) => ({ other: positive, ...(minus && { "-other": minus }), ...(always && { "+other": always }) });
  const short = bare(compact({ notation: "compact" }, "compact"), { other: NUM });
  const long = bare(compact({ notation: "compact", compactDisplay: "long" }, "long compact"), { other: NUM });
  data.Compact = [short, same(short, long) ? null : long];
  const usd = entries.find((e) => e.code === "USD" && e.kind === "code" && e.sign === "standard");
  const pure = entries.find((e) => e.kind === "symbol" && e.sign === "standard" && !kinds[0].letter(e) && same(e.pattern, kinds[0].plain));
  const money = (entry) => bare(compact({ ...entry.options, notation: "compact" }, `compact ${entry.code}`), asForms(entry.pattern));
  data.CurrencyCompact = money(pure ?? usd);
  const alpha = money(usd);
  if (!same(alpha, data.CurrencyCompact)) data.AlphaCompact = alpha;

  // ------------------------------------------------------------ units

  data.Units = [];
  data.Per = [];
  data.Compounds = [];
  for (const unitDisplay of DISPLAYS) {
    const options = (unit) => ({ style: "unit", unit, unitDisplay });
    const simple = {};
    const five = {};
    const one = {};
    for (const unit of UNITS) {
      simple[unit] = forms(observe(options(unit), reps), `${unitDisplay} ${unit}`);
      five[unit] = draw(options(unit), 5);
      one[unit] = draw(options(unit), 1);
    }
    data.Units.push(simple);
    const per = {};
    const compounds = {};
    const made = new Map();
    for (const denominator of UNITS) {
      const votes = new Map();
      for (const numerator of UNITS) {
        const unit = `${numerator}-per-${denominator}`;
        const formatter = new Intl.NumberFormat(tag, options(unit));
        const full = render(formatter.formatToParts(5));
        made.set(unit, [full, render(formatter.formatToParts(1))]);
        const at = full.indexOf(five[numerator]);
        if (at < 0) continue;
        const add = JSON.stringify([full.slice(0, at), full.slice(at + five[numerator].length)]);
        votes.set(add, (votes.get(add) ?? 0) + 1);
      }
      per[denominator] = votes.size ? JSON.parse([...votes].sort((a, b) => b[1] - a[1])[0][0]) : ["", ""];
    }
    for (const numerator of UNITS)
      for (const denominator of UNITS) {
        const unit = `${numerator}-per-${denominator}`;
        const [before, after] = per[denominator];
        const [full5, full1] = made.get(unit);
        if (full5 === before + five[numerator] + after && full1 === before + one[numerator] + after) continue;
        compounds[unit] = forms(observe(options(unit), reps), `${unitDisplay} ${unit}`);
      }
    data.Per.push(per);
    data.Compounds.push(compounds);
  }

  // Intl writes an abbreviated percent, short or narrow, with a unit pattern of its own.
  const small = reps.filter((value) => Number(value) < 1000);
  const percent = ["short", "narrow"].map((unitDisplay) =>
    forms(observe({ style: "unit", unit: "percent", unitDisplay, notation: "compact" }, small), `compact ${unitDisplay} percent`),
  );
  if (percent.some((value, i) => !same(value, data.Units[i].percent))) data.CompactPercent = percent;

  // A name in full may start with the symbol, which abbreviated amounts leave out.
  const nameOf = (code, notation, n) => new Intl.NumberFormat(tag, { ...named, currency: code, notation }).formatToParts(n).findLast((p) => p.type === "currency").value;
  if (nameOf("USD", "compact", 2e6) !== nameOf("USD", "standard", 2e6))
    for (const code of CODES) {
      const full = nameOf(code, "standard", 2e6);
      const bare = nameOf(code, "compact", 2e6);
      if (full === bare) continue;
      must(full.endsWith(bare), `${tag}: compact name of ${code}`);
      const currency = (currencies[code] ??= {});
      currency.Trail = full.slice(0, -bare.length);
      // The plural forms hold the names without it.
      const strip = (name) => (name.startsWith(currency.Trail) ? name.slice(currency.Trail.length) : name);
      if (currency.Plural) currency.Plural = Object.fromEntries(Object.entries(currency.Plural).map(([k, v]) => [k, strip(v)]));
      else currency.Plural = { other: strip(full) };
    }

  if (Object.keys(currencies).length) data.Currencies = currencies;
  return data;
}

// ---------------------------------------------------------------- tables of every locale

if (process.argv[1] === import.meta.filename) {
  const source = readFileSync(resolve(process.env.PRECISEKIT, "src/modules/formatter/country-currencies.ts"), "utf8");
  const pack = (name) => JSON.stringify(new RegExp(`const ${name} =\\s*"([^"]*)"`).exec(source)[1]);
  const digits = CODES.map((code) => [code, new Intl.NumberFormat("en-US", { style: "currency", currency: code }).resolvedOptions().maximumFractionDigits]);
  const target = resolve(import.meta.dirname, "../internal/data/currencies.go");
  writeFileSync(
    target,
    `// Code generated by gen/numbers.mjs; DO NOT EDIT.
// Intl data of Node ${process.versions.node} (ICU ${process.versions.icu}, CLDR ${process.versions.cldr}).

package data

// SupportedCurrencies are the active legal-tender codes (Unicode CLDR 48.2.0, as packaged by precisekit).
const SupportedCurrencies = ${pack("SUPPORTED_CURRENCY_CODES")}

// CountryCurrencies lists "region:code|code" for every region (same source).
const CountryCurrencies = ${pack("COUNTRY_CURRENCY_PACK")}

// CurrencyDigits holds the codes that do not have two decimals.
var CurrencyDigits = map[string]int{
${digits.filter(([, d]) => d !== 2).map(([c, d]) => `"${c}": ${d},`).join("\n")}
}
`,
  );
  execFileSync("gofmt", ["-w", target]);
}
