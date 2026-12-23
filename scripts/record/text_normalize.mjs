// Records precisekit's normalization functions. Schemas are recorded as data, and both this
// script and the Go test build the same normalizers from them. Keys are inserted in sorted
// order, which is the order the port reports issues in.
// Run: PRECISEKIT=/path/to/clone node scripts/record/text_normalize.mjs
import { pk, record, save } from "./lib.mjs";
import { pick, random } from "./text_inputs.mjs";

const fail = () => {
  throw new Error("private");
};
const fields = {
  text: (v) => (typeof v === "string" ? v.trim() : null),
  same: (v) => v,
  nil: () => null,
  throw: fail,
};
// Array items: normalizers that return a result object.
const items = {
  text: (v) => (typeof v === "string" ? { success: true, data: v.trim() } : fail()),
  null: () => ({ success: true, data: null }),
  empty: () => ({ success: false, errors: [] }),
  throw: fail,
};

const object = (entries) => Object.fromEntries(entries);
const field = (spec) => {
  const normalize = spec.record ? pk.createRecordNormalizer(schema(spec.record), { unknownKeys: spec.reject ? "reject" : "strip" })
    : spec.array ? pk.createArrayNormalizer(item(spec.array), { onError: spec.failFast ? "fail-fast" : "collect" })
      : fields[spec.fn];
  const descriptor = { normalize };
  for (const key of ["default", "optional", "nullable"]) if (key in spec) descriptor[key] = spec[key];
  return spec.plain ? normalize : descriptor;
};
const schema = (spec) => object(Object.keys(spec).map((key) => [key, spec[key] === null ? null : field(spec[key])]));
const item = (spec) => (spec.record ? pk.createRecordNormalizer(schema(spec.record), { unknownKeys: spec.reject ? "reject" : "strip" }) : items[spec.fn]);

const strip = (result) => ({
  ...result,
  ...(result.errors && { errors: result.errors.map(({ path, code }) => ({ path, code })) }),
});

const names = ["__proto__", "a", "b", "c", "constructor", "d", "prototype"];
const subset = (chance) => names.filter((name) => random(name.length > 1 ? chance * 6 : chance) === 0);
const maybe = () => random(2) === 0;
const value = (depth) => {
  switch (random(depth > 1 ? 4 : 6)) {
    case 0: return null;
    case 1: return pick([" x ", "y", "", "\u00a0z\ufeff"]);
    case 2: return random(3);
    case 3: return maybe();
    case 4: return object(subset(2).map((name) => [name, value(depth + 1)]));
    default: return Array.from({ length: random(4) }, () => value(depth + 1));
  }
};
const fieldSpec = (depth) => {
  const kind = random(depth > 1 ? 6 : 9);
  if (kind === 8 && maybe()) return null;
  const spec = kind >= 7 ? { record: schemaSpec(depth + 1), reject: maybe() }
    : kind === 6 ? { array: itemSpec(depth + 1), failFast: maybe() }
      : { fn: pick(["text", "text", "text", "same", "nil", "throw"]) };
  if (random(4) === 0) spec.default = value(2);
  if (random(3) === 0) spec.optional = maybe();
  if (random(3) === 0) spec.nullable = maybe();
  if (!("default" in spec) && !("optional" in spec) && !("nullable" in spec) && maybe()) spec.plain = true;
  return spec;
};
const schemaSpec = (depth) => object(subset(3).map((name) => [name, fieldSpec(depth)]));
const itemSpec = (depth) => (depth < 3 && maybe() ? { record: schemaSpec(depth + 1), reject: maybe() } : { fn: pick(["text", "text", "null", "empty", "throw"]) });
// Inputs that mostly fit the schema, so that nested success is reached.
const fitting = (spec, depth) => object(Object.keys(spec).filter(() => random(5) !== 0).map((key) => {
  const f = spec[key];
  if (f === null || random(4) === 0) return [key, value(depth)];
  if (f.record) return [key, fitting(f.record, depth + 1)];
  if (f.array) return [key, Array.from({ length: random(3) }, () => (f.array.record ? fitting(f.array.record, depth + 1) : " v "))];
  return [key, pick([" x ", "y", null])];
}));

const normalizeRecord = (input, spec, reject) => strip(pk.normalizeRecord(input, schema(spec), { unknownKeys: reject ? "reject" : "strip" }));
const normalizeArray = (input, spec, failFast) => strip(pk.normalizeArray(input, item(spec), { onError: failFast ? "fail-fast" : "collect" }));

for (let i = 0; i < 1500; i++) {
  const spec = schemaSpec(0);
  const input = random(10) === 0 ? value(0) : fitting(spec, 0);
  if (random(3) === 0 && input && typeof input === "object" && !Array.isArray(input)) {
    const extra = object([...Object.entries(input), [pick(names), value(1)]].sort(([a], [b]) => (a < b ? -1 : 1)));
    record("normalizeRecord", normalizeRecord, extra, spec, maybe());
  } else {
    record("normalizeRecord", normalizeRecord, input, spec, maybe());
  }
}
for (const input of [null, 1, "x", [], true]) record("normalizeRecord", normalizeRecord, input, {}, false);
for (let i = 0; i < 700; i++) {
  const spec = itemSpec(0);
  const input = random(10) === 0 ? value(0) : Array.from({ length: random(5) }, () => (spec.record && random(3) !== 0 ? fitting(spec.record, 1) : value(1)));
  record("normalizeArray", normalizeArray, input, spec, maybe());
}
for (const input of [null, 1, "x", {}, true]) record("normalizeArray", normalizeArray, input, { fn: "text" }, false);
save("normalize/testdata/parity/text.jsonl");
