// Records how Node's WHATWG URL parser reads a set of inputs, for internal/whatwg.
// Run: node scripts/record/whatwg.mjs [calls] [out]
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";

import { createRequire } from "node:module";
const punycode = createRequire(import.meta.filename)("node:punycode");

const fixed = [
  // ContextJ: a virama, or a joiner on each side, with transparent marks between.
  "http://xn--a-vbbd", "http://\u0628\u200c\u0627", "http://\u0628\u200c\u0628", "http://\u0628\u064b\u200c\u0628", "http://\u200c\u0627",
  "http://\u0628\u200c", "http://\u0628\u200d\u0627", "http://\u0915\u094d\u200d\u0915", "http://\u0915\u094d\u200c\u0915", "http://\u0628\u200c\u0301\u0627",
  "http://\u0628\u0301\u200c\u0627", "http://\u0628\u200ca", "http://\u0627\u0661", "http://a\u0661", "http://a1", "http://\u05d0\u05d0\u0301",
  "http://\u05d0\u05d0\u0301\u0301", "http://\u05d0a", "http://a\u05d0", "http://\u05d0\u05d0\u05d0.1",
  // Checks that only reach labels of a domain that is not all ASCII.
  "http://\u00e9.xn--xn---epa", "http://\u00e9.xn--xn--a-", "http://\u00e9.xn--a", "http://\u00e9.xn--zn7c", "http://\u00e9.xn--abc-",
  "http://\u05d01\u0661\u05d0", "http://\u05d01\u05d0", "sc://@:", "sc://u@:", "sc://:p@:", "sc://:", "sc://u@:80",
  // Limits of schemes, drive letters, credentials and address numbers.
  "z:", "Z:", "A:", "a0:", "a9:", "zz:", "a.:", "a`:", "a{:", "a@:", "a[:", "a/:",
  "file:///a:/..", "file:///z|/..", "file:///A:/..", "file:///Z|/..", "file:///1:/..", "file:///{:/..", "file:///`:/..", "file:///@:/..", "file:///[:/..",
  "sc://:p@", "sc://u:@", "http://1.2.3.4.0", "http://255.255.255.255", "http://255.1", "http://1.255.1", "http://1.16777215", "http://1.16777216",
  "http://1.2.65535", "http://1.2.3.255", "http://1.2.3.256", "http://[1:2:3::4:5:6:7]", "http://[1:2:3:4::5:6:7:8]", "http://[1:2:3:4:5:6:7::]",
  "http://[::2:3:4:5:6:7:8]", "http://[00001::]", "http://[0001::]", "http://[10000::]", "http://[1:0:0:2:3:4:5:6]", "http://[0:0:1:1:1:1:1:1]", "http://[1:1:1:1:1:1:0:0]",
  "", " ", "a", "a:", "http:", "http://", "http://a", "https://example.com/a/b?c=d#e",
  "  \u0000https://example.com\u001f ", "ht\ttp://ex\nam\rple.com/", "HTTP://EXAMPLE.COM:80/A", "https://example.com:443",
  "http://example.com:0/", "http://example.com:65535", "http://example.com:65536", "http://example.com:000080/", "http://example.com:/", "http://example.com:8a",
  "ws://a:80", "wss://a:443/x", "ftp://a:21/", "http:example.com", "http:/example.com", "http:////example.com//x", "http:\\\\example.com\\a\\b",
  "http://user@host", "http://user:pass@host", "http://:pass@host", "http://user:@host", "http://@host", "http://a@b@c", "http://@", "http://a:b@/x",
  "http://u s\"<>`{}|^:p=;[]@h/", "http://[::1]", "http://[::1]:8080/", "http://[1:0:0:2::3:0]", "http://[0:0:0:0:0:0:0:0]", "http://[::ffff:192.168.0.1]",
  "http://[1:2:3:4:5:6:7:8]", "http://[1:2:3:4:5:6:7:8:9]", "http://[1::2::3]", "http://[:1]", "http://[1:]", "http://[::1", "http://::1]", "http://[g::]", "http://[::1.2.3]",
  "http://[::1.2.3.04]", "http://[::1.2.3.256]", "http://[1:2:3:4:5:6:1.2.3.4]", "http://[1:2:3:4:5:6:7:1.2.3.4]", "http://[]", "http://[::%31]", "http://[fe80::1%25eth0]",
  "http://127.0.0.1", "http://127.1", "http://0x7f.0x1", "http://0X7F.1.", "http://017700000001", "http://4294967295", "http://4294967296", "http://1.2.3.4.5",
  "http://1.2.3.4.", "http://1.2.3.4..", "http://256.0.0.1", "http://1.2.65536", "http://09", "http://a.09", "http://0x", "http://a.0x", "http://foo.123", "http://123.foo",
  "http://%41%62/", "http://%zz/", "http://%", "http://ex%20ample.com", "http://ex ample.com", "http://a<b", "http://a>b", "http://a|b", "http://a^b", "http://a%25b",
  "http://..", "http://.", "http://a..b", "http://a.b./", "http://-a-.com", "http://a_b.com", "http://xn--/", "http://xn--a/", "http://xn--nxasmq6b.com", "http://xn--ls8h",
  "http://ß.de", "http://faß.de", "http://ÄÖÜ.example", "http://ＧＯ.com", "http://a。b．c｡d", "http://︒", "http://a\u00adb", "http://\u200d", "http://a\u200cb",
  "http://क्\u200d", "http://ex%C3%A4mple.com", "http://%C3", "http://%E2%80%8B.com", "http://ไทย.th", "http://việt.vn", "http://مثال.إختبار", "http://a.مثال",
  "http://1.مثال", "http://0a.א", "http://xn--mgbh0fb", "http://xn--zca.com", "http://xn--ASCII-", "http://xn--maana-pta.com", "http://XN--MAANA-PTA", "http://xn--u-ccb",
  "http://①.②.③.④", "http://０x7f.1", "http://www.foo。bar.com", "http://\ufdd0zyx.com", "http://🌈.ws", "https://www.google.com/search?q=a b&x='\"<>#f `<>\"",
  // Marks and mappings of Unicode 18, which the IDNA tables of Node's parser already have.
  "http://\u0558/", "http://\u209d/", "http://\u05c8/", "http://\u1ade/", "http://\u00fc.xn--xdb3nuj", "http://a\u0619\u05c9/", "http://xn--a.\u00fc", "http://\u00fc.xn--a",
  "http://h/a/./b/../c", "http://h/a/b/..", "http://h/a/b/.", "http://h/%2e/%2E%2e/x", "http://h/.%2e", "http://h//..//a", "http://h/..", "http://h\\a\\..\\b",
  "http://h/ \"<>`{}|^[]'", "http://h/ü%zz%41", "http://h?'\"<> {}`", "http://h#'\"<> {}`", "http://h/?", "http://h/#", "http://h?#", "http://h#?/\\",
  "file:", "file:/", "file://", "file:///", "file:///etc/passwd", "file://localhost/x", "file://LOCALHOST/", "file://host/x", "file://%41/", "file://a:1/", "file://u@h/",
  "file:c:\\x", "file:///C|/x/..", "file:/C:/..", "file://C:/x", "file:\\\\server\\share", "file:x/../y", "file://[::1]/", "file://1.2/",
  "mailto:a@b.com", "mailto:", "data:text/plain,hi ", "data:,a b  ?q", "data:x #y", "javascript:alert(1) ", "urn:isbn:0", "a+b-c.d:x", "1a:b", "-a:b", "a_b:c", ":a", "//a", "/a", "a/b:c",
  "sc://", "sc:///", "sc://h/a/../b?'#'", "sc://u:p@h:80/", "sc://h:65536", "sc://@h", "sc://:1", "sc://u@", "sc://h\\a", "sc://a b", "sc://a%zz", "sc://ü/ü", "sc://[::1]/",
  "sc:/a/../b", "sc:/..//p", "sc:/.//p", "sc://..//p", "sc:\\a", "non-spec:/.//", "web+demo:/..//not-a-host/",
  "blob:https://example.com/uuid", "blob:http://a:81/x", "blob:file:///x", "blob:ftp://a/x", "blob:blob:https://a/", "blob:nope", "blob:",
];

