// Records the locale functions. PRECISEKIT=/path/to/clone node scripts/record/locale.mjs
import { pk, record, save } from "./lib.mjs";

process.env.TZ = "UTC";

let seed = 20260101;
const random = () => {
  seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
  return seed / 2 ** 32;
};
const int = (n) => Math.floor(random() * n);
const pick = (list) => list[int(list.length)];
const times = (n, fn) => Array.from({ length: n }, (_, i) => fn(i));
const maybe = (p, key, value) => (random() < p ? { [key]: value } : {});

const LOCALES = ["en-US", "vi-VN", "th-TH"];
const digits = (n) => times(n, () => int(10)).join("");
const decimalText = () => {
  const whole = random() < 0.2 ? "0" : String(1 + int(9)) + digits(pick([0, 1, 2, 3, 4, 5, 6, 8, 11, 14, 17, 24]));
  const fraction = random() < 0.5 ? "" : "." + (random() < 0.2 ? "000" : "") + digits(1 + int(5)) + (random() < 0.3 ? pick(["5", "50", "05", "995", "999999"]) : "");
  return pick(["", "", "-"]) + whole + fraction;
};
const EDGES = [
  "0", "-0", "1", "-1", "2", "0.5", "-0.5", "1.5", "2.5", "-2.5", "0.005", "-0.005", "0.004", "1.005", "999.995", "999.999",
  "1000", "1200", "-1200", "9999", "10000", "99999", "999949", "999950", "999999", "1000000", "1234567.891", "999999999",
  "999999999999", "999960000000000", "1e15", "1e20", "1e21", "1.5e30", "123456789012345678901234567890.123456789",
  "1e308", "1e309", "-1e309", "1e-7", "1e-400", "0.000000123456", "12e3", "1E+2", "007", "+5", ".5", "5.", " 5 ", "",
  "abc", "1,000", "0x10", "NaN", "Infinity", "-Infinity", "1_000",
];
const NUMBERS = [0, -0, 1, -1, 0.1, 1.005, 12.5, 1234567.891, 1e21, 1e-7, 2 ** 53, 123456n, -5n, 10n ** 30n, NaN, Infinity, -Infinity, null, true, {}];
const value = () => (random() < 0.15 ? pick(EDGES) : random() < 0.08 ? pick(NUMBERS) : decimalText());

const ROUNDING = ["halfExpand", "halfEven", "ceil", "floor", "expand", "trunc", "halfCeil", "halfFloor", "halfTrunc"];
const INCREMENTS = [1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000, 3];
const UNITS = Intl.supportedValuesOf("unit");
const CODES = Intl.supportedValuesOf("currency");
const COMMON = ["USD", "VND", "THB", "EUR", "JPY", "KWD", "GBP", "CNY", "BHD", "CLF", "XYZ", "usd", "Thb"];
const code = () => (random() < 0.6 ? pick(COMMON) : pick(CODES));
const unit = () => (random() < 0.8 ? pick(UNITS) : `${pick(UNITS)}-per-${pick(UNITS)}`);

const digitOptions = () => ({
  ...maybe(0.12, "minimumFractionDigits", pick([0, 0, 1, 2, 3, 6, 20, 100, 101, -1])),
  ...maybe(0.15, "maximumFractionDigits", pick([0, 0, 1, 2, 3, 6, 20, 100, 101])),
  ...maybe(0.08, "minimumSignificantDigits", pick([1, 1, 2, 3, 6, 21, 0, 22])),
  ...maybe(0.1, "maximumSignificantDigits", pick([1, 2, 3, 4, 6, 21, 0])),
  ...maybe(0.06, "minimumIntegerDigits", pick([1, 2, 3, 6, 21, 0, 22])),
  ...maybe(0.15, "roundingMode", pick([...ROUNDING, "up"])),
  ...maybe(0.06, "roundingPriority", pick(["auto", "morePrecision", "lessPrecision", "other"])),
  ...maybe(0.06, "roundingIncrement", pick(INCREMENTS)),
  ...maybe(0.08, "trailingZeroDisplay", pick(["auto", "stripIfInteger", "x"])),
  ...maybe(0.12, "useGrouping", pick(["auto", "always", "min2", true, false, "x"])),
  ...maybe(0.12, "signDisplay", pick(["auto", "never", "always", "exceptZero", "negative", "x"])),
});
const notation = (p) => maybe(p, "notation", pick(["standard", "scientific", "engineering", "compact", "x"]));
const compactDisplay = () => maybe(0.4, "compactDisplay", pick(["short", "long", "x"]));
const options = () => ({
  ...digitOptions(),
  ...notation(0.2),
  ...compactDisplay(),
  ...maybe(0.04, "style", pick(["decimal", "percent", "bytes"])),
});

