<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick, useId } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api, postJson } from "../api";
import { useSession } from "../session";
import FxSvg, { type FxIconName } from "./FxSvg.vue";
import FxIcon from "./FxIcon.vue";
import PlaceIcon from "./PlaceIcon.vue";
import { useCreateModals } from "../composables/useCreateModals";
import { useItemDetailCommandHandlers } from "../composables/useItemDetailCommandBridge";
import { useLocationDetailCommandHandlers } from "../composables/useLocationDetailCommandBridge";
import { useI18n } from "vue-i18n";
import { buildContextCommands } from "./commandPaletteContext";
import { allLocalesSearchBlob } from "../utils/commandPaletteAllLocaleKeywords";
import { confirmAlert } from "../composables/useAlertDialog";
import { commandPaletteRequests } from "../composables/useCommandPalette";
import { toast } from "../composables/useToast";
import { useTheme } from "../composables/useTheme";
import MoveDialog from "./MoveDialog.vue";
import { colorClass } from "../utils/colorClass";
import { PERM_ITEMS_WRITE, PERM_LABELS_WRITE, PERM_LOCATIONS_WRITE } from "../permissions";

/** Static palette rows: match query against every loaded UI language (labels stay current locale). */
const GO_TO_CMD_KW = {
  home: allLocalesSearchBlob(["cpUi.goHomeKw", "cpUi.goHome"]),
  locations: allLocalesSearchBlob(["cpUi.goLocationsKw", "cpUi.goLocations"]),
  items: allLocalesSearchBlob(["cpUi.goItemsKw", "cpUi.goItems"]),
  labels: allLocalesSearchBlob(["cpUi.goLabelsKw", "cpUi.goLabels"]),
  search: allLocalesSearchBlob(["cpUi.goSearchKw", "cpUi.goSearch"]),
  adminUsers: allLocalesSearchBlob(["cpUi.goAdminUsersKw", "cpUi.goAdminUsers"]),
  adminSettings: allLocalesSearchBlob(["cpUi.goAdminSettingsKw", "cpUi.goAdminSettings"]),
  adminTemplates: allLocalesSearchBlob(["cpUi.goAdminTemplatesKw", "cpUi.goAdminTemplates"]),
  toolsLabelGenerator: allLocalesSearchBlob(["cpUi.goToolsLabelGeneratorKw", "cpUi.goToolsLabelGenerator"]),
  profile: allLocalesSearchBlob(["cpUi.goProfileKw", "cpUi.goProfile"]),
} as const;

const router = useRouter();
const route = useRoute();
const { t, locale } = useI18n();
const { isAdmin, can } = useSession();
const { isDark, toggleDark } = useTheme();
const canEditItems = computed(() => can(PERM_ITEMS_WRITE));
const canEditLocations = computed(() => can(PERM_LOCATIONS_WRITE));
const canEditLabels = computed(() => can(PERM_LABELS_WRITE));
const { openCreateItem, openCreateLocation, openCreateLabel } = useCreateModals();
const itemDetailHandlers = useItemDetailCommandHandlers();
const locationDetailHandlers = useLocationDetailCommandHandlers();

const dialog = ref<HTMLDialogElement | null>(null);
const inputEl = ref<HTMLInputElement | null>(null);
const triggerBtn = ref<HTMLButtonElement | null>(null);
const q = ref("");
const selectedIdx = ref(0);
type SearchLoc = { id: string; name: string; icon?: string; path: string; item_count: number };
const searchItems = ref<{ id: string; name: string; location_name: string }[]>([]);
const searchLocs = ref<SearchLoc[]>([]);
const moveTarget = ref<{ id: string; name: string } | null>(null);
/** A leading ">" limits the list to commands (no search). */
const cmdOnly = computed(() => q.value.trimStart().startsWith(">"));
function cmdText(query: string) {
  const s = query.trimStart();
  return s.startsWith(">") ? s.slice(1) : query;
}
const showResultsWrap = ref(false);
const commandSearchLoading = ref(false);
let debounceTimer: ReturnType<typeof setTimeout>;
let fetchAbort: AbortController | null = null;
let searchReq = 0;
let lastFocus: Element | null = null;

const COMMAND_CLOSE_FALLBACK_MS = 320;

const isMac = computed(() => {
  const nav = navigator as Navigator & { userAgentData?: { platform?: string } };
  const ua = nav.userAgentData;
  return /Mac|iPhone|iPad|iPod/i.test(navigator.platform || "") || ua?.platform === "macOS";
});

const modLabel = computed(() => (isMac.value ? "⌘" : "Ctrl+"));

/** Chord for search-hit item actions menu (⌘⇧K — distinct from ⌘K palette toggle). */
const itemActionsChordLabel = computed(() => (isMac.value ? "⌘⇧K" : "Ctrl+Shift+K"));

const itemSearchActionsMenuId = useId();
const itemSearchActionsOpen = ref(false);
const itemSearchActionsTarget = ref<{ id: string; name: string } | null>(null);
const searchHitActionsPanelRef = ref<HTMLElement | null>(null);
const itemSearchHitMenuStyle = ref<{ top: string; left: string }>({ top: "0px", left: "0px" });

function itemQrDownloadFilename(name: string) {
  const raw = (name || "item").replace(/[^\w\-._\s]+/g, "").trim().replace(/\s+/g, "-");
  const base = raw.length ? raw.slice(0, 80) : "item";
  return `findus-${base}-qr.png`;
}

function itemOpenAbsoluteUrl(id: string) {
  return `${window.location.origin}/items/${id}`;
}

function getSelectedSearchHitEl(): HTMLButtonElement | null {
  const items = visibleItems();
  const el = items[selectedIdx.value];
  if (el?.hasAttribute("data-cmd-search-hit")) return el as HTMLButtonElement;
  return null;
}

