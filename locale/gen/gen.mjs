// Writes ../internal/data from the Intl data of Node, so that package locale formats as
// precisekit does there. Run from this directory:
//   PRECISEKIT=/path/to/precisekit node gen.mjs
// The currency and region lists come from precisekit (Unicode CLDR 48.2.0 data).
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";

const LOCALES = ["en-US", "vi-VN", "th-TH"];
const q = (s) => JSON.stringify(s).replace(/[\u007f-\uffff]/g, (c) => (/[\p{L}\p{M}\p{N}\p{P}\p{S}]/u.test(c) ? c : "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0")));
const must = (ok, message) => {
  if (!ok) throw new Error(message);
};

const source = readFileSync(resolve(process.env.PRECISEKIT, "src/modules/formatter/country-currencies.ts"), "utf8");
const pack = (name) => new RegExp(`const ${name} =\\s*"([^"]*)"`).exec(source)[1];

// render writes parts with the number as "#".
const render = (parts, currency) => {
  let out = "";
  let numbered = false;
  for (const p of parts) {
    if (["integer", "group", "decimal", "fraction"].includes(p.type)) {
      if (!numbered) out += "#";
      numbered = true;
    } else if (p.type === "currency" && currency) out += "¤";
    else out += p.value;
  }
  return out;
};

// ---------------------------------------------------------------- currencies

const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
const codes = [];
for (const a of letters) for (const b of letters) for (const c of letters) codes.push(a + b + c);

const digits = new Map();
const names = {};
const currencyPatterns = {};
for (const locale of LOCALES) {
  names[locale] = new Map();
  const display = new Intl.DisplayNames(locale, { type: "currency" });
  for (const code of codes) {
    const format = (currencyDisplay) => new Intl.NumberFormat(locale, { style: "currency", currency: code, currencyDisplay });
    const part = (f, n) => f.formatToParts(n).find((p) => p.type === "currency").value;
    const d = format("symbol").resolvedOptions().maximumFractionDigits;
    must(!digits.has(code) || digits.get(code) === d, `digits of ${code} differ`);
    digits.set(code, d);
    const name = format("name");
    const entry = [
      part(format("symbol"), 0),
      part(format("narrowSymbol"), 0),
      part(name, 1) === code ? code : part(new Intl.NumberFormat(locale, { style: "currency", currency: code, currencyDisplay: "name", maximumFractionDigits: 0, minimumFractionDigits: 0 }), 1),
      part(name, 2),
      display.of(code),
    ];
    if (entry.some((v) => v !== code)) names[locale].set(code, entry.map((v) => (v === code ? "" : v)));
    must(part(format("code"), 0) === code, `code of ${code}`);
  }
  const pattern = (currencyDisplay, currencySign, value, signDisplay = "auto") =>
    render(new Intl.NumberFormat(locale, { style: "currency", currency: "USD", currencyDisplay, currencySign, signDisplay }).formatToParts(value), true);
  // USD shows as a symbol here, so no spacing is added; "code" spacing is added at run time.
  currencyPatterns[locale] = ["standard", "accounting"].map((sign) => [pattern("symbol", sign, 1), pattern("symbol", sign, -1), pattern("symbol", sign, 1, "always")]);
  currencyPatterns[locale].push([pattern("name", "standard", 2), pattern("name", "standard", -2), pattern("name", "standard", 2, "always")]);
}

// ---------------------------------------------------------------- units

