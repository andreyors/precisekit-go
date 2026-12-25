// The time zone data that Intl shows.
//
// `node zones.mjs` rebuilds what all locales share: ../internal/data/zones.go, the periods of
// every zone, and zones.json, the instant at which each name tuple is read. zones(tags) reads
// those instants in one locale and returns its data.ZoneData.
//
// A generic name also depends on the region of the locale, whose reference zone ICU compares a
// zone with: for each zone, one of each set of regions that read it alike in English or Catalan
// joins the probes, and so do locales whose names change where those of these probes do not.
//
// Every zone is sampled from 1840 to the end of 2128. Rules repeat by then, so zoneName reads a
// later year as the year of 2101 to 2128 with the same calendar. A period lasts for as long as
// one UTC offset keeps showing the same names in the probe locales; its bounds are found by
// bisection, to the second. A last period holds the names from the end of 9999. Names are then
// read in every locale once per zone, period and offset, equal results share a tuple, and
// random instants check the result in every locale.
import { execFileSync, fork } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { availableParallelism } from "node:os";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { digitsOf } from "./dates.mjs";
import { allTags } from "./tags.mjs";

// Locales whose names between them change wherever those of any locale do.
const PROBES = ["en-US", "en-GB", "en-IN", "en-AU", "vi-VN", "th-TH", "de-DE", "fr-FR", "ja-JP", "zh-CN", "zh-TW", "zh-Hant-HK", "ru-RU"];
const STYLES = ["short", "long", "shortGeneric", "longGeneric"];
const DAY = 86_400_000;
const FIRST = Date.UTC(1840, 0, 1);
const LAST = Date.UTC(2129, 0, 1);
// ICU ends the time zone to meta zone mappings a minute before the year 10000.
const BEYOND = Date.UTC(9999, 11, 31, 23, 59);
const STEP = 15 * DAY;
// The share of random instants that may read another name.
const MISSED = 0.0005;
const REPS = resolve(import.meta.dirname, "zones.json");

const format = (locale, timeZone, timeZoneName) => new Intl.DateTimeFormat(locale, { timeZone, timeZoneName });
const nameAt = (f, t) => f.formatToParts(t).find((p) => p.type === "timeZoneName").value;

const offsetReader = (zone) => {
  const offsets = format("en-US", zone, "longOffset");
  return (t) => {
    const m = /^GMT(?:([+-])(\d\d):(\d\d)(?::(\d\d))?)?$/.exec(nameAt(offsets, t));
    if (!m) throw new Error(`offset of ${zone}: ${nameAt(offsets, t)}`);
    return m[1] ? (m[1] === "-" ? -1 : 1) * (Number(m[2]) * 3600 + Number(m[3]) * 60 + Number(m[4] ?? 0)) : 0;
  };
};

// ---------------------------------------------------------------- offset names

const WINTER = Date.UTC(2026, 0, 1);
const EARLY = Date.UTC(1880, 0, 1);
// For short and long, positive and negative: an offset of whole hours, one with minutes and one
// with seconds, and a zone and instant that show it.
const SHAPES = [
  [
    ["Etc/GMT-7", WINTER, 7],
    ["+05:30", WINTER, 5, 30],
    ["Asia/Bangkok", EARLY, 6, 42, 4],
  ],
  [
    ["Etc/GMT+7", WINTER, 7],
    ["-10:30", WINTER, 10, 30],
    ["America/New_York", EARLY, 4, 56, 2],
  ],
];
const pad = (n) => String(n).padStart(2, "0");

const offsetForms = (tag) => {
  const digits = digitsOf(new Intl.DateTimeFormat(tag).resolvedOptions().numberingSystem);
  const native = (text) => text.replace(/\d/g, (d) => (digits ? Array.from(digits)[d] : d));
  const patterns = [false, true].map((long) =>
    SHAPES.map((shapes) =>
      shapes.map(([zone, t, h, m, s]) => {
        const text = nameAt(format(tag, zone, long ? "longOffset" : "shortOffset"), t);
        let out = "";
        let rest = text;
        const take = (value, code) => {
          if (value === undefined) return;
          const at = rest.indexOf(native(value));
          if (at < 0) throw new Error(`offset form of ${tag}: ${text} has no ${value}`);
          out += rest.slice(0, at) + code;
          rest = rest.slice(at + native(value).length);
        };
        take(long ? pad(h) : String(h), "{h}");
        take(m === undefined ? (long ? "00" : undefined) : pad(m), "{m}");
        take(s === undefined ? undefined : pad(s), "{s}");
        return out + rest;
      }),
    ),
  );
  return { OffsetDigits: digits, OffsetPatterns: patterns };
};