function detachItemSearchActionsListeners() {
  window.removeEventListener("scroll", updateItemSearchActionsMenuPosition, true);
  window.removeEventListener("resize", updateItemSearchActionsMenuPosition);
  document.removeEventListener("pointerdown", onItemSearchActionsPointerDown, true);
}

function updateItemSearchActionsMenuPosition() {
  const id = itemSearchActionsTarget.value?.id;
  if (!id || !itemSearchActionsOpen.value) return;
  const btn = dialog.value?.querySelector<HTMLElement>(`button[data-cmd-search-hit][data-href="/items/${id}"]`);
  if (!btn) {
    closeItemSearchActionsMenu();
    return;
  }
  const r = btn.getBoundingClientRect();
  const margin = 8;
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  let leftPx = r.left;
  let topPx = r.bottom + margin;
  itemSearchHitMenuStyle.value = { top: `${topPx}px`, left: `${leftPx}px` };
  requestAnimationFrame(() => {
    const panel = searchHitActionsPanelRef.value;
    if (!panel || !itemSearchActionsOpen.value) return;
    const pr = panel.getBoundingClientRect();
    if (pr.right > vw - margin) leftPx = Math.max(margin, vw - margin - pr.width);
    if (pr.left < margin) leftPx = margin;
    if (pr.bottom > vh - margin && r.top - margin - pr.height >= margin) {
      topPx = r.top - margin - pr.height;
    }
    itemSearchHitMenuStyle.value = { top: `${topPx}px`, left: `${leftPx}px` };
  });
}

function onItemSearchActionsPointerDown(e: PointerEvent) {
  if (!itemSearchActionsOpen.value) return;
  const t = e.target as Node | null;
  const panel = searchHitActionsPanelRef.value;
  if (t && panel?.contains(t)) return;
  closeItemSearchActionsMenu();
}

function closeItemSearchActionsMenu() {
  itemSearchActionsOpen.value = false;
  itemSearchActionsTarget.value = null;
}

function searchHitMenuItemButtons(): HTMLButtonElement[] {
  const panel = searchHitActionsPanelRef.value;
  if (!panel) return [];
  return Array.from(panel.querySelectorAll<HTMLButtonElement>("button.fx-cmd-search-hit-menu-item"));
}

function onSearchHitActionsMenuKeydown(e: KeyboardEvent) {
  if (!itemSearchActionsOpen.value) return;
  const items = searchHitMenuItemButtons();
  if (items.length === 0) return;
  const active = document.activeElement;
  const cur = active instanceof HTMLButtonElement ? items.indexOf(active) : -1;

  if (e.key === "ArrowDown") {
    e.preventDefault();
    e.stopPropagation();
    const next = cur >= 0 ? (cur + 1) % items.length : 0;
    items[next]?.focus();
    return;
  }
  if (e.key === "ArrowUp") {
    e.preventDefault();
    e.stopPropagation();
    const next = cur >= 0 ? (cur - 1 + items.length) % items.length : items.length - 1;
    items[next]?.focus();
    return;
  }
}

function toggleItemSearchActionsMenu() {
  const el = getSelectedSearchHitEl();
  if (!el) return;
  const href = el.getAttribute("data-href") || "";
  const m = /^\/items\/([^/]+)$/.exec(href);
  if (!m) return;
  const id = m[1];
  const row = searchItems.value.find((x) => x.id === id);
  const name = row?.name ?? "";
  if (itemSearchActionsOpen.value && itemSearchActionsTarget.value?.id === id) {
    closeItemSearchActionsMenu();
    return;
  }
  if (itemSearchActionsOpen.value) closeItemSearchActionsMenu();
  itemSearchActionsTarget.value = { id, name };
  itemSearchActionsOpen.value = true;
}

function runSearchHitMove() {
  const x = itemSearchActionsTarget.value;
  if (!x || !canEditItems.value) return;
  const target = { ...x };
  closeItemSearchActionsMenu();
  void waitForCommandDialogClosed().then(() => {
    moveTarget.value = target;
  });
}

function runSearchHitPrint() {
  const id = itemSearchActionsTarget.value?.id;
  if (!id) return;
  closeItemSearchActionsMenu();
  goHref(`/items/${id}?print=1`);
}

function runSearchHitCopyId() {
  const id = itemSearchActionsTarget.value?.id;
  if (!id) return;
  lastFocus = null;
  void navigator.clipboard.writeText(id).catch(() => {});
  closeItemSearchActionsMenu();
  closePalette();
}

function runSearchHitEdit() {
  const id = itemSearchActionsTarget.value?.id;
  if (!id || !canEditItems.value) return;
  closeItemSearchActionsMenu();
  goHref(`/items/${id}?edit=1`);
}

function runSearchHitDownloadQr() {
  const x = itemSearchActionsTarget.value;
  if (!x) return;
  const durl = `/items/${x.id}/qr.png`;
  const fn = itemQrDownloadFilename(x.name);
  lastFocus = null;
  const d = dialog.value;
  const run = () => {
    const a = document.createElement("a");
    a.href = durl;
    a.download = fn;
    a.rel = "noopener";
    document.body.appendChild(a);
    a.click();
    a.remove();
  };
  if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
  else nextTick(run);
  closeItemSearchActionsMenu();
  closePalette();
}

function runSearchHitCopyLink() {
  const id = itemSearchActionsTarget.value?.id;
  if (!id) return;
  const text = itemOpenAbsoluteUrl(id);
  lastFocus = null;
  const d = dialog.value;
  const run = () => void navigator.clipboard.writeText(text).catch(() => {});
  if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
  else nextTick(run);
  closeItemSearchActionsMenu();
  closePalette();
}

/** Native `<dialog>` top layer sits above any z-index; wait until it is gone before global confirm modals. */
function waitForCommandDialogClosed(): Promise<void> {
  const d = dialog.value;
  if (!d || !d.open) return Promise.resolve();
  return new Promise((resolve) => {
    d.addEventListener("close", () => nextTick(resolve), { once: true });
    closePalette();
  });
}

