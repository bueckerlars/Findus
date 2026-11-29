<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import PlaceIcon from "./PlaceIcon.vue";
import { PLACE_ICON_KEYS } from "../utils/placeIcons";

const { t } = useI18n();
/** modelValue is an icon key; "" is the default ("place"). */
const props = defineProps<{ modelValue: string; labelledby?: string }>();
const emit = defineEmits<{ "update:modelValue": [string]; pick: [string] }>();

const group = ref<HTMLElement | null>(null);
const current = () => props.modelValue || "place";

function select(k: string) {
  const v = k === "place" ? "" : k;
  emit("update:modelValue", v);
  emit("pick", v);
}

function onKey(e: KeyboardEvent) {
  const dir = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
  if (!dir) return;
  e.preventDefault();
  const n = PLACE_ICON_KEYS.length;
  const next = PLACE_ICON_KEYS[(PLACE_ICON_KEYS.indexOf(current() as never) + dir + n) % n];
  select(next);
  requestAnimationFrame(() => group.value?.querySelector<HTMLElement>(`[data-k="${next}"]`)?.focus());
}
</script>

<template>
  <div ref="group" role="radiogroup" :aria-labelledby="labelledby" :aria-label="labelledby ? undefined : t('placeIcons.group')" class="icon-grid" @keydown="onKey">
    <button
      v-for="k in PLACE_ICON_KEYS"
      :key="k"
      type="button"
      role="radio"
      :data-k="k"
      :aria-checked="current() === k"
      :aria-label="t('placeIcons.' + k)"
      :title="t('placeIcons.' + k)"
      :tabindex="current() === k ? 0 : -1"
      class="icon-opt"
      @click="select(k)"
    >
      <PlaceIcon :name="k" :size="20" />
    </button>
  </div>
</template>

<style scoped>
.icon-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(36px, 1fr)); gap: 4px; }
.icon-opt { height: 36px; display: grid; place-items: center; border-radius: 8px; border: 1px solid var(--line); background: var(--surface); color: var(--ink-2); cursor: pointer; }
.icon-opt:hover { background: var(--surface-2); }
.icon-opt[aria-checked="true"] { background: var(--accent-soft); border-color: var(--accent); color: var(--accent-text); }
.icon-opt:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; }
</style>
