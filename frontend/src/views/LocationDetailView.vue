<script setup lang="ts">
import { onMounted, onUnmounted, ref, computed, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { api, inventoryVersion, postJson } from "../api";
import { colorClass } from "../utils/colorClass";
import { confirmAlert } from "../composables/useAlertDialog";
import { toast } from "../composables/useToast";
import { useCreateModals } from "../composables/useCreateModals";
import { setLocationDetailCommandHandlers } from "../composables/useLocationDetailCommandBridge";
import { useSession } from "../session";
import { PERM_ITEMS_WRITE, PERM_LOCATIONS_WRITE } from "../permissions";
import { pathText, type LocationNode } from "../utils/locationTree";
import type { NiimbotLabel } from "../utils/niimbot";
import FxIcon from "../components/FxIcon.vue";
import PlaceIcon from "../components/PlaceIcon.vue";
import LocationIconPicker from "../components/LocationIconPicker.vue";
import FxSkeleton from "../components/primitives/FxSkeleton.vue";
import FxSkeletonList from "../components/primitives/FxSkeletonList.vue";
import FxDropdownMenu from "../components/primitives/FxDropdownMenu.vue";
import FxDropdownItem from "../components/primitives/FxDropdownItem.vue";
import MoveDialog from "../components/MoveDialog.vue";
import { openScan } from "../composables/useScan";
import NiimbotPrintModal from "../components/NiimbotPrintModal.vue";

type Location = { ID: string; Name: string; Description: string; Icon?: string; ParentID?: string | null };
type Crumb = { ID: string; Name: string; Icon?: string };
type Item = { ID: string; Name: string; LocationID: string; PhotoPath?: string | null; location_path?: Crumb[] };
type Group = { id: string; name: string; icon?: string; items: Item[] };

const route = useRoute();
const router = useRouter();
const { isAdmin, can } = useSession();
const canManageLocations = computed(() => isAdmin.value || can(PERM_LOCATIONS_WRITE));
const canWriteItems = computed(() => isAdmin.value || can(PERM_ITEMS_WRITE));
const { openCreateItem, openCreateLocation } = useCreateModals();
const { t } = useI18n();

const loc = ref<Location | null>(null);
const children = ref<Location[]>([]);
const items = ref<Item[]>([]);
const breadcrumb = ref<Crumb[]>([]);
const itemsFailed = ref(false);
const selected = ref(new Set<string>());
const moveIds = ref<string[] | null>(null);
const labelLoad = ref<(() => Promise<NiimbotLabel[]>) | null>(null);
const VIEW_KEY = "findus.locationView";
const view = ref<"grid" | "list">(readView());

function readView(): "grid" | "list" {
  try {
    const v = localStorage.getItem(VIEW_KEY);
    if (v === "grid" || v === "list") return v;
  } catch {
    /* storage unavailable */
  }
  return window.matchMedia("(max-width: 639px)").matches ? "list" : "grid";
}
function setView(v: "grid" | "list") {
  view.value = v;
  try {
    localStorage.setItem(VIEW_KEY, v);
  } catch {
    /* ignore */
  }
}

const id = computed(() => route.params.id as string);

// Groups: items directly here first, then one group per sub-location that holds items.
const groups = computed<Group[]>(() => {
  const map = new Map<string, Group>();
  const rel = (it: Item) => {
    const p = it.location_path ?? [];
    const i = p.findIndex((c) => c.ID === id.value);
    return pathText(p.slice(i + 1));
  };
  for (const it of items.value) {
    let g = map.get(it.LocationID);
    if (!g) {
      const direct = it.LocationID === id.value;
      g = { id: it.LocationID, name: direct ? t("locations.directIn", { name: loc.value?.Name ?? "" }) : rel(it), icon: direct ? loc.value?.Icon : it.location_path?.at(-1)?.Icon, items: [] };
      map.set(it.LocationID, g);
    }
    g.items.push(it);
  }
  return [...map.values()].sort((a, b) => Number(b.id === id.value) - Number(a.id === id.value));
});
const emptyChildren = computed(() => children.value.filter((c) => !groups.value.some((g) => g.id === c.ID)));
const summary = computed(() => {
  const n = items.value.length;
  const direct = groups.value.find((g) => g.id === id.value)?.items.length ?? 0;
  return groups.value.length > 1 || (n && !direct) ? t("locations.summaryGroups", { n, groups: groups.value.length }) : t("locations.itemCount", { n });
});

const iconOpen = ref(false);
const iconWrap = ref<HTMLElement | null>(null);
function onDocDown(e: Event) {
  if (iconOpen.value && !iconWrap.value?.contains(e.target as Node)) iconOpen.value = false;
}
onMounted(() => document.addEventListener("pointerdown", onDocDown));
onUnmounted(() => document.removeEventListener("pointerdown", onDocDown));

// Saves at once; the old icon comes back if the request fails.
async function setIcon(icon: string) {
  const l = loc.value;
  if (!l || (l.Icon ?? "") === icon) return;
  const before = l.Icon;
  l.Icon = icon;
  try {
    await postJson("/api/locations/" + l.ID, { name: l.Name, description: l.Description, icon, parent_id: l.ParentID ?? "" });
    iconOpen.value = false;
  } catch {
    l.Icon = before;
    toast.error(t("placeIcons.saveFailed"));
  }
}


onMounted(load);
// The global scan modal moves items without telling this view.
watch(inventoryVersion, () => void load().catch(() => {}));
watch(id, () => {
  selected.value = new Set();
  moveIds.value = null;
  loc.value = null;
  void load();
});

async function load() {
  const here = id.value;
  const r = await api<{ location: Location; children: Location[] | null; breadcrumb: Crumb[] | null }>("/api/locations/" + here);
  if (here !== id.value) return;
  loc.value = r.location;
  children.value = r.children ?? [];
  breadcrumb.value = r.breadcrumb ?? [];
  itemsFailed.value = false;
  try {
    const all: Item[] = [];
    for (let offset = 0; ; offset += 500) {
      const p = await api<{ items: Item[] | null; total: number }>(`/api/items?location_id=${here}&recursive=1&limit=500&offset=${offset}&sort=name`);
      all.push(...(p.items ?? []));
      if (all.length >= p.total || !p.items?.length) break;
    }
    if (here === id.value) items.value = all;
  } catch {
    itemsFailed.value = true;
  }
}

function toggleSel(itemId: string) {
  const next = new Set(selected.value);
  if (!next.delete(itemId)) next.add(itemId);
  selected.value = next;
}
function groupAllSelected(g: Group) {
  return g.items.every((it) => selected.value.has(it.ID));
}
function toggleGroup(g: Group) {
  const next = new Set(selected.value);
  const all = groupAllSelected(g);
  for (const it of g.items) all ? next.delete(it.ID) : next.add(it.ID);
  selected.value = next;
}

// Only a shared source location can be disabled as target.
const moveCurrent = computed(() => {
  const locs = new Set(items.value.filter((it) => moveIds.value?.includes(it.ID)).map((it) => it.LocationID));
  return locs.size === 1 ? [...locs][0] : undefined;
});
const selectedItems = computed(() => items.value.filter((it) => selected.value.has(it.ID)));

function openMove(ids: string[]) {
  moveIds.value = ids;
}

async function onMoved(p: { locationId: string; locationName: string; moved: number }) {
  const ids = moveIds.value ?? [];
  // Previous location per item, so Undo can put each one back.
  const prev = new Map(items.value.filter((it) => ids.includes(it.ID)).map((it) => [it.ID, it.LocationID]));
  moveIds.value = null;
  selected.value = new Set();
  toast(p.moved === 1 ? t("locations.moveDoneOne", { name: p.locationName }) : t("locations.moveDone", { n: p.moved, name: p.locationName }), {
    duration: 8000,
    action: { label: t("locations.undo"), onClick: () => void undo(prev) },
  });
  await load();
}

async function undo(prev: Map<string, string>) {
  const byLoc = new Map<string, string[]>();
  for (const [itemId, locId] of prev) byLoc.set(locId, [...(byLoc.get(locId) ?? []), itemId]);
  try {
    for (const [locId, ids] of byLoc) await postJson("/api/items/move", { item_ids: ids, location_id: locId });
    toast.success(t("locations.undone"));
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("locations.undoFailed"));
  }
  await load();
}

