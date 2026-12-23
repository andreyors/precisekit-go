// Records what precisekit returns for the date and timezone functions, and writes the zone
// name table of package timezone.
//
// Every recording of package date starts with a zone name: the recorder sets TZ to it for
// that one call, because the original reads and writes the host zone. The Go tests pass the
// same zone as the Location of the time.Time. Instants are milliseconds since 1970.
//
// Run without arguments, it runs itself once per package, because each writes its own file.
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { pk, record, save } from "./lib.mjs";

const only = process.argv[2];
if (!only) {
  for (const name of ["date", "timezone"]) {
    execFileSync(process.execPath, [import.meta.filename, name], { stdio: "inherit" });
  }
  process.exit();
}

const ZONES = [
  "UTC",
  "Asia/Ho_Chi_Minh",
  "Asia/Bangkok",
  "America/New_York",
  "Europe/London",
  "America/Havana", // clocks skip midnight
  "America/Santiago",
  "Australia/Lord_Howe", // half-hour daylight saving
  "Pacific/Apia", // skipped a whole day
];

let seed = 0x5eed;
const random = () => {
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const pick = (n) => Math.floor(random() * n);
const between = (lo, hi) => lo + pick(hi - lo + 1);
const oneOf = (list) => list[pick(list.length)];

const HOUR = 3_600_000;
const DAY = 24 * HOUR;
const LIMIT = 8.64e15;

// transitions lists the instants at which the offset of a zone changes.
function transitions(zone, from, to) {
  process.env.TZ = zone;
  const offset = (ms) => new Date(ms).getTimezoneOffset();
  const found = [];
  for (let ms = Date.UTC(from, 0, 1); ms < Date.UTC(to, 0, 1); ms += DAY) {
    if (offset(ms) === offset(ms + DAY)) continue;
    let lo = ms;
    let hi = ms + DAY;
    while (hi - lo > 1) {
      const mid = Math.floor((lo + hi) / 2);
      if (offset(mid) === offset(lo)) lo = mid;
      else hi = mid;
    }
    found.push(hi);
  }
  return found;
}
const TRANSITIONS = Object.fromEntries(ZONES.map((z) => [z, transitions(z, 1975, 2036)]));

const instant = (zone) => {
  const near = TRANSITIONS[zone];
  if (near.length && random() < 0.5) {
    // Around a transition, or a whole number of days, months or years away from it.
    const base = oneOf(near) + oneOf([0, 0, DAY, -DAY, 7 * DAY, 30 * DAY, -30 * DAY, 365 * DAY, -365 * DAY]);
    return base + oneOf([0, -1, 1, -HOUR, HOUR, -HOUR / 2, HOUR / 2, between(-30 * HOUR, 30 * HOUR)]);
  }
  switch (pick(4)) {
    case 0:
      return Date.UTC(between(1971, 2060), pick(12), between(25, 32), pick(24), pick(60), pick(60), pick(1000));
    case 1:
      return Date.UTC(between(1971, 2060), oneOf([0, 1, 11]), oneOf([1, 28, 29, 31]), oneOf([0, 12, 23]), oneOf([0, 59]));
    default:
      return Date.UTC(between(1900, 2100), pick(12), between(1, 31), pick(24), pick(60), pick(60), pick(1000));
  }
};

const inZone = (name) => (zone, ...args) => {
  process.env.TZ = zone;
  return pk[name](...args);
};
const recordIn = (name, zone, ...args) => record(name, inZone(name), zone, ...args);

function recordDate() {

// ---------------------------------------------------------------- date: arithmetic

const ADDERS = {
  addDays: [-800, 800],
  subDays: [-800, 800],
  addWeeks: [-120, 120],
  subWeeks: [-120, 120],
  addMonths: [-60, 60],
  subMonths: [-60, 60],
  addYears: [-12, 12],
  subYears: [-12, 12],
};
for (const [name, [lo, hi]] of Object.entries(ADDERS)) {
  for (let i = 0; i < 400; i++) {
    const zone = oneOf(ZONES);
    const amount = i % 3 === 0 ? oneOf([0, 1, -1]) : between(lo, hi);
    recordIn(name, zone, instant(zone), amount);
  }
  for (const zone of ZONES) {
    for (const t of TRANSITIONS[zone].slice(-6)) {
      for (const amount of [-1, 0, 1]) {
        recordIn(name, zone, t, amount);
        recordIn(name, zone, t - HOUR / 2, amount);
      }
    }
  }
  for (const amount of [1e9, -1e9, 1e9 + 1, -1e9 - 1, 2 ** 53, -(2 ** 53), 1e8, -1e8]) {
    recordIn(name, "UTC", 0, amount);
  }
  for (const ms of [LIMIT, -LIMIT]) {
    for (const amount of [1, -1, 0]) recordIn(name, "UTC", ms, amount);
    recordIn(name, "America/New_York", ms, 0);
  }
}

// ---------------------------------------------------------------- date: boundaries

const BOUNDS = ["startOfDay", "endOfDay", "startOfISOWeek", "endOfISOWeek", "startOfMonth", "endOfMonth", "startOfYear", "endOfYear", "getDaysInMonth", "getDayOfYear", "isLeapYear"];
for (const name of BOUNDS) {
  for (let i = 0; i < 350; i++) {
    const zone = oneOf(ZONES);
    recordIn(name, zone, instant(zone));
  }
  for (const zone of ZONES) {
    for (const t of TRANSITIONS[zone].slice(-6)) {
      recordIn(name, zone, t);
      recordIn(name, zone, t + DAY);
    }
  }
}
for (const name of ["startOfWeek", "endOfWeek"]) {
  for (let i = 0; i < 400; i++) {
    const zone = oneOf(ZONES);
    recordIn(name, zone, instant(zone), { weekStartsOn: pick(7) });
  }
  for (const weekStartsOn of [-1, 7, 100]) recordIn(name, "UTC", 0, { weekStartsOn });
  recordIn(name, "UTC", 0);
}

// ---------------------------------------------------------------- date: differences and predicates

const pair = (zone) => {
  const a = instant(zone);
  const b = oneOf([
    a,
    a + oneOf([-1, 1, -HOUR, HOUR, -DAY, DAY]),
    a + between(-40 * DAY, 40 * DAY),
    a + between(-800 * DAY, 800 * DAY),
    a + 365 * DAY * between(-4, 4),
    instant(zone),
  ]);
  return [a, b];
};
const PAIRS = ["differenceInCalendarDays", "differenceInDays", "differenceInCalendarMonths", "differenceInMonths", "differenceInYears", "isSameDay", "isSameMonth", "isSameYear"];
for (const name of PAIRS) {
  for (let i = 0; i < 500; i++) {
    const zone = oneOf(ZONES);
    recordIn(name, zone, ...pair(zone));
  }
  for (const zone of ZONES) {
    for (const t of TRANSITIONS[zone].slice(-4)) {
      for (const shift of [DAY - HOUR, DAY, DAY + HOUR, -DAY + HOUR, -DAY, -DAY - HOUR]) recordIn(name, zone, t + shift, t);
    }
  }
}
for (const name of ["isToday", "isYesterday", "isTomorrow"]) {
  for (let i = 0; i < 400; i++) {
    const zone = oneOf(ZONES);
    const now = instant(zone);
    const date = now + oneOf([0, DAY, -DAY, 2 * DAY, -2 * DAY, between(-48 * HOUR, 48 * HOUR)]);
    recordIn(name, zone, date, { now });
  }
}

const interval = (zone, span) => {
  const start = instant(zone);
  return { start, end: start + between(random() < 0.1 ? -span : 0, span) };
};
for (let i = 0; i < 500; i++) {
  const zone = oneOf(ZONES);
  const range = interval(zone, 4 * DAY);
  const date = oneOf([range.start, range.end, range.start - 1, range.end + 1, range.start + between(-DAY, 5 * DAY)]);
  recordIn("isWithinInterval", zone, date, range);
  recordIn("clampDate", zone, date, range);
  const other = oneOf([
    { start: range.end, end: range.end + DAY },
    { start: range.start - DAY, end: range.start },
    { start: range.start + between(-4 * DAY, 4 * DAY), end: range.end + between(-4 * DAY, 4 * DAY) },
  ]);
  recordIn("areIntervalsOverlapping", zone, range, other, { inclusive: random() < 0.5 });
}
recordIn("areIntervalsOverlapping", "UTC", { start: 0, end: 1 }, { start: 1, end: 2 });
for (let i = 0; i < 300; i++) {
  const zone = oneOf(ZONES);
  const range = interval(zone, 40 * DAY);
  recordIn("eachDayOfInterval", zone, range, { step: oneOf([1, 1, 2, 7]) });
}
for (const zone of ZONES) {
  for (const t of TRANSITIONS[zone].slice(-8)) recordIn("eachDayOfInterval", zone, { start: t - 2 * DAY, end: t + 2 * DAY });
  for (const t of TRANSITIONS[zone].slice(-8)) recordIn("eachDayOfInterval", zone, { start: t + HOUR, end: t + 3 * DAY });
}
for (const step of [0, -1]) recordIn("eachDayOfInterval", "UTC", { start: 0, end: DAY }, { step });
recordIn("eachDayOfInterval", "UTC", { start: 0, end: 1_000_000 * DAY }, {});
recordIn("eachDayOfInterval", "UTC", { start: 0, end: 999_999 * DAY }, { step: 100_000 });
recordIn("eachDayOfInterval", "UTC", { start: DAY, end: 0 }, {});

// ---------------------------------------------------------------- date: ISO 8601 strings

const FIXED_ISO = [
  "2024-02-29", "2026-10-03", "20261003", "2026-10-03T10:30:15.250+07:00", "2026-10-03 10:30", "2026-276", "2026-276T00:00Z",
  "2026-W40-6", "2026-W40-6T00:00Z", "2026W406", "2026-W40", "2026W40", "2026-10", "202610", "2026", "20", "+002026-01-01", "-000001-06-15",
  "+0020", "-0001", "2026-02-29", "2026-13-01", "2026-00-01", "2026-01-00", "2026-04-31", "2026-366", "2024-366", "2026-000", "2026-365",
  "2026-W00-1", "2026-W54-1", "2026-W01-0", "2026-W01-8", "2026-W53-7", "2026-01-01T24:00", "2026-01-01T24:01", "2026-01-01T25:00",
  "2026-01-01T23:60", "2026-01-01T23:59:60", "2026-01-01T10,5", "2026-01-01T10:30.5", "2026-01-01T10:30:15,1234567", "2026-01-01T103015",
  "2026-01-01T1030", "2026-01-01T10", "2026-01-01T10.", "2026-01-01T1", "2026-01-01T10:30Z", "2026-01-01T10:30z", "2026-01-01Z",
  "2026-01-01z", "2026-01-01 Z", "2026-01-01T10:30+07", "2026-01-01T10:30+0730", "2026-01-01T10:30-07:30", "2026-01-01T10:30+07:60",
  "2026-01-01T10:30+7", "2026-01-01T10:30Zjunk", "2026-01-01T10:30+99:00", "2026-01-01T10:30 +07:00", "2026-01-01T", "2026-01-01T ",
  "10:30", "T10:30", "", " ", "junk", "2026-01-01TT10", "2026-01-01 10 00", "2026/01/01", "2026-1-1", "+275760-09-13T00:00Z",
  "+275760-09-13T00:00:00.001Z", "-271821-04-20T00:00Z", "-271821-04-19T23:59Z", "+999999-01-01", "0000-01-01", "0099-12-31",
  "1969-12-31T23:59:59.9999Z", "1969-12-31T23:59:59.9999", "2026-03-08T02:30", "2026-11-01T01:30", "2026-01-01T10:30\n", "2026-01-01\nT10",
  "2026-01-01T10:30+07:00\r", "not a date", "2026-10-03T10:30:15.250+07:00Z",
];
const digits = (n) => Array.from({ length: n }, () => pick(10)).join("");
const two = (lo, hi) => String(between(lo, hi)).padStart(2, "0");
const randomISO = () => {
  let s = oneOf([two(19, 20) + two(0, 99), two(19, 20) + two(0, 99), "+00" + two(19, 20) + two(0, 99), "-00" + two(0, 99) + two(0, 99), two(0, 99)]);
  s += oneOf([
    () => `-${two(0, 13)}-${two(0, 32)}`,
    () => `${two(0, 13)}${two(0, 32)}`,
    () => `-${digits(3)}`,
    () => `-W${two(0, 54)}-${between(0, 8)}`,
    () => `W${two(0, 54)}`,
    () => `-${two(1, 12)}`,
    () => "",
  ])();
  if (random() < 0.7) {
    s += oneOf(["T", "T", " "]) + two(0, 25);
    if (random() < 0.8) s += oneOf([":", ":", ""]) + two(0, 60);
    if (random() < 0.5) s += oneOf([":", ""]) + two(0, 60);
    if (random() < 0.3) s += oneOf([".", ","]) + digits(between(0, 7));
    if (random() < 0.5) s += oneOf(["Z", "z", "+07", "+07:00", "-0930", "+14:45", "-12:60", "+", "-3"]);
  }
  if (random() < 0.05) s = s.slice(0, pick(s.length)) + oneOf(["x", "-", ":", "Z", " ", "T"]) + s.slice(pick(s.length));
  return s;
};
for (const s of FIXED_ISO) {
  for (const zone of ["UTC", "America/New_York", "Asia/Ho_Chi_Minh"]) recordIn("parseISO", zone, s);
}
for (let i = 0; i < 2500; i++) recordIn("parseISO", oneOf(ZONES), randomISO());
for (const zone of ZONES) {
  for (const t of TRANSITIONS[zone].slice(-10)) {
    for (const shift of [-HOUR, -HOUR / 2, 0, HOUR / 2, HOUR]) {
      recordIn("parseISO", zone, new Date(t + shift).toISOString().slice(0, 19));
    }
  }
}

// ---------------------------------------------------------------- date: calendar dates

const dateText = () => {
  const roll = random();
  if (roll < 0.04) return oneOf(["", "2026-2-1", "2026-02-30", "2025-02-29", "2026-13-01", "2026-00-10", "2026-01-00", "junk", "2026-01-01T00:00", "+002026-01-01", "2026-01-01\n"]);
  if (roll < 0.1) return oneOf(["0000-01-01", "0000-02-29", "0000-01-03", "9999-12-31", "9999-12-27", "9999-01-31", "0000-03-31"]);
  return `${two(19, 21)}${two(0, 99)}-${two(1, 12)}-${two(1, 31)}`;
};
const closeDate = () => `2026-${two(1, 12)}-${two(1, 28)}`;
const rules = () => {
  const options = {};
  if (random() < 0.5) options.weekend = oneOf([[], [0], [5, 6], [1, 2, 3, 4, 5, 6], [0, 0, 6], [0, 6], [0, 1, 2, 3, 4, 5, 6], [7], [-1]]);
  if (random() < 0.5) options.holidays = Array.from({ length: pick(12) }, () => (random() < 0.02 ? "junk" : closeDate()));
  return options;
};
const amounts = () => oneOf([0, 1, -1, between(-30, 30), between(-30, 30), between(-3000, 3000), 1e6, -1e6, 2 ** 53 - 1, -(2 ** 53 - 1), 2 ** 53, -(2 ** 53), 1e7, -1e7]);
for (let i = 0; i < 700; i++) {
  const date = random() < 0.5 ? closeDate() : dateText();
  const amount = amounts();
  record("isBusinessDay", pk.isBusinessDay, date, rules());
  record("addBusinessDays", pk.addBusinessDays, date, amount, rules());
  record("nextBusinessDay", pk.nextBusinessDay, date, rules());
  record("previousBusinessDay", pk.previousBusinessDay, date, rules());
  record("differenceInBusinessDays", pk.differenceInBusinessDays, date, random() < 0.9 ? closeDate() : dateText(), rules());
  const from = closeDate();
  const to = random() < 0.02 ? "junk" : pk.addCalendarDays(from, between(-10, 60));
  record("listBusinessDays", pk.listBusinessDays, random() < 0.02 ? dateText() : from, to, rules());
  record("isValidCalendarDate", pk.isValidCalendarDate, dateText());
  record("compareCalendarDates", pk.compareCalendarDates, dateText(), dateText());
  record("differenceInCalendarDateDays", pk.differenceInCalendarDateDays, dateText(), random() < 0.1 ? date : dateText());
  for (const name of ["addCalendarDays", "subCalendarDays", "addCalendarMonths", "subCalendarMonths", "addCalendarYears", "subCalendarYears"]) {
    record(name, pk[name], dateText(), amounts());
  }
}
for (const [a, b] of [["2026-01-01", "2026-01-01"], ["2026-01-02", "2026-01-01"]]) {
  record("compareCalendarDates", pk.compareCalendarDates, a, b);
}
for (const [date, amount] of [["9999-12-31", 1], ["0000-01-01", -1], ["9999-12-30", 1], ["0000-01-02", -1], ["9999-12-24", 5], ["9999-12-24", 6]]) {
  for (const options of [{}, { weekend: [] }, { holidays: ["2026-12-25"] }, { weekend: [1, 2, 3, 4, 5, 6] }]) {
    record("addBusinessDays", pk.addBusinessDays, date, amount, options);
  }
}
record("isBusinessDay", pk.isBusinessDay, "2026-12-25", { holidays: ["2026-12-25"] });
record("addBusinessDays", pk.addBusinessDays, "2026-12-24", 1, { holidays: ["2026-12-25"] });
record("differenceInBusinessDays", pk.differenceInBusinessDays, "2026-12-24", "2026-12-29", { holidays: ["2026-12-25"] });

// ---------------------------------------------------------------- date: ISO 8601 durations

const DURATIONS = [
  "P1Y2M3DT4H5M6.5S", "-PT1H30M", "+P1Y", "P2W", "PT0,25S", "PT0S", "P0D", "", "P", "PT", "1H", "P1D2Y", "P1.5Y2M", "P1YT", "-", "+", "P-1D",
  "P1", "P1H", "PT1D", "PT1H1H", "P1.D", "P.5D", "P1..5D", "P1,5.5D", "PT1.5H30M", "P1.5DT1H", "P1.5D", "PTS", "PAB", "pt1h", "P1Y 2M",
  `P${"9".repeat(400)}Y`, "P9999999999999999999999D", "PT0.0000001S", "P1MT1M", "P1M1Y", "TP1D", "PT1S1M", "--P1D", "é", "PéD", "P1é", "P1DTT1S",
];
for (const s of DURATIONS) record("parseIsoDuration", pk.parseIsoDuration, s);
for (let i = 0; i < 2000; i++) {
  let s = oneOf(["", "", "", "-", "+"]) + "P";
  let inTime = false;
  for (const unit of ["Y", "M", "W", "D", "T", "H", "M", "S"]) {
    if (unit === "T") {
      if (random() < 0.6) {
        s += "T";
        inTime = true;
      }
      continue;
    }
    if (random() < (inTime ? 0.5 : 0.3)) s += oneOf([String(pick(100)), String(pick(100)), "0", `${pick(9)}.${digits(between(1, 4))}`, `${pick(9)},5`, digits(25)]) + unit;
  }
  if (random() < 0.1) s = s.slice(0, pick(s.length)) + oneOf(["x", "T", "P", ".", "1", "M"]) + s.slice(pick(s.length));
  record("parseIsoDuration", pk.parseIsoDuration, s);
}
record("formatIsoDuration", pk.formatIsoDuration, {});
record("formatIsoDuration", pk.formatIsoDuration, { sign: -1, hours: 1, minutes: 30 });
for (const value of [0, -0, 1, 1.5, 0.1 + 0.2, 1e-6, 1e-7, 1.5e-7, 1e20, 1e21, 1.5e300, -1, NaN, Infinity, -Infinity, 5e-324]) {
  for (const key of ["years", "months", "seconds"]) record("formatIsoDuration", pk.formatIsoDuration, { [key]: value });
  record("formatIsoDuration", pk.formatIsoDuration, { days: value, seconds: 1 });
}
for (const sign of [1, -1, 2]) record("formatIsoDuration", pk.formatIsoDuration, { sign, days: 1 });
for (let i = 0; i < 1500; i++) {
  const parts = {};
  if (random() < 0.3) parts.sign = oneOf([1, -1]);
  for (const key of ["years", "months", "weeks", "days", "hours", "minutes", "seconds"]) {
    if (random() < 0.35) parts[key] = oneOf([0, pick(100), pick(100), pick(100), pick(1000) / 8, random() * 1e-7, pick(10) * 1e20]);
  }
  record("formatIsoDuration", pk.formatIsoDuration, parts);
}

save("date/testdata/parity/dates.jsonl");

}

function recordTimeZone() {
// ---------------------------------------------------------------- timezone

const goroot = execFileSync("go", ["env", "GOROOT"]).toString().trim();
const accepted = (name) => {
  try {
    new Intl.DateTimeFormat("en-US", { timeZone: name });
    return true;
  } catch {
    return false;
  }
};
// Names both the original and Go know. Go's own zone database is the source.
const names = execFileSync("unzip", ["-Z1", `${goroot}/lib/time/zoneinfo.zip`])
  .toString()
  .split("\n")
  .filter((name) => name && !name.endsWith("/") && accepted(name))
  .sort();
writeFileSync(
  resolve(import.meta.dirname, "../..", "timezone/names.go"),
  `// Code generated by scripts/record/dates.mjs; DO NOT EDIT.

package timezone

// names lists the zones of Go's time zone database that the original also accepts.
var names = [...]string{
${names.map((name) => `\t${JSON.stringify(name)},`).join("\n")}
}
`,
);

process.env.TZ = "UTC";
const zoneName = () => {
  const name = oneOf(names);
  return oneOf([name, name, name.toLowerCase(), name.toUpperCase()]);
};
const ODD = [
  "+07", "+0700", "+07:00", "-07:00", "-00:00", "+00:00", "+23:59", "+24:00", "+07:60", "+7", "+7:00", "07:00", "+07:00:00", "+070000", "Z", "UTC+7",
  "GMT+7", "Etc/GMT+1", "Etc/GMT-14", "Etc/GMT+12", "Etc/GMT+13", "Etc/GMT-15", "Etc/GMT+0", "etc/gmt-0", "Etc/GMT0", "gmt", "utc", "Etc/UTC",
  "UCT", "Zulu", "EST5EDT", "US/Eastern", "asia/bangkok", "ASIA/HO_CHI_MINH", "", " ", "Local", "localtime", "posixrules", "Factory", "Etc/Unknown",
  "Not/A_Timezone", "Nope/Zone", "Asia/Bangkok ", "Asia//Bangkok", "../Asia/Bangkok", "America", "Asia/Saigon", "Europe/Kyiv", "Europe/Kiev",
];
for (const name of [...ODD, ...names]) record("isTimeZone", pk.isTimeZone, name);
for (let i = 0; i < 300; i++) record("isTimeZone", pk.isTimeZone, zoneName());

// Instants after 1970, where the three database versions in play agree.
const modern = () => Date.UTC(between(1971, 2037), pick(12), between(1, 31), pick(24), pick(60), pick(60), pick(1000));
const zoned = () => {
  const zone = oneOf(ZONES);
  return [random() < 0.7 ? instant(zone) : modern(), zone];
};
const anywhere = () => [modern(), random() < 0.5 ? zoneName() : oneOf(ODD)];
for (let i = 0; i < 1500; i++) {
  const [ms, zone] = i % 3 === 0 ? anywhere() : zoned();
  record("utcToZonedParts", pk.utcToZonedParts, ms, zone);
  record("getTimeZoneOffset", pk.getTimeZoneOffset, ms, zone, { unit: oneOf(["seconds", "minutes", "hours"]), direction: oneOf(["utc", "native"]) });
  record("startOfDayInTimeZone", pk.startOfDayInTimeZone, ms, zone);
  record("endOfDayInTimeZone", pk.endOfDayInTimeZone, ms, zone);
  record("toCalendarDateInTimeZone", pk.toCalendarDateInTimeZone, ms, zone);
}
const EDGES = [
  -1, 0, Date.UTC(-1, 5, 15, 12), -62167219200000, -62167219200001, -61586000000000, 253402214399999,
  253402214400000, 253402300799999, 253402300800000, LIMIT, -LIMIT, -3e12, -2.5e12,
];
for (const ms of EDGES) {
  for (const zone of ["UTC", "Etc/GMT-14", "Etc/GMT+12", "+07:00", "-07:00", "Asia/Bangkok", "America/New_York"]) {
    for (const name of ["utcToZonedParts", "getTimeZoneOffset", "startOfDayInTimeZone", "endOfDayInTimeZone", "toCalendarDateInTimeZone"]) {
      record(name, pk[name], ms, zone);
    }
  }
}
for (const [ms, zone] of [["2026-01-15T17:30:00.250Z", "Asia/Ho_Chi_Minh"], ["2026-03-08T06:30:00Z", "America/New_York"], ["2026-12-24T10:00:00Z", "Asia/Ho_Chi_Minh"]]) {
  for (const name of ["utcToZonedParts", "startOfDayInTimeZone", "endOfDayInTimeZone", "toCalendarDateInTimeZone"]) record(name, pk[name], Date.parse(ms), zone);
}

const DISAMBIGUATION = ["compatible", "earlier", "later", "reject"];
const wallText = (ms) => new Date(ms).toISOString().slice(0, oneOf([10, 16, 19, 21, 22, 23]));
const wallParts = (ms) => {
  const d = new Date(ms);
  return {
    year: d.getUTCFullYear(), month: d.getUTCMonth() + 1, day: d.getUTCDate(),
    hour: d.getUTCHours(), minute: d.getUTCMinutes(), second: d.getUTCSeconds(), millisecond: d.getUTCMilliseconds(),
  };
};
const convert = (input, zone, disambiguation) => record("zonedTimeToUtc", pk.zonedTimeToUtc, input, zone, { disambiguation });
for (const zone of ZONES) {
  for (const t of TRANSITIONS[zone]) {
    // The wall-clock readings around a transition: before it, inside the gap or fold, after it.
    process.env.TZ = zone;
    const before = -new Date(t - 1).getTimezoneOffset() * 60_000;
    process.env.TZ = "UTC";
    if (t < Date.UTC(2005, 0, 1) && random() < 0.8) continue;
    for (const shift of [-HOUR, -1, 0, HOUR / 4, HOUR / 2, HOUR - 1, HOUR]) {
      const wall = t + before + shift;
      convert(random() < 0.5 ? wallText(wall) : wallParts(wall), zone, oneOf(DISAMBIGUATION));
      if (t > Date.UTC(2025, 0, 1) && t < Date.UTC(2028, 0, 1)) for (const d of DISAMBIGUATION) convert(wallParts(wall), zone, d);
    }
  }
}
for (let i = 0; i < 1500; i++) {
  const [ms, zone] = i % 3 === 0 ? anywhere() : zoned();
  convert(random() < 0.5 ? wallText(ms) : wallParts(ms), zone, oneOf(DISAMBIGUATION));
}
const WALLS = [
  "2026-01-16T00:30:05.25", "2026-01-16 00:30", "2026-01-16", "0050-06-15T12:00", "0000-01-01", "9999-12-31T23:59:59.999", "2026-02-30", "2026-02-29",
  "2026-13-01", "2026-00-01", "2026-01-32", "2026-01-00", "2026-04-31", "2026-01-01T24:00", "2026-01-01T23:60", "2026-01-01T23:59:60", "2026-01-01T10",
  "2026-01-01T10:00:00.1234", "2026-01-01T10:00Z", "2026-01-01T10:00+07:00", "junk", "", "2026-1-1", "2026-01-01\n", " 2026-01-01", "+002026-01-01",
  { year: 50, month: 6, day: 15, hour: 12 }, { year: -1, month: 1, day: 1 }, { year: 10000, month: 1, day: 1 }, { year: 2026, month: 0, day: 1 },
  { year: 2026, month: 13, day: 1 }, { year: 2026, month: 1, day: 0 }, { year: 2026, month: 1, day: 32 }, { year: 2026, month: 2, day: 30 },
  { year: 2026, month: 1, day: 1, hour: 24 }, { year: 2026, month: 1, day: 1, hour: -1 }, { year: 2026, month: 1, day: 1, minute: 60 },
  { year: 2026, month: 1, day: 1, second: 60 }, { year: 2026, month: 1, day: 1, millisecond: 1000 }, { year: 9999, month: 12, day: 31 },
];
for (const wall of WALLS) {
  for (const zone of ["UTC", "Asia/Ho_Chi_Minh", "America/New_York", "+05:30", "Not/A_Timezone"]) convert(wall, zone, "compatible");
}
for (const d of ["", "Compatible", "nearest"]) convert("2026-01-01", "UTC", d);
record("zonedTimeToUtc", pk.zonedTimeToUtc, "2026-11-01T01:30", "America/New_York");

save("timezone/testdata/parity/dates.jsonl");
}

if (only === "date") recordDate();
else recordTimeZone();