const DISPLAYS = ["short", "narrow", "long"];
const UNITS = Intl.supportedValuesOf("unit");
const unitPattern = (locale, unit, unitDisplay, n) => {
  const parts = new Intl.NumberFormat(locale, { style: "unit", unit, unitDisplay }).formatToParts(n);
  return render(parts, false);
};
const units = {};
const per = {};
const compounds = {};
for (const locale of LOCALES) {
  units[locale] = [];
  per[locale] = [];
  compounds[locale] = [];
  for (const display of DISPLAYS) {
    const simple = new Map(UNITS.map((u) => [u, [unitPattern(locale, u, display, 1), unitPattern(locale, u, display, 2)]]));
    units[locale].push(simple);
    // What "per <unit>" adds around the numerator: the most common addition wins.
    const perUnit = new Map();
    for (const denominator of UNITS) {
      const votes = new Map();
      for (const numerator of UNITS) {
        const full = unitPattern(locale, `${numerator}-per-${denominator}`, display, 2);
        const base = simple.get(numerator)[1];
        const at = full.indexOf(base);
        if (at < 0) continue;
        const add = JSON.stringify([full.slice(0, at), full.slice(at + base.length)]);
        votes.set(add, (votes.get(add) ?? 0) + 1);
      }
      perUnit.set(denominator, JSON.parse([...votes].sort((a, b) => b[1] - a[1])[0][0]));
    }
    per[locale].push(perUnit);
    const exceptions = new Map();
    for (const numerator of UNITS)
      for (const denominator of UNITS) {
        const unit = `${numerator}-per-${denominator}`;
        const [pre, post] = perUnit.get(denominator);
        const want = [1, 2].map((n) => unitPattern(locale, unit, display, n));
        const got = simple.get(numerator).map((p) => pre + p + post);
        if (want[0] !== got[0] || want[1] !== got[1]) exceptions.set(unit, want);
      }
    compounds[locale].push(exceptions);
    console.log(locale, display, "compound exceptions", exceptions.size);
  }
}

// ---------------------------------------------------------------- compact

const compact = {};
for (const locale of LOCALES) {
  compact[locale] = ["short", "long"].map((compactDisplay) => {
    const rows = [];
    for (let magnitude = 3; magnitude <= 14; magnitude++) {
      const row = [1, 2, 5].map((lead) => {
        const parts = new Intl.NumberFormat(locale, { notation: "compact", compactDisplay }).formatToParts(lead * 10 ** magnitude);
        const shown = parts.filter((p) => p.type === "integer" || p.type === "group").map((p) => p.value).join("").replace(/\D/g, "").length;
        const at = parts.findIndex((p) => p.type === "compact");
        const suffix = at < 0 ? "" : parts.slice(at - (parts[at - 1].type === "literal" ? 1 : 0)).map((p) => p.value).join("");
        return [at < 0 ? 0 : magnitude + 1 - shown, suffix];
      });
      must(row.every((r) => JSON.stringify(r) === JSON.stringify(row[0])), `plural compact ${locale} ${compactDisplay} ${magnitude}`);
      rows.push(row[0]);
    }
    return rows;
  });
}

// ---------------------------------------------------------------- output

const perLocale = (name, type, body) => `var ${name} = map[string]${type}{\n${LOCALES.map((l) => `${q(l)}: ${body(l)},\n`).join("")}}\n\n`;
const map = (entries, value) => `{\n${[...entries].map(([k, v]) => `${q(k)}: ${value(v)},\n`).join("")}}`;
const list = (values) => `{${values.map(q).join(", ")}}`;

const header = `// Code generated by gen/gen.mjs; DO NOT EDIT.
// Intl data of Node ${process.versions.node} (ICU ${process.versions.icu}, CLDR ${process.versions.cldr}, tz ${process.versions.tz}).

`;
const save = (file, body) => {
  const target = resolve(import.meta.dirname, "../internal/data", file);
  writeFileSync(target, header + "package data\n\n" + body);
  execFileSync("gofmt", ["-w", target]);
};

