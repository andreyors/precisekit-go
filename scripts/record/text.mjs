// Records precisekit's text, validator and normalization functions.
// Run: PRECISEKIT=/path/to/clone node scripts/record/text.mjs
import { pk, record, save } from "./lib.mjs";
import { pick, random, randomText, texts } from "./text_inputs.mjs";

const one = ["camelCase", "pascalCase", "kebabCase", "snakeCase", "titleCase", "escapeHtml", "unescapeHtml", "reverseText", "strip", "lstrip", "rstrip", "title", "firstChar", "lastChar", "normalizeWhitespace", "removeDiacritics", "slugify", "capitalize"];
const inputs = texts(500);
for (const name of one) for (const input of inputs) record(name, pk[name], input);

for (const input of inputs) record("countWords", pk.countWords, input);

const markers = ["...", "", "…", "—>", "é", "👨‍👩‍👧"];
for (const input of inputs) {
  record("truncateText", (t, max, ellipsis, preserveWords) => pk.truncateText(t, max, { ellipsis, preserveWords }), input, random(14), pick(markers), random(2) === 1);
  record("shortenString", (t, startLength, endLength, separator) => pk.shortenString(t, { startLength, endLength, separator }), input, random(5), random(5), pick(markers));
  record("maskString", (t, visibleStart, visibleEnd, mask) => pk.maskString(t, { visibleStart, visibleEnd, mask }), input, random(5), random(5), pick(["*", "•", "é", "👨‍👩‍👧", "", "**"]));
}
for (const bad of [-1, -5]) {
  record("truncateText", (t, max, ellipsis, preserveWords) => pk.truncateText(t, max, { ellipsis, preserveWords }), "hello", bad, "...", false);
  record("shortenString", (t, startLength, endLength, separator) => pk.shortenString(t, { startLength, endLength, separator }), "hello", bad, 1, "...");
  record("shortenString", (t, startLength, endLength, separator) => pk.shortenString(t, { startLength, endLength, separator }), "hello", 1, bad, "...");
  record("maskString", (t, visibleStart, visibleEnd, mask) => pk.maskString(t, { visibleStart, visibleEnd, mask }), "hello", bad, 1, "*");
  record("maskString", (t, visibleStart, visibleEnd, mask) => pk.maskString(t, { visibleStart, visibleEnd, mask }), "hello", 1, bad, "*");
}
const huge = Number.MAX_SAFE_INTEGER;
record("shortenString", (t, startLength, endLength, separator) => pk.shortenString(t, { startLength, endLength, separator }), "hello", huge, huge, "...");
record("maskString", (t, visibleStart, visibleEnd, mask) => pk.maskString(t, { visibleStart, visibleEnd, mask }), "hello", huge, huge, "*");
save("text/testdata/parity/text.jsonl");