// Long hosts, recorded after the generated inputs: Node takes at most 16384 UTF-8 bytes of a
// host that is not all ASCII and rejects a Punycode delta past 2^31-1. The last two overflow a
// 32-bit decoder.
const limits = [
  `http://${"\u00e9".repeat(8192)}/`, `http://${"\u00e9".repeat(8193)}/`, `http://${"%C3%A9".repeat(8192)}/`, `http://${"%C3%A9".repeat(8193)}/`,
  `http://${"a".repeat(16382)}\u00e9/`, `http://${"a".repeat(16383)}\u00e9/`, `http://${"a".repeat(20000)}/`,
  `http://\u00e9${"\u00ad".repeat(8191)}/`, `http://\u00e9${"\u00ad".repeat(8192)}/`, `sc://${"\u00e9".repeat(9000)}/`,
  `http://${"a".repeat(10000)}\u{31350}/`, `http://${"a".repeat(11000)}\u{31350}/`,
  `http://\u{2a6d5}\u00e9${"a".repeat(12372)}/`, `http://\u{2a6d6}\u00e9${"a".repeat(12372)}/`,
  `http://\u00e9.xn--${"a".repeat(50)}-on303321e/`, `http://\u00e9.xn--${"a".repeat(10)}-wk582321e/`,
];

