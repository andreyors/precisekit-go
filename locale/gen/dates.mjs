// dates(tag) returns the data.DateData of one locale, read from the Intl data of Node.
// `node dates.mjs check [tag...]` compares what that data renders with Intl at random
// instants, for every language tag and differing region when no tag is given.
import { pathToFileURL } from "node:url";

const STYLES = ["", "full", "long", "medium", "short"];
const WIDTHS = ["short", "long", "narrow"];
export const RELATIVE_UNITS = ["year", "month", "week", "day", "hour", "minute", "second"];
export const CATEGORIES = ["zero", "one", "two", "few", "many", "other"];
// The most years FormatRelativeTime can count: two times 8.64e15 ms in years.
const MOST = 547_581;
const DAY = 86_400_000;
const range = (n) => Array.from({ length: n }, (_, i) => i);

export const utc = (y, m, d, h = 0, min = 0, s = 0) => {
  const date = new Date(Date.UTC(2000, 0, 1, h, min, s));
  date.setUTCFullYear(y, m, d);
  return date;
};

const formats = new Map();
const dtf = (locale, options) => {
  const key = locale + JSON.stringify(options);
  let format = formats.get(key);
  if (!format) formats.set(key, (format = new Intl.DateTimeFormat(locale, { timeZone: "UTC", ...options })));
  return format;
};
const partOf = (locale, options, date, type) => dtf(locale, options).formatToParts(date).find((p) => p.type === type)?.value ?? "";

export const digitsOf = (numberingSystem) => {
  const format = new Intl.NumberFormat(`en-US-u-nu-${numberingSystem}`);
  const digits = range(10).map((i) => format.format(i));
  return digits.join("") === "0123456789" ? "" : digits.join("");
};
const asciiDigits = (text, digits) => (digits ? Array.from(digits).reduce((t, d, i) => t.replaceAll(d, String(i)), text) : text);

// monthOf is the month, from 0, of an instant in a calendar.
const monthOf = (calendar, date) => Number(partOf(`en-US-u-ca-${calendar}`, { month: "numeric" }, date, "month")) - 1;
// monthDates holds an instant in the middle of each month of a calendar.
const monthDates = (calendar) => {
  const dates = [];
  for (let day = 0; day < 366; day += 10) {
    const date = new Date(utc(2025, 0, 1).getTime() + day * DAY);
    const month = monthOf(calendar, date);
    if (!dates[month]) dates[month] = date;
  }
  return dates;
};

// names are what FormatDate reads. It writes Gregorian fields, so the names are those of the
// Gregorian calendar whatever calendar the locale prefers.
const names = (tag) => {
  const locale = `${tag}-u-ca-gregory`;
  const Eras = [-2000, 2000].map((y) => WIDTHS.map((w) => partOf(locale, { era: w }, utc(y, 0, 1), "era")));
  const Months = [true, false].map((formatting) =>
    WIDTHS.map((w) => range(12).map((m) => partOf(locale, formatting ? { month: w, day: "numeric" } : { month: w }, utc(2000, m, 15), "month"))),
  );
  const Weekdays = WIDTHS.map((w) => range(7).map((d) => partOf(locale, { weekday: w }, utc(2000, 0, 2 + d), "weekday")));
  // The two-letter form is the first two UTF-16 units of the short name, as precisekit cuts it.
  const TinyWeekdays = Weekdays[0].map((name) => name.slice(0, 2).toWellFormed());
  const DayPeriods = [1, 13].map((h) => partOf(locale, { hour: "numeric", hour12: true }, utc(2000, 0, 1, h), "dayPeriod"));
  const info = new Intl.Locale(tag).getWeekInfo();
  return {
    Eras,
    Months,
    Weekdays,
    TinyWeekdays,
    DayPeriods,
    LowerDayPeriods: DayPeriods.map((p) => p.toLowerCase()),
    Weeks: [info.firstDay % 7, info.minimalDays ?? 1],
  };
};

