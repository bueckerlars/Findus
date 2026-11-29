<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 30 });
</script>

<template>
  <!-- Rounded square in the accent color with a white "F" (docs/redesign/artboards). Decorative: pair it with the name. -->
  <svg class="logo" :width="size" :height="size" viewBox="0 0 28 28" aria-hidden="true">
    <rect class="lg-bg" width="28" height="28" rx="7" />
    <path class="lg-f" d="M9.5 7h9.5v3.4h-5.6v2.5h4.8v3.3h-4.8V21H9.5z" />
  </svg>
</template>
