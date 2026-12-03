<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import type { LocationQuery } from "vue-router";
import { useI18n } from "vue-i18n";
import { api } from "../api";
import { useSession } from "../session";
import { PERM_ITEMS_WRITE } from "../permissions";
import { useCreateModals } from "../composables/useCreateModals";
import { readItemsViewMode, writeItemsViewMode } from "../composables/itemsViewMode";
import { toast } from "../composables/useToast";
import { locationChain, locationRows, pathText, type LocationNode } from "../utils/locationTree";
import { colorClass } from "../utils/colorClass";
import { bcp47ForUiLocale, type SupportedLocale } from "../locale/constants";
import FxIcon from "../components/FxIcon.vue";
import FxAlert from "../components/primitives/FxAlert.vue";
import FxDropdownMenu from "../components/primitives/FxDropdownMenu.vue";
import FxDropdownItem from "../components/primitives/FxDropdownItem.vue";
import MoveDialog from "../components/MoveDialog.vue";
import NiimbotPrintModal from "../components/NiimbotPrintModal.vue";
import type { NiimbotLabel } from "../utils/niimbot";

type Entry = {
  ID: string;
  Name: string;
  LocationID: string;
  TemplateType: string;
  UpdatedAt: string;
  location_name: string;
  location_path: { ID: string; Name: string }[];
  labels: { id: string; name: string; color: string }[];
  template_name: string;
  has_photo: boolean;
};
type Label = { ID: string; Name: string; Color: string };
type ColKey = "id" | "place" | "labels" | "template" | "updated";

const PAGE_SIZE = 50;
const route = useRoute();
const router = useRouter();
const { t, locale } = useI18n();
const { isAdmin, can } = useSession();
const canWrite = computed(() => isAdmin.value || can(PERM_ITEMS_WRITE));
const { openCreateItem } = useCreateModals();
const dateLocale = computed(() => bcp47ForUiLocale(locale.value as SupportedLocale));

// ---- URL state ----
const str = (v: unknown) => (typeof v === "string" ? v : "");
const qp = computed(() => {
  const x = route.query;
  const q = str(x.q);
  const sortRaw = str(x.sort);
  const sort = ["name", "updated", "id"].includes(sortRaw) ? sortRaw : q ? "" : "updated";
  return {
    q,
    labels: ([] as unknown[]).concat(x.label ?? []).filter((v): v is string => typeof v === "string" && v !== ""),
    location: str(x.location_id),
    template: str(x.template),
    photo: str(x.has_photo) === "1" || str(x.has_photo) === "0" ? str(x.has_photo) : "",
    changed: ["today", "7", "30"].includes(str(x.changed)) ? str(x.changed) : "",
    sort,
    order: str(x.order) === "asc" || str(x.order) === "desc" ? str(x.order) : sort === "name" || sort === "id" ? "asc" : "desc",
    page: Math.max(1, parseInt(str(x.page), 10) || 1),
    view: str(x.view) === "gallery" || str(x.view) === "table" ? str(x.view) : readItemsViewMode("page_items") === "gallery" ? "gallery" : "table",
  };
});
const filtersActive = computed(() => !!(qp.value.labels.length || qp.value.location || qp.value.template || qp.value.photo || qp.value.changed));

function setQuery(patch: Record<string, string | string[] | undefined>, opts: { replace?: boolean; keepPage?: boolean } = {}) {
  const next: LocationQuery = { ...route.query };
  if (!opts.keepPage) delete next.page;
  for (const [k, v] of Object.entries(patch)) {
    if (v === undefined || v === "" || (Array.isArray(v) && !v.length)) delete next[k];
    else next[k] = v;
  }
  void (opts.replace ? router.replace({ query: next }) : router.push({ query: next }));
}

function setView(v: "table" | "gallery") {
  writeItemsViewMode("page_items", v === "gallery" ? "gallery" : "list");
  setQuery({ view: v }, { replace: true, keepPage: true });
}
function resetAll() {
  void router.push({ query: { ...(route.query.view ? { view: route.query.view } : {}) } });
}
function toggleLabel(id: string) {
  const cur = qp.value.labels;
  setQuery({ label: cur.includes(id) ? cur.filter((l) => l !== id) : [...cur, id] });
}
function sortBy(key: string) {
  const { sort, order } = qp.value;
  if (sort === key) setQuery({ sort: key, order: order === "asc" ? "desc" : "asc" });
  else setQuery({ sort: key, order: key === "updated" ? "desc" : "asc" });
}
const ariaSort = (key: string) => (qp.value.sort === key ? (qp.value.order === "asc" ? "ascending" : "descending") : "none");