let out = `// SupportedCurrencies are the active legal-tender codes (Unicode CLDR 48.2.0, as packaged by precisekit).
const SupportedCurrencies = ${q(pack("SUPPORTED_CURRENCY_CODES"))}

// CountryCurrencies lists "region:code|code" for every region (same source).
const CountryCurrencies = ${q(pack("COUNTRY_CURRENCY_PACK"))}

`;
out += `// CurrencyDigits holds the codes that do not have two decimals.\nvar CurrencyDigits = map[string]int${map([...digits].filter(([, d]) => d !== 2), String)}\n\n`;
out += "// CurrencyNames holds symbol, narrow symbol, singular, plural and display name. An empty\n// string stands for the code.\n";
out += perLocale("CurrencyNames", "map[string][5]string", (l) => map(names[l], list));
out += "// CurrencyPatterns holds positive, negative and plus patterns for standard, accounting and\n// name display. # is the number, ¤ the currency.\n";
out += perLocale("CurrencyPatterns", "[3][3]string", (l) => `{${currencyPatterns[l].map(list).join(", ")}}`);
out += "// UnitPatterns holds the singular and plural pattern per unit for short, narrow and long.\n";
out += perLocale("UnitPatterns", "[3]map[string][2]string", (l) => `{\n${units[l].map((m) => map(m, list)).join(",\n")},\n}`);
out += "// PerUnitAffixes holds what \"per unit\" puts before and after a pattern.\n";
out += perLocale("PerUnitAffixes", "[3]map[string][2]string", (l) => `{\n${per[l].map((m) => map(m, list)).join(",\n")},\n}`);
out += "// CompoundPatterns holds the compound units that PerUnitAffixes gets wrong.\n";
out += perLocale("CompoundPatterns", "[3]map[string][2]string", (l) => `{\n${compounds[l].map((m) => map(m, list)).join(",\n")},\n}`);
out += "// Compact is the power of ten to divide by and the suffix.\ntype Compact struct {\nExponent int\nSuffix string\n}\n\n";
out += "// CompactPatterns holds, for short and long and for magnitudes 3 to 14, the compact form.\n";
out += perLocale("CompactPatterns", "[2][12]Compact", (l) => `{\n${compact[l].map((rows) => `{${rows.map(([e, s]) => `{${e}, ${q(s)}}`).join(", ")}}`).join(",\n")},\n}`);
save("numbers.go", out);

// ---------------------------------------------------------------- date names and patterns

const utc = (y, m, d, h = 0, min = 0, s = 0) => {
  const date = new Date(Date.UTC(2000, 0, 1, h, min, s));
  date.setUTCFullYear(y, m, d);
  return date;
};
const WIDTHS = ["short", "long", "narrow"];
const STYLES = ["", "full", "long", "medium", "short"];
const range = (n) => Array.from({ length: n }, (_, i) => i);
const partOf = (locale, options, date, type) => {
  const part = new Intl.DateTimeFormat(locale, { ...options, timeZone: "UTC" }).formatToParts(date).find((p) => p.type === type);
  return part ? part.value : "";
};

// Names as formatDate reads them.
const eras = {};
const months = {};
const weekdays = {};
const periods = {};
const weeks = {};
for (const l of LOCALES) {
  eras[l] = [-2000, 2000].map((y) => WIDTHS.map((w) => partOf(l, { era: w }, utc(y, 0, 1), "era")));
  months[l] = [true, false].map((formatting) =>
    WIDTHS.map((w) => range(12).map((m) => partOf(l, formatting ? { month: w, day: "numeric" } : { month: w }, utc(2000, m, 15), "month"))),
  );
  weekdays[l] = WIDTHS.map((w) => range(7).map((d) => partOf(l, { weekday: w }, utc(2000, 0, 2 + d), "weekday")));
  periods[l] = [1, 13].map((h) => partOf(l, { hour: "numeric", hour12: true }, utc(2000, 0, 1, h), "dayPeriod"));
  const info = new Intl.Locale(l).getWeekInfo();
  weeks[l] = [info.firstDay % 7, info.minimalDays ?? 1];
}

