<script setup lang="ts">
withDefaults(
  defineProps<{
    title: string;
    subtitle?: string;
    titleAs?: "h1" | "h2";
  }>(),
  { subtitle: undefined, titleAs: "h1" },
);
</script>

<template>
  <header class="fx-page-header">
    <div class="min-w-0">
      <component :is="titleAs" class="h1">{{ title }}</component>
      <p v-if="subtitle" class="mut mb-0 mt-1">{{ subtitle }}</p>
    </div>
    <div v-if="$slots.actions" class="fx-page-header__actions">
      <slot name="actions" />
    </div>
  </header>
</template>