// ---- search box (debounced into the URL) ----
const qInput = ref(qp.value.q);
let debounce: ReturnType<typeof setTimeout>;
watch(qInput, (v) => {
  clearTimeout(debounce);
  debounce = setTimeout(() => {
    if (v.trim() !== qp.value.q) setQuery({ q: v.trim() }, { replace: true });
  }, 300);
});
watch(
  () => qp.value.q,
  (v) => {
    if (v !== qInput.value.trim()) qInput.value = v;
  },
);
onUnmounted(() => clearTimeout(debounce));

// ---- lookup data ----
const tree = ref<LocationNode[]>([]);
const allLabels = ref<Label[]>([]);
const templates = ref<{ ID: string; DisplayName: string }[]>([]);
onMounted(async () => {
  const [loc, lb, tp] = await Promise.allSettled([
    api<{ tree: LocationNode[] | null }>("/api/locations"),
    api<{ label_rows: { label: Label }[] }>("/api/labels"),
    api<{ templates?: { ID: string; DisplayName: string }[] }>("/api/items/new"),
  ]);
  if (loc.status === "fulfilled") tree.value = loc.value.tree ?? [];
  if (lb.status === "fulfilled") allLabels.value = (lb.value.label_rows ?? []).map((r) => r.label);
  // Needs items.write; without it the Vorlage filter is simply hidden.
  if (tp.status === "fulfilled") templates.value = tp.value.templates ?? [];
});
const allPlaceIds = computed(() => {
  const ids = new Set<string>();
  const walk = (ns: LocationNode[]) => ns.forEach((n) => (ids.add(n.ID), walk(n.children)));
  walk(tree.value);
  return ids;
});
const placeRows = computed(() => locationRows(tree.value, allPlaceIds.value));
const placeName = computed(() => locationChain(tree.value, qp.value.location).at(-1)?.Name ?? "");
const templateName = computed(() => templates.value.find((x) => x.ID === qp.value.template)?.DisplayName ?? qp.value.template);

// ---- items ----
const items = ref<Entry[]>([]);
const total = ref(0);
const loading = ref(true);
const error = ref("");
let seq = 0;

async function load() {
  const my = ++seq;
  const p = qp.value;
  const sp = new URLSearchParams();
  if (p.q) sp.set("q", p.q);
  p.labels.forEach((l) => sp.append("label", l));
  if (p.location) (sp.set("location_id", p.location), sp.set("recursive", "1"));
  if (p.template) sp.set("template", p.template);
  if (p.photo) sp.set("has_photo", p.photo);
  if (p.changed === "today") sp.set("updated_since", new Date(new Date().setHours(0, 0, 0, 0)).toISOString());
  else if (p.changed) sp.set("updated_since", p.changed);
  if (p.sort) (sp.set("sort", p.sort), sp.set("order", p.order));
  sp.set("limit", String(PAGE_SIZE));
  sp.set("offset", String((p.page - 1) * PAGE_SIZE));
  loading.value = true;
  error.value = "";
  try {
    const r = await api<{ items: Entry[]; total: number }>("/api/items?" + sp.toString());
    if (my !== seq) return;
    items.value = r.items ?? [];
    total.value = r.total;
  } catch (e) {
    if (my !== seq) return;
    items.value = [];
    total.value = 0;
    error.value = (e as Error).message || t("items.loadFailed");
  } finally {
    if (my === seq) loading.value = false;
  }
}
// Everything but the view mode changes the result.
const fetchKey = computed(() => JSON.stringify({ ...qp.value, view: "" }));
watch(fetchKey, () => void load(), { immediate: true });

const pages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)));
const from = computed(() => (qp.value.page - 1) * PAGE_SIZE + 1);
const to = computed(() => (qp.value.page - 1) * PAGE_SIZE + items.value.length);
function goPage(n: number) {
  setQuery({ page: n > 1 ? String(n) : undefined }, { keepPage: true });
  window.scrollTo({ top: 0 });
}