async function runSearchHitDelete() {
  const id = itemSearchActionsTarget.value?.id;
  const name = itemSearchActionsTarget.value?.name ?? "";
  if (!id || !canEditItems.value) return;
  await waitForCommandDialogClosed();
  const ok = await confirmAlert({
    title: t("itemDetail.deleteTitle"),
    message: t("itemDetail.deleteMsg", { name }),
    confirmLabel: t("itemDetail.deleteConfirm"),
    variant: "danger",
  });
  if (!ok) return;
  try {
    await postJson("/api/items/" + id + "/delete", {});
    toast.success(t("toast.itemDeleted"));
    closeItemSearchActionsMenu();
    closePalette();
    await router.push("/items");
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.deleteFailed"));
  }
}

function norm(s: string) {
  return (s || "").toLowerCase().trim();
}

function staticItems(): HTMLButtonElement[] {
  return Array.from(
    dialog.value?.querySelectorAll<HTMLButtonElement>("[data-cmd-static][data-keywords]") || [],
  );
}

function searchResultButtons(): HTMLButtonElement[] {
  return Array.from(dialog.value?.querySelectorAll<HTMLButtonElement>("[data-cmd-search-hit]") || []);
}

function openSearchHitEls(): HTMLButtonElement[] {
  const o = document.getElementById("fx-command-open-search");
  return o && !o.classList.contains("hidden") ? [o as HTMLButtonElement] : [];
}

function visibleItems(): HTMLElement[] {
  const a = staticItems().filter((el) => !el.classList.contains("hidden"));
  return [...searchResultButtons(), ...openSearchHitEls(), ...a];
}

function syncGroupVisibility() {
  dialog.value?.querySelectorAll("[data-fx-cmd-group]").forEach((g) => {
    if (g.id === "fx-command-search-wrap") return;
    const any = g.querySelector("[data-cmd-static][data-keywords]:not(.hidden), [data-cmd-search-hit]");
    g.classList.toggle("hidden", !any);
  });
}

function filterStatic(query: string) {
  const nq = norm(cmdText(query));
  staticItems().forEach((el) => {
    const kw = (el.getAttribute("data-keywords") || "") + " " + (el.textContent || "");
    if (!nq) {
      el.classList.remove("hidden");
      return;
    }
    el.classList.toggle("hidden", norm(kw).indexOf(nq) === -1);
  });
  syncGroupVisibility();
}

function setActive(items: HTMLElement[]) {
  items.forEach((el, i) => {
    const on = i === selectedIdx.value;
    el.setAttribute("aria-selected", on ? "true" : "false");
    el.classList.toggle("fx-command-item-active", on);
    if (on) {
      try {
        el.scrollIntoView({ block: "nearest", behavior: "smooth" });
      } catch {
        el.scrollIntoView(false);
      }
    }
  });
}

function clampSelection() {
  const items = visibleItems();
  if (items.length === 0) {
    selectedIdx.value = 0;
    return;
  }
  if (selectedIdx.value >= items.length) selectedIdx.value = items.length - 1;
  if (selectedIdx.value < 0) selectedIdx.value = 0;
  setActive(items);
}

function renderSearchItems(items: { id: string; name: string; location_name: string }[], query: string, locs: SearchLoc[] = []) {
  searchItems.value = items;
  searchLocs.value = locs;
  const hasQ = norm(query).length > 0;
  showResultsWrap.value = !cmdOnly.value && (items.length > 0 || locs.length > 0 || hasQ);
  selectedIdx.value = 0;
  nextTick(() => clampSelection());
}

async function runSearch(query: string) {
  if (fetchAbort) fetchAbort.abort();
  const nq = norm(query);
  if (!nq || cmdOnly.value) {
    searchReq++;
    commandSearchLoading.value = false;
    searchItems.value = [];
    searchLocs.value = [];
    showResultsWrap.value = false;
    filterStatic("");
    clampSelection();
    return;
  }
  const myReq = ++searchReq;
  commandSearchLoading.value = true;
  fetchAbort = new AbortController();
  try {
    const data = await api<{ items: { id: string; name: string; location_name: string }[]; locations?: SearchLoc[] }>(
      "/api/command-search?q=" + encodeURIComponent(query.trim()),
      { signal: fetchAbort.signal },
    );
    if (myReq !== searchReq) return;
    const items = data?.items || [];
    filterStatic(query);
    renderSearchItems(items, query, data?.locations || []);
    clampSelection();
  } catch (e) {
    if ((e as Error).name === "AbortError") return;
    if (myReq !== searchReq) return;
    filterStatic(query);
    renderSearchItems([], query);
    clampSelection();
  } finally {
    if (myReq === searchReq) commandSearchLoading.value = false;
  }
}

function scheduleSearch() {
  clearTimeout(debounceTimer);
  filterStatic(q.value);
  debounceTimer = setTimeout(() => {
    void runSearch(q.value);
  }, 220);
}

function openPalette() {
  if (dialog.value?.open) return;
  closeItemSearchActionsMenu();
  dialog.value?.classList.remove("fx-command-dialog--closing");
  lastFocus = document.activeElement;
  dialog.value?.showModal();
  triggerBtn.value?.setAttribute("aria-expanded", "true");
  q.value = "";
  searchReq++;
  commandSearchLoading.value = false;
  filterStatic("");
  searchItems.value = [];
  searchLocs.value = [];
  showResultsWrap.value = false;
  selectedIdx.value = 0;
  nextTick(() => {
    inputEl.value?.focus();
    inputEl.value?.select();
    clampSelection();
  });
}

