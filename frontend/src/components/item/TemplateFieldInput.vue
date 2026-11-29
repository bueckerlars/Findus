<script setup lang="ts">
import { useId } from "vue";
import type { RuleField } from "../../utils/templateFieldValidation";

defineProps<{ field: RuleField; modelValue: string; error?: string }>();
defineEmits<{ "update:modelValue": [string] }>();
const id = useId();
</script>

<template>
  <div class="field">
    <label :for="id">{{ field.label }}<span v-if="field.required" aria-hidden="true"> *</span></label>
    <select
      v-if="field.widget === 'select'"
      :id="id"
      class="inp"
      :class="{ err: error }"
      :value="modelValue"
      :aria-invalid="error ? 'true' : undefined"
      @change="$emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
    >
      <option value="">{{ $t("common.optionEmpty") }}</option>
      <option v-for="o in field.options || []" :key="o.value" :value="o.value">{{ o.label }}</option>
    </select>
    <input
      v-else
      :id="id"
      class="inp"
      :class="{ err: error }"
      type="text"
      :value="modelValue"
      :placeholder="field.placeholder"
      :aria-invalid="error ? 'true' : undefined"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
    <span v-if="error" class="ferr" role="alert">{{ error }}</span>
  </div>
</template>
