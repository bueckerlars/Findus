/** Pure parsing of the two UI preferences stored on the user (no Vue, no DOM): see useTheme.ts / useNavConfig.ts. */

export type ThemeMode = "light" | "dark" | "system";
export type AccentId = "petrol" | "blue" | "coral" | "violet" | "berry";
export type Theme = { mode: ThemeMode; accent: AccentId };

export const THEME_MODES: readonly ThemeMode[] = ["light", "dark", "system"];
/** `swatch` is the light-mode accent, used for the color picker buttons. */
export const ACCENTS: readonly { id: AccentId; swatch: string }[] = [
  { id: "petrol", swatch: "#0F7B6C" },
  { id: "blue", swatch: "#2856A8" },
  { id: "coral", swatch: "#C2502E" },
  { id: "violet", swatch: "#6A3FA8" },
  { id: "berry", swatch: "#A3305E" },
];
export const DEFAULT_THEME: Theme = { mode: "system", accent: "petrol" };

/** Mirrors backend legacyUIThemes, for a stale localStorage value from the old ten-theme design. */
const LEGACY: Record<string, string> = {
  ocean: "light-petrol",
  forest: "light-petrol",
  amber: "light-coral",
  rose: "light-berry",
  night: "dark-blue",
  "ocean-night": "dark-petrol",
  "forest-night": "dark-petrol",
  "amber-night": "dark-coral",
  "rose-night": "dark-berry",
};

export function parseTheme(raw: string | null | undefined): Theme {
  const [m, a] = (LEGACY[raw ?? ""] ?? raw ?? "").split("-");
  const mode = THEME_MODES.includes(m as ThemeMode) ? (m as ThemeMode) : DEFAULT_THEME.mode;
  const accent = ACCENTS.some((x) => x.id === a) ? (a as AccentId) : DEFAULT_THEME.accent;
  return { mode, accent };
}

export function formatTheme(t: Theme): string {
  return `${t.mode}-${t.accent}`;
}

export type NavId = "search" | "places" | "items" | "scan" | "tools" | "labels" | "settings";
type ToggleableId = Exclude<NavId, "search" | "settings">;

const TOGGLEABLE: readonly ToggleableId[] = ["places", "items", "scan", "tools", "labels"];
export const DEFAULT_NAV = "places,items,scan,tools,!labels";

/** Parse a stored preference into the toggleable entries, in order (same rules as the backend). */
export function parseNav(raw: string | null | undefined): { id: ToggleableId; visible: boolean }[] {
  const seen = new Set<string>();
  const out: { id: ToggleableId; visible: boolean }[] = [];
  const take = (part: string) => {
    const p = part.trim();
    const id = p.replace(/^!/, "") as ToggleableId;
    if (!TOGGLEABLE.includes(id) || seen.has(id)) return;
    seen.add(id);
    out.push({ id, visible: !p.startsWith("!") });
  };
  (raw ?? "").split(",").forEach(take);
  if (!out.length) return parseNav(DEFAULT_NAV);
  DEFAULT_NAV.split(",").forEach(take);
  return out;
}

export function formatNav(entries: { id: NavId; visible: boolean }[]): string {
  return entries
    .filter((e) => e.id !== "search" && e.id !== "settings")
    .map((e) => (e.visible ? e.id : `!${e.id}`))
    .join(",");
}