// styles turns dateStyle and timeStyle into patterns, each field a {code}.
const styles = (tag) => {
  const resolved = dtf(tag, { dateStyle: "full" }).resolvedOptions();
  const calendar = resolved.calendar;
  if (!["gregory", "buddhist", "persian"].includes(calendar)) throw new Error(`calendar ${calendar} of ${tag}`);
  const Digits = digitsOf(resolved.numberingSystem);
  const native = (n) => String(n).replace(/\d/g, (d) => (Digits ? Array.from(Digits)[d] : d));
  const lists = { W: [], N: [], G: [], P: [] };
  const listIndex = (kind, found) => {
    const key = JSON.stringify(found);
    let index = lists[kind].findIndex((other) => JSON.stringify(other) === key);
    if (index < 0) index = lists[kind].push(found) - 1;
    return index;
  };
  // 2026-04-23 has a one-digit month and day in every supported calendar but the month of
  // the Gregorian ones, which 2026-03-05 gives.
  const probe = calendar === "persian" ? utc(2026, 3, 23, 4, 7, 9) : utc(2026, 2, 5, 4, 7, 9);
  const months = monthDates(calendar);
  const Patterns = STYLES.map((dateStyle) =>
    STYLES.map((timeStyle) => {
      if (!dateStyle && !timeStyle) return "";
      const options = {};
      if (dateStyle) options.dateStyle = dateStyle;
      if (timeStyle) options.timeStyle = timeStyle;
      const format = dtf(tag, options);
      const cycle = format.resolvedOptions().hourCycle;
      const value = (date, type) => format.formatToParts(date).find((p) => p.type === type)?.value;
      let pattern = "";
      for (const part of format.formatToParts(probe)) {
        const { type } = part;
        const ascii = asciiDigits(part.value, Digits);
        const pad = (letter) => (ascii.length === 2 && ascii[0] === "0" ? letter + letter : letter);
        let code = "";
        if (type === "literal") {
          if (/[{}]/.test(part.value)) throw new Error(`brace in ${tag}`);
          pattern += part.value;
          continue;
        } else if (type === "month" && /^\d+$/.test(ascii) && !months.every((date, m) => [native(m + 1), native(String(m + 1).padStart(2, "0"))].includes(value(date, type)))) {
          code = "N" + listIndex("N", months.map((date) => value(date, type)));
        } else if (type === "weekday") code = "W" + listIndex("W", range(7).map((d) => value(utc(2000, 0, 2 + d, 12), type)));
        else if (type === "month" && !/^\d+$/.test(ascii)) code = "N" + listIndex("N", months.map((date) => value(date, type)));
        else if (type === "month") code = pad("M");
        else if (type === "day") code = pad("d");
        else if (type === "year" || type === "relatedYear") code = ascii.length === 2 ? "yy" : "y";
        else if (type === "era") code = "G" + listIndex("G", [utc(-2000, 5, 15), utc(2000, 5, 15)].map((date) => value(date, type)));
        else if (type === "hour") code = pad({ h11: "K", h12: "h", h23: "H", h24: "k" }[cycle]);
        else if (type === "minute") code = pad("m");
        else if (type === "second") code = pad("s");
        else if (type === "dayPeriod") {
          code = "P" + listIndex("P", range(24).map((h) => value(utc(2026, 2, 5, h, 30), type)));
        } else if (type === "timeZoneName") code = timeStyle === "full" ? "zzzz" : "z";
        else throw new Error(`part ${type} in ${tag} ${dateStyle} ${timeStyle}`);
        pattern += `{${code}}`;
      }
      return pattern;
    }),
  );
  // The sign that a year before 1 shows in the calendars that have no era for it.
  let Minus = "";
  if (calendar !== "gregory") {
    const year = dtf(tag, { dateStyle: "long" }).formatToParts(utc(-3000, 5, 15));
    const at = year.findIndex((p) => p.type === "year");
    const text = year[at].value;
    Minus = text.slice(0, text.search(/\p{Nd}/u));
  }
  return { Calendar: calendar, Digits, Minus, Patterns, StyleWeekdays: lists.W, StyleMonths: lists.N, StyleEras: lists.G, StylePeriods: lists.P };
};

// plurals holds the category of the integers below 200, after which they repeat every 100, and
// the integers up to MOST that do not.
const pluralCache = new Map();
const plurals = (tag) => {
  const rules = new Intl.PluralRules(tag);
  const key = rules.resolvedOptions().locale;
  let found = pluralCache.get(key);
  if (!found) {
    const category = (n) => CATEGORIES.indexOf(rules.select(n));
    const table = range(200).map(category);
    const rare = {};
    for (let n = 200; n <= MOST; n++) if (category(n) !== table[100 + (n % 100)]) rare[n] = category(n);
    pluralCache.set(key, (found = { Plural: table.join(""), PluralRare: rare }));
  }
  return found;
};

