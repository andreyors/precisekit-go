// Records what precisekit returns for the dates and time zone names of every language tag, a few
// calls each, to locale/testdata/parity/dates.jsonl.gz. Run like the other recorders:
// PRECISEKIT=/path/to/clone node locale_dates.mjs
import { createRequire } from "node:module";
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { gzipSync } from "node:zlib";
import { allTags } from "../../locale/gen/tags.mjs";

if (!process.env.PRECISEKIT) throw new Error("set PRECISEKIT to a built precisekit clone");
const pk = createRequire(import.meta.url)(resolve(process.env.PRECISEKIT, "dist/index.js"));

let seed = 20260503;
const random = () => {
  seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
  return seed / 2 ** 32;
};
const pick = (list) => list[Math.floor(random() * list.length)];
const between = (from, to) => from + Math.floor(random() * (to - from));

const ZONES = ["UTC", "Asia/Bangkok", "Europe/Berlin", "Europe/London", "America/New_York", "America/Sao_Paulo", "Asia/Kolkata", "Asia/Tokyo", "Asia/Tehran", "Australia/Lord_Howe", "Africa/Casablanca", "Pacific/Chatham", "America/Argentina/Ushuaia", "Europe/Moscow"];
// Instants that every time zone database version agrees on.
const modern = () => between(Date.UTC(1975, 0, 1), Date.UTC(2037, 0, 1));
// Instants far apart, for the calendars.
const far = () => between(Date.UTC(1, 0, 1), Date.UTC(3500, 0, 1));
const STYLES = [undefined, "full", "long", "medium", "short"];
const ZONE_STYLES = ["short", "long", "shortOffset", "longOffset", "shortGeneric", "longGeneric"];
const SIZES = [1000, 60_000, 3_600_000, 86_400_000, 604_800_000, 2_629_800_000, 31_557_600_000];
const COUNTS = [0, 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 14, 19, 21, 22, 25, 100, 101, 102, 111, 121, 1000, 1001, 12_345, 100_000, 1_000_000];
const NAMES = "G GGGG GGGGG|MMMM MMM MMMMM|LLLL LLL LLLLL|EEEE EEE EEEEE EEEEEE|a aaaa b bbbb B|QQQ QQQQ|do MMMM y|w Y e";

const lines = [];
const record = (name, fn, ...args) => {
  const ok = fn(...args);
  lines.push(JSON.stringify({ fn: name, args, ok }));
};
// FormatDate writes Gregorian fields and names them in the Gregorian calendar, where upstream takes
// the era and month names of the locale's own calendar (th, fa, ...): upstream is asked for the
// Gregorian ones.
const formatDate = (ms, p, o) => {
  const own = new Intl.DateTimeFormat(o.locale).resolvedOptions().calendar === "gregory";
  return pk.formatDate(new Date(ms), p, own ? o : { ...o, locale: `${o.locale}-u-ca-gregory` });
};
const relative = (ms, o) => pk.formatRelativeTime(new Date(ms), { ...o, now: new Date(o.now) });
const zoneName = (ms, z, locale, style) => pk.getTimeZoneName(new Date(ms), z, locale, style);
const inZone = (ms, z, locale, o) => pk.formatInTimeZone(new Date(ms), z, locale, o);

for (const locale of allTags()) {
  for (let i = 0; i < 3; i++) record("formatDate", formatDate, far(), NAMES, { locale, timeZone: "UTC" });
  for (let i = 0; i < 8; i++) {
    const count = pick(COUNTS);
    const size = pick(SIZES);
    // A count of this unit that does not reach the next one.
    const next = SIZES[SIZES.indexOf(size) + 1];
    const n = next ? count % Math.ceil(next / size) : Math.min(count, 100_000);
    record("formatRelativeTime", relative, (random() < 0.5 ? -n : n) * size, { now: 0, locale, numeric: pick(["auto", "always"]) });
  }
  for (let i = 0; i < 6; i++) {
    const dateStyle = pick(STYLES);
    const timeStyle = pick(dateStyle ? STYLES : STYLES.slice(1));
    const [ms, zone] = random() < 0.5 ? [far(), "UTC"] : [modern(), pick(ZONES)];
    record("formatInTimeZone", inZone, ms, zone, locale, { dateStyle, timeStyle });
  }
  for (let i = 0; i < 5; i++) record("getTimeZoneName", zoneName, modern(), pick(ZONES), locale, pick(ZONE_STYLES));
}

// Regions whose reference zone names a zone differently, for locales without an English or
// Catalan form of their region, and offset zones written in the other ways for zero.
for (const locale of ["ar", "ar-EG", "cv", "cv-RU", "da-GL", "es-MX", "fo", "fo-FO", "fr-HT", "fr-MQ"])
  for (const zone of ["Europe/Athens", "Europe/Helsinki", "Europe/Lisbon", "America/Halifax", "America/Nuuk", "America/Mexico_City", "America/New_York", "America/Havana"])
    for (const month of [0, 6]) record("getTimeZoneName", zoneName, Date.UTC(2026, month, 17, 5), zone, locale, "longGeneric");
// Short generic names may change at other times than long ones.
for (const [locale, zone, year] of [["cv", "Australia/Brisbane", 2026], ["cv", "Australia/Darwin", 2026], ["cv", "America/Hermosillo", 2026], ["pt", "America/Recife", 1995], ["el", "Europe/Helsinki", 1976]])
  for (const month of [0, 6]) record("getTimeZoneName", zoneName, Date.UTC(year, month, 17, 5), zone, locale, "shortGeneric");
for (const zone of ["-00:00", "+0000", "-0000", "+00", "-00"])
  for (const style of ["short", "long", "longGeneric"]) record("getTimeZoneName", zoneName, Date.UTC(2026, 0, 17), zone, "en-US", style);

const target = resolve(import.meta.dirname, "../../locale/testdata/parity/dates.jsonl.gz");
mkdirSync(resolve(target, ".."), { recursive: true });
writeFileSync(target, gzipSync(lines.join("\n") + "\n", { level: 9 }));
console.log(`${lines.length} calls -> locale/testdata/parity/dates.jsonl.gz`);
