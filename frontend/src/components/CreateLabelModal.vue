<script setup lang="ts">
import LabelDialog from "./settings/LabelDialog.vue";

/** Shell-level "new label" dialog (command palette, start page, /labels/new); shares the settings label dialog. */
defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{ "update:modelValue": [boolean] }>();
</script>

<template>
  <LabelDialog :model-value="modelValue" @update:model-value="emit('update:modelValue', $event)" />
</template>