// ---- columns ----
const COLS_KEY = "findus_items_cols";
const colDefs: { key: ColKey; label: string }[] = [
  { key: "id", label: "items.colId" },
  { key: "place", label: "items.colPlace" },
  { key: "labels", label: "items.colLabels" },
  { key: "template", label: "items.colTemplate" },
  { key: "updated", label: "items.colUpdated" },
];
const cols = ref<Record<ColKey, boolean>>({ id: true, place: true, labels: true, template: true, updated: true });
try {
  Object.assign(cols.value, JSON.parse(localStorage.getItem(COLS_KEY) ?? "{}"));
} catch {
  /* defaults */
}
function toggleCol(k: ColKey, e: Event) {
  e.preventDefault(); // keep the menu open
  cols.value[k] = !cols.value[k];
  try {
    localStorage.setItem(COLS_KEY, JSON.stringify(cols.value));
  } catch {
    /* not remembered */
  }
}

// ---- selection ----
const selected = ref(new Map<string, string>()); // id -> name
const allOnPage = computed(() => items.value.length > 0 && items.value.every((i) => selected.value.has(i.ID)));
function toggleSel(it: Entry) {
  const m = new Map(selected.value);
  if (!m.delete(it.ID)) m.set(it.ID, it.Name);
  selected.value = m;
}
function toggleAll() {
  const m = new Map(selected.value);
  if (allOnPage.value) items.value.forEach((i) => m.delete(i.ID));
  else items.value.forEach((i) => m.set(i.ID, i.Name));
  selected.value = m;
}
const clearSel = () => (selected.value = new Map());

// ---- move / print ----
const moveIds = ref<string[] | null>(null);
const moveNames = computed(() => (moveIds.value ?? []).map((id) => selected.value.get(id) ?? items.value.find((i) => i.ID === id)?.Name ?? ""));
function moveOne(it: Entry) {
  selected.value = new Map(selected.value).set(it.ID, it.Name);
  moveIds.value = [it.ID];
}
function onMoved(p: { locationName: string; moved: number }) {
  moveIds.value = null;
  clearSel();
  toast.success(t("items.movedToast", { n: p.moved, name: p.locationName }));
  void load();
}
const printLoad = ref<(() => Promise<NiimbotLabel[]>) | null>(null);
function printIds(entries: { id: string; name: string }[]) {
  printLoad.value = async () => entries.map((e) => ({ qrUrl: `/items/${e.id}/qr.png?px=1`, title: e.name, subtitle: e.id }));
}

// ---- display helpers ----
const pathOf = (it: Entry) => pathText(it.location_path) || it.location_name;
function when(iso: string) {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const day = (x: Date) => Math.floor(new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime() / 864e5);
  const diff = day(new Date()) - day(d);
  if (diff === 0) return t("items.today");
  if (diff === 1) return t("items.yesterday");
  const sameYear = d.getFullYear() === new Date().getFullYear();
  return d.toLocaleDateString(dateLocale.value, { day: "numeric", month: "short", ...(sameYear ? {} : { year: "numeric" }) });
}

// ---- "Meintest du": nearest label or place name (edit distance <= 2) ----
function dist(a: string, b: string) {
  let prev = Array.from({ length: b.length + 1 }, (_, i) => i);
  for (let i = 1; i <= a.length; i++) {
    const cur = [i];
    for (let j = 1; j <= b.length; j++) cur[j] = Math.min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
    prev = cur;
  }
  return prev[b.length];
}
const suggestion = computed(() => {
  const q = qp.value.q.toLowerCase();
  if (!q || items.value.length) return "";
  const names = [...allLabels.value.map((l) => l.Name), ...placeRows.value.map((r) => r.name)];
  let best = "";
  let bd = 3;
  for (const n of names) {
    const d = dist(q, n.toLowerCase());
    if (d < bd && d > 0) (best = n), (bd = d);
  }
  return best;
});
</script>

