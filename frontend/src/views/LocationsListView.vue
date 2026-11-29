<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api } from "../api";
import { useCreateModals } from "../composables/useCreateModals";
import { useSession } from "../session";
import { PERM_LOCATIONS_WRITE } from "../permissions";
import { locationRows, type LocationNode } from "../utils/locationTree";
import LocationTreeRow from "../components/LocationTreeRow.vue";
import FxIcon from "../components/FxIcon.vue";
import FxEmptyState from "../components/primitives/FxEmptyState.vue";
import FxSkeletonList from "../components/primitives/FxSkeletonList.vue";
import { useI18n } from "vue-i18n";

const { t } = useI18n();
const tree = ref<LocationNode[]>([]);
const loading = ref(true);
const expanded = ref(new Set<string>());
const query = ref("");
const { isAdmin, can } = useSession();
const canManageLocations = computed(() => isAdmin.value || can(PERM_LOCATIONS_WRITE));
const { openCreateLocation } = useCreateModals();

// Item totals including everything below a place.
const totals = computed(() => {
  const out = new Map<string, number>();
  const walk = (n: LocationNode) => {
    out.set(n.ID, n.item_count_recursive ?? 0);
    n.children.forEach(walk);
  };
  tree.value.forEach(walk);
  return out;
});
const placeCount = computed(() => {
  const n = (nodes: LocationNode[]): number => nodes.reduce((a, c) => a + 1 + n(c.children), 0);
  return n(tree.value);
});
const itemTotal = computed(() => tree.value.reduce((a, n) => a + (n.item_count_recursive ?? 0), 0));
const subCounts = computed(() => {
  const out = new Map<string, number>();
  const n = (nodes: LocationNode[]): number =>
    nodes.reduce((a, c) => {
      const k = n(c.children);
      out.set(c.ID, k);
      return a + 1 + k;
    }, 0);
  n(tree.value);
  return out;
});

const searching = computed(() => query.value.trim() !== "");
const rows = computed(() => locationRows(tree.value, expanded.value, query.value));

function collectParents(nodes: LocationNode[]): string[] {
  return nodes.flatMap((n) => (n.children.length ? [n.ID, ...collectParents(n.children)] : []));
}

function toggle(id: string) {
  const next = new Set(expanded.value);
  if (!next.delete(id)) next.add(id);
  expanded.value = next;
}
const allOpen = computed(() => expanded.value.size > 0 && expanded.value.size >= collectParents(tree.value).length);
function toggleAll() {
  expanded.value = allOpen.value ? new Set() : new Set(collectParents(tree.value));
}

onMounted(async () => {
  try {
    tree.value = (await api<{ tree: LocationNode[] | null }>("/api/locations")).tree ?? [];
    expanded.value = new Set(tree.value.map((n) => n.ID));
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="wrap" style="max-width: 820px">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="h1">{{ t("locations.title") }}</h1>
        <p v-if="!loading" class="help" style="margin-top: 6px">
          {{ t("locations.summary", { areas: tree.length, places: placeCount, items: itemTotal }) }}
        </p>
      </div>
      <div class="flex gap-2">
        <button v-if="tree.some((n) => n.children.length)" type="button" class="btn" @click="toggleAll">
          {{ allOpen ? t("locations.collapseAll") : t("locations.expandAll") }}
        </button>
        <button v-if="canManageLocations" type="button" class="btn pri" @click="openCreateLocation()">
          <FxIcon name="plus" :stroke-width="2" />{{ t("locations.newLocation") }}
        </button>
      </div>
    </div>

    <label for="place-filter" class="inp flex items-center gap-2.5" style="height: 38px">
      <FxIcon name="search" :size="18" class="text-muted" />
      <input
        id="place-filter"
        v-model="query"
        type="search"
        :placeholder="t('locations.find')"
        class="min-w-0 flex-1 border-0 bg-transparent text-sm text-ink outline-none"
      />
    </label>

    <div v-if="loading" class="panel"><FxSkeletonList :rows="6" :aria-label="$t('common.loadingAria')" /></div>
    <div v-else-if="rows.length" class="panel" style="padding: 8px" role="tree" :aria-label="t('locations.treeLabel')">
      <LocationTreeRow
        v-for="r in rows"
        :key="r.id"
        :row="r"
        :open="expanded.has(r.id)"
        :flat="searching"
        :count="totals.get(r.id) ?? 0"
        :meta="r.hasKids && !expanded.has(r.id) ? t('locations.subCount', { n: subCounts.get(r.id) ?? 0 }) : ''"
        @toggle="toggle(r.id)"
      />
    </div>
    <FxEmptyState v-else icon="mapPin" :title="searching ? t('locations.noMatch') : t('locations.noLocations')">
      <button v-if="canManageLocations && !searching" type="button" class="btn pri sm" @click="openCreateLocation()">{{ t("locations.createFirst") }}</button>
    </FxEmptyState>
  </div>
</template>
