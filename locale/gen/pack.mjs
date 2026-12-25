// Writes one data file per locale:  node pack.mjs [outDir [tag...]]
// Without arguments, the built-in locales go to ../internal/store/embedded.
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { gzipSync } from "node:zlib";
import { numbers } from "./numbers.mjs";
import { dates } from "./dates.mjs";
import { zones } from "./zones.mjs";

export const BUILT_IN = ["en-US", "de-DE", "th-TH"];

const [out = resolve(import.meta.dirname, "../internal/store/embedded"), ...rest] = process.argv.slice(2);
const tags = rest.length ? rest : BUILT_IN;
mkdirSync(out, { recursive: true });
const zoneNames = zones(tags);
for (const tag of tags) {
  const body = JSON.stringify({ Tag: tag, Numbers: numbers(tag), Dates: dates(tag), Zones: zoneNames[tag] });
  writeFileSync(resolve(out, `${tag}.json.gz`), gzipSync(body, { level: 9 }));
}