<template>
  <div class="wrap" style="max-width: 1180px; gap: 18px">
    <div class="flex flex-wrap items-end gap-3">
      <div class="flex-1">
        <h1 class="h1">{{ t("items.title") }}</h1>
        <p class="help mt-1" aria-live="polite">{{ loading && !items.length ? "" : t("items.count", { n: total }) }}</p>
      </div>
      <button v-if="canWrite" type="button" class="btn pri" @click="openCreateItem()">
        <FxIcon name="plus" />{{ t("items.newItem") }}
      </button>
    </div>

    <div class="panel flex flex-col gap-3 p-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <label for="iq" class="items-search">
          <FxIcon name="search" :size="18" style="color: var(--accent)" />
          <input id="iq" v-model="qInput" type="search" autocomplete="off" :placeholder="t('items.searchPlaceholder')" :aria-label="t('items.searchLabel')" />
        </label>
        <div class="seg" role="group" :aria-label="t('items.view')">
          <button type="button" class="inline-flex items-center gap-1.5" :aria-pressed="qp.view === 'table'" @click="setView('table')">
            <FxIcon name="list" :size="16" />{{ t("items.table") }}
          </button>
          <button type="button" class="inline-flex items-center gap-1.5" :aria-pressed="qp.view === 'gallery'" @click="setView('gallery')">
            <FxIcon name="grid" :size="16" />{{ t("items.gallery") }}
          </button>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <FxDropdownMenu align="start" content-class="max-h-80 overflow-y-auto">
          <template #trigger>
            <button type="button" class="fbtn" :class="{ set: qp.location }">
              {{ qp.location ? t("items.filterPlaceSet", { name: placeName }) : t("items.filterPlace") }}<FxIcon name="chevronDown" :size="14" stroke-width="2.2" />
            </button>
          </template>
          <FxDropdownItem @select="setQuery({ location_id: undefined })">{{ t("items.anyPlace") }}</FxDropdownItem>
          <FxDropdownItem v-for="r in placeRows" :key="r.id" @select="setQuery({ location_id: r.id })">
            <span :style="{ paddingLeft: r.depth * 12 + 'px' }">{{ r.name }}</span>
          </FxDropdownItem>
        </FxDropdownMenu>

        <FxDropdownMenu v-if="templates.length" align="start" content-class="max-h-80 overflow-y-auto">
          <template #trigger>
            <button type="button" class="fbtn" :class="{ set: qp.template }">
              {{ qp.template ? t("items.filterTemplateSet", { name: templateName }) : t("items.filterTemplate") }}<FxIcon name="chevronDown" :size="14" stroke-width="2.2" />
            </button>
          </template>
          <FxDropdownItem @select="setQuery({ template: undefined })">{{ t("items.anyTemplate") }}</FxDropdownItem>
          <FxDropdownItem v-for="tp in templates" :key="tp.ID" @select="setQuery({ template: tp.ID })">{{ tp.DisplayName }}</FxDropdownItem>
        </FxDropdownMenu>

        <FxDropdownMenu align="start">
          <template #trigger>
            <button type="button" class="fbtn" :class="{ set: qp.photo }">
              {{ qp.photo === "1" ? t("items.photoWith") : qp.photo === "0" ? t("items.photoWithout") : t("items.filterPhoto") }}<FxIcon name="chevronDown" :size="14" stroke-width="2.2" />
            </button>
          </template>
          <FxDropdownItem @select="setQuery({ has_photo: undefined })">{{ t("items.photoAny") }}</FxDropdownItem>
          <FxDropdownItem @select="setQuery({ has_photo: '1' })">{{ t("items.photoYes") }}</FxDropdownItem>
          <FxDropdownItem @select="setQuery({ has_photo: '0' })">{{ t("items.photoNo") }}</FxDropdownItem>
        </FxDropdownMenu>

        <FxDropdownMenu align="start">
          <template #trigger>
            <button type="button" class="fbtn" :class="{ set: qp.changed }">
              {{ t("items.filterChanged." + (qp.changed || "any")) }}<FxIcon name="chevronDown" :size="14" stroke-width="2.2" />
            </button>
          </template>
          <FxDropdownItem v-for="c in ['', 'today', '7', '30']" :key="c" @select="setQuery({ changed: c || undefined })">{{ t("items.changedOption." + (c || "any")) }}</FxDropdownItem>
        </FxDropdownMenu>

        <template v-if="allLabels.length">
          <span class="mx-1 h-[22px] w-px bg-line" aria-hidden="true"></span>
          <span class="mut">{{ t("items.labels") }}</span>
          <button
            v-for="l in allLabels"
            :key="l.ID"
            type="button"
            class="chip"
            :aria-pressed="qp.labels.includes(l.ID)"
            @click="toggleLabel(l.ID)"
          >
            <span class="dot" :style="{ color: l.Color }"></span>{{ l.Name }}
          </button>
        </template>
        <span class="flex-1"></span>
        <button type="button" class="btn ghost sm" @click="resetAll">{{ t("items.reset") }}</button>
      </div>
    </div>

    <FxAlert v-if="error" tone="danger">{{ error }}</FxAlert>

    <!-- loading -->
    <div v-if="loading && !items.length" class="panel" aria-busy="true" :aria-label="t('common.loadingAria')">
      <div v-for="n in 6" :key="n" class="row">
        <span class="skel" style="width: 40px; height: 40px"></span>
        <span class="flex flex-1 flex-col gap-2">
          <span class="skel" :style="{ width: 40 + ((n * 13) % 30) + '%', height: '12px' }"></span>
          <span class="skel" :style="{ width: 25 + ((n * 7) % 20) + '%', height: '10px' }"></span>
        </span>
      </div>
    </div>

    <!-- empty -->
    <div v-else-if="!items.length && !error" class="panel flex flex-col items-start gap-2.5 p-7">
      <template v-if="qp.q">
        <span class="text-sm font-semibold">{{ t("items.noMatchTitle", { q: qp.q }) }}</span>
        <span class="help">
          <template v-if="suggestion">
            {{ t("items.didYouMean") }}
            <RouterLink :to="{ path: '/items', query: { q: suggestion } }" style="color: var(--accent-text); font-weight: 600; text-decoration: underline">{{ suggestion }}</RouterLink>?
          </template>
          <template v-if="filtersActive"> {{ t("items.filtersActive") }}</template>
        </span>
        <div class="flex gap-2">
          <button v-if="filtersActive" type="button" class="btn sm" @click="setQuery({ label: undefined, location_id: undefined, template: undefined, has_photo: undefined, changed: undefined })">{{ t("items.removeFilters") }}</button>
          <button v-if="canWrite" type="button" class="btn sm" @click="openCreateItem()">{{ t("items.createNamed", { q: qp.q }) }}</button>
        </div>
      </template>
      <template v-else-if="filtersActive">
        <span class="text-sm font-semibold">{{ t("items.noMatchFilters") }}</span>
        <button type="button" class="btn sm" @click="resetAll">{{ t("items.resetFilters") }}</button>
      </template>
      <template v-else>
        <span class="text-sm font-semibold">{{ t("items.empty") }}</span>
        <button v-if="canWrite" type="button" class="btn pri sm" @click="openCreateItem()">{{ t("items.addFirst") }}</button>
      </template>
    </div>

    <!-- table -->
    <div v-else-if="qp.view === 'table'" class="panel" style="overflow: auto; max-height: 760px">
      <table class="dt">
        <thead>
          <tr>
            <th scope="col" style="width: 36px">
              <input type="checkbox" class="cb" :checked="allOnPage" :aria-label="t('items.selectAll')" @change="toggleAll" />
            </th>
            <th scope="col" :aria-sort="ariaSort('name')">
              <button type="button" :style="qp.sort === 'name' ? 'color: var(--accent-text)' : ''" @click="sortBy('name')">
                {{ t("items.colName") }}<FxIcon v-if="qp.sort === 'name'" :name="qp.order === 'asc' ? 'chevronUp' : 'chevronDown'" :size="12" :stroke-width="2.4" />
              </button>
            </th>
            <th v-if="cols.id" scope="col" :aria-sort="ariaSort('id')">
              <button type="button" :style="qp.sort === 'id' ? 'color: var(--accent-text)' : ''" @click="sortBy('id')">
                {{ t("items.colId") }}<FxIcon v-if="qp.sort === 'id'" :name="qp.order === 'asc' ? 'chevronUp' : 'chevronDown'" :size="12" :stroke-width="2.4" />
              </button>
            </th>
            <th v-if="cols.place" scope="col">{{ t("items.colPlace") }}</th>
            <th v-if="cols.labels" scope="col">{{ t("items.colLabels") }}</th>
            <th v-if="cols.template" scope="col">{{ t("items.colTemplate") }}</th>
            <th v-if="cols.updated" scope="col" :aria-sort="ariaSort('updated')">
              <button type="button" :style="qp.sort === 'updated' ? 'color: var(--accent-text)' : ''" @click="sortBy('updated')">
                {{ t("items.colUpdated") }}<FxIcon v-if="qp.sort === 'updated'" :name="qp.order === 'asc' ? 'chevronUp' : 'chevronDown'" :size="12" :stroke-width="2.4" />
              </button>
            </th>
            <th scope="col" style="width: 44px">
              <FxDropdownMenu>
                <template #trigger>
                  <button type="button" :aria-label="t('items.columns')"><FxIcon name="settings" :size="16" :stroke-width="2" /></button>
                </template>
                <FxDropdownItem v-for="c in colDefs" :key="c.key" @select="toggleCol(c.key, $event)">
                  <span class="inline-flex items-center gap-2"><input type="checkbox" class="cb" tabindex="-1" aria-hidden="true" :checked="cols[c.key]" />{{ t(c.label) }}</span>
                </FxDropdownItem>
              </FxDropdownMenu>
            </th>
          </tr>
        </thead>
        <tbody :aria-busy="loading">
          <tr v-for="it in items" :key="it.ID" :class="{ sel: selected.has(it.ID) }">
            <td><input type="checkbox" class="cb" :checked="selected.has(it.ID)" :aria-label="t('items.selectItem', { name: it.Name })" @change="toggleSel(it)" /></td>
            <td>
              <RouterLink :to="'/items/' + it.ID" class="flex items-center gap-2.5 font-semibold">
                <span class="thumb" :class="colorClass(it.ID)">
                  <img v-if="it.has_photo" :src="'/items/' + it.ID + '/photo?size=thumb'" alt="" loading="lazy" class="h-full w-full object-cover" />
                  <FxIcon v-else name="item" />
                </span>
                {{ it.Name }}
              </RouterLink>
            </td>
            <td v-if="cols.id"><span class="id">{{ it.ID }}</span></td>
            <td v-if="cols.place" class="mut">{{ pathOf(it) }}</td>
            <td v-if="cols.labels">
              <span class="flex flex-wrap gap-1">
                <span v-for="l in it.labels.slice(0, 2)" :key="l.id" class="lbl" style="height: 24px; font-size: 12px"><span class="dot" :style="{ color: l.color }"></span>{{ l.name }}</span>
                <span v-if="it.labels.length > 2" class="lbl" style="height: 24px; font-size: 12px">+{{ it.labels.length - 2 }}</span>
              </span>
            </td>
            <td v-if="cols.template" class="mut">{{ it.template_name || t("items.noTemplate") }}</td>
            <td v-if="cols.updated" class="mut whitespace-nowrap">{{ when(it.UpdatedAt) }}</td>
            <td>
              <FxDropdownMenu>
                <template #trigger>
                  <button type="button" class="btn ghost icon sm" style="width: 30px; height: 30px" :aria-label="t('items.rowActions', { name: it.Name })"><FxIcon name="more" :size="16" /></button>
                </template>
                <FxDropdownItem :to="'/items/' + it.ID">{{ t("items.open") }}</FxDropdownItem>
                <FxDropdownItem v-if="canWrite" :to="{ path: '/items/' + it.ID, query: { edit: '1' } }">{{ t("items.edit") }}</FxDropdownItem>
                <FxDropdownItem v-if="canWrite" @select="moveOne(it)">{{ t("items.move") }}</FxDropdownItem>
                <FxDropdownItem @select="printIds([{ id: it.ID, name: it.Name }])">{{ t("items.print") }}</FxDropdownItem>
              </FxDropdownMenu>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- gallery -->
    <div v-else class="grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-4 max-sm:grid-cols-2 max-sm:gap-3">
      <div v-for="it in items" :key="it.ID" class="gc relative" :class="{ 'gc-sel': selected.has(it.ID) }">
        <RouterLink :to="'/items/' + it.ID" class="flex flex-col">
          <span class="flex items-center justify-center overflow-hidden" :class="colorClass(it.ID)" style="aspect-ratio: 4 / 3">
            <img v-if="it.has_photo" :src="'/items/' + it.ID + '/photo?size=thumb'" alt="" loading="lazy" class="h-full w-full object-cover" />
            <FxIcon v-else name="item" :size="36" :stroke-width="1.3" />
          </span>
          <span class="flex flex-col gap-1.5 p-3">
            <span class="font-semibold leading-snug">{{ it.Name }}</span>
            <span class="mut" style="font-size: 13px">{{ pathOf(it) }}</span>
            <span class="mt-0.5 flex flex-wrap items-center gap-1.5">
              <span class="id">{{ it.ID }}</span>
              <span v-for="l in it.labels.slice(0, 1)" :key="l.id" class="lbl" style="height: 22px; font-size: 12px"><span class="dot" :style="{ color: l.color }"></span>{{ l.name }}</span>
            </span>
          </span>
        </RouterLink>
        <input type="checkbox" class="cb absolute left-2.5 top-2.5" :checked="selected.has(it.ID)" :aria-label="t('items.selectItem', { name: it.Name })" @change="toggleSel(it)" />
      </div>
    </div>

    <nav v-if="items.length" class="flex flex-wrap items-center gap-3" :aria-label="t('items.paging')">
      <span class="mut flex-1">{{ t("items.shown", { from, to, total }) }}</span>
      <template v-if="pages > 1">
        <button type="button" class="btn sm" :disabled="qp.page <= 1" @click="goPage(qp.page - 1)">{{ t("items.prev") }}</button>
        <span class="mut">{{ t("items.page", { page: qp.page, pages }) }}</span>
        <button type="button" class="btn sm" :disabled="qp.page >= pages" @click="goPage(qp.page + 1)">{{ t("items.next") }}</button>
      </template>
    </nav>

    <div
      v-if="selected.size"
      role="region"
      :aria-label="t('items.selectionBar')"
      class="sticky mx-auto flex flex-wrap items-center gap-2.5 rounded-[14px] py-2.5 pl-[18px] pr-2.5"
      style="bottom: 24px; max-width: 640px; width: 100%; background: var(--inverse); color: var(--inverse-ink); box-shadow: var(--shadow)"
    >
      <span class="flex-1 text-sm font-semibold">{{ t("items.selected", { n: selected.size }) }}</span>
      <button type="button" class="btn ghost" style="color: var(--inverse-ink)" @click="clearSel">{{ t("items.clearSelection") }}</button>
      <button type="button" class="btn" @click="printIds([...selected].map(([id, name]) => ({ id, name })))">{{ t("items.print") }}</button>
      <button v-if="canWrite" type="button" class="btn sun" @click="moveIds = [...selected.keys()]">{{ t("items.moveTo") }}</button>
    </div>

    <MoveDialog v-if="moveIds" :item-ids="moveIds" :item-names="moveNames" @close="moveIds = null" @moved="onMoved" />
    <NiimbotPrintModal v-if="printLoad" :load="printLoad" @close="printLoad = null" />
  </div>