const parts = {
  scheme: ["http", "https", "file", "ftp", "ws", "wss", "sc", "blob", "HtTp", "", "1", "a+.-"],
  sep: [":", "://", ":/", ":\\\\", ":///", "", "//"],
  host: ["", "a", "example.com", "[::1]", "[1::", "1.2.3.4", "0x1.2", "999999999999", "a.b.", "ß", "xn--", "ü", "%41", "%2f", "a b", "C:", "c|", "localhost", "u:p@", "@", ":", "80", ":443", ":99999", "-", "_", "*", "'", "\""],
  path: ["/", "\\", ".", "..", "%2e", "a", " ", "é", "?", "#", "'", "\"", "<", ">", "`", "{", "}", "|", "^", "%", "%4", "\t", "\n", "\u0000", "\u007f", "\u00a0", "\u3000", "=", "&", ";", "[", "]", "@", ":", "~", "$", "!", "+", ",", "*", "(", ")", "🌈", "\ufeff"],
};

let seed = 1;
const random = (n) => (seed = (seed * 48271) % 2147483647) % n;
const pick = (list) => list[random(list.length)];
const many = (list, max) => Array.from({ length: random(max + 1) }, () => pick(list)).join("");

// Code points that reach every rule of IDNA processing: the joining types, the Bidi classes,
// viramas, marks, mappings and ignored characters.
const letters = [..."\u0627\u0628\u0629\u0640\u064b\u0663\u06f1\u05d0\u05bc\u0915\u094d\u200c\u200d\ua872\u{10acd}\u0300\u0301\u{1f308}", ..."abz019-_+!$,:\u00e9\u00df\u03c2\u4e2d\uff21\u00ad\u3002\u2212\u00a9\u05be\u0660\u06dd\u{e0100}"];

// Hosts that reach Punycode, the joiner and Bidi rules and the number forms of addresses.
function host() {
  const label = () => Array.from({ length: 1 + random(random(4) ? 6 : 40) }, () => pick(letters)).join("");
  switch (random(6)) {
    case 0:
      return Array.from({ length: 1 + random(3) }, label).join(".");
    case 1:
    case 2: {
      // An "xn--" label is only decoded next to a label that is not ASCII.
      let encoded = "";
      try {
        encoded = new URL(`http://${label()}${random(2) ? String.fromCodePoint(0x3400 + random(0x2000), 0x20000 + random(0xa000)) : ""}`).hostname;
      } catch {
        encoded = "xn--";
      }
      if (random(2)) {
        const at = random(encoded.length + 1);
        encoded = encoded.slice(0, at) + (random(2) ? pick([..."abz059-{`@[/:AZ"]) : "") + encoded.slice(at + random(2));
      }
      return `\u00e9.${encoded}`;
    }
    case 3:
      return `\u00e9.xn--${Array.from({ length: random(14) }, () => pick([..."abcxyz0189-AZ_"])).join("")}`;
    case 4:
      return Array.from({ length: 1 + random(5) }, () => pick(["0", "1", "9", "08", "010", "255", "256", "65535", "65536", "16777215", "16777216", "4294967295", "4294967296", "99999999999999999999", "0x", "0xff", "0x100", "0xfg", "a"])).join(".");
    default:
      return `[${Array.from({ length: 1 + random(9) }, () => pick(["0", "0", "0", "1", "abcd", "FFFF", "00001", "12345", "", "", "g", "1.2.3.4", "0.0.0.255", "01.2.3.4"])).join(":")}]`;
  }
}

// Punycode of labels that IDNA would reject or reorder, so that the codec is checked on its own.
function labels(count) {
  const out = [];
  while (out.length < count) {
    const label = Array.from({ length: 1 + random(random(4) ? 8 : 40) }, () => pick(letters)).join("");
    out.push({ label, encoded: punycode.encode(label) });
  }
  return out;
}

function decodings(count) {
  const out = [];
  while (out.length < count) {
    const encoded = Array.from({ length: 1 + random(random(4) ? 8 : 40) }, () => pick([..."abcegkpqz059-AZ-_"])).join("");
    let label;
    try {
      label = punycode.decode(encoded);
    } catch {
      label = null;
    }
    out.push({ label, encoded });
  }
  return out;
}

export function inputs(count) {
  const out = [...fixed];
  const hosts = count - Math.floor(count / 3);
  while (out.length < hosts) out.push(pick(parts.scheme) + pick(parts.sep) + pick(parts.host) + (random(3) ? "" : pick(parts.host)) + many(parts.path, 8));
  while (out.length < count) out.push(`http://${host()}/`);
  return out;
}

export function read(input) {
  try {
    const u = new URL(input);
    return { input, href: u.href, origin: u.origin, protocol: u.protocol, username: u.username, password: u.password, hostname: u.hostname, port: u.port, pathname: u.pathname, search: u.search, hash: u.hash };
  } catch {
    return { input };
  }
}

if (import.meta.filename === process.argv[1]) {
  const count = Number(process.argv[2] ?? 9000);
  const out = process.argv[3] ?? resolve(import.meta.dirname, "../../internal/whatwg/testdata/node.jsonl");
  writeFileSync(out, [...inputs(count), ...limits].map((input) => JSON.stringify(read(input))).join("\n") + "\n");
  const codec = resolve(import.meta.dirname, "../../internal/whatwg/testdata/punycode.jsonl");
  writeFileSync(codec, [...labels(600), ...decodings(600)].map((row) => JSON.stringify(row)).join("\n") + "\n");
}