for (const locale of LOCALES) {
  for (const v of [...EDGES, ...NUMBERS]) {
    record("formatNumber", pk.formatNumber, v, locale);
    record("formatCompactNumber", pk.formatCompactNumber, v, locale);
    record("formatCompactNumber", pk.formatCompactNumber, v, locale, { compactDisplay: "long" });
    record("formatPercent", pk.formatPercent, v, locale);
    record("formatCurrency", pk.formatCurrency, v, "USD", locale);
    record("formatCurrency", pk.formatCurrency, v, "VND", locale);
    record("formatCurrency", pk.formatCurrency, v, "THB", locale, { currencySign: "accounting" });
    for (const n of ["scientific", "engineering"]) record("formatNumber", pk.formatNumber, v, locale, { notation: n });
  }
  for (const v of ["0", "1", "-1", "2", "1234.5", "-0.001", "1000000", "999999.999"]) {
    for (const u of UNITS) for (const unitDisplay of ["short", "narrow", "long"]) if (random() < 0.3) record("formatUnit", pk.formatUnit, v, u, locale, { unitDisplay });
  }
  for (const currency of CODES) {
    record("getCurrencyName", pk.getCurrencyName, currency, locale);
    record("getCurrencySymbol", pk.getCurrencySymbol, currency, locale);
    record("getCurrencySymbol", pk.getCurrencySymbol, currency, locale, "narrowSymbol");
    for (const currencyDisplay of ["symbol", "narrowSymbol", "code", "name"]) {
      if (random() < 0.4) record("formatCurrency", pk.formatCurrency, pick(["1", "-1", "0", "1234.567", "-5.5"]), currency, locale, { currencyDisplay });
    }
  }
  for (const currency of ["USD", "XYZ", "usd", "us", "USDD", "12A", ""]) {
    record("getCurrencyName", pk.getCurrencyName, currency, locale);
    for (const display of ["symbol", "narrowSymbol", "code", "name", "x"]) record("getCurrencySymbol", pk.getCurrencySymbol, currency, locale, display);
    record("formatCurrency", pk.formatCurrency, "5", currency, locale);
  }
  times(900, () => record("formatNumber", pk.formatNumber, value(), locale, options()));
  times(400, () => record("formatCompactNumber", pk.formatCompactNumber, value(), locale, { ...maybe(0.3, "maximumFractionDigits", int(4)), ...maybe(0.5, "compactDisplay", pick(["short", "long"])), ...(random() < 0.3 ? digitOptions() : {}) }));
  times(300, () => record("formatPercent", pk.formatPercent, value(), locale, random() < 0.5 ? {} : options()));
  times(1200, () => record("formatCurrency", pk.formatCurrency, value(), code(), locale, {
    ...maybe(0.5, "currencyDisplay", pick(["symbol", "narrowSymbol", "code", "name", "x"])),
    ...maybe(0.5, "currencySign", pick(["standard", "accounting", "x"])),
    ...(random() < 0.3 ? digitOptions() : {}),
    ...notation(0.1),
    ...compactDisplay(),
  }));
  times(700, () => record("formatUnit", pk.formatUnit, value(), unit(), locale, {
    ...maybe(0.6, "unitDisplay", pick(["short", "narrow", "long", "x"])),
    ...(random() < 0.2 ? digitOptions() : {}),
    ...notation(0.1),
    ...compactDisplay(),
  }));
  for (const u of ["parsec", "", "meter-per-", "-per-second", "meter-per-second-per-day"]) record("formatUnit", pk.formatUnit, "1", u, locale);
}

for (const region of ["US", "vn", "Th", "DE", "AQ", "ZZ", "U", "USA", "1A", "", "PA", "CU", "BT", "IR", "XK"]) record("getCountryCurrencies", pk.getCountryCurrencies, region);
for (const a of "ABCDEFGHIJKLMNOPQRSTUVWXYZ") for (const b of "ABCDEFGHIJKLMNOPQRSTUVWXYZ") record("getCountryCurrencies", pk.getCountryCurrencies, a + b);