</template>

<style scoped>
.items-search {
  flex: 1 1 320px;
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 14px;
  background: var(--surface);
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  box-shadow: inset 0 1px 2px rgba(20, 48, 44, 0.05);
}
.items-search:focus-within { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
.items-search input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; font-size: 14px; color: var(--ink); }
.dt { border-collapse: collapse; width: 100%; min-width: 900px; font-size: 14px; }
.dt th { position: sticky; top: 0; z-index: 1; background: var(--surface-2); text-align: left; font-size: 13px; font-weight: 600; color: var(--muted); padding: 10px 12px; border-bottom: 1px solid var(--line); }
.dt th button { border: 0; background: transparent; padding: 0; font: inherit; color: inherit; cursor: pointer; display: inline-flex; align-items: center; gap: 4px; }
.dt td { padding: 8px 12px; border-bottom: 1px solid var(--line-2); vertical-align: middle; }
.dt tbody tr:hover td { background: var(--surface-2); }
.dt tr.sel td { background: var(--accent-soft); }
.dt .thumb { width: 36px; height: 36px; border-radius: 8px; }
.dt .thumb svg { width: 18px; height: 18px; }
.gc { display: flex; flex-direction: column; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; overflow: hidden; box-shadow: var(--sh-1); }
.gc:hover { box-shadow: var(--sh-2); }
.gc-sel { border-color: var(--accent); box-shadow: 0 0 0 2px var(--accent-soft); }
.fbtn { display: inline-flex; align-items: center; gap: 6px; height: 30px; padding: 0 10px; border: 1px solid var(--line-strong); border-radius: 8px; background: var(--surface); font-size: 13px; font-weight: 500; color: var(--ink-2); cursor: pointer; box-shadow: var(--sh-1); }
.fbtn.set { border-color: var(--accent); background: var(--accent-soft); color: var(--accent-text); font-weight: 600; }
</style>
