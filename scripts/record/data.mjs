// Records the slice-6 functions of precisekit, one package per run:
// PRECISEKIT=/path/to/clone node scripts/record/data.mjs <package>
import { pk, record, recordAsync, save } from "./lib.mjs";
import { createHmac } from "node:crypto";

let state = 0x5eed1234;
const rand = () => {
  state = (state + 0x6d2b79f5) | 0;
  let t = Math.imul(state ^ (state >>> 15), 1 | state);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const int = (n) => Math.floor(rand() * n);
const pick = (a) => a[int(a.length)];
const times = (n, fn) => Array.from({ length: n }, (_, i) => fn(i));
const text = (alphabet, max = 8) => times(int(max + 1), () => pick(alphabet)).join("");

const json = (v) => JSON.stringify(v, (_, x) => (typeof x === "bigint" ? Number(x) : x));
const KEYS = ["a", "b", "c", "d", "0", "1", "2", "a.b", "length", "toString", "__proto__", "constructor", "prototype"];
const SAFE_KEYS = ["a", "b", "c", "d", "e"];
const leaf = () => pick([0, 1, -1, 1.5, -0, NaN, "", "x", "abc", true, false, null, 1n, 2n ** 70n]);
// Keys are inserted in sorted order, which is the order the port walks a map in.
const obj = (entries) => Object.fromEntries(entries.sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)));
const value = (depth = 3, keys = KEYS) => {
  const r = rand();
  if (depth <= 0 || r < 0.45) return leaf();
  if (r < 0.65) return times(int(4), () => value(depth - 1, keys));
  return plain(depth, keys);
};
const plain = (depth = 3, keys = KEYS) => obj(times(int(4), () => [pick(keys), value(depth - 1, keys)]));
const proto = (v) => obj([["__proto__", v]]);
const some = (o) => (rand() < 0.5 ? o : undefined);