// Patterns of dateStyle and timeStyle. Each field becomes {code}.
const probe = utc(2026, 2, 5, 4, 7, 9);
const stylePatterns = {};
const styleMonths = {};
const styleWeekdays = {};
for (const l of LOCALES) {
  styleMonths[l] = [];
  styleWeekdays[l] = [];
  stylePatterns[l] = STYLES.map((dateStyle) =>
    STYLES.map((timeStyle) => {
      const options = { timeZone: "UTC" };
      if (dateStyle) options.dateStyle = dateStyle;
      if (timeStyle) options.timeStyle = timeStyle;
      const format = new Intl.DateTimeFormat(l, options);
      const at = STYLES.indexOf(dateStyle);
      let pattern = "";
      for (const { type, value } of format.formatToParts(probe)) {
        const pad = (short, long) => (value.length === 2 && value[0] === "0" ? long : short);
        const nameIndex = (count, date, list) => {
          const found = range(count).map((i) => format.formatToParts(date(i)).find((p) => p.type === type).value);
          const key = JSON.stringify(found);
          let index = list.findIndex((other) => JSON.stringify(other) === key);
          if (index < 0) index = list.push(found) - 1;
          return index;
        };
        let code = "";
        if (type === "literal") pattern += value;
        else if (type === "weekday") code = "W" + nameIndex(7, (d) => utc(2000, 0, 2 + d), styleWeekdays[l]);
        else if (type === "month" && !/^\d+$/.test(value)) code = "N" + nameIndex(12, (m) => utc(2026, m, 15), styleMonths[l]);
        else if (type === "month") code = pad("M", "MM");
        else if (type === "day") code = pad("d", "dd");
        else if (type === "year") code = value.length === 2 ? "yy" : "y";
        else if (type === "era") code = "G";
        else if (type === "hour") code = format.resolvedOptions().hourCycle === "h12" ? pad("h", "hh") : pad("H", "HH");
        else if (type === "minute") code = pad("m", "mm");
        else if (type === "second") code = pad("s", "ss");
        else if (type === "dayPeriod") code = "a";
        else if (type === "timeZoneName") code = timeStyle === "full" ? "zzzz" : "z";
        else throw new Error(`part ${type} in ${l} ${dateStyle} ${timeStyle}`);
        if (code) pattern += `{${code}}`;
      }
      return pattern;
    }),
  );
}

// Relative time: the patterns for one and many, and the phrases of numeric "auto".
const RELATIVE = ["year", "month", "week", "day", "hour", "minute", "second"];
const relative = {};
const phrases = {};
for (const l of LOCALES) {
  const always = new Intl.RelativeTimeFormat(l);
  const auto = new Intl.RelativeTimeFormat(l, { numeric: "auto" });
  const pattern = (n, unit) => always.formatToParts(n, unit).map((p) => (p.unit ? "#" : p.value)).join("").replace(/#+/g, "#");
  relative[l] = RELATIVE.map((unit) => [-1, -2, 1, 2].map((n) => pattern(n, unit)));
  phrases[l] = RELATIVE.map((unit) =>
    new Map([-3, -2, -1, 0, 1, 2, 3].flatMap((n) => (auto.format(n, unit) === always.format(n, unit) ? [] : [[n, auto.format(n, unit)]]))),
  );
}

const nested = (v) => (Array.isArray(v) ? `{${v.map(nested).join(", ")}}` : typeof v === "number" ? String(v) : q(v));
out = "// Eras holds, before and after year 1, the short, long and narrow era name.\n";
out += perLocale("Eras", "[2][3]string", (l) => nested(eras[l]));
out += "// Months holds the formatting and standalone month names, short, long and narrow.\n";
out += perLocale("Months", "[2][3][12]string", (l) => nested(months[l]));
out += "// Weekdays holds the weekday names from Sunday, short, long and narrow.\n";
out += perLocale("Weekdays", "[3][7]string", (l) => nested(weekdays[l]));
out += "// DayPeriods holds the names of AM and PM.\n" + perLocale("DayPeriods", "[2]string", (l) => nested(periods[l]));
out += "// Weeks holds the first weekday, Sunday being 0, and the minimal days of the first week.\n";
out += perLocale("Weeks", "[2]int", (l) => nested(weeks[l]));
out += "// StylePatterns is indexed by dateStyle and timeStyle: none, full, long, medium, short.\n";
out += perLocale("StylePatterns", "[5][5]string", (l) => nested(stylePatterns[l]));
out += "// StyleMonths and StyleWeekdays are the name lists that {N0} and {W0} of StylePatterns pick.\n";
out += perLocale("StyleMonths", "[][12]string", (l) => nested(styleMonths[l]));
out += perLocale("StyleWeekdays", "[][7]string", (l) => nested(styleWeekdays[l]));
out += "// Relative holds, for year to second, the patterns of -1, -2, 1 and 2.\n";
out += perLocale("Relative", "[7][4]string", (l) => nested(relative[l]));
out += "// RelativePhrases holds the phrases that replace a pattern when numeric is auto.\n// Negative zero reads like zero.\n";
out += perLocale("RelativePhrases", "[7]map[string]string", (l) => `{${phrases[l].map((m) => map([...m].map(([n, v]) => [String(n), v]), q)).join(",\n")}}`);
save("dates.go", out);