// Parsers: what Intl writes, then damaged copies of it.
const damage = (text) => {
  const at = int(text.length + 1);
  const extra = pick([".", ",", " ", "\u00a0", "0", "1", "-", "+", "%", "$", "₫", "฿", "(", ")", "e", "๑", "USD"]);
  return pick([
    () => text.slice(0, at) + extra + text.slice(at),
    () => text.slice(0, at) + text.slice(at + 1),
    () => text.slice(0, at) + extra + text.slice(at + 1),
    () => text.replace(/[.,]/g, (c) => (c === "." ? "," : ".")),
    () => extra + text,
    () => text + extra,
  ])();
};
const parsedText = (format) => {
  const source = pick([() => decimalText(), () => decimalText(), () => pick(["0", "-0", "1", "-1", "12", "1234567.5"])])();
  let text = format.format(source);
  const r = random();
  if (r < 0.35) text = damage(text);
  if (r < 0.08) text = damage(text);
  return text;
};
const FIXED = ["", "0", "-0", "1234", "1.234", "1,234", "1,234.5", "1.234,5", "12,34", "1,2345", ",5", ".5", "5.", "+5", "-", "1e5", "١٢", "๑๒", "12%", "-12%", "0%", "12 %", "$1.00", "-$1.00", "($1.00)", "US$ 1", "1 ₫", "1.000 ₫", "฿1", "THB 1", "1.00", "0,0", "00012", "1,,000", "1.000.000,25"];
for (const locale of LOCALES) {
  for (const text of FIXED) {
    record("parseLocalizedNumber", pk.parseLocalizedNumber, text, { locale });
    record("parseLocalizedPercent", pk.parseLocalizedPercent, text, { locale });
    record("parseLocalizedCurrency", pk.parseLocalizedCurrency, text, { locale, currency: "USD" });
    record("parseLocalizedCurrency", pk.parseLocalizedCurrency, text, { locale, currency: "VND", currencySign: "accounting" });
  }
  const plain = new Intl.NumberFormat(locale, { maximumFractionDigits: 20 });
  const percent = new Intl.NumberFormat(locale, { style: "percent", maximumFractionDigits: 20 });
  times(500, () => record("parseLocalizedNumber", pk.parseLocalizedNumber, parsedText(plain), { locale }));
  times(500, () => record("parseLocalizedPercent", pk.parseLocalizedPercent, parsedText(percent), { locale }));
  times(1500, () => {
    const o = {
      locale,
      currency: code(),
      ...maybe(0.6, "currencyDisplay", pick(["symbol", "code", "narrowSymbol", "name"])),
      ...maybe(0.5, "currencySign", pick(["standard", "accounting", "x"])),
      ...maybe(0.3, "allowCustomCurrency", random() < 0.8),
    };
    let text = "1";
    try {
      text = parsedText(new Intl.NumberFormat(locale, { style: "currency", currency: o.currency, currencyDisplay: o.currencyDisplay, currencySign: o.currencySign, maximumFractionDigits: 20, minimumFractionDigits: 0 }));
    } catch {}
    record("parseLocalizedCurrency", pk.parseLocalizedCurrency, text, o);
  });
  record("parseLocalizedNumber", pk.parseLocalizedNumber, "1".repeat(600101), { locale: "" });
}

// Bytes.
const size = () => (random() < 0.3 ? pick(["0", "1", "999", "1000", "1023", "1024", "999994", "999995", "999999", "1048575", "1e27", "1e30", "1e33", "1e36", "1e400"]) : digits(1 + int(3)) + pick(["", "995", "000", digits(int(12)), digits(int(30))]) + pick(["", "", ".5", ".999999"]));
const bytesOptions = () => ({
  ...maybe(0.5, "base", pick([1000, 1024, 1000, 1024, 512])),
  ...maybe(0.4, "decimals", pick([0, 1, 2, 3, 6, 20, 21, -1])),
  ...maybe(0.5, "locale", pick(LOCALES)),
});
times(1500, () => record("formatBytes", pk.formatBytes, size().replace(/^0+(?=\d)/, ""), bytesOptions()));
for (const v of ["-1", "-0", "0", "1e-400", "abc", -0, 1.5, 123n, NaN]) record("formatBytes", pk.formatBytes, v);
record("formatBytes", pk.formatBytes, "1" + "0".repeat(400), { decimals: 0 });