const relative = (tag) => {
  const always = new Intl.RelativeTimeFormat(tag);
  const auto = new Intl.RelativeTimeFormat(tag, { numeric: "auto" });
  const { Plural, PluralRare } = plurals(tag);
  const digits = digitsOf(always.resolvedOptions().numberingSystem);
  // How the count is grouped: {least digits that group, size of the last group, size of the others}.
  const integer = (n) => always.formatToParts(n, "year").filter((p) => p.type === "integer" || p.type === "group");
  const long = integer(123_456_789);
  const sizes = long.filter((p) => p.type === "integer").map((p) => [...p.value].length);
  const separator = long.find((p) => p.type === "group")?.value ?? "";
  const least = separator ? [2, 3, 4, 5, 6].find((d) => integer(10 ** (d - 1)).length > 1) : 0;
  if (separator && !least) throw new Error(`grouping of ${tag}`);
  const Grouping = separator ? [least, sizes.at(-1), sizes.length > 2 ? sizes.at(-2) : sizes.at(-1)] : [0, 0, 0];
  const render = (n, unit) => {
    const parts = always.formatToParts(n, unit);
    return parts.map((p) => (p.unit ? "#" : p.value)).join("").replace(/#+/g, "#");
  };
  // A count of each category that each unit can show.
  const counts = CATEGORIES.map((_, category) => {
    const at = range(200).filter((n) => Number(Plural[n]) === category);
    const rare = Object.keys(PluralRare).find((n) => PluralRare[n] === category);
    return at.length ? at : rare ? [Number(rare)] : [];
  });
  const Relative = RELATIVE_UNITS.map((unit) =>
    [-1, 1].map((sign) =>
      CATEGORIES.map((_, category) => {
        const n = counts[category].find((n) => n > 0) ?? counts[category][0];
        if (n === undefined) return "";
        return render(sign * n, unit);
      }),
    ),
  );
  const RelativePhrases = RELATIVE_UNITS.map((unit) =>
    Object.fromEntries(range(7).map((i) => i - 3).flatMap((n) => (auto.format(n, unit) === always.format(n, unit) ? [] : [[n, auto.format(n, unit)]]))),
  );
  return { Plural, PluralRare, Relative, RelativePhrases, RelativeDigits: digits, Group: separator, Grouping };
};

export const dates = (tag) => ({ ...names(tag), ...styles(tag), ...relative(tag) });

// ---------------------------------------------------------------- self-check

// floorDiv and calendarOf mirror what package locale does.
const floorDiv = (a, b) => Math.floor(a / b);
// The years that follow one which is leap by the 33-year rule but not in ICU: their first day
// comes a day early. package locale holds the same list.
const persianEarly = new Set([
  1503, 1602, 1635, 1668, 1701, 1734, 1767, 1800, 1833, 1866, 1899, 1932, 1965, 1998, 2031, 2060, 2064, 2097, 2130, 2159,
  2163, 2192, 2196, 2225, 2229, 2258, 2262, 2291, 2295, 2324, 2328, 2357, 2361, 2390, 2394, 2423, 2427, 2456, 2460, 2489,
  2493, 2522, 2526, 2555, 2559, 2588, 2592, 2621, 2625, 2654, 2658, 2687, 2691, 2720, 2724, 2749, 2753, 2757, 2782, 2786,
  2790, 2819, 2823, 2848, 2852, 2856, 2881, 2885, 2889, 2914, 2918, 2922, 2947, 2951, 2955, 2980, 2984, 2988,
]);
const persianStart = (year) => 365 * (year - 1) + floorDiv(8 * year + 21, 33) - (persianEarly.has(year) ? 1 : 0);
const persianStarts = [0, 31, 62, 93, 124, 155, 186, 216, 246, 276, 306, 336];
export const calendarOf = (calendar, time) => {
  const date = new Date(time);
  const jd = floorDiv(time, DAY) + 2440588;
  if (calendar === "persian") {
    const since = jd - 1948320;
    let year = 1 + floorDiv(33 * since + 3, 12053);
    if (since < persianStart(year)) year--;
    else if (since >= persianStart(year + 1)) year++;
    const day = since - persianStart(year);
    const month = day < 216 ? floorDiv(day, 31) : floorDiv(day - 6, 30);
    return [year, month, day - persianStarts[month] + 1];
  }
  let [year, month, day] = [date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate()];
  if (calendar === "buddhist") {
    if (floorDiv(time, DAY) < -141427) {
      const c = jd + 32082;
      const d = floorDiv(4 * c + 3, 1461);
      const e = c - floorDiv(1461 * d, 4);
      const m = floorDiv(5 * e + 2, 153);
      [year, month, day] = [d - 4800 + floorDiv(m, 10), m + 2 - 12 * floorDiv(m, 10), e - floorDiv(153 * m + 2, 5) + 1];
    }
    year += 543;
  }
  return [year, month, day];
};

const render = (data, pattern, time, zone) => {
  const date = new Date(time);
  const [year, month, day] = calendarOf(data.Calendar, time);
  const hours = date.getUTCHours();
  const digits = Array.from(data.Digits || "0123456789");
  const number = (value, width) => Array.from(String(value).padStart(width, "0"), (d) => digits[d]).join("");
  return pattern.replace(/\{([^}]*)\}/g, (_, code) => {
    const list = Number(code.slice(1));
    switch (code[0]) {
      case "W": return data.StyleWeekdays[list][date.getUTCDay()];
      case "N": return data.StyleMonths[list][month];
      case "G": return data.StyleEras[list][year > 0 ? 1 : 0];
      case "P": return data.StylePeriods[list][hours];
      case "M": return number(month + 1, code.length);
      case "d": return number(day, code.length);
      case "y": {
        let shown = year;
        let sign = "";
        if (data.Calendar === "gregory") shown = year > 0 ? year : 1 - year;
        else if (year < 0) [sign, shown] = [data.Minus, -year];
        return sign + number(code === "yy" ? shown % 100 : shown, code.length === 2 ? 2 : 1);
      }
      case "h": return number(hours % 12 || 12, code.length);
      case "K": return number(hours % 12, code.length);
      case "H": return number(hours, code.length);
      case "k": return number(hours || 24, code.length);
      case "m": return number(date.getUTCMinutes(), code.length);
      case "s": return number(date.getUTCSeconds(), code.length);
      case "z": return zone;
    }
    throw new Error(code);
  });
};

