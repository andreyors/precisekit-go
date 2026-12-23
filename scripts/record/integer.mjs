// Replays the recorded integer calls, so the file keeps its inputs and gets fresh results.
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { pk, record, save } from "./lib.mjs";

const file = "numeric/testdata/parity/integer.jsonl";

function decode(v) {
  if (Array.isArray(v)) return v.map(decode);
  if (v === null || typeof v !== "object") return v;
  if ("$bigint" in v) return BigInt(v.$bigint);
  if ("$num" in v) return Number(v.$num);
  if ("$undefined" in v) return undefined;
  return Object.fromEntries(Object.entries(v).map(([k, x]) => [k, decode(x)]));
}

for (const text of readFileSync(resolve(import.meta.dirname, "../..", file), "utf8").split("\n")) {
  if (!text) continue;
  const { fn, args } = JSON.parse(text);
  if (fn !== "$meta") record(fn, pk[fn], ...args.map(decode));
}
save(file)
