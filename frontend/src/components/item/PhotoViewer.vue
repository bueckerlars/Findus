<script setup lang="ts">
import { nextTick, onUnmounted, ref, watch } from "vue";
import FxIcon from "../FxIcon.vue";

const props = defineProps<{ modelValue: boolean; src: string; title: string; downloadName?: string; canReplace?: boolean }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; replace: [] }>();
const root = ref<HTMLElement | null>(null);

function close() {
  emit("update:modelValue", false);
}
function onKeydown(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.preventDefault();
    e.stopPropagation();
    close();
  } else if (e.key === "Tab" && root.value) {
    const c = Array.from(root.value.querySelectorAll<HTMLElement>("a[href], button"));
    if (!c.length) return;
    const first = c[0];
    const last = c[c.length - 1];
    if (e.shiftKey && document.activeElement === first) (e.preventDefault(), last.focus());
    else if (!e.shiftKey && document.activeElement === last) (e.preventDefault(), first.focus());
  }
}
watch(
  () => props.modelValue,
  async (open) => {
    if (open) {
      document.addEventListener("keydown", onKeydown, true);
      await nextTick();
      root.value?.querySelector<HTMLElement>("button[data-close]")?.focus();
    } else document.removeEventListener("keydown", onKeydown, true);
  },
);
onUnmounted(() => document.removeEventListener("keydown", onKeydown, true));
</script>

<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      ref="root"
      role="dialog"
      aria-modal="true"
      :aria-label="title"
      class="fixed inset-0 z-[110] flex flex-col"
      style="background: #0b0c0d; color: #fff"
    >
      <div style="display: flex; align-items: center; gap: 12px; padding: 16px 20px">
        <span style="flex: 1; min-width: 0; font-weight: 600" class="truncate">{{ title }}</span>
        <a :href="src" :download="downloadName || true" class="btn ghost" style="color: #fff">{{ $t("itemDetail.photoDownload") }}</a>
        <button v-if="canReplace" type="button" class="btn ghost" style="color: #fff" @click="emit('replace')">{{ $t("itemDetail.photoReplaceShort") }}</button>
        <button type="button" data-close class="btn ghost icon" style="color: #fff" :aria-label="$t('common.dismiss')" @click="close"><FxIcon name="close" :stroke-width="2" /></button>
      </div>
      <div class="flex min-h-0 flex-1 items-center justify-center px-4 pb-6 sm:px-10 sm:pb-10" @pointerdown.self="close">
        <img :src="src" :alt="title" class="max-h-full max-w-full rounded-sm object-contain" />
      </div>
      <p class="max-sm:hidden" style="margin: 0 0 18px; text-align: center; font-size: 14px; color: rgba(255,255,255,0.6)">{{ $t("itemDetail.photoCloseHint") }}</p>
    </div>
  </Teleport>
</template>