function closePalette() {
  const d = dialog.value;
  if (!d?.open) return;
  if (d.classList.contains("fx-command-dialog--closing")) return;

  closeItemSearchActionsMenu();

  triggerBtn.value?.setAttribute("aria-expanded", "false");

  const panel = d.querySelector(".fx-command-panel");
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!panel || reduce) {
    d.close();
    return;
  }

  d.classList.add("fx-command-dialog--closing");
  void d.offsetHeight;

  let finished = false;
  const cleanup = () => {
    if (finished) return;
    finished = true;
    panel.removeEventListener("transitionend", onTransitionEnd);
    d.classList.remove("fx-command-dialog--closing");
    if (d.open) d.close();
  };

  const onTransitionEnd = (e: Event) => {
    if (!(e instanceof TransitionEvent)) return;
    if (e.target !== panel) return;
    if (e.propertyName !== "opacity") return;
    cleanup();
  };

  panel.addEventListener("transitionend", onTransitionEnd);
  window.setTimeout(cleanup, COMMAND_CLOSE_FALLBACK_MS);
}

function goHref(href: string) {
  lastFocus = null;
  const d = dialog.value;
  const navigate = () => {
    void router.push(href);
  };
  if (d?.open) {
    d.addEventListener("close", () => nextTick(navigate), { once: true });
    closePalette();
  } else {
    closePalette();
    nextTick(navigate);
  }
}

function focusTargetAfterModal(sel: string) {
  const apply = () => {
    nextTick(() => {
      const el = document.querySelector(sel) as HTMLElement | null;
      el?.focus();
      if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
        try {
          el.select();
        } catch {
          /* ignore */
        }
      }
    });
  };
  const d = dialog.value;
  if (d?.open) {
    d.addEventListener("close", apply, { once: true });
  } else {
    apply();
  }
}

function runCmdAction(action: string) {
  if (!action) return;
  if (action.startsWith("focus:")) {
    const sel = action.slice("focus:".length).trim();
    lastFocus = null;
    focusTargetAfterModal(sel);
    closePalette();
    return;
  }
  if (action.startsWith("tab:")) {
    const url = action.slice(4);
    lastFocus = null;
    const d = dialog.value;
    const open = () => window.open(url, "_blank", "noopener,noreferrer");
    if (d?.open) d.addEventListener("close", () => nextTick(open), { once: true });
    else nextTick(open);
    closePalette();
    return;
  }
  if (action.startsWith("item-detail:")) {
    const sub = action.slice("item-detail:".length);
    const h = itemDetailHandlers.value;
    if (!h) return;
    lastFocus = null;
    const d = dialog.value;
    const run = () => {
      if (sub === "save" && h.save) void h.save();
      else if (sub === "cancel" && h.cancel) void h.cancel();
      else if (sub === "delete" && h.deleteItem) void h.deleteItem();
      else if (sub === "download-qr" && h.downloadQrPng) void h.downloadQrPng();
      else if (sub === "copy-link" && h.copyPageLink) void h.copyPageLink();
    };
    if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
    else nextTick(run);
    closePalette();
    return;
  }
  if (action.startsWith("loc-detail:")) {
    const sub = action.slice("loc-detail:".length);
    const h = locationDetailHandlers.value;
    if (!h) return;
    lastFocus = null;
    const d = dialog.value;
    const run = () => {
      if (sub === "delete" && h.deleteLocation) void h.deleteLocation();
      else if (sub === "download-qr" && h.downloadQrPng) void h.downloadQrPng();
      else if (sub === "copy-link" && h.copyPageLink) void h.copyPageLink();
    };
    if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
    else nextTick(run);
    closePalette();
    return;
  }
  if (action === "theme:toggle") {
    closePalette();
    void toggleDark().catch(() => toast.error(t("common.saveFailed")));
    return;
  }
  closePalette();
  if (action === "back") {
    nextTick(() => void router.back());
  }
}

function goCreate(
  kind: "item" | "location" | "label",
  opts?: { itemLocationId?: string; locationParentId?: string },
) {
  lastFocus = null;
  const d = dialog.value;
  const run = () => {
    if (kind === "item") openCreateItem(opts?.itemLocationId ? { locationId: opts.itemLocationId } : undefined);
    else if (kind === "location") openCreateLocation(opts?.locationParentId ? { parentId: opts.locationParentId } : undefined);
    else openCreateLabel();
  };
  if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
  else nextTick(run);
  closePalette();
}

function handleCommandButton(btn: HTMLElement) {
  const clipboard = btn.getAttribute("data-clipboard");
  if (clipboard) {
    lastFocus = null;
    const d = dialog.value;
    const run = () => void navigator.clipboard.writeText(clipboard).catch(() => {});
    if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
    else nextTick(run);
    closePalette();
    return true;
  }
  const ext = btn.getAttribute("data-external-href");
  if (ext) {
    lastFocus = null;
    const d = dialog.value;
    const go = () => {
      window.location.href = ext;
    };
    if (d?.open) d.addEventListener("close", go, { once: true });
    else go();
    closePalette();
    return true;
  }
  const durl = btn.getAttribute("data-download-url");
  if (durl) {
    const fn = btn.getAttribute("data-download-filename") || "download.png";
    lastFocus = null;
    const d = dialog.value;
    const run = () => {
      const a = document.createElement("a");
      a.href = durl;
      a.download = fn;
      a.rel = "noopener";
      document.body.appendChild(a);
      a.click();
      a.remove();
    };
    if (d?.open) d.addEventListener("close", () => nextTick(run), { once: true });
    else nextTick(run);
    closePalette();
    return true;
  }

  const create = btn.getAttribute("data-create");
  if (create === "item" || create === "location" || create === "label") {
    const itemLoc = btn.getAttribute("data-create-location-id");
    const locParent = btn.getAttribute("data-create-parent-id");
    if (create === "item" && itemLoc) goCreate("item", { itemLocationId: itemLoc });
    else if (create === "location" && locParent) goCreate("location", { locationParentId: locParent });
    else goCreate(create);
    return true;
  }
  const cmdAction = btn.getAttribute("data-cmd-action");
  if (cmdAction) {
    runCmdAction(cmdAction);
    return true;
  }
  const href = btn.getAttribute("data-href");
  if (href) {
    goHref(href);
    return true;
  }
  return false;
}