const SIZE_UNITS = ["", " ", "B", "b", "kB", "KB", "KiB", "MB", "MiB", "GB", "GiB", "TB", "PB", "EB", "EiB", "ZB", "YB", "YiB", "RB", "QB", "RiB", "QiB", "K", "iB", "bytes", "kbps", "B "];
const space = () => pick(["", "", " ", "  ", "\t", "\u00a0", "\u0085"]);
const sizeText = () => space() + pick(["", "", "", "+", "-"]) + pick([digits(1 + int(6)), digits(1 + int(3)) + "." + digits(int(4)), "." + digits(1 + int(3)), digits(1 + int(30)), "0", "", "1e3", "1e", "1e+", "1.5E-2", "9007199254740991", "9007199254740992", "1e400000", "0e999999999", "1e-999999999", "5.", "1,5"]) + space() + pick(SIZE_UNITS) + space();
times(2000, () => record("parseBytes", pk.parseBytes, sizeText(), { bigint: true, ...maybe(0.3, "base", pick([1000, 1024, 512])) }));
times(600, () => record("parseBytes", pk.parseBytes, sizeText(), { ...maybe(0.3, "base", pick([1000, 1024])) }));

// Durations.
const millis = () => (random() < 0.3 ? pick(["0", "1", "999", "1000", "1001", "59999", "60000", "3600000", "86400000", "90061001", "1e30", "-1", "-0", "0.5", "999.9", "abc"]) : digits(1 + int(12)) + pick(["", ".5", ".999"]));
times(800, () => record("formatDuration", pk.formatDuration, millis().replace(/^0+(?=\d)/, ""), maybe(0.4, "maxUnits", pick([1, 2, 3, 10, 0, -1]))));
const DURATION_UNITS = ["ms", "msec", "msecs", "millisecond", "milliseconds", "s", "sec", "secs", "second", "seconds", "m", "min", "mins", "minute", "minutes", "h", "hr", "hrs", "hour", "hours", "d", "day", "days", "w", "wk", "wks", "week", "weeks", "H", "Days", "y", "mo", ""];
const part = () => pick(["", "", "1", "12", "1.5", ".25", "0.0005", "100000"]) + pick(["", "", " "]) + pick(DURATION_UNITS);
times(2500, () => record("parseDuration", pk.parseDuration, space() + times(1 + int(3), part).join(pick(["", " ", ", ", " and ", " AND ", ",", " , and ", " andx ", "  "])) + space()));
for (const text of ["", " ", "0", "-1", "5", "5 5", "1h,", ", 1h", "and 1h", "9007199254740991ms", "9007199254740992ms", "1" + "0".repeat(400) + "w", "0." + "0".repeat(400) + "1s", "1..5s", "1.s"]) record("parseDuration", pk.parseDuration, text);

// Dates.
const ZONES = ["UTC", "Asia/Bangkok", "Asia/Ho_Chi_Minh", "America/New_York", "Europe/London", "Australia/Lord_Howe", "Asia/Kolkata", "Pacific/Chatham", "America/Sao_Paulo", "Africa/Monrovia", "Europe/Dublin", "Asia/Kathmandu", "Pacific/Apia", "Etc/GMT+7", "+07:00", "-03:30", "+00:00", "asia/bangkok", "GMT"];
const ALL_ZONES = Intl.supportedValuesOf("timeZone");
const zone = () => (random() < 0.7 ? pick(ZONES) : pick(ALL_ZONES));
const DAY = 86_400_000;
const instant = () => pick([
  () => Date.UTC(2000, 0, 1) + Math.floor((random() - 0.5) * 80 * 365 * DAY),
  () => Date.UTC(2026, int(12), 1 + int(28), int(24), int(60), int(60), int(1000)),
  () => Date.UTC(2025, 11, 25) + int(15) * DAY + int(DAY),
  () => Date.UTC(1900, 0, 1) + Math.floor(random() * 137 * 365 * DAY),
])();
const anyInstant = () => (random() < 0.06 ? pick([0, -1, 999, -62135596800001, -62135596800000, -81000000000000, -200000000000000, 253402300800000, 1e15, -3000000000000, 8.64e15 + 1]) : instant());

