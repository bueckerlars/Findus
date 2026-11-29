<script setup lang="ts">
import { openCommandPalette } from "../composables/useCommandPalette";
import FxIcon from "./FxIcon.vue";

/** Command palette trigger: "Suche  ⌘K" pill (Ctrl K off Mac). */
const mac = /Mac|iPhone|iPad|iPod/i.test(navigator.platform || "");
</script>

<template>
  <button type="button" class="spill" aria-haspopup="dialog" aria-keyshortcuts="Meta+K Control+K" @click="openCommandPalette">
    <FxIcon name="search" :size="16" />
    <span class="flex-1 text-left">{{ $t("palette.pill") }}</span>
    <span class="kbd" aria-hidden="true">{{ mac ? "⌘K" : "Ctrl K" }}</span>
  </button>
</template>

<style scoped>
.spill { display: flex; align-items: center; gap: 8px; width: 100%; height: 34px; padding: 0 8px 0 10px; margin-bottom: 8px; border: 1px solid var(--line-strong); border-radius: 8px; background: var(--surface); color: var(--muted); font: inherit; font-size: 14px; cursor: pointer; }
.spill:hover { border-color: var(--line-hover); color: var(--ink); }
</style>