function activateSelected() {
  const items = visibleItems();
  const el = items[selectedIdx.value];
  if (!el) return;
  void handleCommandButton(el);
}

function onGlobalKeydown(e: KeyboardEvent) {
  if (e.key === "Escape" && dialog.value?.open && itemSearchActionsOpen.value) {
    e.preventDefault();
    e.stopPropagation();
    closeItemSearchActionsMenu();
    return;
  }
  const itemActionsChord =
    (e.metaKey || e.ctrlKey) &&
    e.shiftKey &&
    !e.altKey &&
    (e.key === "k" || e.key === "K") &&
    !e.repeat;
  if (itemActionsChord && dialog.value?.open && getSelectedSearchHitEl()) {
    e.preventDefault();
    e.stopPropagation();
    toggleItemSearchActionsMenu();
    return;
  }
  const cmdk =
    (e.metaKey || e.ctrlKey) && !e.shiftKey && !e.altKey && (e.key === "k" || e.key === "K") && !e.repeat;
  if (!cmdk) return;
  e.preventDefault();
  if (dialog.value?.open) closePalette();
  else openPalette();
}

function onDialogCancel(e: Event) {
  e.preventDefault();
  if (itemSearchActionsOpen.value) {
    closeItemSearchActionsMenu();
    return;
  }
  closePalette();
}

function onDialogClose() {
  closeItemSearchActionsMenu();
  detachItemSearchActionsListeners();
  clearTimeout(debounceTimer);
  if (fetchAbort) fetchAbort.abort();
  triggerBtn.value?.setAttribute("aria-expanded", "false");
  const lf = lastFocus as HTMLElement | null;
  if (lf && typeof lf.focus === "function") {
    try {
      lf.focus();
    } catch {
      /* ignore */
    }
  }
}

function input_atEnd() {
  const el = inputEl.value;
  return !!el && el.selectionStart === el.value.length && el.selectionEnd === el.value.length;
}

function onInputKeydown(e: KeyboardEvent) {
  if (e.key === "ArrowDown") {
    e.preventDefault();
    const n = visibleItems().length;
    if (n) selectedIdx.value = (selectedIdx.value + 1) % n;
    clampSelection();
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    const m = visibleItems().length;
    if (m) selectedIdx.value = (selectedIdx.value - 1 + m) % m;
    clampSelection();
  } else if (e.key === "Enter") {
    e.preventDefault();
    activateSelected();
  } else if (e.key === "ArrowRight" && getSelectedSearchHitEl() && input_atEnd()) {
    e.preventDefault();
    toggleItemSearchActionsMenu();
  }
}

function onBodyClick(e: MouseEvent) {
  const btn = (e.target as HTMLElement)?.closest?.(
    "[data-href], [data-create], [data-cmd-action], [data-clipboard], [data-external-href], [data-download-url]",
  ) as HTMLElement | null;
  if (!btn || !dialog.value?.contains(btn)) return;
  if (!btn.hasAttribute("data-cmd-static") && !btn.hasAttribute("data-cmd-search-hit") && btn.id !== "fx-command-open-search")
    return;
  e.preventDefault();
  void handleCommandButton(btn);
}

function onBodyMousemove(e: MouseEvent) {
  const btn = (e.target as HTMLElement)?.closest?.(
    "[data-href], [data-create], [data-cmd-action], [data-clipboard], [data-external-href], [data-download-url]",
  ) as HTMLElement | null;
  if (!btn || !dialog.value?.contains(btn)) return;
  const items = visibleItems();
  const idx = items.indexOf(btn as HTMLElement);
  if (idx >= 0) {
    selectedIdx.value = idx;
    setActive(items);
  }
}

onMounted(() => {
  document.addEventListener("keydown", onGlobalKeydown, true);
});
watch(commandPaletteRequests, () => openPalette());
onUnmounted(() => {
  document.removeEventListener("keydown", onGlobalKeydown, true);
  detachItemSearchActionsListeners();
});

watch(itemSearchActionsOpen, async (isOpen) => {
  if (isOpen) {
    await nextTick();
    updateItemSearchActionsMenuPosition();
    window.addEventListener("scroll", updateItemSearchActionsMenuPosition, true);
    window.addEventListener("resize", updateItemSearchActionsMenuPosition);
    document.addEventListener("pointerdown", onItemSearchActionsPointerDown, true);
    await nextTick();
    updateItemSearchActionsMenuPosition();
    const panel = searchHitActionsPanelRef.value;
    panel?.querySelector<HTMLButtonElement>("button.fx-cmd-search-hit-menu-item")?.focus();
  } else {
    detachItemSearchActionsListeners();
    await nextTick();
    if (dialog.value?.open) inputEl.value?.focus();
  }
});

watch(q, () => scheduleSearch());

const openSearchQText = computed(() =>
  norm(q.value).length > 0 ? t("cpUi.openSearchFor", { q: q.value.trim() }) : "",
);

const inputPlaceholder = computed(() =>
  route.path === "/items" ? t("cpUi.placeholderFilter") : t("cpUi.placeholderSearch"),
);

const contextCommands = computed(() => {
  void locale.value;
  return buildContextCommands(
    route,
    {
      isAdmin: isAdmin.value,
      canEditItems: canEditItems.value,
      canEditLocations: canEditLocations.value,
      canEditLabels: canEditLabels.value,
      itemDetail: itemDetailHandlers.value,
      locationDetail: locationDetailHandlers.value,
    },
    t,
  );
});

type CreateKind = "item" | "location" | "label";