const TOKENS = ["G", "GGGG", "GGGGG", "y", "yo", "yy", "yyy", "yyyy", "yyyyy", "YY", "YYYY", "Y", "Yo", "R", "RRRR", "u", "uuuu", "Q", "Qo", "QQ", "QQQ", "QQQQ", "QQQQQ", "q", "qqq", "qqqq", "M", "Mo", "MM", "MMM", "MMMM", "MMMMM", "L", "LLL", "LLLL", "LLLLL", "w", "wo", "ww", "I", "Io", "II", "d", "do", "dd", "D", "DD", "DDD", "Do", "E", "EE", "EEE", "EEEE", "EEEEE", "EEEEEE", "EEEEEEE", "i", "io", "ii", "iii", "iiii", "iiiiii", "e", "eo", "ee", "eee", "eeee", "eeeeee", "c", "ccc", "cccc", "ccccc", "a", "aa", "aaa", "aaaa", "aaaaa", "b", "bbb", "bbbb", "bbbbb", "B", "BBBB", "BBBBB", "h", "ho", "hh", "H", "Ho", "HH", "K", "Ko", "KK", "k", "ko", "kk", "m", "mo", "mm", "s", "so", "ss", "S", "SS", "SSS", "SSSS", "SSSSSS", "X", "XX", "XXX", "XXXX", "XXXXX", "x", "xx", "xxx", "O", "OOOO", "z", "zzzz", "t", "tt", "T", "P", "PP", "PPP", "PPPP", "PPPPP", "p", "pp", "ppp", "pppp", "Pp", "PPpp", "PPPppp", "PPPPpppp", "Ppppp"];
const LITERALS = [" ", "-", "/", ":", ", ", "'at'", "''", "'o''clock'", "'", "'abc", ".", "T", "j", "n", "o", "_", "7", "é", "😀", "\n", "\u2028", "'\n'"];
const pattern = () => times(1 + int(5), () => (random() < 0.7 ? pick(TOKENS) : pick(LITERALS))).join(random() < 0.6 ? " " : "");
const dateOptions = () => ({
  ...maybe(0.75, "locale", pick(LOCALES)),
  ...maybe(0.1, "weekStartsOn", pick([0, 1, 3, 6, 7, -1])),
  ...maybe(0.1, "firstWeekContainsDate", pick([1, 4, 7, 8])),
  ...maybe(0.5, "useAdditionalWeekYearTokens", true),
  ...maybe(0.5, "useAdditionalDayOfYearTokens", true),
});
const formatDate = (ms, p, o) => pk.formatDate(new Date(ms), p, o);
for (const locale of LOCALES) {
  for (const t of TOKENS) {
    for (const ms of [Date.UTC(2026, 0, 1), Date.UTC(2026, 4, 3, 12, 30, 5, 7), Date.UTC(1999, 11, 31, 23, 59, 59, 999), Date.UTC(-44, 2, 15, 5)]) {
      record("formatDate", formatDate, ms, t, { locale, timeZone: "UTC", useAdditionalWeekYearTokens: true, useAdditionalDayOfYearTokens: true });
    }
  }
  // Every weekday, month and hour.
  times(12, (i) => record("formatDate", formatDate, Date.UTC(2026, i, 1 + i, i * 2), "MMMM MMM MMMMM LLLL LLL LLLLL EEEE EEE EEEEE EEEEEE a aaaa b bbbb B QQQQ", { locale, timeZone: "UTC" }));
}
times(3000, () => record("formatDate", formatDate, anyInstant(), pattern(), { ...dateOptions(), timeZone: zone() }));
times(1500, () => {
  const tz = pick(["UTC", "Asia/Bangkok", "America/New_York", "Australia/Lord_Howe", "Asia/Kolkata", "Europe/Dublin", "Africa/Monrovia"]);
  record("formatDateLocal", (ms, p, o, name) => {
    process.env.TZ = name;
    try {
      return formatDate(ms, p, o);
    } finally {
      process.env.TZ = "UTC";
    }
  }, anyInstant(), pattern(), dateOptions(), tz);
});
for (const z of ["Mars/Base", "", "+24:00"]) record("formatDate", formatDate, 0, "yyyy", { timeZone: z });

