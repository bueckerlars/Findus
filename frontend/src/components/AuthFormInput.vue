<script setup lang="ts">
import { computed, ref } from "vue";

const props = withDefaults(
  defineProps<{
    id: string;
    label: string;
    /** Password field with the "Anzeigen" toggle in the label row */
    password?: boolean;
    type?: "text" | "email";
    autocomplete?: string;
    placeholder?: string;
    disabled?: boolean;
    required?: boolean;
    /** Shown below the field; sets aria-invalid when non-empty */
    errorMessage?: string;
  }>(),
  { password: false, type: "text", autocomplete: undefined, placeholder: undefined, disabled: false, required: true, errorMessage: undefined },
);

const model = defineModel<string>({ required: true });
const showPassword = ref(false);
const hasError = computed(() => Boolean(props.errorMessage?.trim()));
const errorId = computed(() => `${props.id}-field-error`);
</script>

<template>
  <div class="field">
    <div v-if="password" style="display: flex; justify-content: space-between; align-items: baseline">
      <label :for="id">{{ label }}</label>
      <button
        type="button"
        class="btn ghost sm"
        style="height: 24px; padding: 0 6px; font-size: 13px"
        :disabled="disabled"
        :aria-pressed="showPassword"
        @click="showPassword = !showPassword"
      >
        {{ showPassword ? $t("auth.hide") : $t("auth.show") }}
      </button>
    </div>
    <label v-else :for="id">{{ label }}</label>
    <input
      :id="id"
      v-model="model"
      class="inp"
      :class="{ err: hasError }"
      :type="password ? (showPassword ? 'text' : 'password') : type"
      :autocomplete="autocomplete"
      :placeholder="placeholder"
      :disabled="disabled"
      :required="required"
      :aria-invalid="hasError"
      :aria-describedby="hasError ? errorId : undefined"
    />
    <span v-if="hasError" :id="errorId" class="ferr" role="alert">{{ errorMessage }}</span>
    <slot />
  </div>
</template>
