// Records how Node's WHATWG URL parser reads a set of inputs, for internal/whatwg.
// Run: node scripts/record/whatwg.mjs [calls] [out]
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";

const fixed = [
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

export function inputs(count) {
  const out = [...fixed];
  while (out.length < count) out.push(pick(parts.scheme) + pick(parts.sep) + pick(parts.host) + (random(3) ? "" : pick(parts.host)) + many(parts.path, 8));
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
  const count = Number(process.argv[2] ?? 2500);
  const out = process.argv[3] ?? resolve(import.meta.dirname, "../../internal/whatwg/testdata/node.jsonl");
  writeFileSync(out, inputs(count).map((input) => JSON.stringify(read(input))).join("\n") + "\n");
}
