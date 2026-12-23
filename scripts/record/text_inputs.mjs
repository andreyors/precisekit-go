// Inputs shared by the text recorder: fixed cases from the upstream tests and seeded
// random strings from a pool of code points that exercise every rule.
export const fixed = [
  "", " ", "a", "A", "i", "hello world", "Hello World", "hello-world", "hello_world", "helloWorld", "HelloWorld", "XMLHttpRequest", "parseHTML5String", "ABCdef", "abc123DEF", "v2API",
  "  --Hello__World--  ", "ĐÀ NẴNG", "Đà Nẵng đẹp lắm", "crème brûlée", "Straße", "ẞ æ Œ þ Þ ð ø ł ħ ı İ", "İSTANBUL", "istanbul", "ǅ ǈ ǋ ǲ", "ﬁﬂ ŉ ǰ", "ΟΔΟΣ ΣΟΦΙΑΣ Σ", "A.Σ.", "ὈΔΥΣΣΕΎΣ",
  "O'Neil rock'n'roll l’été a'' 'quoted'", "mother-in-law x2y a_b", "e\u0301cole", "\u1100\u1161\u11a8 한글", "क्षत्रिय नमस्ते", "مرحبا بالعالم", "שלום עולם", "Привет, мир!", "👨‍👩‍👧‍👦 family 🇻🇳🇹🇭🇺 👍🏽", "a\r\nb\n\tc",
  "\u00a0a\u3000b\ufeff", "\u0085a\u0085", "\u200ba\u200b", "abc...xyz", "4111222233334444", "0x41 3.14 1,000 1:2 a:b a.b a@b.com http://x.y/z?q=1", "can't won’t 3'000 __ _a_ a__b", "<a href=\"x\">'&'</a>", "&amp;lt; &lt; &gt; &quot; &#39; &#x27; &#X27; &nbsp; &amp", "a.b*c+d?(e)[f]{g}^$|\\/-",
  "a  b   c", "one two three four five", "word", "trailing space ", " leading", "tab\there", "©®™ ℹ ⓐ ² ½ Ⅻ", "ภาษาไทย", "中文", "かな", "カタカナ ｱｲｳ ー", "ລາວ", "ខ្មែរ", "မြန်မာ", "ꀀꀁ", "ᥐᥑ ᦀᦁ ᨠᨡ",
];

const pool = [..."aAbBzZiI019 _-.,:;'’\"!?&<>#/\\()@+=*%$", "\t", "\n", "\r", "\u00a0", "\u2028", "\u3000", "\ufeff", "\u0085", "\u200b", "\u200d", "\u200c", "\u0301", "\u0323", "\u0307", "\u0338", "\u1ab0", "\u20dd", "\ufe20", "\u093f", "\u094d", "\u0915", "\u0e31", "\u0600", "\u0903",
  "é", "É", "ñ", "đ", "Đ", "ß", "ẞ", "æ", "ø", "ł", "ħ", "ı", "İ", "Σ", "σ", "ς", "ǅ", "ﬁ", "ŉ", "ǰ", "ά", "ᾳ", "Ⅻ", "ⓐ", "²", "½", "·", "‿", "．", "：", "，", "א", "ב", "״", "׳", "ا", "١", "٫", "한", "ᄀ", "ᅡ", "ᆨ", "가", "각", "😀", "👨", "👩", "🏽", "♀", "️", "🇻", "🇳", "©", "ℹ", "𝐀", "𐐀", "𝟘", "中", "ก", "あ", "ア", "ー", "ﾞ", "ꟓ", "Ａ", "ａ", "０"];

let seed = 20261223;
export const random = (n) => Math.floor(((seed = (seed * 48271) % 2147483647) / 2147483647) * n);
export const pick = (list) => list[random(list.length)];
export const randomText = (max = 12) => Array.from({ length: random(max + 1) }, () => pick(pool)).join("");
export const texts = (count) => [...fixed, ...Array.from({ length: count }, () => randomText())];