const createKindMeta = computed((): Record<CreateKind, { label: string; keywords: string }> => ({
  item: {
    label: t("cpUi.newItem"),
    keywords: allLocalesSearchBlob(["cpUi.newItemKw", "cpUi.newItem"]),
  },
  location: {
    label: t("cpUi.newLocation"),
    keywords: allLocalesSearchBlob(["cpUi.newLocationKw", "cpUi.newLocation"]),
  },
  label: {
    label: t("cpUi.newLabel"),
    keywords: allLocalesSearchBlob(["cpUi.newLabelKw", "cpUi.newLabel"]),
  },
}));

const DEFAULT_CREATE_ORDER: CreateKind[] = ["item", "location", "label"];

const createCommandOrder = computed((): CreateKind[] => {
  const path = route.path;
  if (path === "/locations" || path.startsWith("/locations/")) {
    return ["location", "item", "label"];
  }
  if (path === "/items" || path.startsWith("/items/")) {
    return ["item", "location", "label"];
  }
  if (path.startsWith("/settings/labels")) {
    return ["label", "item", "location"];
  }
  return DEFAULT_CREATE_ORDER;
});

const createCommands = computed(() =>
  createCommandOrder.value
    .map((kind) => ({
      kind,
      ...createKindMeta.value[kind],
    }))
    .filter((row) => {
      if (row.kind === "item") return canEditItems.value;
      if (row.kind === "location") return canEditLocations.value;
      if (row.kind === "label") return canEditLabels.value;
      return false;
    }),
);

type GoRow = { href: string; icon: FxIconName; kw: string; label: string };
const goRows = computed((): GoRow[] => [
  { href: "/", icon: "home", kw: GO_TO_CMD_KW.home, label: t("cpUi.goHome") },
  { href: "/locations", icon: "mapPin", kw: GO_TO_CMD_KW.locations, label: t("cpUi.goLocations") },
  { href: "/items", icon: "cube", kw: GO_TO_CMD_KW.items, label: t("cpUi.goItems") },
  { href: "/settings/labels", icon: "tag", kw: GO_TO_CMD_KW.labels, label: t("cpUi.goLabels") },
  { href: "/items?q=", icon: "magnifyingGlass", kw: GO_TO_CMD_KW.search, label: t("cpUi.goSearch") },
  ...(isAdmin.value
    ? ([
        { href: "/settings/members", icon: "users", kw: GO_TO_CMD_KW.adminUsers, label: t("cpUi.goAdminUsers") },
        { href: "/settings/general", icon: "gear", kw: GO_TO_CMD_KW.adminSettings, label: t("cpUi.goAdminSettings") },
        { href: "/settings/templates", icon: "gear", kw: GO_TO_CMD_KW.adminTemplates, label: t("cpUi.goAdminTemplates") },
        { href: "/tools", icon: "qr", kw: GO_TO_CMD_KW.toolsLabelGenerator, label: t("cpUi.goToolsLabelGenerator") },
      ] as GoRow[])
    : []),
  { href: "/settings/account", icon: "users", kw: GO_TO_CMD_KW.profile, label: t("cpUi.goProfile") },
]);

const themeLabel = computed(() => (isDark.value ? t("palette.themeLight") : t("palette.themeDark")));

function onMoved() {
  moveTarget.value = null;
  toast.success(t("palette.moved"));
}
</script>

