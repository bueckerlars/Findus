import { computed, ref } from "vue";
import type { User } from "../api";
import { patchJson } from "../api";
import { useSession } from "../session";
import type { AccentId, Theme, ThemeMode } from "../utils/uiPrefs";
import { DEFAULT_THEME, formatTheme, parseTheme } from "../utils/uiPrefs";

export { ACCENTS, THEME_MODES, formatTheme, parseTheme } from "../utils/uiPrefs";
export type { AccentId, Theme, ThemeMode } from "../utils/uiPrefs";

/**
 * Theme = mode (light / dark / follow the OS) + accent color.
 * Stored server-side in `users.ui_theme` as "<mode>-<accent>" (see backend domain.NormalizeUITheme),
 * applied as `html.dark` + `html[data-accent]` (tokens in styles/fx.css).
 */
const STORAGE_KEY = "findus.lastUserUiTheme";

const mode = ref<ThemeMode>(DEFAULT_THEME.mode);
const accent = ref<AccentId>(DEFAULT_THEME.accent);
const systemDark = ref(false);

if (typeof window !== "undefined" && window.matchMedia) {
  const mq = window.matchMedia("(prefers-color-scheme: dark)");
  systemDark.value = mq.matches;
  mq.addEventListener("change", (e) => {
    systemDark.value = e.matches;
    render();
  });
}

/** True when dark tokens are active (explicit dark, or "system" on a dark OS). */
export const isDark = computed(() => mode.value === "dark" || (mode.value === "system" && systemDark.value));

function render() {
  if (typeof document === "undefined") return;
  const root = document.documentElement;
  root.classList.toggle("dark", isDark.value);
  root.dataset.accent = accent.value;
}

function persist() {
  try {
    localStorage.setItem(STORAGE_KEY, formatTheme({ mode: mode.value, accent: accent.value }));
  } catch {
    /* private mode, quota: the server copy still applies after login */
  }
}

/** Apply a stored theme string (user.theme) to the document. */
export function applyTheme(raw: string | null | undefined): void {
  const t = parseTheme(raw);
  mode.value = t.mode;
  accent.value = t.accent;
  render();
}

/** Remember the signed-in user's theme for guest pages and the first paint. */
export function persistLastUserTheme(raw: string | null | undefined): void {
  applyTheme(raw);
  persist();
}

/** No session: use the last user's theme from this browser, or the default. */
export function resetTheme(): void {
  let raw: string | null = null;
  try {
    raw = localStorage.getItem(STORAGE_KEY);
  } catch {
    /* ignore */
  }
  applyTheme(raw);
}

/** Change mode and/or accent: applies immediately, then saves to the server. Reverts and rethrows on failure. */
let themeSeq = 0;
export async function setTheme(change: Partial<Theme>): Promise<void> {
  const before = { mode: mode.value, accent: accent.value };
  const next = { ...before, ...change };
  const mine = ++themeSeq;
  applyTheme(formatTheme(next));
  persist();
  try {
    const r = await patchJson<{ user: User }>("/api/profile/theme", { theme: formatTheme(next) });
    const { user } = useSession();
    // Merge only the theme: a nav save may be in flight and its optimistic value must survive.
    if (user.value) user.value = { ...user.value, theme: r.user.theme };
  } catch (e) {
    // A newer click already applied its own theme; do not roll that back.
    if (mine === themeSeq) {
      applyTheme(formatTheme(before));
      persist();
    }
    throw e;
  }
}

/** Palette / shortcut convenience: switch to the opposite of what is shown now. */
export function toggleDark(): Promise<void> {
  return setTheme({ mode: isDark.value ? "light" : "dark" });
}

export function useTheme() {
  return {
    mode: computed(() => mode.value),
    accent: computed(() => accent.value),
    isDark,
    setTheme,
    toggleDark,
  };
}