const relative = (ms, o) => pk.formatRelativeTime(new Date(ms), { ...o, now: new Date(o.now) });
const SIZES = [1000, 60000, 3600000, DAY, 7 * DAY, 2629800000, 31557600000];
times(3000, () => {
  const now = instant();
  const diff = pick([-1, 1]) * pick([() => int(1000), () => pick(SIZES) * int(4), () => pick(SIZES) * int(4) - 1, () => Math.floor(random() * pick(SIZES) * pick([1, 2, 5, 60, 2000]))])();
  record("formatRelativeTime", relative, now + diff, { now, ...maybe(0.8, "locale", pick(LOCALES)), ...maybe(0.6, "numeric", pick(["auto", "always", "x"])) });
});
for (const locale of LOCALES) for (const numeric of ["auto", "always"]) for (const size of SIZES) for (const n of [-12, -3, -2, -1, 0, 1, 2, 3, 12]) record("formatRelativeTime", relative, n * size, { now: 0, locale, numeric });
record("formatRelativeTime", relative, 8.64e15, { now: -8.64e15 });
record("formatRelativeTime", relative, 8.64e15 + 1, { now: 0 });

const STYLE = ["full", "long", "medium", "short"];
const zoneName = (ms, z, locale, style) => pk.getTimeZoneName(new Date(ms), z, locale, style);
const inZone = (ms, z, locale, o) => pk.formatInTimeZone(new Date(ms), z, locale, o);
const modern = () => Date.UTC(1900, 0, 2) + Math.floor(random() * 137 * 365 * DAY);
times(5000, () => record("getTimeZoneName", zoneName, random() < 0.5 ? instant() : modern(), zone(), pick(LOCALES), pick(["short", "long", "shortOffset", "longOffset", "shortGeneric", "longGeneric"])));
for (const z of ["Mars/Base", "", "+24:00"]) record("getTimeZoneName", zoneName, 0, z, "en-US", "short");
record("getTimeZoneName", zoneName, 0, "UTC", "en-US", "x");
times(3000, () => {
  const date = pick([...STYLE, undefined]);
  const clock = pick([...STYLE, undefined]);
  const o = date || clock ? { ...(date ? { dateStyle: date } : {}), ...(clock ? { timeStyle: clock } : {}) } : undefined;
  record("formatInTimeZone", inZone, anyInstant(), zone(), pick(LOCALES), o);
});
for (const locale of LOCALES) {
  for (const dateStyle of STYLE) for (const year of [-600, -543, -542, -44, 0, 1, 999, 1582, 2569, 10000]) {
    const d = new Date(Date.UTC(2000, 1, 3, 13, 4, 5));
    d.setUTCFullYear(year);
    record("formatInTimeZone", inZone, d.getTime(), "UTC", locale, { dateStyle, timeStyle: "short" });
  }
}
record("formatInTimeZone", inZone, 0, "UTC", "en-US", { dateStyle: "x" });
record("formatInTimeZone", inZone, 0, "UTC", "en-US", { timeStyle: "x" });
record("formatInTimeZone", inZone, 8.64e15 + 1, "UTC", "en-US");
for (const ms of [0, -8.64e15, 8.64e15, 8.64e15 + 1]) record("isValidDate", (v) => pk.isValidDate(new Date(v)), ms);

