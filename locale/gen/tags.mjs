// The locales of this Node: every language, script, region and variant tag that Intl has data of
// its own for, in canonical spelling. Run "node tags.mjs" to print them.
// The data and the recorded samples are those of one Node.
const NODE = "26.15.1";
if (process.versions.node !== NODE) throw new Error(`Node ${NODE} is required, not ${process.versions.node}`);

const letters = "abcdefghijklmnopqrstuvwxyz".split("");
const two = letters.flatMap((a) => letters.map((b) => a + b));
const three = two.flatMap((a) => letters.map((b) => a + b));
const upper = two.map((t) => t.toUpperCase());
const regions = [...upper, ...Array.from({ length: 1000 }, (_, i) => String(i).padStart(3, "0"))];

// own reports whether Intl resolves a tag to itself rather than to a parent or the host's locale.
const own = (tag) => {
  try {
    return new Intl.DateTimeFormat(tag).resolvedOptions().locale === tag && Intl.getCanonicalLocales(tag)[0] === tag;
  } catch {
    return false;
  }
};

export function allTags() {
  const languages = [...two, ...three].filter(own);
  const names = new Intl.DisplayNames("en", { type: "script", fallback: "none" });
  const scripts = two.flatMap((a) => two.map((b) => a[0].toUpperCase() + a[1] + b)).filter((s) => names.of(s));
  const scripted = languages.flatMap((l) => scripts.map((s) => `${l}-${s}`)).filter(own);
  const bases = [...languages, ...scripted];
  const regional = bases.flatMap((b) => regions.map((r) => `${b}-${r}`)).filter(own);
  const variants = [...bases, ...regional].map((t) => `${t}-valencia`).filter(own);
  return [...bases, ...regional, ...variants].sort();
}

if (process.argv[1] === import.meta.filename) console.log(allTags().join("\n"));
