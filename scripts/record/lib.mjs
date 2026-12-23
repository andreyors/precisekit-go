// Records what precisekit returns, as the JSON lines internal/paritytest reads.
// Needs a built clone of precisekit 1.3.3 (6867b6a): PRECISEKIT=/path/to/clone.
// Only the recorders need Node; the Go tests read the saved files.
import { createRequire } from "node:module";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";

if (!process.env.PRECISEKIT) throw new Error("set PRECISEKIT to a built precisekit clone");
export const pk = createRequire(import.meta.url)(resolve(process.env.PRECISEKIT, "dist/index.js"));

export function encode(v) {
  if (typeof v === "bigint") return { $bigint: String(v) };
  if (typeof v === "number") {
    if (Object.is(v, -0)) return { $num: "-0" };
    return Number.isFinite(v) ? v : { $num: String(v) };
  }
  if (v === undefined) return { $undefined: true };
  if (v === null || typeof v !== "object") {
    if (typeof v === "function" || typeof v === "symbol") return { $type: typeof v };
    return v;
  }
  if (Array.isArray(v)) return Array.from(v, encode);
  if (v instanceof Date) return { $date: Number.isNaN(v.getTime()) ? "Invalid" : v.toISOString() };
  if (v instanceof Map) return { $map: Array.from(v, encode) };
  if (v instanceof Set) return { $set: Array.from(v, encode) };
  if (v instanceof Uint8Array) return { $bytes: Buffer.from(v).toString("base64") };
  if (v.constructor?.name === "Decimal") return { $decimal: v.toString() };
  return Object.fromEntries(Object.keys(v).map((k) => [k, encode(v[k])]));
}

const lines = [
  JSON.stringify({ fn: "$meta", node: process.versions.node, icu: process.versions.icu, tz: process.versions.tz, unicode: process.versions.unicode }),
];

const failure = (e) => ({ error: String(e?.message ?? e), error_type: e?.constructor?.name ?? typeof e, code: e?.code });

// record calls fn now and saves its arguments, as they were before the call, with the
// result or the error. name is what the Go test asks for.
export function record(name, fn, ...args) {
  const line = { fn: name, args: args.map(encode) };
  try {
    Object.assign(line, { ok: encode(fn(...args)) });
  } catch (e) {
    Object.assign(line, failure(e));
  }
  lines.push(JSON.stringify(line));
}

// recordAsync is record for a function that returns a promise.
export async function recordAsync(name, fn, ...args) {
  const line = { fn: name, args: args.map(encode) };
  try {
    Object.assign(line, { ok: encode(await fn(...args)) });
  } catch (e) {
    Object.assign(line, failure(e));
  }
  lines.push(JSON.stringify(line));
}

// save writes the recording to file, relative to the repository root.
export function save(file) {
  const path = resolve(import.meta.dirname, "../..", file);
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, lines.join("\n") + "\n");
  console.log(`${lines.length - 1} calls -> ${file}`);
}
