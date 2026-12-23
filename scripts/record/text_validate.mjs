// Records precisekit's validator functions.
// Run: PRECISEKIT=/path/to/clone node scripts/record/text_validate.mjs
import { pk, record, save } from "./lib.mjs";
import { fixed, pick, random } from "./text_inputs.mjs";

const glue = (pool, max) => Array.from({ length: random(max + 1) }, () => pick(pool)).join("");

const emails = [...fixed, "user@example.com", "first.last+tag@sub.example.co", "a@b.co", "a@b.c", "a@b.cd.", "@b.co", "a@", "a@@b.co", "a@b@c.co",
  ".a@b.co", "a.@b.co", "a..b@c.co", "a@.b.co", "a@-b.co", "a@b..co", "a b@c.co", "a@b.co\n", "a@b.\u{1f600}", "a@b.\u{1f600}\u{1f600}",
  "a".repeat(64) + "@example.com", "a".repeat(65) + "@example.com", "\u{1f600}".repeat(32) + "@b.co", "\u{1f600}".repeat(33) + "@b.co",
  "a@" + "b".repeat(249) + ".co", "a@" + "b".repeat(250) + ".co", "a@" + "\u{1f600}".repeat(124) + ".co", "a@" + "\u{1f600}".repeat(125) + ".co"];
for (let i = 0; i < 600; i++) emails.push(glue(["a", "b", "co", ".", ".", "@", "@", "-", "+", " ", "\u00a0", "\ufeff", "\u0085", "é", "\u{1f600}", "example"], 9));
for (const email of emails) record("isEmail", pk.isEmail, email);

const urls = ["https://example.com/path?q=1#x", "http://localhost:3000", "ftp://example.com", "javascript:alert(1)", "example.com", " https://example.com",
  "https://example.com ", "https://example.com\u00a0", "\u0085https://example.com", "", "http://", "file:///etc/hosts", "file:", "mailto:a@b.co", "data:text/plain,x",
  "HTTP://EXAMPLE.COM", "http:example.com", "https://[::1]:80/", "https://exa mple.com", "http://999.999.999.999", "https://xn--nxasmq6b.com/", "https://bücher.de/", "blob:https://x.y/z", "ws://x", "foo://", "foo://bar"];
for (let i = 0; i < 400; i++) urls.push(pick(["http:", "https:", "ftp:", "file:", "mailto:", "foo:", "", "HtTp:"]) + glue(["/", "/", "\\", "a", "B", ".", ":", "@", "80", "443", "0", "[", "]", "%", "41", "?", "#", " ", "é", "example.com"], 8));
for (const url of urls) {
  record("isUrl", pk.isUrl, url);
  record("isUrlWith", (value, protocols) => pk.isUrl(value, { protocols }), url, pick([[], ["ftp:"], ["file:", "foo:"], ["mailto:", "https:"], ["http"], ["HTTP:"]]));
}

const hex = [..."0123456789abcdefABCDEF"];
const uuids = [...fixed, "123e4567-e89b-12d3-a456-426614174000", "123E4567-E89B-42D3-A456-426614174000", "not-a-uuid", "123e4567-e89b-12d3-a456-426614174000\n", "00000000-0000-0000-0000-000000000000"];
for (let i = 0; i < 600; i++) {
  const part = (n) => Array.from({ length: n }, () => pick(hex)).join("");
  let uuid = `${part(8)}-${part(4)}-${pick(hex)}${part(3)}-${pick([..."89abAB7c0"])}${part(3)}-${part(12)}`;
  if (random(4) === 0) {
    const at = random(uuid.length + 1);
    uuid = uuid.slice(0, at) + pick(["", "g", "-", "0", "é", "Ａ", "ſ", "K"]) + uuid.slice(at + random(2));
  }
  uuids.push(uuid);
}
for (const uuid of uuids) {
  record("isUuid", pk.isUuid, uuid);
  record("isUuidVersion", pk.isUuid, uuid, pick([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, -1]));
}

const luhns = [...fixed, "79927398713", "7992-7398-713", "4532 0151 1283 0366", "79927398714", "0", "00", "abc", "0".repeat(64), "0".repeat(65), "0".repeat(64) + " ".repeat(64), "0".repeat(64) + " ".repeat(65), "0 ", "- 0", "1\t8", "１８"];
for (let i = 0; i < 700; i++) luhns.push(glue([..."0123456789012345678901234567890123456789 -", "a"], 20));
for (const value of luhns) record("isValidLuhn", pk.isValidLuhn, value);

for (const bad of [null, undefined, 123, true, {}, []]) {
  record("isEmail", pk.isEmail, bad);
  record("isUrl", pk.isUrl, bad);
  record("isUuid", pk.isUuid, bad);
  record("isValidLuhn", pk.isValidLuhn, bad);
}
save("validate/testdata/parity/text.jsonl");
