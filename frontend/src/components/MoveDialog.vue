<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../api";
import { toast } from "../composables/useToast";
import { locationChain, locationRows, pathText, type LocationNode } from "../utils/locationTree";
import FxModal from "./FxModal.vue";
import FxIcon from "./FxIcon.vue";
import PlaceIcon from "./PlaceIcon.vue";

/** Shared move picker (MoveDialog.dc.html): search, recent targets, tree, inline "new place". Moves via POST /api/items/move. */
const props = defineProps<{ itemIds: string[]; itemNames?: string[]; currentLocationId?: string }>();
const emit = defineEmits<{
  close: [];
  moved: [payload: { locationId: string; locationName: string; moved: number }];
}>();

const { t } = useI18n();
const RECENT_KEY = "findus.moveRecentTargets";

const tree = ref<LocationNode[]>([]);
const loadFailed = ref(false);
const query = ref("");
const expanded = ref(new Set<string>());
const target = ref("");
const busy = ref(false);
const failures = ref<string[]>([]);
const creating = ref(false);
const newName = ref("");
const createErr = ref("");
const recentIds = ref<string[]>([]);

const rows = computed(() => locationRows(tree.value, expanded.value, query.value));
const searching = computed(() => query.value.trim() !== "");
const pathOf = (id: string) => pathText(locationChain(tree.value, id));
const nameOf = (id: string) => locationChain(tree.value, id).at(-1)?.Name ?? "";
const targetName = computed(() => (target.value ? nameOf(target.value) : ""));
const recent = computed(() => recentIds.value.filter((id) => id !== props.currentLocationId && locationChain(tree.value, id).length).slice(0, 3));

const title = computed(() => (props.itemIds.length === 1 ? t("locations.moveTitleOne") : t("locations.moveTitleN", { n: props.itemIds.length })));
const help = computed(() => {
  const names = (props.itemNames ?? []).filter(Boolean);
  const head = names.length > 2 ? `${names.slice(0, 2).join(", ")} +${names.length - 2}` : names.join(" und ");
  const here = props.currentLocationId ? t("locations.moveNow", { path: pathOf(props.currentLocationId) }) : "";
  return [head, here].filter(Boolean).join(", ");
});

// shortcut: /api/locations returns at most 500 locations; same limit as LocationPicker.
async function loadTree() {
  try {
    tree.value = (await api<{ tree: LocationNode[] | null }>("/api/locations")).tree ?? [];
  } catch {
    loadFailed.value = true;
  }
}

onMounted(async () => {
  try {
    const raw = JSON.parse(localStorage.getItem(RECENT_KEY) || "[]");
    if (Array.isArray(raw)) recentIds.value = raw.filter((x) => typeof x === "string");
  } catch {
    /* storage unavailable */
  }
  await loadTree();
  if (props.currentLocationId) {
    expanded.value = new Set(locationChain(tree.value, props.currentLocationId).slice(0, -1).map((n) => n.ID));
  }
});

function toggle(id: string) {
  const next = new Set(expanded.value);
  if (!next.delete(id)) next.add(id);
  expanded.value = next;
}

function pick(id: string) {
  if (id === props.currentLocationId) return;
  target.value = id;
  creating.value = false;
}

async function createHere() {
  const name = newName.value.trim();
  if (!name) return;
  createErr.value = "";
  try {
    const r = await postJson<{ id: string }>("/api/locations", { name, description: "", parent_id: target.value });
    await loadTree();
    expanded.value = new Set([...expanded.value, ...locationChain(tree.value, r.id).slice(0, -1).map((n) => n.ID)]);
    query.value = "";
    target.value = r.id;
    creating.value = false;
    newName.value = "";
  } catch (e) {
    createErr.value = e instanceof Error ? e.message : t("common.saveFailed");
  }
}

