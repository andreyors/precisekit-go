// Records Intl number formatting and the precisekit parsers for every locale: the first line
// lists the calls, each following line the results of one locale in that order.
// PRECISEKIT=/path/to/clone node scripts/record/numbers.mjs
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { gzipSync } from "node:zlib";
import { pk } from "./lib.mjs";
import { allTags } from "../../locale/gen/tags.mjs";

const cases = [];
const add = (fn, value, options = {}) => cases.push({ fn, v: value, o: options });
const format = (value, options) => add("format", value, options);

for (const v of ["-1234567.891", "1234", "12345.6", "0"]) format(v);
format("1234", { useGrouping: "min2" });
format("1234", { useGrouping: "always" });
format("1234567", { useGrouping: false });
format("1.5", { signDisplay: "always" });
format("0", { signDisplay: "exceptZero" });
for (const v of ["-0.1234", "12.345"]) format(v, { style: "percent", maximumFractionDigits: 1 });
format("0.05", { style: "percent", signDisplay: "always" });
const money = (value, currency, more) => format(value, { style: "currency", currency, ...more });
for (const code of ["USD", "EUR", "JPY", "CHF", "INR", "XYZ"]) money("-1234567.5", code);
for (const currencyDisplay of ["code", "narrowSymbol"]) money("12345.6", "USD", { currencyDisplay });
money("-1234.5", "USD", { currencySign: "accounting" });
money("1234.5", "EUR", { currencySign: "accounting", signDisplay: "always" });
for (const v of ["1", "2", "-5.5", "1000000"]) money(v, "USD", { currencyDisplay: "name" });
money("0", "GBP", { currencyDisplay: "name", maximumFractionDigits: 0, minimumFractionDigits: 0 });
const compact = (value, more) => format(value, { notation: "compact", ...more });
for (const v of ["999", "1000", "-1234", "21000", "1500000", "2000000000", "5500000000000", "123000000000000000"]) compact(v);
for (const v of ["1000", "-1234", "2000000", "11000000", "1000000000", "3000000000000"]) compact(v, { compactDisplay: "long" });
for (const v of ["950", "1234", "-2500000"]) compact(v, { style: "currency", currency: "USD" });
compact("1500000", { style: "currency", currency: "EUR", compactDisplay: "long" });
compact("2000000", { style: "currency", currency: "USD", currencyDisplay: "name", compactDisplay: "long" });
compact("123.45", { style: "percent" });
compact("2000000", { style: "unit", unit: "meter", unitDisplay: "long", compactDisplay: "long" });
// Fractions before a compact unit take plural forms that whole numbers never do.
for (const v of ["1500", "15500", "-15500", "1250000", "12500000", "-2500000000"]) compact(v, { compactDisplay: "long", maximumFractionDigits: 1 });
for (const v of ["15500", "-15500", "1250000000"]) compact(v, { style: "currency", currency: "USD", maximumFractionDigits: 1 });
// Short and narrow percent units are grouped as percentages; compact ones keep a denominator.
for (const unitDisplay of ["short", "narrow", "long"]) {
  format("-1234567.8", { style: "unit", unit: "percent", unitDisplay });
  format("1234567", { style: "unit", unit: "percent-per-hour", unitDisplay });
  compact("5", { style: "unit", unit: "percent-per-hour", unitDisplay });
  compact("-1234567", { style: "unit", unit: "percent-per-meter", unitDisplay });
}
// Zero, the first number of its category, has no plus sign to stand for the others.
format("102", { style: "unit", unit: "percent", signDisplay: "always" });
for (const v of ["123456", "-0.000123", "1"]) format(v, { notation: "scientific" });
format("1234567", { notation: "engineering" });
for (const v of ["0", "1", "2", "3", "5", "11", "21", "101", "1.5", "1000000"]) format(v, { style: "unit", unit: "day", unitDisplay: "long" });
for (const unitDisplay of ["short", "narrow", "long"]) {
  format("-3.5", { style: "unit", unit: "celsius", unitDisplay });
  format("50", { style: "unit", unit: "kilometer-per-hour", unitDisplay });
  format("2", { style: "unit", unit: "byte-per-second", unitDisplay });
  format("1", { style: "unit", unit: "percent", unitDisplay });
}
format("7", { style: "unit", unit: "kilogram" });
for (const code of ["USD", "EUR", "THB", "XYZ"]) {
  add("symbol", code, { display: "symbol" });
  add("symbol", code, { display: "narrowSymbol" });
  add("name", code);
}
add("bytes", "1234567");
add("bytes", "999");

// Parsers read what Intl writes for a value, and text grouped where it may not be.
const parser = (fn, value, format, options) => cases.push({ fn, v: value, o: options ?? {}, write: format });
for (const v of ["-1234567.891", "1234", "0.5"]) parser("parseNumber", v, {});
parser("parseNumber", "1234", { useGrouping: "always" });
parser("parseNumber", "-12345.6", {});
parser("parsePercent", "-12.345", { style: "percent", maximumFractionDigits: 4 });
for (const [currencyDisplay, currencySign] of [["symbol", "standard"], ["symbol", "accounting"], ["code", "standard"], ["narrowSymbol", "accounting"]])
  parser("parseCurrency", "-1234567.5", { style: "currency", currency: "USD", currencyDisplay, currencySign }, { currency: "USD", display: currencyDisplay, sign: currencySign });
parser("parseCurrency", "1234", { style: "currency", currency: "EUR" }, { currency: "EUR" });

function run(tag, c) {
  const { fn, v, o } = c;
  if (fn === "format") return new Intl.NumberFormat(tag, o).format(v);
  if (fn === "symbol") return new Intl.NumberFormat(tag, { style: "currency", currency: v, currencyDisplay: o.display }).formatToParts(0).find((p) => p.type === "currency").value;
  if (fn === "name") return new Intl.DisplayNames(tag, { type: "currency" }).of(v);
  if (fn === "bytes") return pk.formatBytes(Number(v), { locale: tag });
  const text = new Intl.NumberFormat(tag, { maximumFractionDigits: 20, ...c.write }).format(v);
  let ok;
  try {
    if (fn === "parseNumber") ok = pk.parseLocalizedNumber(text, { locale: tag });
    else if (fn === "parsePercent") ok = pk.parseLocalizedPercent(text, { locale: tag });
    else ok = pk.parseLocalizedCurrency(text, { locale: tag, currency: o.currency, currencyDisplay: o.display, currencySign: o.sign });
  } catch {
    ok = null;
  }
  return [text, ok];
}

const tags = allTags();
const lines = [JSON.stringify({ node: process.versions.node, cases: cases.map(({ write, ...c }) => c) })];
for (const tag of tags) lines.push(JSON.stringify({ tag, ok: cases.map((c) => run(tag, c)) }));
const out = gzipSync(lines.join("\n") + "\n", { level: 9 });
out[9] = 255;
writeFileSync(resolve(import.meta.dirname, "../../locale/testdata/parity/numbers.jsonl.gz"), out);
console.log(`${tags.length} locales x ${cases.length} calls, ${out.length} bytes`);
