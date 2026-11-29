<script setup lang="ts">
import { computed } from "vue";
import { placeIconMarkup } from "../utils/placeIcons";

/** Icon of a location; an empty or unknown key shows the default place icon. */
const props = withDefaults(defineProps<{ name?: string | null; size?: number | string; strokeWidth?: number | string }>(), {
  name: "",
  size: undefined,
  strokeWidth: 1.75,
});
const markup = computed(() => placeIconMarkup(props.name));
</script>

<template>
  <!-- eslint-disable-next-line vue/no-v-html -- constant markup from PLACE_ICONS -->
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" :stroke-width="strokeWidth" stroke-linecap="round" stroke-linejoin="round" :width="size" :height="size" aria-hidden="true" focusable="false" v-html="markup" />
</template>
