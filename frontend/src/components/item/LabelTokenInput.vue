<script setup lang="ts">
import { computed, ref, useId } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../../api";
import { toast } from "../../composables/useToast";
import FxIcon from "../FxIcon.vue";

export type TokenLabel = { ID: string; Name: string; Color: string };

const props = defineProps<{
  labels: TokenLabel[];
  modelValue: string[];
  /** labels.write: Enter on an unknown name creates the label. */
  canCreate?: boolean;
}>();
const emit = defineEmits<{ "update:modelValue": [string[]]; created: [TokenLabel] }>();
const { t } = useI18n();
const listId = useId();
const query = ref("");
const focused = ref(false);
const active = ref(0);
const busy = ref(false);

const selected = computed(() => props.labels.filter((l) => props.modelValue.includes(l.ID)));
const suggestions = computed(() => {
  const q = query.value.trim().toLowerCase();
  return props.labels.filter((l) => !props.modelValue.includes(l.ID) && (!q || l.Name.toLowerCase().includes(q)));
});
const exact = computed(() => props.labels.find((l) => l.Name.toLowerCase() === query.value.trim().toLowerCase()));
const showCreate = computed(() => !!props.canCreate && query.value.trim() !== "" && !exact.value);
const open = computed(() => focused.value && (suggestions.value.length > 0 || showCreate.value));

function add(id: string) {
  if (!props.modelValue.includes(id)) emit("update:modelValue", [...props.modelValue, id]);
  query.value = "";
  active.value = 0;
}
function remove(id: string) {
  emit("update:modelValue", props.modelValue.filter((x) => x !== id));
}

async function create() {
  const name = query.value.trim();
  if (!name || busy.value) return;
  busy.value = true;
  try {
    await postJson("/api/labels", { name, color: "#6366f1", default_template_type: "" });
    const r = await api<{ label_rows: { label: TokenLabel }[] }>("/api/labels");
    const lb = r.label_rows.map((x) => x.label).find((l) => l.Name === name);
    if (lb) {
      emit("created", lb);
      add(lb.ID);
    }
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.saveFailed"));
  } finally {
    busy.value = false;
  }
}

function onEnter(e: KeyboardEvent) {
  e.preventDefault();
  if (exact.value && !props.modelValue.includes(exact.value.ID)) return add(exact.value.ID);
  const s = suggestions.value[active.value];
  if (s && query.value.trim() === "") return add(s.ID);
  if (showCreate.value) return void create();
  if (s) add(s.ID);
}
function onKeydown(e: KeyboardEvent) {
  if (e.key === "ArrowDown") {
    e.preventDefault();
    active.value = Math.min(active.value + 1, suggestions.value.length - 1);
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    active.value = Math.max(active.value - 1, 0);
  } else if (e.key === "Backspace" && query.value === "" && selected.value.length) {
    remove(selected.value[selected.value.length - 1].ID);
  } else if (e.key === "Escape" && open.value) {
    e.stopPropagation();
    focused.value = false;
  }
}
</script>

<template>
  <div class="relative">
    <div class="inp" style="height: auto; min-height: 38px; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; padding: 6px 8px">
      <span v-for="lb in selected" :key="lb.ID" class="lbl" style="padding-right: 4px">
        <span class="dot" :style="{ color: lb.Color }"></span>{{ lb.Name }}
        <button type="button" class="btn ghost icon" style="width: 22px; height: 22px" :aria-label="$t('itemDetail.removeLabel', { name: lb.Name })" @click="remove(lb.ID)">
          <FxIcon name="close" :size="14" :stroke-width="2.2" />
        </button>
      </span>
      <input
        v-model="query"
        role="combobox"
        aria-autocomplete="list"
        :aria-expanded="open ? 'true' : 'false'"
        :aria-controls="listId"
        :aria-label="canCreate ? $t('itemDetail.labelInputAria') : $t('itemDetail.labelInputAriaNoCreate')"
        :placeholder="$t('itemDetail.labelAdd')"
        :disabled="busy"
        style="flex: 1; min-width: 120px; border: 0; outline: 0; background: transparent; font-size: 14px; color: var(--ink)"
        @focus="focused = true"
        @blur="focused = false"
        @input="active = 0"
        @keydown.enter="onEnter"
        @keydown="onKeydown"
      />
    </div>
    <ul v-show="open" :id="listId" role="listbox" class="fx-menu absolute left-0 right-0 top-full mt-1 max-h-56 overflow-y-auto" style="list-style: none; margin: 4px 0 0">
      <li
        v-for="(lb, i) in suggestions"
        :key="lb.ID"
        role="option"
        :aria-selected="i === active"
        class="fx-menu-item"
        :style="i === active ? { background: 'var(--accent-soft)' } : undefined"
        @pointerdown.prevent="add(lb.ID)"
      >
        <span class="dot" :style="{ color: lb.Color }"></span>{{ lb.Name }}
      </li>
      <li v-if="showCreate" role="option" aria-selected="false" class="fx-menu-item" @pointerdown.prevent="create">
        <FxIcon name="plus" :size="16" />{{ $t("itemDetail.labelCreate", { name: query.trim() }) }}
      </li>
    </ul>
  </div>
</template>
