// Records how Node's Intl.Segmenter splits random mixtures of the code points that the
// segmentation rules treat differently, for internal/uni.
// Run: node scripts/record/segments.mjs
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";

const letters = [
  "a", "é", "\u05d0", "'", '"', ".", ",", ":", "1", "_", " ", "\r", "\n",
  "\u0301", "\u200d", "\u00ad", "\u094d", "\u0915", "\u0600", "\u0903",
  "\uac00", "\ud7a4", "\u1100", "\u1161", "\u11a8", "\u30a2", "\u{1f600}", "\u{1f1fa}", "\u{1f1f8}",
];

let state = 1;
function random(n) {
  state = (Math.imul(state, 48271) >>> 0) % 2147483647;
  return state % n;
}

const graphemes = new Intl.Segmenter("en", { granularity: "grapheme" });
const words = new Intl.Segmenter("en", { granularity: "word" });
const rows = [];
while (rows.length < 4000) {
  // A few letters at a time, so that they meet each other often.
  const some = Array.from({ length: 2 + random(4) }, () => letters[random(letters.length)]);
  const input = Array.from({ length: 1 + random(9) }, () => some[random(some.length)]).join("");
  rows.push(JSON.stringify({
    input,
    graphemes: Array.from(graphemes.segment(input), (s) => s.segment),
    words: Array.from(words.segment(input), (s) => s.segment),
    wordLike: Array.from(words.segment(input), (s) => s.isWordLike),
  }));
}
writeFileSync(resolve(import.meta.dirname, "../../internal/uni/testdata/segments.jsonl"), rows.join("\n") + "\n");