const groups = {
  csv() {
    const cell = ["=", "+", "-", "@", "\t", "\r", "\n", " ", '"', ",", ";", "|", "a", "1", "'", "\u00a0", "\ufeff", "\u2028", "\u0085", "\u200b", "é", "\v", "\f", "\u3000"];
    const scalar = () =>
      pick([() => text(cell), () => text(cell), () => int(2000) - 1000, () => rand() * 10 ** (int(60) - 30), () => -0, () => NaN, () => -Infinity, () => BigInt(int(100)) - 50n, () => rand() < 0.5, () => null, () => undefined])();
    const options = () => some({ ...(rand() < 0.6 ? { delimiter: pick([",", ";", "|", "\t", " ", "a", "1", "-", "é", "'", '"', "\r", "\n", "😀"]) } : {}), ...(rand() < 0.5 ? { protectFormulas: rand() < 0.5 } : {}) });
    const escape = (v, o) => record("escapeCsvCell", pk.escapeCsvCell, v, ...(o === undefined ? [] : [o]));
    for (const v of ["=CMD|' /C calc'!A0", "+1", "-1", "@x", "\tx", "\rx", "  =1", "\ufeff=1", "\u0085=1", " \t", "a\"b", "a,b", "plain", "", -42.5, 1e21, 1e-7, 123456789012345680000, 5e-324, null, true]) escape(v);
    times(700, () => escape(scalar(), options()));
    const row = (v, o) => record("formatCsvRow", pk.formatCsvRow, v, ...(o === undefined ? [] : [o]));
    row(["Alice", -42.5, "=SUM(A1)"]);
    row([]);
    row([null, undefined, ""]);
    times(400, () => row(times(int(5), scalar), options()));

    const chars = ["a", "b", ",", '"', "\n", "\r", " ", ";", "\ufeff", "é", "\t", ",", '"', "\n"];
    const parse = (s, o) => record("parseCsv", pk.parseCsv, s, ...(o === undefined ? [] : [o]));
    for (const s of ["", "\ufeff", "a,b,", ",", "\n", "\n\n", "a\r\nb", "a\rb", '"a"', '"a""b",c', '"a', 'a"b', '"a"b', '""', '"",', '""\n', "a\n", "__proto__,a\n1,2", "a,a\n1,2", "a,b\n1", "a\n1,2", "constructor\nx"]) {
      parse(s);
      parse(s, { headers: true });
      parse(s, { skipEmptyLines: true });
      parse(s, { stripBom: false });
    }
    parse("a", { delimiter: "" });
    parse("a", { delimiter: "ab" });
    parse("a", { maxRows: -1 });
    parse("a", { maxBytes: -1 });
    parse("a|b", { delimiter: "|" });
    parse("a€b", { delimiter: "€" });
    times(1500, () => {
      const o = {
        ...(rand() < 0.3 ? { delimiter: pick([",", ";", "\t", "é", " ", '"', "\n", "\r", "😀"]) } : {}),
        ...(rand() < 0.4 ? { headers: rand() < 0.8 } : {}),
        ...(rand() < 0.2 ? { stripBom: rand() < 0.5 } : {}),
        ...(rand() < 0.3 ? { skipEmptyLines: rand() < 0.8 } : {}),
        ...(rand() < 0.2 ? { maxBytes: int(12) + 1 } : {}),
        ...(rand() < 0.2 ? { maxRows: int(3) + 1 } : {}),
      };
      parse(text(chars, 14), o);
    });
  },

  redact() {
    const keys = ["password", "Password", "TOKEN", "token", "a", "b", "0", "1", "length", "__proto__", "İ", "ΟΔΟΣ", "οδος", "οδοσ", "Σ", "σ"];
    const patterns = [["^pass", ""], ["TOK", "i"], ["^\\d+$", ""], ["th$", ""], ["a", "g"], ["b", "y"]];
    const run = (v, o) =>
      record(
        "redactSensitiveFields",
        (v, o) => pk.redactSensitiveFields(v, { ...o, ...(o.patterns ? { keyPatterns: o.patterns.map(([s, f]) => new RegExp(s, f)) } : {}), ...(o.mask ? { mask: (value, key) => `${key}:***` } : {}) }),
        v,
        o,
      );
    run({ password: "secret", user: { PASSWORD: "x", name: "n" } }, { keys: ["password"] });
    run({ password: "secret", PASSWORD: "x" }, { keys: ["password"], caseSensitive: true });
    run([1, 2, 3], { keys: ["1"] });
    run([1, 2, 3], { keys: ["length"] });
    run([], { patterns: [["th$", ""]] });
    run([1], { keys: ["length"], mask: true });
    run({ length: 1 }, { keys: ["length"] });
    run(1, {});
    run(1, { keys: [] });
    run("s", { patterns: [] });
    times(900, () => {
      const o = {
        ...(rand() < 0.7 ? { keys: times(int(3), () => pick(keys)) } : {}),
        ...(rand() < 0.4 ? { patterns: times(int(2) + 1, () => pick(patterns)) } : {}),
        ...(rand() < 0.3 ? { caseSensitive: rand() < 0.5 } : {}),
        ...(rand() < 0.3 ? { replacement: pick(["", "*", "x"]) } : {}),
        ...(rand() < 0.2 ? { mask: true } : {}),
      };
      run(value(4, keys), o);
    });
  },

  object() {
    const path = () => times(int(4), () => pick(KEYS.filter((k) => k !== "a.b").concat("01", "3", "7"))).join(pick([".", ".", "]["]));
    const arrayPath = () => times(int(3), () => pick(KEYS.concat(0, 1, 5)));
    const somePath = () => (rand() < 0.75 ? path() : arrayPath());
    const target = () => (rand() < 0.8 ? plain(4) : value(3));
    for (const p of ["a.b[0].c", "[0]", "a..b", "", "a[1]b", ".a."]) record("getByPath", pk.getByPath, { a: { b: [{ c: 1 }] } }, p);
    record("getByPath", pk.getByPath, "abc", "length");
    record("getByPath", pk.getByPath, { a: "abc" }, "a.1", "d");
    record("getByPath", pk.getByPath, { a: null }, "a", "d");
    record("getByPath", pk.getByPath, { a: null }, "a.b", "d");
    times(900, () => record("getByPath", pk.getByPath, target(), somePath(), "dflt"));
    times(900, () => record("hasByPath", pk.hasByPath, target(), somePath()));
    times(1200, () => record("setByPath", pk.setByPath, target(), somePath(), leaf()));
    record("setByPath", pk.setByPath, {}, "a.0.b", 1);
    record("setByPath", pk.setByPath, [1], "3", 9);
    record("setByPath", pk.setByPath, {}, "a.prototype", 1);
    times(1200, () => record("deleteByPath", pk.deleteByPath, target(), somePath()));
    record("deleteByPath", pk.deleteByPath, [1, 2, 3], "1");
    record("deleteByPath", pk.deleteByPath, [1, 2, 3], "length");

    times(500, () => record("deepMerge", pk.deepMerge, plain(4), rand() < 0.95 ? plain(4) : value(2)));
    record("deepMerge", pk.deepMerge, proto({ polluted: 1 }), { a: proto(1), constructor: { prototype: 1 } });
    times(900, () => {
      const a = value(3);
      record("deepEqual", pk.deepEqual, a, rand() < 0.5 ? structuredClone(a) : value(3));
    });
    for (const [a, b] of [[NaN, NaN], [0, -0], [{ a: 1 }, { b: 1 }], [[1], { 0: 1 }], [1n, 1n], [1, 1n], ["1", 1], [null, {}]]) record("deepEqual", pk.deepEqual, a, b);
    for (const v of [null, undefined, "", "a", [], [1], {}, { a: 1 }, 0, false, NaN, 1n]) record("isEmpty", pk.isEmpty, v);
    times(300, () => record("pick", pk.pick, plain(2), times(int(4), () => pick(KEYS))));
    times(300, () => record("omit", pk.omit, plain(2), times(int(4), () => pick(KEYS))));
    times(300, () => record("mapValues", (o) => pk.mapValues(o, (v, k) => [k, v]), plain(2)));

    const flattenOptions = () =>
      some({
        ...(rand() < 0.4 ? { delimiter: pick([".", "_", "::", "/"]) } : {}),
        ...(rand() < 0.4 ? { maxDepth: pick([1, 2, 3, 100, 101, -1, 1.5]) } : {}),
        ...(rand() < 0.5 ? { flattenArrays: rand() < 0.7 } : {}),
      });
    const nestedKeys = ["a", "b", "c", "d", "0", "__proto__", "constructor", "a.b"];
    times(900, () => record("flattenObject", pk.flattenObject, rand() < 0.95 ? plain(5, nestedKeys) : value(2), ...[flattenOptions()].filter(Boolean)));
    record("flattenObject", pk.flattenObject, { a: {}, b: [], c: [[1], {}] }, { flattenArrays: true });
    record("flattenObject", pk.flattenObject, { user: { name: "An" } });
    const flatKeys = ["a", "b", "a.b", "a.b.c", "a.c", "b.a", "c_d", "c", "__proto__", "a.__proto__", "a..b", ".a", "0.1", "a::b"];
    const unflattenOptions = () => some({ ...(rand() < 0.4 ? { delimiter: pick([".", "_", "::"]) } : {}), ...(rand() < 0.4 ? { maxDepth: pick([1, 2, 100, 101, -1, 1.5]) } : {}) });
    const flat = () => obj(times(int(4), () => [pick(flatKeys), pick([1, "x", null, {}, [1]])]));
    times(900, () => record("unflattenObject", pk.unflattenObject, rand() < 0.95 ? flat() : value(2), ...[unflattenOptions()].filter(Boolean)));
    record("unflattenObject", pk.unflattenObject, { "user.name": "An" });

    const diffKeys = ["a", "b", "c", "__proto__", "constructor", "\ue000", "😀", "é"];
    const diffOptions = () => some({ ...(rand() < 0.4 ? { delimiter: pick(["/", "::"]) } : {}), ...(rand() < 0.4 ? { maxDepth: pick([1, 2, 100, 101, -1, 1.5]) } : {}) });
    times(900, () => record("diffObjects", pk.diffObjects, plain(4, diffKeys), rand() < 0.95 ? plain(4, diffKeys) : value(2), ...[diffOptions()].filter(Boolean)));
    record("diffObjects", pk.diffObjects, { a: 1, b: 2 }, { a: 1, b: 3, c: 4 });
    record("diffObjects", pk.diffObjects, [], {});
  },

  query() {
    const item = () => pick(["", "a b", "é", "*-._~!'()", "+&=#%", "😀", "\u0000", 0, -0, 1.5, 1e21, 1e-7, 100, NaN, Infinity, true, false, 5n]);
    const key = () => pick(["a", "b", "q", "a b", "é", "&=", "__proto__", "constructor", "prototype", "x1", ""]);
    const build = (entries) => record("buildQueryString", (pairs) => pk.buildQueryString(Object.fromEntries(pairs)), entries);
    build([]);
    build([["b", "2"], ["a", [1, 2]], ["n", null], ["u", undefined], ["e", []]]);
    build([["__proto__", null]]);
    times(700, () => {
      const seen = new Map();
      times(int(5), () => seen.set(key(), rand() < 0.2 ? times(int(3), item) : rand() < 0.1 ? null : item()));
      build([...seen]);
    });
    const chars = ["a", "b", "=", "&", "+", "%", "2", "0", "F", "f", "?", " ", "é", "#", ";", "%E2", "%82", "%AC", "%F0", "%9F", "%C3", "%80", "%ED", "%A0", "__proto__", "constructor", "😀", "\ufeff", "%EF%BB%BF"];
    const parse = (s) => record("parseQueryString", pk.parseQueryString, s);
    for (const s of ["", "?", "??a=1", "a=1&a=2&a=3", "a&b=&=c&&", "%", "%2", "%zz", "__proto__=1", "a=%E2%82%ACx", "%E2%82", "%F0%9F%98", "%ED%A0%80", "%C0%AF", "%F4%90%80%80"]) parse(s);
    times(1200, () => parse(text(chars, 10)));
  },

  jsonsafe() {
    const parse = (s, o) =>
      record(
        "safeJsonParse",
        (s, o) => {
          const result = o === undefined ? pk.safeJsonParse(s) : pk.safeJsonParse(s, o);
          if (!result.ok) throw result.error;
          return result.value;
        },
        s,
        ...(o === undefined ? [] : [o]),
      );
    for (const s of ["", "1", "-0", "1e400", "-1e400", "1e-400", "01", "1.", ".5", "NaN", "'a'", "[1,]", "{}", "[]", '{"a":1,"a":2}', "\ufeff1", " \t\r\n1 ", "1 2", '"\\u0041"', '"a\nb"', "null", "{a:1}", '{"__proto__":{"x":1}}', "9007199254740993", "[[[[1]]]]"]) parse(s);
    for (const maxDepth of [0, 1, 2, -1, 1.5]) for (const s of ["1", "[]", "[[]]", '{"a":{"b":1}}', '{"a":[1,[2]]}']) parse(s, { maxDepth });
    for (const maxBytes of [1, 2, 4, -1, 1.5]) for (const s of ["1", '"é"', "[1,2]", "{"]) parse(s, { maxBytes });
    parse("1", { protoPolicy: "x" });
    for (const protoPolicy of ["preserve", "strip", "reject"]) {
      for (const s of ['{"__proto__":1,"a":2}', '{"a":{"constructor":{"prototype":1}}}', '[{"prototype":[]}]', '{"a":1}']) parse(s, { protoPolicy });
      // A stripped key is not descended into, so its depth does not count.
      parse('{"__proto__":[[[1]]],"a":1}', { protoPolicy, maxDepth: 2 });
    }
    // Either depth limits or unsafe keys, never both in one document: the original reports
    // whichever its stack reaches first, which depends on key order.
    times(400, () => parse(json(value(5)), rand() < 0.5 ? { protoPolicy: pick(["preserve", "strip", "reject"]) } : undefined));
    times(400, () => parse(json(value(5, SAFE_KEYS)), { maxDepth: int(5) }));
    times(400, () => parse(text(["[", "]", "{", "}", '"', "a", ":", ",", "1", "-", ".", "e", " ", "true", "null"], 8)));
  },

  collection() {
    const scalar = () => pick([0, -0, 1, 2, 3, NaN, 1.5, -1]);
    const list = (n = 8) => times(int(n), scalar);
    const strings = (n = 8) => times(int(n), () => pick(["a", "b", "ab", "", "__proto__", "constructor"]));
    const mixed = () => (rand() < 0.5 ? list() : strings());
    times(200, () => record("unique", pk.unique, mixed()));
    times(200, () => record("uniqueBy", (a) => pk.unique(a, (x) => String(x).slice(0, 1)), mixed()));
    times(200, () => record("difference", pk.difference, list(), list(4)));
    times(200, () => record("intersection", pk.intersection, list(), list(5)));
    times(200, () => record("union", (all) => pk.union(...all), times(int(4), () => list(5))));
    times(200, () => record("partition", (a) => pk.partition(a, (x, i) => x > 0 || i === 0), list()));
    times(200, () => record("findIndexes", (a) => pk.findIndexes(a, (x) => x > 0), list()));
    times(200, () => record("countBy", (a) => pk.countBy(a, (x) => String(x)), mixed()));
    times(200, () => record("keyBy", (a) => pk.keyBy(a, (x) => String(x).slice(0, 1)), mixed()));
    times(200, () => record("groupBy", (a) => pk.groupBy(a, (x) => String(x).slice(0, 1)), mixed()));
    times(200, () => record("zip", pk.zip, list(5), strings(5)));
    const nested = (depth) => times(int(5), () => (depth > 0 && rand() < 0.5 ? nested(depth - 1) : leaf()));
    times(200, () => record("flattenDeep", pk.flattenDeep, nested(5), ...[some(int(4) - 1)].filter((d) => d !== undefined)));
    times(20, () => record("flattenDeep", pk.flattenDeep, leaf()));
    record("flattenDeep", pk.flattenDeep, [1, [2, [3, [4]]]]);

    const range = (...args) => record("range", pk.range, ...args);
    for (const args of [[3], [1, 4], [0, 10, 5], [0, 0.5, 0.1], [0.1, 0.4, 0.1], [-0.0, 2], [3, 0], [0, 3, -1], [3, 3], [0, 1, 0], [NaN], [0, Infinity], [0, 1, NaN], [2 ** 53, 0], [0, -(2 ** 53)], [0, 1e8], [0, 1, 1e-9], [-1e-300, 1, 1], [1e-300, 1, 1], [0, 1e-7, 1e-8], [5, 0.5], [0, 10000001], [1, 0, 0.3], [0, 2 ** 53 - 1, 2 ** 52], [0, 1, 1 / 3], [0, 1, 0.3333333333333333]]) range(...args);
    times(300, () => range(int(40) - 20, int(40) - 20, pick([1, 2, 3, -1, -2, 7])));
    times(400, () => {
      const scale = 10 ** int(4);
      range((int(200) - 100) / scale, (int(200) - 100) / scale, pick([1, -1]) * ((int(30) + 1) / scale));
    });
    times(150, () => range(rand() * 4 - 2, rand() * 4 - 2, pick([1, -1]) * (rand() + 0.05)));
  },

  async secrets() {
    const verify = (...args) => recordAsync("verifyHmacSha256", pk.verifyHmacSha256, ...args);
    for (let i = 0; i < 500; i++) {
      const secret = pick(["whsec_test", "k", "é😀", "x".repeat(100), ""]);
      const message = text(["a", "b", "{", "}", "é", "😀", " "], 10);
      const encoding = pick(["hex", "base64url", "hex", "base64url", "base64", undefined]);
      const prefix = pick(["", "", "sha256=", "v1=", undefined]);
      let signature = createHmac("sha256", secret).update(message).digest(encoding === "base64url" ? "base64url" : "hex");
      signature = pick([signature, signature, signature.toUpperCase(), signature.slice(1), signature + "0", "", "zz", signature.replace(/.$/, "0")]);
      if (rand() < 0.8) signature = (prefix ?? "") + signature;
      else signature = pick(["sha1=", "SHA256="]) + signature;
      const options = { ...(encoding === undefined ? {} : { encoding }), ...(prefix === undefined ? {} : { prefix }) };
      await verify(secret, message, signature, ...(rand() < 0.9 ? [options] : []));
    }
  },

  security() {
    const name = ["a", "b", ".", " ", "/", "\\", ":", "*", "?", '"', "<", ">", "|", "\u0000", "\n", "\t", "\u007f", "\u200e", "\u202e", "\u2066", "\u061c", "\u00a0", "\u0085", "\ufeff", "é", "😀", "-", "_", "CON", "com1", "LPT9", "nul", "txt", ".pdf", ".", ".", "A:"];
    const sanitize = (...args) => record("sanitizeFilename", pk.sanitizeFilename, ...args);
    for (const s of ["../invoice\u202e.pdf", "CON", "con.txt", "CONx", "COM0", "lpt1.", "...", "", "a".repeat(300), "a".repeat(260) + ".txt", ".hidden", "a.", "  .a.  "]) sanitize(s);
    sanitize("CONx", { maxLength: 3 });
    sanitize("", { fallback: ".." });
    sanitize("CON", { replacement: "." });
    sanitize("abc", { maxLength: -1 });
    for (const r of ["$&", "$`", "$'", "$$", "$1", "$"]) sanitize("a/b:c", { replacement: r });
    sanitize("abc", { replacement: "/" });
    sanitize("abc", { fallback: "a/b" });
    sanitize("abc", { fallback: "   " });
    times(1500, () => {
      const o = {
        ...(rand() < 0.3 ? { replacement: pick(["", "_", "-", ".", " ", "x", "/", "\n", "$&", "$`", "$'", "$$", "$1", "a$b$"]) } : {}),
        ...(rand() < 0.3 ? { fallback: pick(["file", "..", "CON", "a.b ", "é😀x", "  "]) } : {}),
        ...(rand() < 0.5 ? { maxLength: pick([1, 2, 3, 4, 5, 6, 8, 12, -1]) } : {}),
      };
      sanitize(text(name, 8), o);
    });
    const seg = ["a", "b", "/", "/", ".", "..", "\\", "C:", ":", " ", "\u0000", "\u202e", "é", "%2e"];
    for (const s of ["uploads/2026/report.pdf", "", "/", "a/", "/a", "a//b", "a/./b", "a/../b", "..a", "a..", "c:x", "1:x", "a\\b"]) record("isSafeRelativePath", pk.isSafeRelativePath, s);
    record("isSafeRelativePath", pk.isSafeRelativePath, 1);
    times(1000, () => record("isSafeRelativePath", pk.isSafeRelativePath, text(seg, 8)));
    urls();
  },
};

