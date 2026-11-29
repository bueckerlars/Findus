<script setup lang="ts">
import { SwitchRoot } from "reka-ui";

const props = withDefaults(
  defineProps<{
    modelValue?: boolean;
    /** Kept for API compatibility; the design has one switch size. */
    size?: "sm" | "md";
    disabled?: boolean;
    label?: string;
    description?: string;
    inputId?: string;
    ariaLabel?: string;
  }>(),
  {
    modelValue: false,
    size: "sm",
    disabled: false,
    label: undefined,
    description: undefined,
    inputId: undefined,
    ariaLabel: undefined,
  },
);

const emit = defineEmits<{ "update:modelValue": [boolean] }>();

function onUpdate(v: boolean) {
  emit("update:modelValue", v);
}
</script>

<template>
  <span class="inline-flex items-center gap-2.5">
    <SwitchRoot
      :id="inputId"
      :model-value="modelValue"
      :disabled="disabled"
      class="tog"
      :aria-label="ariaLabel ?? label"
      @update:model-value="onUpdate"
    />
    <span v-if="label || description" class="min-w-0 leading-tight">
      <span v-if="label" class="block text-sm font-medium text-ink">{{ label }}</span>
      <span v-if="description" class="mut block text-[13px]">{{ description }}</span>
    </span>
  </span>
</template>