// offsetName writes an offset in seconds as package locale does.
const offsetName = ({ OffsetDigits: digits, OffsetPatterns: patterns }, seconds, long) => {
  const a = Math.abs(seconds);
  const [h, m, s] = [Math.floor(a / 3600), Math.floor(a / 60) % 60, a % 60];
  const shape = s ? 2 : m || long ? 1 : 0;
  const native = (text) => (digits ? text.replace(/\d/g, (d) => Array.from(digits)[d]) : text);
  return patterns[long ? 1 : 0][seconds < 0 ? 1 : 0][shape]
    .replace("{h}", native(long ? pad(h) : String(h)))
    .replace("{m}", native(pad(m)))
    .replace("{s}", native(pad(s)));
};

// namesAt returns the four names of one locale and zone, "" standing for the offset form.
const namer = (tag, zone, forms) => {
  const formats = STYLES.map((style) => format(tag, zone, style));
  return (t, offset) =>
    formats.map((f, i) => {
      const value = nameAt(f, t);
      return value === offsetName(forms, offset, i % 2 === 1) ? "" : value;
    });
};

// zones returns the data.ZoneData of each tag.
export const zones = (tags) => {
  const reps = JSON.parse(readFileSync(REPS, "utf8"));
  const out = Object.fromEntries(tags.map((tag) => [tag, { ...offsetForms(tag), Names: [] }]));
  const byZone = Map.groupBy(
    reps.tuples.map(([zone, at], id) => ({ zone, at, id })),
    (r) => r.zone,
  );
  for (const [index, list] of byZone) {
    const zone = reps.zones[index];
    const offset = offsetReader(zone);
    const times = list.map(({ at }) => [at * 1000, offset(at * 1000)]);
    for (const tag of tags) {
      const names = namer(tag, zone, out[tag]);
      list.forEach(({ id }, i) => (out[tag].Names[id] = names(...times[i])));
    }
  }
  return out;
};

// ---------------------------------------------------------------- shared structure

