/**
 * Colors come from the CSS custom properties in src/styles/fx.css, so every utility follows
 * light/dark mode and the user's accent. `<alpha-value>` keeps opacity modifiers (bg-ink/50) working.
 */
const v = (name) => `color-mix(in srgb, var(--${name}) calc(<alpha-value> * 100%), transparent)`;
const mix = (a, pct, b) =>
  `color-mix(in srgb, color-mix(in srgb, var(--${a}) ${pct}%, var(--${b})) calc(<alpha-value> * 100%), transparent)`;

/** Legacy palettes remapped onto tokens, so old views using zinc / sky / red / … get the new look and dark mode. */
const neutral = Object.fromEntries([50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950].map((n) => [n, v(`n-${n}`)]));
const ramp = (soft, base, strong, text) => ({
  50: mix(soft, 50, "surface"),
  100: v(soft),
  200: mix(base, 25, soft),
  300: mix(base, 45, soft),
  400: mix(base, 75, "surface"),
  500: v(base),
  600: v(base),
  700: v(strong),
  800: v(text),
  900: v(text),
  950: v(text),
});
const accent = ramp("accent-soft", "accent", "accent-hover", "accent-text");
const danger = ramp("danger-soft", "danger", "danger-text", "danger-text");
const success = ramp("t4", "t4i", "t4i", "t4i");
const warning = ramp("warn-bg", "t3i", "warn-ink", "warn-ink");

/** @type {import('tailwindcss').Config} */
export default {
  darkMode: "class",
  content: ["./index.html", "./src/**/*.{vue,ts}"],
  theme: {
    extend: {
      colors: {
        // design tokens (preferred in new code): bg-surface, text-muted, border-line, bg-accent, text-accent-text …
        bg: v("bg"),
        surface: { DEFAULT: v("surface"), 2: v("surface-2") },
        sunken: v("sunken"),
        line: { DEFAULT: v("line"), 2: v("line-2"), strong: v("line-strong"), hover: v("line-hover") },
        ink: { DEFAULT: v("ink"), 2: v("ink-2") },
        muted: v("muted"),
        accent: { DEFAULT: v("accent"), hover: v("accent-hover"), ink: v("accent-ink"), soft: v("accent-soft"), text: v("accent-text") },
        sun: { DEFAULT: v("sun"), ink: v("sun-ink"), soft: v("sun-soft") },
        hero: { DEFAULT: v("hero"), ink: v("hero-ink"), muted: v("hero-muted") },
        tag: { DEFAULT: v("tag"), ink: v("tag-ink") },
        warn: { DEFAULT: v("warn-bg"), ink: v("warn-ink") },
        danger: { DEFAULT: v("danger"), ink: v("danger-ink"), soft: v("danger-soft"), text: v("danger-text") },
        inverse: { DEFAULT: v("inverse"), ink: v("inverse-ink") },
        // legacy palettes
        white: v("surface"),
        zinc: neutral,
        slate: neutral,
        gray: neutral,
        stone: neutral,
        sky: accent,
        cyan: accent,
        indigo: accent,
        red: danger,
        rose: danger,
        emerald: success,
        green: success,
        amber: warning,
        yellow: warning,
      },
      fontFamily: {
        sans: ["Schibsted Grotesk Variable", "Schibsted Grotesk", "system-ui", "sans-serif"],
        mono: ["JetBrains Mono", "ui-monospace", "monospace"],
      },
      borderRadius: {
        tag: "4px",
        ctl: "8px",
        tile: "10px",
        card: "12px",
        dlg: "16px",
      },
      boxShadow: {
        1: "var(--sh-1)",
        2: "var(--sh-2)",
        dlg: "var(--shadow)",
        card: "var(--sh-1)",
        "card-hover": "var(--sh-2)",
        nav: "0 1px 0 var(--line)",
      },
      transitionTimingFunction: {
        "out-expo": "cubic-bezier(0.16, 1, 0.3, 1)",
      },
    },
  },
  plugins: [],
};