async function confirm() {
  if (!target.value || busy.value) return;
  busy.value = true;
  failures.value = [];
  const locationId = target.value;
  const locationName = targetName.value;
  try {
    const r = await postJson<{ moved: number; failures?: { item_id: string; error: string }[] | null }>("/api/items/move", {
      item_ids: props.itemIds,
      location_id: locationId,
    });
    try {
      localStorage.setItem(RECENT_KEY, JSON.stringify([locationId, ...recentIds.value.filter((x) => x !== locationId)].slice(0, 5)));
    } catch {
      /* ignore */
    }
    const failed = r.failures ?? [];
    if (failed.length) {
      failures.value = failed.map((f) => f.error);
      toast.error(t("locations.movePartial", { n: r.moved, total: props.itemIds.length, reason: failed[0].error }));
    }
    if (r.moved > 0) emit("moved", { locationId, locationName, moved: r.moved });
  } catch (e) {
    failures.value = [e instanceof Error ? e.message : t("locations.moveFailed")];
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <FxModal :model-value="true" :title="title" max-width-class="max-w-[520px]" @update:model-value="!busy && emit('close')">
    <p v-if="help" class="help" style="margin-top: -8px">{{ help }}</p>
    <label for="move-search" class="inp focus flex items-center gap-2.5" style="height: 38px">
      <FxIcon name="search" :size="18" class="text-muted" />
      <input
        id="move-search"
        v-model="query"
        type="search"
        :placeholder="t('locations.moveSearch')"
        class="min-w-0 flex-1 border-0 bg-transparent text-sm text-ink outline-none"
      />
    </label>
    <div v-if="recent.length && !searching" class="flex flex-wrap items-center gap-1.5">
      <span class="mut text-[13px]">{{ t("locations.moveRecent") }}</span>
      <button v-for="id in recent" :key="id" type="button" class="chip" :aria-pressed="target === id" @click="pick(id)">
        {{ pathOf(id) }}
      </button>
    </div>
    <div role="tree" :aria-label="t('locations.moveTree')" class="min-h-[200px] flex-1 overflow-auto rounded-ctl border border-line p-1.5">
      <div
        v-for="r in rows"
        :key="r.id"
        role="treeitem"
        :aria-expanded="r.hasKids && !searching ? expanded.has(r.id) : undefined"
        :aria-selected="target === r.id"
        :aria-disabled="r.id === currentLocationId || undefined"
        class="tree"
        :class="{ on: target === r.id }"
        :style="{ paddingLeft: searching ? undefined : `${8 + r.depth * 22}px` }"
      >
        <button
          v-if="r.hasKids && !searching"
          type="button"
          class="flex h-6 w-6 shrink-0 items-center justify-center rounded text-muted"
          :aria-label="t('locations.toggle', { name: r.name })"
          @click="toggle(r.id)"
        >
          <FxIcon name="chevronRight" :stroke-width="2" :class="expanded.has(r.id) ? 'rotate-90' : ''" />
        </button>
        <span v-else-if="!searching" class="w-6 shrink-0" aria-hidden="true" />
        <button
          type="button"
          class="flex min-w-0 flex-1 items-center gap-2 text-left"
          :class="r.id === currentLocationId ? 'cursor-not-allowed text-muted' : ''"
          :disabled="r.id === currentLocationId"
          @click="pick(r.id)"
        >
          <PlaceIcon :name="r.icon" :size="16" class="shrink-0 text-muted" />
          <span class="min-w-0 truncate">{{ searching ? r.path : r.name }}</span>
          <span v-if="r.id === currentLocationId" class="n">{{ t("locations.moveCurrent") }}</span>
          <FxIcon v-else-if="target === r.id" name="check" :stroke-width="2.4" class="ml-auto" />
        </button>
      </div>
      <p v-if="loadFailed" class="px-2 py-2 text-sm text-danger-text">{{ t("common.loadFailed") }}</p>
      <p v-else-if="searching && !rows.length" class="px-2 py-2 text-sm text-muted">{{ t("locations.noMatch") }}</p>

      <form v-if="creating" class="mt-1 flex items-center gap-2 p-1" @submit.prevent="createHere">
        <input v-model="newName" class="inp sm flex-1" :aria-label="t('locations.moveNewName')" :placeholder="t('locations.moveNewName')" autofocus />
        <button type="submit" class="btn sm pri" :disabled="!newName.trim()">{{ t("locations.create") }}</button>
      </form>
      <p v-if="createErr" class="ferr px-2">{{ createErr }}</p>
      <button v-if="!creating" type="button" class="btn ghost sm" style="margin: 4px 0 0 4px" @click="creating = true">
        {{ target ? t("locations.moveNewIn", { name: targetName }) : t("locations.moveNewTop") }}
      </button>
    </div>
    <ul v-if="failures.length" class="note" role="alert">
      <li v-for="(f, i) in failures" :key="i">{{ f }}</li>
    </ul>
    <template #footer>
      <button type="button" class="btn ghost" :disabled="busy" @click="emit('close')">{{ t("common.cancel") }}</button>
      <button type="button" class="btn pri" :disabled="!target || busy" :aria-busy="busy || undefined" @click="confirm">
        {{ target ? t("locations.moveConfirm", { name: targetName }) : t("locations.moveConfirmNone") }}
      </button>
    </template>
  </FxModal>
</template>
