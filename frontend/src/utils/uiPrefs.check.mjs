// Self-check, no test runner needed: node src/utils/uiPrefs.check.mjs (Node 22.18+)
import assert from "node:assert/strict";
import { DEFAULT_NAV, formatNav, formatTheme, parseNav, parseTheme } from "./uiPrefs.ts";

assert.deepEqual(parseTheme("dark-coral"), { mode: "dark", accent: "coral" });
assert.deepEqual(parseTheme("rose-night"), { mode: "dark", accent: "berry" }, "legacy name");
assert.deepEqual(parseTheme("default"), { mode: "system", accent: "petrol" });
assert.deepEqual(parseTheme(undefined), { mode: "system", accent: "petrol" });
assert.equal(formatTheme(parseTheme("light-blue")), "light-blue");

// Same cases as backend TestNormalizeUINav.
const norm = (s) => formatNav(parseNav(s));
assert.equal(norm(""), DEFAULT_NAV);
assert.equal(norm("x,y"), DEFAULT_NAV);
assert.equal(norm("labels,!places"), "labels,!places,items,scan,tools");
assert.equal(norm("scan,scan,!scan,items"), "scan,items,places,tools,!labels");
assert.equal(norm(" tools , search,places"), "tools,places,items,scan,!labels");
console.log("uiPrefs ok");