<template>
  <dialog
    id="fx-command-dialog"
    ref="dialog"
    class="fx-command-dialog mx-auto w-[calc(100vw-1.5rem)] max-w-[680px] border-0 bg-transparent p-0 sm:w-[calc(100vw-2rem)]"
    style="margin-top: min(96px, 8vh)"
    aria-labelledby="fx-command-title"
    @cancel="onDialogCancel"
    @close="onDialogClose"
  >
    <div class="fx-command-panel fx-command-glass">
      <h2 id="fx-command-title" class="sr-only">{{ $t("cpUi.title") }}</h2>
      <label for="fx-command-input" class="cp-input">
        <FxSvg name="magnifyingGlass" class="cp-ic" aria-hidden="true" />
        <input
          id="fx-command-input"
          ref="inputEl"
          v-model="q"
          type="text"
          role="combobox"
          aria-expanded="true"
          aria-controls="fx-command-body"
          enterkeyhint="search"
          autocomplete="off"
          autocorrect="off"
          spellcheck="false"
          :placeholder="inputPlaceholder"
          @keydown="onInputKeydown"
        />
        <span class="kbd" aria-hidden="true">esc</span>
      </label>
      <div id="fx-command-body" class="cp-body" @click="onBodyClick" @mousemove="onBodyMousemove">
        <div id="fx-command-search-wrap" data-fx-cmd-group="results" :class="{ hidden: !showResultsWrap }">
          <p class="pg">{{ $t("palette.items") }}</p>
          <div id="fx-command-search-results" role="listbox" :aria-label="$t('cpUi.matchingItems')" :aria-busy="commandSearchLoading && norm(q).length > 0">
            <template v-if="commandSearchLoading && norm(q).length > 0">
              <div v-for="n in 3" :key="'cmd-sk-' + n" class="pr" aria-hidden="true">
                <span class="thumb skel"></span>
                <span style="flex: 1"><span class="skel" style="display: block; height: 14px; width: 40%; border-radius: 4px"></span></span>
              </div>
            </template>
            <template v-else>
              <button
                v-for="it in searchItems"
                :key="it.id"
                type="button"
                role="option"
                data-cmd-search-hit
                :data-href="'/items/' + it.id"
                class="pr"
              >
                <span class="thumb" :class="colorClass(it.id)"><FxSvg name="cube" aria-hidden="true" /></span>
                <span class="cp-main">
                  <span class="cp-name">{{ it.name }}</span>
                  <span class="mut cp-sub">{{ it.location_name }}</span>
                </span>
                <span class="cp-hints">
                  <span class="mut cp-sel">{{ $t("palette.open") }}</span><span class="kbd cp-sel">↵</span>
                  <span class="mut cp-sel" style="margin-left: 6px">{{ $t("palette.actions") }}</span><span class="kbd cp-sel">→</span>
                  <span class="id cp-unsel">{{ it.id }}</span>
                </span>
              </button>
            </template>
          </div>
          <template v-if="searchLocs.length && !(commandSearchLoading && norm(q).length > 0)">
            <p class="pg">{{ $t("palette.places") }}</p>
            <div role="listbox" :aria-label="$t('palette.places')">
              <button v-for="l in searchLocs" :key="l.id" type="button" role="option" data-cmd-search-hit :data-href="'/locations/' + l.id" class="pr">
                <PlaceIcon :name="l.icon" class="cp-ic" style="margin: 0 7px" />
                <span class="cp-main">
                  <span class="cp-name">{{ l.name }} <span class="mut" style="font-weight: 400">{{ l.path }}</span></span>
                </span>
                <span class="mut cp-sub">{{ $t("palette.itemCount", { n: l.item_count }) }}</span>
              </button>
            </div>
          </template>
          <button
            id="fx-command-open-search"
            type="button"
            class="pr"
            :class="{ hidden: !norm(q) || cmdOnly }"
            :data-href="'/items?q=' + encodeURIComponent(q.trim())"
          >
            <FxSvg name="magnifyingGlass" class="cp-ic" aria-hidden="true" style="margin: 0 7px" />
            <span class="cp-main"><span class="cp-name">{{ $t("cpUi.openFullSearch") }}</span><span id="fx-command-open-search-q" class="mut cp-sub">{{ openSearchQText }}</span></span>
          </button>
        </div>

        <div v-if="contextCommands.length" data-fx-cmd-group="context">
          <p class="pg">{{ $t("cpUi.onPage") }}</p>
          <div role="listbox" :aria-label="$t('cpUi.onPageAria')">
            <button
              v-for="cmd in contextCommands"
              :key="cmd.id"
              type="button"
              role="option"
              data-cmd-static
              :data-keywords="cmd.keywords"
              :data-href="cmd.href"
              :data-cmd-action="cmd.action"
              :data-clipboard="cmd.clipboard"
              :data-external-href="cmd.externalHref"
              :data-download-url="cmd.downloadUrl"
              :data-download-filename="cmd.downloadFilename"
              :data-create="cmd.createPreset?.kind"
              :data-create-location-id="cmd.createPreset?.locationId"
              class="pr"
            >
              <FxSvg :name="cmd.icon" class="cp-ic" aria-hidden="true" style="margin: 0 7px" />
              <span class="cp-main"><span class="cp-name" style="font-weight: 500">{{ cmd.label }}</span></span>
            </button>
          </div>
        </div>
        <div v-if="createCommands.length" data-fx-cmd-group="create">
          <p class="pg">{{ $t("cpUi.create") }}</p>
          <div role="listbox" :aria-label="$t('cpUi.createAria')">
            <button v-for="row in createCommands" :key="row.kind" type="button" role="option" data-cmd-static :data-create="row.kind" :data-keywords="row.keywords" class="pr">
              <FxSvg name="plus" class="cp-ic" aria-hidden="true" style="margin: 0 7px" />
              <span class="cp-main"><span class="cp-name" style="font-weight: 500">{{ row.label }}</span></span>
            </button>
          </div>
        </div>
        <div data-fx-cmd-group="go">
          <p class="pg">{{ $t("palette.commands") }}</p>
          <div role="listbox" :aria-label="$t('cpUi.pagesAria')">
            <button v-for="r in goRows" :key="r.href" type="button" role="option" data-cmd-static :data-href="r.href" :data-keywords="r.kw" class="pr">
              <FxSvg :name="r.icon" class="cp-ic" aria-hidden="true" style="margin: 0 7px" />
              <span class="cp-main"><span class="cp-name" style="font-weight: 500">{{ r.label }}</span></span>
            </button>
            <button type="button" role="option" data-cmd-static data-cmd-action="theme:toggle" :data-keywords="$t('palette.themeKw')" class="pr">
              <FxIcon name="contrast" class="cp-ic" aria-hidden="true" style="margin: 0 7px" />
              <span class="cp-main"><span class="cp-name" style="font-weight: 500">{{ themeLabel }}</span></span>
            </button>
          </div>
        </div>
      </div>
      <div class="cp-foot">
        <span><span class="kbd">↑</span> <span class="kbd">↓</span> {{ $t("palette.choose") }}</span>
        <span><span class="kbd">↵</span> {{ $t("palette.open") }}</span>
        <span><span class="kbd">→</span> {{ $t("palette.actions") }}</span>
        <span style="margin-left: auto">{{ $t("palette.tip") }}</span>
      </div>
    </div>
    <div
      v-if="itemSearchActionsOpen && itemSearchActionsTarget"
      :id="itemSearchActionsMenuId"
      ref="searchHitActionsPanelRef"
      role="menu"
      :aria-label="$t('palette.actionsFor', { name: itemSearchActionsTarget.name })"
      class="panel fixed z-[60] cp-menu"
      :style="{ top: itemSearchHitMenuStyle.top, left: itemSearchHitMenuStyle.left }"
      @keydown="onSearchHitActionsMenuKeydown"
    >
      <button v-if="canEditItems" type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi" @click="runSearchHitMove"><FxIcon name="arrowRight" :size="16" />{{ $t("palette.move") }}</button>
      <button type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi" @click="runSearchHitPrint"><FxIcon name="print" :size="16" />{{ $t("palette.print") }}</button>
      <button v-if="canEditItems" type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi" @click="runSearchHitEdit"><FxIcon name="edit" :size="16" />{{ $t("palette.edit") }}</button>
      <div class="cp-menu-sep" role="separator"></div>
      <button type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi" @click="runSearchHitCopyId"><FxIcon name="copy" :size="16" />{{ $t("palette.copyId") }}</button>
      <button type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi" @click="runSearchHitCopyLink"><FxIcon name="link" :size="16" />{{ $t("cp.ctx_item_copy_link_l") }}</button>
      <button type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi" @click="runSearchHitDownloadQr"><FxIcon name="qr" :size="16" />{{ $t("cp.ctx_item_qr_dl_l") }}</button>
      <template v-if="canEditItems">
        <div class="cp-menu-sep" role="separator"></div>
        <button type="button" role="menuitem" class="btn ghost fx-cmd-search-hit-menu-item cp-mi cp-mi--danger" @click="runSearchHitDelete"><FxIcon name="trash" :size="16" />{{ $t("cp.ctx_item_delete_l") }}</button>
      </template>
    </div>
  </dialog>
  <MoveDialog
    v-if="moveTarget"
    :item-ids="[moveTarget.id]"
    :item-names="[moveTarget.name]"
    @close="moveTarget = null"
    @moved="onMoved"
  />
  <button
    id="fx-command-trigger"
    ref="triggerBtn"
    type="button"
    class="fx-command-fab"
    :aria-label="$t('cpUi.openCommandPalette')"
    aria-haspopup="dialog"
    aria-controls="fx-command-dialog"
    aria-expanded="false"
    aria-keyshortcuts="Meta+K Control+K"
    @click="openPalette"
  >
    <FxSvg name="magnifyingGlass" class="h-4 w-4 shrink-0" aria-hidden="true" />
    <span>{{ $t("palette.pill") }}</span>
    <kbd class="kbd pointer-events-none" :title="$t('cpUi.keyboardShortcut')">{{ modLabel }}K</kbd>
  </button>