// Hostile URL inputs for the redirect and logging functions.
function urls() {
  const schemes = ["http://", "https://", "HTTPS://", "http:", "https:/", "https:\\\\", "https:////", "ftp://", "javascript:", "//", "/", "", "blob:https://", "ws://", " https://", "ht\ttps://", "https ://", "://"];
  const hosts = ["example.com", "EXAMPLE.com", "example.com.", "evil.com", "a.example.com", "localhost", "127.0.0.1", "0x7f.1", "2130706433", "0177.0.0.1", "127.1", "1.2.3.4.5", "256.1.1.1", "999999999999", "09", "0x", "a.09", "a.0x1g", "[::1]", "[0:0:0:0:0:0:0:1]", "[::ffff:127.0.0.1]", "[1:0:0:2::3]", "[::1", "::1", "[v1.a]", "[::1%25eth0]", "ex%61mple.com", "%65xample.com", "exa%2fmple.com", "exa%00mple.com", "ex%zzample.com", "%C3%A9.com", "bücher.example", "xn--bcher-kva.example", "XN--BCHER-KVA.example", "xn--a", "xn--", "ｅxample.com", "例え.jp", "ex\u00adample.com", "example。com", "ex ample.com", "ex<ample", "ex|ample", "ex^ample", "a..b", ".a", "-a-", "a_b.com", "a*b", "a!$&'()+,;=b", '"q"', "`{}", "", ".", "..", "example.com\\@evil.com", "th.example", "xn--o3cw4h.com"];
  const users = ["", "", "", "", "u@", "u:p@", "@", ":@", "evil.com@", "a@b@"];
  const ports = ["", "", "", "", ":443", ":80", ":8080", ":0", ":65535", ":65536", ":abc", ":", ":00443"];
  const paths = ["", "/", "/a", "/a/b", "/.", "/..", "/a/..", "/%2e%2E/a", "/a/.%2e", "/%2f", "/%5C", "/%25", "/%00", "/%0a", "/%7f", "/%C3%A9", "/%C3", "/%FF", "/%", "/%2", "\\a", "/é", "/a b", "/<>{}|^`\"", "//x", "/a;b", "/😀"];
  const queries = ["", "", "", "?", "?a=1", "?token=secret", "?Token=s&a=b+c%20d", "?password=p&password=q", "?a=%zz&b=%E2%82", "?q='\"<>", "?é=é", "?=x&y", "?api_key=1&ACCESS_TOKEN=2&authorization=3&secret=4", "?x=\ud7ff", "?a=*-._~"];
  const fragments = ["", "", "", "#", "#f", "#access_token=x", "# <>`é", "#a#b"];
  const url = () => pick(schemes) + pick(users) + pick(hosts) + pick(ports) + pick(paths) + pick(queries) + pick(fragments);
  const noise = () => {
    let s = url();
    const extra = ["\\", "\t", "\n", "\r", " ", "%", "@", ":", "/", "?", "#", "[", "]", ".", "\u0000", "\u001f", "\u007f", "\u00a0", "\u2028", "é"];
    while (rand() < 0.35) {
      const i = int(s.length + 1);
      s = s.slice(0, i) + pick(extra) + s.slice(i);
    }
    return s;
  };
  const origins = ["https://example.com", "https://example.com/", "http://example.com", "https://example.com:8080", "https://EXAMPLE.com:443", "https://example.com/path", "https://example.com/?q", "https://example.com/?", "https://example.com#", "https://example.com#f", "https://u@example.com", "ftp://example.com", "blob:https://example.com/x", "example.com", "", "https://127.0.0.1", "https://[::1]", "https://xn--bcher-kva.example", "https://localhost", "https://evil.com", "https://example.com.", "https://th.example"];
  const options = () =>
    some({ ...(rand() < 0.9 ? { allowedOrigins: times(int(3) + 1, () => pick(origins)) } : {}), ...(rand() < 0.2 ? { allowRelative: rand() < 0.5 } : {}) });
  // The same host on both sides, so that accepted decisions are well represented.
  const matching = () => {
    const host = pick(hosts);
    const port = pick(ports);
    const scheme = pick(["http://", "https://"]);
    return [scheme + pick(users) + host + port + pick(paths) + pick(queries) + pick(fragments), { allowedOrigins: [pick(["http://", "https://", scheme]) + host + pick([port, port, ""])] }];
  };
  const redirect = (v, o) => record("isSafeRedirectUrl", pk.isSafeRedirectUrl, v, ...(o === undefined ? [] : [o]));
  for (const h of hosts) redirect(`https://${h}/`, { allowedOrigins: [`https://${h}`] });
  for (const p of paths) {
    redirect(`https://example.com${p}`, { allowedOrigins: ["https://example.com"] });
    redirect(p);
  }
  times(2500, () => redirect(...matching()));
  times(2500, () => redirect(noise(), options()));
  const target = (v, o) => record("getSafeRedirectTarget", pk.getSafeRedirectTarget, v, o);
  target("//evil.example", { fallback: "/" });
  target("/a", { fallback: "//evil" });
  target("/a", { fallback: "/", allowRelative: false });
  times(500, () => target(noise(), { ...options(), fallback: pick(["/", "/home", "https://example.com/", "bad", "//x"]) }));
  const log = (v, o) => record("sanitizeUrlForLogging", pk.sanitizeUrlForLogging, v, ...(o === undefined ? [] : [o]));
  const logOptions = () =>
    some({
      ...(rand() < 0.3 ? { sensitiveQueryKeys: times(int(3), () => pick(["a", "Token", "é", "q", "b"])) } : {}),
      ...(rand() < 0.3 ? { caseSensitive: rand() < 0.6 } : {}),
      ...(rand() < 0.3 ? { replacement: pick(["", "*", "a b&c=é"]) } : {}),
      ...(rand() < 0.3 ? { preserveFragment: rand() < 0.7 } : {}),
    });
  log("https://example.com/?token=secret");
  for (const h of hosts) log(`https://${h}/`);
  for (const p of paths) log(`https://example.com${p}?a=${p}#${p}`, { preserveFragment: true });
  times(2500, () => log(matching()[0], logOptions()));
  times(2500, () => log(noise(), logOptions()));
}

const name = process.argv[2];
if (!groups[name]) throw new Error(`usage: data.mjs ${Object.keys(groups).join("|")}`);
await groups[name]();
save(`${name}/testdata/parity/data.jsonl`);