const zoneNames = () => {
  const known = readFileSync(resolve(import.meta.dirname, "../../timezone/names.go"), "utf8");
  return [...new Set([...Intl.supportedValuesOf("timeZone"), ...[...known.matchAll(/^\t"([^"]+)",$/gm)].map((m) => m[1]), "UTC", "+00:00"])].sort();
};

// regionsOf returns the regions of the tags.
const regionsOf = (tags) => [...new Set(tags.flatMap((tag) => new Intl.Locale(tag).region ?? []))].sort();

// periodsOf returns [from, [[offset, instant]...]] of a zone, the instant in seconds being one at
// which the offset shows the names it keeps through the period.
const periodsOf = (zone, probes, formsOf) => {
  const namers = probes.map((tag) => namer(tag, zone, formsOf(tag)));
  const offsetAt = offsetReader(zone);
  const look = (t) => {
    const offset = offsetAt(t);
    return [offset, namers.map((names) => names(t, offset).join("\x01")).join("\x02"), t];
  };
  const add = (period, [offset, names, t]) => period.offsets.set(offset, { names, at: t / 1000 });

  const periods = [{ from: 0, offsets: new Map() }];
  let previous = FIRST;
  const sample = (t) => {
    // A generic name may differ for the few days between a change of the clocks here and one
    // in the reference zone of a region: sample a day before and after the change.
    const before = offsetAt(previous);
    if (t - previous > 1000 && offsetAt(t) !== before) {
      let low = previous;
      let high = t;
      while (high - low > 1000) {
        const middle = low + Math.floor((high - low) / 2000) * 1000;
        if (offsetAt(middle) === before) low = middle;
        else high = middle;
      }
      if (low - DAY > previous) sample(low - DAY);
      if (high + DAY < t) sample(high + DAY);
    }
    const found = look(t);
    const [offset, names] = found;
    let current = periods.at(-1);
    const had = current.offsets.get(offset);
    if (had !== undefined && had.names !== names) {
      const fits = (at) => {
        const [o, n] = look(at);
        return !current.offsets.has(o) || current.offsets.get(o).names === n;
      };
      let low = previous;
      let high = t;
      while (high - low > 1000) {
        const middle = low + Math.floor((high - low) / 2000) * 1000;
        if (fits(middle)) low = middle;
        else high = middle;
      }
      // The clocks may change between high and t: keep what shows on both sides of the split,
      // then sample t again, which splits once more if the names changed after high.
      const last = look(high - 1000);
      if (!current.offsets.has(last[0])) add(current, last);
      current = { from: high / 1000, offsets: new Map() };
      add(current, look(high));
      periods.push(current);
      previous = high;
      if (high < t) sample(t);
      return;
    }
    if (had === undefined) add(current, found);
    previous = t;
  };
  for (let t = FIRST; t <= LAST; t += STEP) sample(t);

  // Past BEYOND the zones show no names that they share.
  const beyond = { from: BEYOND / 1000, offsets: new Map() };
  for (let t = BEYOND; t < BEYOND + 366 * DAY; t += STEP) add(beyond, look(t));
  const latest = periods.at(-1).offsets;
  if ([...beyond.offsets].some(([offset, { names }]) => latest.get(offset)?.names !== names)) periods.push(beyond);
  return periods.map((p) => [p.from, [...p.offsets].sort((a, b) => a[0] - b[0]).map(([offset, { at }]) => [offset, at])]);
};

// sampled mirrors the function of package locale.
const sampled = (unix) => {
  if (unix < LAST / 1000 || unix >= BEYOND / 1000) return unix;
  const newYear = (year) => Date.UTC(year, 0, 1) / 1000;
  const year = new Date(unix * 1000).getUTCFullYear();
  const start = newYear(year);
  const length = newYear(year + 1) - start;
  let like = 2101;
  while (new Date(newYear(like) * 1000).getUTCDay() !== new Date(start * 1000).getUTCDay() || newYear(like + 1) - newYear(like) !== length) like++;
  return newYear(like) + unix - start;
};

const random = (seed) => () => {
  seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
  return seed / 2 ** 32;
};

const JOBS = {
  // regions returns, per zone, the locales that join PROBES.
  regions: ({ zones: list, regions, tags }) =>
    list.map((zone) => {
      // Not every language compares alike: ca has short generic names where en has none.
      const alike = ["en", "ca"].flatMap((language) => {
        const classes = new Map();
        for (const region of regions) {
          const formats = ["longGeneric", "shortGeneric"].map((style) => format(`${language}-${region}`, zone, style));
          const hash = createHash("sha1");
          for (let t = Date.UTC(1900, 0, 1); t < Date.UTC(2040, 0, 1); t += 61 * DAY) for (const f of formats) hash.update(`${nameAt(f, t)}\x01`);
          const key = hash.digest("base64");
          if (!classes.has(key)) classes.set(key, `${language}-${region}`);
        }
        return [...classes.values()];
      });
      // Intl keeps a region only in a locale it has data of, so en and ca do not stand for
      // every region: add the locales that change at other times.
      const offsetAt = offsetReader(zone);
      const times = [];
      for (let t = Date.UTC(1900, 0, 1); t < Date.UTC(2040, 0, 1); t += 31 * DAY) times.push(t);
      const offsets = times.map(offsetAt);
      // changes returns the samples at which an offset reads another generic name than before,
      // long and short apart: they do not change at the same times.
      const changes = (tag) => {
        return ["longGeneric", "shortGeneric"].flatMap((style, k) => {
          const f = format(tag, zone, style);
          const last = new Map();
          return times.flatMap((t, i) => {
            const name = nameAt(f, t);
            const before = last.get(offsets[i]);
            last.set(offsets[i], name);
            return before === undefined || before === name ? [] : [2 * i + k];
          });
        });
      };
      const covered = new Set([...PROBES, ...alike].flatMap(changes));
      let rest = tags.map((tag) => [tag, changes(tag)]);
      const picked = [];
      for (;;) {
        for (const candidate of rest) candidate[1] = candidate[1].filter((i) => !covered.has(i));
        rest = rest.filter(([, points]) => points.length).sort((a, b) => b[1].length - a[1].length);
        if (!rest.length) return [...alike, ...picked];
        picked.push(rest[0][0]);
        for (const i of rest[0][1]) covered.add(i);
      }
    }),
  periods: ({ zones: list, probes }) => {
    const cache = new Map();
    const formsOf = (tag) => cache.get(tag) ?? cache.set(tag, offsetForms(tag)).get(tag);
    return list.map((zone, i) => periodsOf(zone, probes[i], formsOf));
  },
  // digests returns one hash of the names of these tags per [zone, period, offset].
  digests: ({ tags, zones: list, triples }) => {
    const forms = tags.map(offsetForms);
    const hashes = triples.map(() => createHash("sha1"));
    const byZone = Map.groupBy(
      triples.map(([zone, at], i) => ({ zone, at, i })),
      (r) => r.zone,
    );
    for (const [index, of] of byZone) {
      const offset = offsetReader(list[index]);
      const times = of.map(({ at }) => [at * 1000, offset(at * 1000)]);
      tags.forEach((tag, t) => {
        const names = namer(tag, list[index], forms[t]);
        of.forEach(({ i }, k) => hashes[i].update(names(...times[k]).join("\x01") + "\x02"));
      });
    }
    return hashes.map((h) => h.digest("base64"));
  },
  // verify reads random instants in every tag and returns those whose names are not those of
  // the tuple that the structure gives them.
  verify: ({ tags, zones: list, periods, tuples, count, seed }) => {
    const next = random(seed);
    const failures = [];
    for (const tag of tags) {
      const forms = offsetForms(tag);
      for (let i = 0; i < count; i++) {
        const z = Math.floor(next() * list.length);
        const zone = list[z];
        const kind = next();
        let t;
        if (kind < 0.6) t = FIRST + Math.floor(next() * (LAST - FIRST));
        else if (kind < 0.8) t = Date.UTC(1970, 0, 1) + Math.floor(next() * 70 * 365 * DAY);
        else if (kind < 0.85) t = Math.floor((next() - 0.5) * 2 * 8.6e15);
        else {
          // Either side of a period bound.
          const at = periods[z][Math.floor(next() * periods[z].length)][0];
          t = at * 1000 + (next() < 0.5 ? -1000 : 0);
        }
        t = Math.floor(t / 1000) * 1000;
        const offset = offsetReader(zone)(t);
        const unix = sampled(t / 1000);
        let at = 0;
        while (at + 1 < periods[z].length && periods[z][at + 1][0] <= unix) at++;
        const id = periods[z][at][1].find(([o]) => o === offset)?.[1];
        const got = namer(tag, zone, forms)(t, offset);
        let want = ["", "", "", ""];
        if (id !== undefined) {
          const [zoneIndex, instant] = tuples[id];
          const other = list[zoneIndex];
          want = namer(tag, other, forms)(instant * 1000, offsetReader(other)(instant * 1000));
        }
        if (got.join("\x01") !== want.join("\x01")) failures.push({ tag, zone, time: new Date(t).toISOString(), got, want });
        const long = next() < 0.5;
        const shown = nameAt(format(tag, zone, long ? "longOffset" : "shortOffset"), t);
        const written = offsetName(forms, offset, long);
        if (shown !== written) failures.push({ tag, zone, time: new Date(t).toISOString(), got: written, want: shown });
      }
    }
    return failures;
  },
};

// parallel runs one job per part in child processes and returns their results in order.
const parallel = (job, parts) =>
  Promise.all(
    parts.map(
      (part) =>
        new Promise((done, fail) => {
          const child = fork(import.meta.filename, ["worker"], { serialization: "advanced" });
          child.once("message", (result) => done(result));
          child.once("exit", (code) => code && fail(new Error(`${job} worker exited with ${code}`)));
          child.send({ job, part });
        }),
    ),
  );
const split = (list, n) => Array.from({ length: n }, (_, i) => list.filter((_, j) => j % n === i));

const generate = async () => {
  const started = Date.now();
  const log = (...text) => console.log(`${Math.round((Date.now() - started) / 1000)}s`, ...text);
  const list = zoneNames();
  const tags = allTags();
  const workers = availableParallelism();

  // inChunks runs a job that answers per zone and returns the answers in the order of list.
  const chunks = split(list, workers * 4);
  const inChunks = async (job, part) => {
    const found = [];
    for (let i = 0; i < chunks.length; i += workers) found.push(...(await parallel(job, chunks.slice(i, i + workers).map(part))));
    return list.map((_, i) => found[i % chunks.length][Math.floor(i / chunks.length)]);
  };
  const regions = regionsOf(tags);
  const found = await inChunks("regions", (zones) => ({ zones, regions, tags }));
  const probes = new Map(list.map((zone, i) => [zone, [...PROBES, ...found[i]]]));
  log("probes", [...probes.values()].reduce((n, p) => n + p.length, 0) / list.length, "per zone");
  const periods = await inChunks("periods", (zones) => ({ zones, probes: zones.map((zone) => probes.get(zone)) }));
  log("periods", periods.reduce((n, p) => n + p.length, 0));

  const triples = [];
  periods.forEach((zone, z) => zone.forEach(([, offsets]) => offsets.forEach(([, at]) => triples.push([z, at]))));
  const digests = await parallel(
    "digests",
    split(tags, workers).map((part) => ({ tags: part, zones: list, triples })),
  );
  log("tags", tags.length, "samples", triples.length);

  const ids = new Map();
  const tuples = [];
  let next = 0;
  const numbered = periods.map((zone) =>
    zone.map(([from, offsets]) => [
      from,
      offsets.map(([offset]) => {
        const i = next++;
        const key = digests.map((d) => d[i]).join();
        if (!ids.has(key)) ids.set(key, tuples.push(triples[i]) - 1);
        return [offset, ids.get(key)];
      }),
    ]),
  );

  const failures = (
    await parallel(
      "verify",
      split(tags, workers).map((part, seed) => ({ tags: part, zones: list, periods: numbered, tuples, count: 600, seed: seed + 1 })),
    )
  ).flat();
  log("verified", tags.length * 600, "random samples, failures", failures.length);
  // A name can change for less than STEP, where a zone and its reference zone move their clocks
  // days apart; a few such instants are expected.
  console.log(failures.slice(0, 5));
  if (failures.length > tags.length * 600 * MISSED) process.exitCode = 1;

  const zoneSets = new Map();
  const byName = list.map((zone, z) => {
    const set = JSON.stringify(numbered[z]);
    if (!zoneSets.has(set)) zoneSets.set(set, zoneSets.size);
    return [zone.toLowerCase(), zoneSets.get(set)];
  });
  const q = JSON.stringify;
  const source = `// Code generated by gen/zones.mjs; DO NOT EDIT.
// Intl data of Node ${process.versions.node} (ICU ${process.versions.icu}, CLDR ${process.versions.cldr}, tz ${process.versions.tz}).

package data

// Period is a span of time in which a UTC offset, in seconds, keeps its names. It starts at
// From, in Unix seconds, and each offset is followed by its index in ZoneData.Names.
type Period struct {
From int64
Offsets []int
}

// ZonePeriods are the periods of the distinct zones, oldest first.
var ZonePeriods = [][]Period{
${[...zoneSets.keys()].map((set) => `{${JSON.parse(set).map(([from, offsets]) => `{${from}, []int{${offsets.flat().join(", ")}}}`).join(", ")}},\n`).join("")}}

// Zones maps a zone name, in lower case, to its index in ZonePeriods.
var Zones = map[string]int{
${byName.map(([name, i]) => `${q(name)}: ${i},\n`).join("")}}
`;
  const target = resolve(import.meta.dirname, "../internal/data/zones.go");
  writeFileSync(target, source);
  execFileSync("gofmt", ["-w", target]);
  writeFileSync(REPS, `{"zones":${q(list)},\n"tuples":${q(tuples)}}\n`);
  log("zones", list.length, "sets", zoneSets.size, "tuples", tuples.length);
};

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  if (process.argv[2] === "worker") {
    process.once("message", ({ job, part }) => process.send(JOBS[job](part), () => process.disconnect()));
  } else await generate();
}
