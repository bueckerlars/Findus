<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from "vue";
import FxIcon from "../FxIcon.vue";
import type { TokenLabel } from "./LabelTokenInput.vue";

const props = defineProps<{
  labels: TokenLabel[];
  modelValue: string[];
  canCreate?: boolean;
  busy?: boolean;
}>();
const emit = defineEmits<{ open: []; toggle: [TokenLabel]; create: [string] }>();

const listId = useId();
const root = ref<HTMLElement | null>(null);
const trigger = ref<HTMLButtonElement | null>(null);
const input = ref<HTMLInputElement | null>(null);
const open = ref(false);
const query = ref("");
const active = ref(0);

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase();
  return props.labels.filter((l) => !q || l.Name.toLowerCase().includes(q));
});
const showCreate = computed(() => {
  const q = query.value.trim().toLowerCase();
  return !!props.canCreate && q !== "" && !props.labels.some((l) => l.Name.toLowerCase() === q);
});
const rowCount = computed(() => filtered.value.length + (showCreate.value ? 1 : 0));

function onDocPointer(e: PointerEvent) {
  if (root.value && !root.value.contains(e.target as Node)) close();
}
async function show() {
  open.value = true;
  query.value = "";
  active.value = 0;
  emit("open");
  document.addEventListener("pointerdown", onDocPointer, true);
  await nextTick();
  input.value?.focus();
}
function close(refocus = false) {
  if (!open.value) return;
  open.value = false;
  document.removeEventListener("pointerdown", onDocPointer, true);
  if (refocus) trigger.value?.focus();
}
onBeforeUnmount(() => document.removeEventListener("pointerdown", onDocPointer, true));
watch(query, () => (active.value = 0));

function pick(i: number) {
  if (i < filtered.value.length) emit("toggle", filtered.value[i]);
  else if (showCreate.value) {
    emit("create", query.value.trim());
    query.value = "";
  }
}
function onKeydown(e: KeyboardEvent) {
  if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    e.preventDefault();
    const n = rowCount.value;
    if (n) active.value = (active.value + (e.key === "ArrowDown" ? 1 : -1) + n) % n;
    void nextTick(() => root.value?.querySelector(`[data-i="${active.value}"]`)?.scrollIntoView({ block: "nearest" }));
  } else if (e.key === "Enter") {
    e.preventDefault();
    if (rowCount.value) pick(active.value);
  } else if (e.key === "Escape") {
    e.stopPropagation();
    close(true);
  } else if (e.key === "Tab") close();
}
</script>

<template>
  <span ref="root" class="lp">
    <button
      ref="trigger"
      type="button"
      class="chip add"
      style="height: 28px; font-size: 13px"
      aria-haspopup="listbox"
      :aria-expanded="open ? 'true' : 'false'"
      @click="open ? close() : show()"
    >
      + {{ $t("itemDetail.labelShort") }}
    </button>
    <template v-if="open">
      <div class="lp-scrim" aria-hidden="true"></div>
      <div class="lp-pop fx-menu" role="dialog" :aria-label="$t('itemDetail.labels')" @keydown.esc.stop="close(true)">
        <input
          ref="input"
          v-model="query"
          class="inp"
          role="combobox"
          aria-autocomplete="list"
          aria-expanded="true"
          :aria-controls="listId"
          :aria-activedescendant="rowCount ? listId + '-' + active : undefined"
          :aria-label="$t('itemDetail.labelSearch')"
          :placeholder="$t('itemDetail.labelSearch')"
          @keydown="onKeydown"
        />
        <ul :id="listId" role="listbox" aria-multiselectable="true" class="lp-list">
          <li
            v-for="(lb, i) in filtered"
            :id="listId + '-' + i"
            :key="lb.ID"
            :data-i="i"
            role="option"
            :aria-selected="modelValue.includes(lb.ID)"
            class="fx-menu-item"
            :style="i === active ? { background: 'var(--accent-soft)' } : undefined"
            @pointerdown.prevent
            @click="active = i; pick(i)"
          >
            <span class="dot" :style="{ color: lb.Color }"></span>
            <span style="flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis">{{ lb.Name }}</span>
            <FxIcon v-if="modelValue.includes(lb.ID)" name="check" :size="16" :stroke-width="2.2" />
          </li>
          <li
            v-if="showCreate"
            :id="listId + '-' + filtered.length"
            :data-i="filtered.length"
            role="option"
            aria-selected="false"
            class="fx-menu-item"
            :style="active === filtered.length ? { background: 'var(--accent-soft)' } : undefined"
            @pointerdown.prevent
            @click="pick(filtered.length)"
          >
            <FxIcon name="plus" :size="16" />{{ $t("itemDetail.labelCreate", { name: query.trim() }) }}
          </li>
          <li v-if="!rowCount" class="help" style="padding: 8px 10px">{{ busy ? $t("common.loadingAria") : $t("itemDetail.labelNone") }}</li>
        </ul>
      </div>
    </template>
  </span>
</template>

<style scoped>
.lp { position: relative; display: inline-block; }
.lp-pop { position: absolute; z-index: 50; top: calc(100% + 6px); left: 0; width: 280px; padding: 8px; display: flex; flex-direction: column; gap: 6px; }
.lp-list { list-style: none; margin: 0; padding: 0; max-height: 240px; overflow-y: auto; }
.lp-scrim { display: none; }
@media (max-width: 639px) {
  .lp-scrim { display: block; position: fixed; inset: 0; z-index: 49; background: rgb(0 0 0 / 0.35); }
  .lp-pop { position: fixed; left: 0; right: 0; bottom: 0; top: auto; width: auto; z-index: 50; border-radius: 16px 16px 0 0; padding: 12px 16px calc(12px + env(safe-area-inset-bottom, 0px)); }
  .lp-list { max-height: 45vh; }
}
</style>
