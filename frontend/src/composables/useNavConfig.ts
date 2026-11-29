import { computed } from "vue";
import type { User } from "../api";
import { patchJson } from "../api";
import { useSession } from "../session";
import type { FxIconName } from "../components/FxIcon.vue";

import type { NavId } from "../utils/uiPrefs";
import { formatNav, parseNav } from "../utils/uiPrefs";

export { DEFAULT_NAV, formatNav, parseNav } from "../utils/uiPrefs";
export type { NavId } from "../utils/uiPrefs";

/**
 * Sidebar / mobile nav preference. Stored server-side in `users.ui_nav` (PATCH /api/profile/theme {nav}),
 * format "places,items,scan,tools,!labels": order = display order, "!" = hidden. Mirrors backend domain.NormalizeUINav.
 * "search" and "settings" are always shown (first and last) and never stored.
 */
export type NavItem = {
  id: NavId;
  /** i18n key of the label */
  labelKey: string;
  /** i18n key of the hint shown in settings, if any */
  hintKey?: string;
  icon: FxIconName;
  /** Route; absent for actions (scan opens the QR modal). */
  to?: string;
  adminOnly?: boolean;
};

export const NAV_ITEMS: Record<NavId, NavItem> = {
  search: { id: "search", labelKey: "nav.search", hintKey: "nav.alwaysVisible", icon: "home", to: "/" },
  places: { id: "places", labelKey: "nav.places", icon: "place", to: "/locations" },
  items: { id: "items", labelKey: "nav.items", hintKey: "nav.itemsHint", icon: "item", to: "/items" },
  scan: { id: "scan", labelKey: "nav.scan", hintKey: "nav.scanHint", icon: "scan" },
  tools: { id: "tools", labelKey: "nav.tools", hintKey: "nav.toolsHint", icon: "print", to: "/tools", adminOnly: true },
  labels: { id: "labels", labelKey: "nav.labels", icon: "tag", to: "/settings/labels" },
  settings: { id: "settings", labelKey: "nav.settings", hintKey: "nav.alwaysVisible", icon: "settings", to: "/settings" },
};

export type NavEntry = { id: NavId; visible: boolean; fixed: boolean };

let saveSeq = 0;

export function useNavConfig() {
  const { user, isAdmin } = useSession();

  /** Every entry for the settings list: search first, settings last, toggleable ones in the user's order. */
  const entries = computed<NavEntry[]>(() => [
    { id: "search", visible: true, fixed: true },
    ...parseNav(user.value?.nav).map((e) => ({ ...e, fixed: false })),
    { id: "settings", visible: true, fixed: true },
  ]);

  /** What the sidebar shows (visible, allowed for this user), in order. */
  const visibleItems = computed<NavItem[]>(() =>
    entries.value.filter((e) => e.visible).map((e) => NAV_ITEMS[e.id]).filter((n) => !n.adminOnly || isAdmin.value),
  );

  async function save(next: NavEntry[]) {
    const u = user.value;
    if (!u) return;
    const before = u.nav;
    const mine = ++saveSeq;
    user.value = { ...u, nav: formatNav(next) };
    try {
      const r = await patchJson<{ user: User }>("/api/profile/theme", { nav: formatNav(next) });
      // Quick reorders overlap; only the newest answer may touch the shown order.
      if (mine === saveSeq && user.value) user.value = { ...user.value, nav: r.user.nav };
    } catch (e) {
      if (mine === saveSeq && user.value) user.value = { ...user.value, nav: before };
      throw e;
    }
  }

  function setVisible(id: NavId, visible: boolean) {
    return save(entries.value.map((e) => (e.id === id && !e.fixed ? { ...e, visible } : e)));
  }

  /** Move a toggleable entry up (-1) or down (+1); fixed entries stay first/last. */
  function move(id: NavId, delta: -1 | 1) {
    const list = [...entries.value];
    const i = list.findIndex((e) => e.id === id);
    const j = i + delta;
    if (i < 0 || list[i].fixed || !list[j] || list[j].fixed) return Promise.resolve();
    [list[i], list[j]] = [list[j], list[i]];
    return save(list);
  }

  return { entries, visibleItems, setVisible, move };
}