// Boundaries that random inputs seldom reach: unit steps, the limit of a double, rounding
// ties and the first day of the Gregorian calendar.
for (const locale of LOCALES) {
  for (const n of [999n, 1000n, 1001n, 1023n, 1024n, 1025n, 10n ** 27n, 10n ** 30n, 10n ** 33n - 1n, 10n ** 36n, 1024n ** 8n - 1n, 1024n ** 8n, 1024n ** 9n]) {
    for (const base of [1000, 1024]) record("formatBytes", pk.formatBytes, n, { base, locale });
  }
}
for (const v of ["1e337", "1e338", "1.5e338", "17976931348623157e322", "17976931348623159e322", "2e338", "1e400"]) record("formatBytes", pk.formatBytes, v);
for (const t of ["1 ZB", "1 zb", "2 ZiB", "3 zib", "1 a", "1 Ba"]) record("parseBytes", pk.parseBytes, t, { bigint: true });
for (const c of ["ZAR", "zar", "ZZZ", "zzz", "AAA", "aaa", "A{A", "@AA"]) record("formatCurrency", pk.formatCurrency, "1", c, "en-US");
for (const pattern of ["zzzz", "aaa", "aaaa", "aaaaa", "9", "99", "0_9", "y\nMM\rdd\u2028y\u2029M", "--\n\n--", "S".repeat(22), "S".repeat(23), "S".repeat(24), "S".repeat(330), "PPpp"]) {
  for (const ms of [0, 1, 100, 999]) record("formatDate", formatDate, ms, pattern, { timeZone: "UTC" });
}
for (const year of [-1, 0, 1, 2]) {
  for (const month of [0, 5, 11]) {
    const d = new Date(Date.UTC(2000, month, 15));
    d.setUTCFullYear(year);
    record("formatDate", formatDate, d.getTime(), "G GGGG GGGGG y yy Y YY R u", { timeZone: "UTC", useAdditionalWeekYearTokens: true });
  }
}
for (const day of [-141429, -141428, -141427, -141426]) {
  for (const locale of LOCALES) record("formatInTimeZone", inZone, day * DAY + DAY / 2, "UTC", locale, { dateStyle: "full", timeStyle: "short" });
}
for (const year of [-10000, -6000, -4801, -4800, -4713, -1, 0, 4]) {
  for (const month of [0, 1, 2, 11]) {
    const d = new Date(Date.UTC(2000, month, 28));
    d.setUTCFullYear(year);
    record("formatInTimeZone", inZone, d.getTime(), "UTC", "th-TH", { dateStyle: "long" });
  }
}
for (const roundingIncrement of [1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000]) {
  // Values half-way between two multiples of the increment, with an even and an odd quotient.
  for (const quotient of [0, 1, 2, 3]) {
    const v = String((quotient + 0.5) * roundingIncrement / 10000);
    for (const roundingMode of ["halfEven", "halfExpand", "halfTrunc", "halfCeil", "halfFloor"]) {
      for (const sign of ["", "-"]) record("formatNumber", pk.formatNumber, sign + v, "en-US", { roundingIncrement, roundingMode, minimumFractionDigits: 4, maximumFractionDigits: 4 });
    }
  }
}
for (const v of ["1", "1.5", "12.345", "0.05", "99.99", "123456", "1234567890123456789012.5"]) {
  for (const roundingPriority of ["morePrecision", "lessPrecision"]) {
    record("formatNumber", pk.formatNumber, v, "en-US", { roundingPriority });
    record("formatNumber", pk.formatNumber, v, "en-US", { roundingPriority, minimumSignificantDigits: 2 });
    for (const maximumSignificantDigits of [1, 2, 3, 4, 5]) {
      for (const maximumFractionDigits of [0, 1, 2, 3]) {
        for (const minimumFractionDigits of [0, maximumFractionDigits]) {
          record("formatNumber", pk.formatNumber, v, "en-US", { roundingPriority, maximumSignificantDigits, minimumSignificantDigits: maximumSignificantDigits, maximumFractionDigits, minimumFractionDigits });
        }
      }
    }
  }
}
record("formatDate", formatDate, 0, "@ ` @@ ``", { timeZone: "UTC" });
for (const maximumSignificantDigits of [21, 22]) record("formatNumber", pk.formatNumber, "1.5", "en-US", { maximumSignificantDigits });
// U+212A is the Kelvin sign, which lower-cases to "k" but is not one.
record("parseBytes", pk.parseBytes, "1 \u212AB", { bigint: true });
for (const year of [1967, 1968, 1969, 1970]) {
  for (const [month, day] of [[11, 27], [11, 28], [11, 31], [0, 1], [0, 3], [0, 4]]) {
    record("formatDate", formatDate, Date.UTC(year, month, day, 12), "y Y R I w e eeee D", { timeZone: "UTC" });
  }
}
for (const day of [4, 14, 15]) record("formatInTimeZone", inZone, Date.UTC(1582, 9, day, 12), "UTC", "en-US", { dateStyle: "long" });
for (const pattern of ["Pp", "Ppp"]) record("formatDate", formatDate, 0, pattern, { timeZone: "UTC" });
save("locale/testdata/parity/locale.jsonl");
