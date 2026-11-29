// Checks i18n keys used in src/ against locale/de.json and locale/en.json.
// Exit 1 on missing keys or keys present in only one locale. Use --unused to list unused keys too.
import { readFileSync, readdirSync, statSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");

function flatten(obj, prefix = "", out = new Set()) {
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k;
    if (v && typeof v === "object") flatten(v, key, out);
    else out.add(key);
  }
  return out;
}

const locales = {};
for (const l of ["de", "en"]) {
  const j = JSON.parse(readFileSync(join(root, "locale", `${l}.json`), "utf8"));
  delete j._meta;
  locales[l] = flatten(j);
}
const namespaces = new Set([...locales.de, ...locales.en].map((k) => k.split(".")[0]));

function walk(dir, out = []) {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) walk(p, out);
    else if (/\.(vue|ts|js|mjs)$/.test(f) && !/\.check\.mjs$/.test(f)) out.push(p);
  }
  return out;
}

const used = new Map(); // key -> first file
const prefixes = new Set();
const add = (k, f) => used.has(k) || used.set(k, f);
// string literals that look like keys but are permissions or property names
const NOT_KEYS = new Set(["items.write", "locations.write", "labels.write", "items.length", "locations.length"]);
const keyRe = /^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_-]+)+$/;

for (const file of walk(join(root, "src"))) {
  const src = readFileSync(file, "utf8");
  const rel = file.slice(root.length + 1);
  // any plain string literal that looks like a key under a known namespace
  for (const m of src.matchAll(/(["'`])([A-Za-z][A-Za-z0-9_.-]*)\1/g)) {
    const s = m[2];
    if (!namespaces.has(s.split(".")[0])) continue;
    if (/[._]$/.test(s)) prefixes.add(s); // 'mcp.actions.' + x
    else if (keyRe.test(s) && !NOT_KEYS.has(s)) add(s, rel);
  }
  // template literals with interpolation: static prefix counts as dynamic usage
  for (const m of src.matchAll(/`([A-Za-z][A-Za-z0-9_.-]*)\$\{/g)) {
    if (namespaces.has(m[1].split(".")[0])) prefixes.add(m[1]);
  }
}

const isUsed = (k) => used.has(k) || [...prefixes].some((p) => k.startsWith(p));
let bad = false;
const section = (title, list) => {
  if (!list.length) return;
  bad = true;
  console.log(`\n${title} (${list.length})`);
  for (const x of list) console.log("  " + x);
};

for (const l of ["de", "en"]) {
  section(`Missing in ${l}.json`, [...used].filter(([k]) => !locales[l].has(k) && ![...locales[l]].some((x) => x.startsWith(k + "."))).map(([k, f]) => `${k}  (${f})`));
}
section("Only in en.json", [...locales.en].filter((k) => !locales.de.has(k)));
section("Only in de.json", [...locales.de].filter((k) => !locales.en.has(k)));

const unused = [...locales.de].filter((k) => !isUsed(k));
if (process.argv.includes("--unused")) {
  console.log(`\nUnused keys (${unused.length})`);
  for (const k of unused) console.log("  " + k);
} else if (unused.length) console.log(`\n${unused.length} unused keys (run with --unused to list)`);

console.log(bad ? "\ni18n check FAILED" : "\ni18n check ok");
process.exit(bad ? 1 : 0);