export const check = (tag, random, count) => {
  const data = dates(tag);
  const failures = [];
  const instant = () => {
    const kind = Math.floor(random() * 4);
    if (kind === 0) return utc(Math.floor(random() * 8000) - 4000, Math.floor(random() * 12), 1 + Math.floor(random() * 31), Math.floor(random() * 24), Math.floor(random() * 60), Math.floor(random() * 60)).getTime();
    if (kind === 1) return Math.floor((random() - 0.5) * 2 * 8.6e15);
    return Date.UTC(1900, 0, 1) + Math.floor(random() * 250 * 365 * DAY);
  };
  for (let i = 0; i < count; i++) {
    const [date, clock] = [Math.floor(random() * 5), Math.floor(random() * 5)];
    if (!date && !clock) continue;
    const options = {};
    if (date) options.dateStyle = STYLES[date];
    if (clock) options.timeStyle = STYLES[clock];
    const time = instant();
    const format = dtf(tag, options);
    const want = format.format(time);
    const zone = format.formatToParts(time).find((p) => p.type === "timeZoneName")?.value;
    const got = render(data, data.Patterns[date][clock], time, zone);
    if (got !== want) failures.push({ tag, time: new Date(time).toISOString(), options, want, got });
  }
  const always = new Intl.RelativeTimeFormat(tag);
  const digits = Array.from(data.RelativeDigits || "0123456789");
  for (let i = 0; i < count; i++) {
    const unit = Math.floor(random() * 7);
    const n = unit ? Math.floor(random() * 60) : Math.floor(random() * pickSize(random));
    const sign = random() < 0.5 ? -1 : 1;
    const category = n < 200 ? Number(data.Plural[n]) : (data.PluralRare[n] ?? Number(data.Plural[100 + (n % 100)]));
    let text = String(n);
    const [least, last, others] = data.Grouping;
    if (least && text.length >= least) {
      let head = text.slice(0, -last);
      const groups = [text.slice(-last)];
      while (head.length > others) {
        groups.unshift(head.slice(-others));
        head = head.slice(0, -others);
      }
      text = [head, ...groups].join("\0");
    }
    text = text.replace(/\d/g, (d) => digits[d]).replaceAll("\0", data.Group);
    const got = data.Relative[unit][sign < 0 ? 0 : 1][category].replace("#", text);
    const want = always.format(sign * n, RELATIVE_UNITS[unit]);
    if (got !== want) failures.push({ tag, n: sign * n, unit, want, got });
  }
  return failures;
};
const pickSize = (random) => [10, 300, 20_000, MOST][Math.floor(random() * 4)];

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href && process.argv[2] === "check") {
  const { allTags } = await import("./tags.mjs");
  const list = process.argv.length > 3 ? process.argv.slice(3) : allTags();
  let seed = 7;
  const random = () => {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    return seed / 2 ** 32;
  };
  const failures = [];
  for (const tag of list) {
    try {
      failures.push(...check(tag, random, 400));
    } catch (error) {
      failures.push({ tag, error: error.message });
    }
    formats.clear();
  }
  const by = new Map();
  for (const f of failures) by.set(f.tag, [...(by.get(f.tag) ?? []), f]);
  console.log("tags", list.length, "failing", by.size, "failures", failures.length);
  for (const [, f] of [...by].slice(0, 30)) console.log(f[0]);
}