function printSelected() {
  const picked = selectedItems.value;
  labelLoad.value = async () => picked.map((it) => ({ qrUrl: `/items/${it.ID}/qr.png?px=1`, title: it.Name, subtitle: it.ID }));
}
function printLocation() {
  if (!loc.value) return;
  const l = loc.value;
  labelLoad.value = async () => [{ qrUrl: `/locations/${l.ID}/qr.png?px=1`, title: l.Name }];
}

function qrDownloadFilename(): string {
  const raw = (loc.value?.Name || "location").replace(/[^\w\-._\s]+/g, "").trim().replace(/\s+/g, "-");
  const base = raw.length ? raw.slice(0, 80) : "location";
  return `findus-${base}-qr.png`;
}

function downloadLocationQrPng() {
  if (!loc.value) return;
  const a = document.createElement("a");
  a.href = "/locations/" + loc.value.ID + "/qr.png";
  a.download = qrDownloadFilename();
  a.rel = "noopener";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

async function copyLocationPageLink() {
  try {
    await navigator.clipboard.writeText(window.location.href);
  } catch {
    /* ignore */
  }
}

watch(
  () => ({ l: loc.value, ad: canManageLocations.value }),
  () => {
    if (!loc.value) {
      setLocationDetailCommandHandlers(null);
      return;
    }
    const shared = { downloadQrPng: downloadLocationQrPng, copyPageLink: copyLocationPageLink };
    setLocationDetailCommandHandlers(canManageLocations.value ? { ...shared, deleteLocation: () => del() } : shared);
  },
  { flush: "post" },
);

onUnmounted(() => setLocationDetailCommandHandlers(null));

function countDescendants(nodes: LocationNode[]): number {
  return nodes.reduce((n, c) => n + 1 + countDescendants(c.children), 0);
}
function findNode(nodes: LocationNode[], target: string): LocationNode | undefined {
  for (const n of nodes) {
    const hit = n.ID === target ? n : findNode(n.children, target);
    if (hit) return hit;
  }
}

async function del() {
  if (!loc.value) return;
  const name = loc.value.Name;
  let places = children.value.length;
  try {
    const tr = await api<{ tree: LocationNode[] | null }>("/api/locations");
    const node = findNode(tr.tree ?? [], id.value);
    if (node) places = countDescendants(node.children);
  } catch {
    /* fall back to direct children */
  }
  if (items.value.length || places) {
    // Only empty locations can be deleted: show the design's blocked dialog.
    const msg =
      items.value.length && places
        ? t("locations.blockedMsg", { items: items.value.length, places })
        : items.value.length
          ? t("locations.blockedItems", { items: items.value.length })
          : t("locations.blockedPlaces", { places });
    const go = await confirmAlert({
      title: t("locations.blockedTitle", { name }),
      message: msg,
      confirmLabel: t("locations.moveContent"),
      cancelLabel: t("locations.close"),
      variant: "default",
    });
    if (!go) return;
    if (items.value.length && canWriteItems.value) openMove(items.value.map((it) => it.ID));
    else if (children.value.length) await router.push("/locations/" + children.value[0].ID);
    return;
  }
  const ok = await confirmAlert({
    title: t("locations.deleteTitle", { name }),
    message: t("locations.deleteMsg"),
    confirmLabel: t("common.delete"),
    variant: "danger",
  });
  if (!ok) return;
  try {
    await postJson("/api/locations/" + id.value + "/delete", {});
    toast.success(t("toast.locationDeleted"));
    await router.push("/locations");
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.deleteFailed"));
  }
}
</script>

<template>
  <div v-if="!loc" class="wrap" :aria-label="$t('common.loadingAria')" aria-busy="true">
    <FxSkeleton width="6rem" height="0.75rem" />
    <div class="panel raised space-y-3" style="padding: 16px">
      <FxSkeleton width="14rem" height="1.5rem" />
      <FxSkeleton width="60%" height="0.75rem" />
    </div>
    <div class="panel"><FxSkeletonList :rows="4" /></div>
  </div>
  <div v-else class="wrap" style="gap: 16px">
    <nav :aria-label="$t('locations.path')" class="crumb" style="flex-wrap: nowrap; min-width: 0">
      <RouterLink to="/locations" style="flex: none">{{ $t("locations.title") }}</RouterLink>
      <span v-if="breadcrumb.length > 2" class="sm:hidden" aria-hidden="true">/ …</span>
      <template v-for="(c, i) in breadcrumb" :key="c.ID">
        <span :class="i < breadcrumb.length - 2 ? 'contents max-sm:hidden' : 'contents'"><span aria-hidden="true">/</span><RouterLink :to="'/locations/' + c.ID" class="crumb-t">{{ c.Name }}</RouterLink></span>
      </template>
      <span aria-hidden="true">/</span><span aria-current="page" class="crumb-t" style="color: var(--ink)">{{ loc.Name }}</span>
    </nav>

    <section class="panel raised max-sm:!border-0 max-sm:!bg-transparent max-sm:!p-0 max-sm:!shadow-none" style="padding: 16px; display: flex; flex-wrap: wrap; gap: 14px; align-items: center">
      <span v-if="!canManageLocations" class="ic c4 max-sm:hidden" style="width: 44px; height: 44px; border-radius: 12px"><PlaceIcon :name="loc.Icon" :size="22" /></span>
      <div v-else ref="iconWrap" class="relative max-sm:hidden" @keydown.esc="iconOpen = false">
        <button type="button" class="ic c4" style="width: 44px; height: 44px; border-radius: 12px; cursor: pointer" :aria-label="$t('placeIcons.changeIcon')" aria-haspopup="dialog" :aria-expanded="iconOpen" @click="iconOpen = !iconOpen">
          <PlaceIcon :name="loc.Icon" :size="22" />
        </button>
        <div v-if="iconOpen" role="dialog" :aria-label="$t('placeIcons.changeIcon')" class="panel raised absolute left-0 z-20" style="top: 52px; width: 292px; padding: 10px">
          <LocationIconPicker :model-value="loc.Icon ?? ''" @update:model-value="setIcon" />
        </div>
      </div>
      <div style="flex: 1 1 260px; min-width: 0">
        <h1 class="h1">{{ loc.Name }}</h1>
        <p class="help" style="margin-top: 4px">
          <template v-if="loc.Description">{{ loc.Description }} · </template>{{ summary }}
        </p>
      </div>
      <div class="flex flex-wrap gap-2 max-sm:w-full max-sm:flex-nowrap">
        <button type="button" class="btn pri lg sm:hidden max-sm:flex-1" @click="openScan({ locationId: loc.ID })"><FxIcon name="scan" />{{ $t("locations.scanHere") }}</button>
        <button type="button" class="btn max-sm:hidden" @click="openScan({ locationId: loc.ID })"><FxIcon name="scan" />{{ $t("locations.scanHere") }}</button>
        <button type="button" class="btn max-sm:hidden" @click="printLocation">{{ $t("locations.label") }}</button>
        <FxDropdownMenu>
          <template #trigger>
            <button type="button" class="btn icon" :aria-label="$t('locations.actions')"><FxIcon name="more" /></button>
          </template>
          <FxDropdownItem class="sm:hidden" @select="printLocation">{{ $t("locations.label") }}</FxDropdownItem>
          <template v-if="canManageLocations">
            <FxDropdownItem icon="pencilSquare" :to="'/locations/' + loc.ID + '/edit'">{{ $t("locations.edit") }}</FxDropdownItem>
            <FxDropdownItem icon="trash" tone="danger" @select="del">{{ $t("locations.delete") }}</FxDropdownItem>
          </template>
        </FxDropdownMenu>
        <button v-if="canWriteItems" type="button" class="btn pri max-sm:hidden" @click="openCreateItem({ locationId: loc.ID })">
          <FxIcon name="plus" :stroke-width="2" />{{ $t("locations.add") }}
        </button>
      </div>
    </section>

    <div class="flex flex-wrap items-center gap-2">
      <a v-for="g in groups" :key="g.id" :href="'#g-' + g.id" class="chip">
        <PlaceIcon v-if="g.id !== loc.ID" :name="g.icon" :size="14" :style="{ color: `var(--t${colorClass(g.id).slice(1)}i)` }" />
        {{ g.id === loc.ID ? $t("locations.directHere") : g.name }} <span class="mut">{{ g.items.length }}</span>
      </a>
      <RouterLink v-for="c in emptyChildren" :key="c.ID" :to="'/locations/' + c.ID" class="chip"><PlaceIcon :name="c.Icon" :size="14" :style="{ color: `var(--t${colorClass(c.ID).slice(1)}i)` }" />{{ c.Name }} <span class="mut">0</span></RouterLink>
      <button v-if="canManageLocations" type="button" class="chip add" @click="openCreateLocation({ parentId: loc.ID })">{{ $t("locations.subPlace") }}</button>
      <span class="flex-1"></span>
      <div class="seg" role="group" :aria-label="$t('locations.view')">
        <button type="button" :aria-pressed="view === 'grid'" @click="setView('grid')">{{ $t("locations.grid") }}</button>
        <button type="button" :aria-pressed="view === 'list'" @click="setView('list')">{{ $t("locations.list") }}</button>
      </div>
    </div>

    <p v-if="itemsFailed" class="note" role="alert">{{ $t("locations.loadFailed") }}</p>
    <p v-else-if="!items.length" class="help">{{ $t("locations.empty") }}</p>

    <section
      v-for="g in groups"
      :id="'g-' + g.id"
      :key="g.id"
      :aria-label="g.name"
      class="flex flex-col"
      style="gap: 12px; scroll-margin-top: 16px"
    >
      <div class="flex items-center gap-3 py-1.5" style="border-bottom: 1px solid var(--line)">
        <span class="ic" :class="colorClass(g.id)" style="width: 30px; height: 30px; border-radius: 8px"><PlaceIcon :name="g.icon" :size="16" :stroke-width="2" /></span>
        <component :is="g.id === loc.ID ? 'span' : RouterLink" :to="g.id === loc.ID ? undefined : '/locations/' + g.id" style="font-weight: 650">{{ g.name }}</component>
        <span class="mut">{{ g.items.length }}</span>
        <span class="flex-1"></span>
        <button type="button" class="btn ghost sm" @click="toggleGroup(g)">{{ groupAllSelected(g) ? $t("locations.selectNone") : $t("locations.selectAll") }}</button>
      </div>

      <div v-if="view === 'grid'" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); gap: 12px">
        <div
          v-for="it in g.items"
          :key="it.ID"
          class="relative flex flex-col overflow-hidden rounded-card border border-line bg-surface shadow-1"
          :class="selected.has(it.ID) ? 'outline outline-2 -outline-offset-1 outline-accent' : ''"
        >
          <div :class="colorClass(it.ID)" class="flex items-center justify-center overflow-hidden" style="aspect-ratio: 4 / 3">
            <img v-if="it.PhotoPath" :src="'/items/' + it.ID + '/photo?size=thumb'" alt="" loading="lazy" class="h-full w-full object-cover" />
            <FxIcon v-else name="item" :size="30" :stroke-width="1.4" />
          </div>
          <input type="checkbox" class="cb absolute left-2.5 top-2.5" :checked="selected.has(it.ID)" :aria-label="$t('locations.select', { name: it.Name })" @change="toggleSel(it.ID)" />
          <RouterLink :to="'/items/' + it.ID" class="flex flex-col gap-1.5" style="padding: 10px 12px 12px">
            <span style="font-weight: 600; line-height: 1.3">{{ it.Name }}</span>
            <span><span class="id">{{ it.ID }}</span></span>
          </RouterLink>
        </div>
      </div>
      <div v-else class="panel">
        <div v-for="it in g.items" :key="it.ID" class="row" :class="{ sel: selected.has(it.ID) }" style="padding: 10px 16px">
          <input type="checkbox" class="cb" :checked="selected.has(it.ID)" :aria-label="$t('locations.select', { name: it.Name })" @change="toggleSel(it.ID)" />
          <RouterLink :to="'/items/' + it.ID" class="flex min-w-0 flex-1 items-center gap-4">
            <span class="thumb" :class="colorClass(it.ID)">
              <img v-if="it.PhotoPath" :src="'/items/' + it.ID + '/photo?size=thumb'" alt="" loading="lazy" class="h-full w-full object-cover" />
              <FxIcon v-else name="item" :stroke-width="1.6" />
            </span>
            <span class="min-w-0 flex-1 truncate" style="font-weight: 600">{{ it.Name }}</span>
            <span class="id">{{ it.ID }}</span>
          </RouterLink>
        </div>
      </div>
    </section>

    <div
      v-if="selected.size"
      role="region"
      :aria-label="$t('locations.selection')"
      class="sticky mx-auto flex w-full flex-wrap items-center gap-2.5 max-sm:!bottom-[88px]"
      style="bottom: 24px; margin-top: 28px; max-width: 640px; padding: 10px 10px 10px 18px; background: var(--inverse); color: var(--inverse-ink); border-radius: 14px; box-shadow: var(--shadow)"
    >
      <span class="flex-1" style="font-weight: 650">{{ $t("locations.selectedN", { n: selected.size }) }}</span>
      <button type="button" class="btn ghost" style="color: var(--inverse-ink)" @click="selected = new Set()">{{ $t("locations.clear") }}</button>
      <button type="button" class="btn" @click="printSelected">{{ $t("locations.printLabels") }}</button>
      <button v-if="canWriteItems" type="button" class="btn sun" @click="openMove([...selected])">{{ $t("locations.moveTo") }}</button>
    </div>

    <MoveDialog
      v-if="moveIds"
      :item-ids="moveIds"
      :item-names="items.filter((it) => moveIds!.includes(it.ID)).map((it) => it.Name)"
      :current-location-id="moveCurrent"
      @close="moveIds = null"
      @moved="onMoved"
    />
    <NiimbotPrintModal v-if="labelLoad" :load="labelLoad" @close="labelLoad = null" />
  </div>
</template>

<style scoped>
.crumb-t { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