</template>

<style scoped>
/* Floating search pill: always visible so every page shows the palette exists. Fixed, so it never takes layout space. */
.fx-command-fab {
  position: fixed; z-index: 45; left: 50%; transform: translateX(-50%);
  bottom: max(24px, calc(env(safe-area-inset-bottom, 0px) + 16px));
  display: inline-flex; align-items: center; gap: 8px; height: 40px; padding: 0 8px 0 14px;
  border: 1px solid var(--line); border-radius: 999px; background: var(--surface); color: var(--ink-2);
  font: inherit; font-size: 14px; font-weight: 500; cursor: pointer; box-shadow: var(--sh-2);
  transition: box-shadow 0.15s, border-color 0.15s;
}
.fx-command-fab:hover { border-color: var(--line-hover); color: var(--ink); box-shadow: var(--shadow); }
.fx-command-fab:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
/* Centre over the content column, not the whole window, when the sidebar is shown. */
@media (min-width: 640px) { .fx-command-fab { left: calc(50% + 110px); } }
/* Phones: sit above the bottom tab bar. */
@media (max-width: 639px) { .fx-command-fab { bottom: calc(var(--tabbar-h, 96px) + env(safe-area-inset-bottom, 0px) + 12px); } }
@media print { .fx-command-fab { display: none; } }
.fx-command-dialog::backdrop { background: var(--scrim); }
.fx-command-panel { display: flex; flex-direction: column; max-height: min(640px, 80vh); background: var(--surface); color: var(--ink); border-radius: 16px; box-shadow: var(--shadow); overflow: hidden; transition: opacity 0.12s; }
.fx-command-dialog--closing .fx-command-panel { opacity: 0; }
/* flex: none, otherwise the long result list squeezes the input row in the column layout. */
.cp-input { flex: none; display: flex; align-items: center; gap: 12px; height: 56px; padding: 0 18px; border-bottom: 1px solid var(--line-2); }
.cp-input input { flex: 1; min-width: 0; height: 100%; border: 0; outline: 0; background: transparent; font-size: 16px; color: var(--ink); }
.cp-ic { width: 20px; height: 20px; color: var(--muted); flex: none; }
.cp-body { flex: 1; min-height: 0; overflow-y: auto; overscroll-behavior: contain; padding: 6px 8px 8px; }
.pg { margin: 10px 12px 4px; font-size: 13px; font-weight: 600; color: var(--muted); }
.pr { display: flex; align-items: center; gap: 12px; width: 100%; min-height: 44px; padding: 0 12px; border-radius: 8px; text-align: left; outline: none; }
.pr .thumb { width: 34px; height: 34px; border-radius: 5px; flex: none; }
.pr .thumb svg { width: 17px; height: 17px; }
.pr:focus-visible { box-shadow: inset 0 0 0 2px var(--accent); }
.pr.fx-command-item-active { background: var(--accent-soft); }
.cp-main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.cp-name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--ink); }
.cp-sub { font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cp-hints { display: flex; gap: 6px; align-items: center; flex: none; }
.cp-sel { display: none; font-size: 13px; }
.cp-hints .kbd.cp-sel { font-size: 12px; }
.fx-command-item-active .cp-sel { display: inline; }
.fx-command-item-active .cp-unsel { display: none; }
.cp-foot { flex: none; display: flex; flex-wrap: wrap; gap: 16px; padding: 10px 18px; border-top: 1px solid var(--line-2); background: var(--surface-2); font-size: 13px; color: var(--muted); }
/* Actions menu: sized to its longest label, small gap between options. */
.cp-menu { display: flex; flex-direction: column; gap: 2px; width: max-content; min-width: 220px; max-width: min(340px, calc(100vw - 24px)); padding: 6px; box-shadow: var(--shadow); }
.cp-menu-sep { height: 1px; margin: 4px 6px; background: var(--line-2); }
.cp-mi { width: 100%; justify-content: flex-start; gap: 10px; white-space: nowrap; }
.cp-mi :deep(svg) { flex: none; color: var(--muted); }
.cp-mi:focus-visible, .cp-mi:hover { background: var(--sunken); }
.cp-mi--danger, .cp-mi--danger :deep(svg) { color: var(--danger-text); }
.hidden { display: none; }
@media (max-width: 640px) { .cp-hints, .cp-foot span:nth-child(n + 2) { display: none; } }
</style>
