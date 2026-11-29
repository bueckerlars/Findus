<script setup lang="ts">
import { ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { postJson } from "../../api";
import { toast } from "../../composables/useToast";
import FxModal from "../FxModal.vue";

const props = defineProps<{ modelValue: boolean; username: string; email: string }>();
const emit = defineEmits<{ "update:modelValue": [boolean] }>();
const { t } = useI18n();
const fid = useId();
const current = ref("");
const next = ref("");
const err = ref("");
const busy = ref(false);

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      current.value = "";
      next.value = "";
      err.value = "";
    }
  },
);

async function save() {
  err.value = "";
  if (next.value.length < 10) {
    err.value = t("settings.account.passwordShort");
    return;
  }
  busy.value = true;
  try {
    await postJson("/api/profile", {
      username: props.username,
      email: props.email,
      current_password: current.value,
      new_password: next.value,
      remove_avatar: false,
    });
    toast.success(t("settings.account.passwordChanged"));
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="$t('settings.account.passwordTitle')" @update:model-value="emit('update:modelValue', $event)">
    <form :id="fid" class="flex flex-col gap-4" @submit.prevent="save">
      <div class="field">
        <label :for="fid + 'c'">{{ $t("settings.account.currentPassword") }}</label>
        <input :id="fid + 'c'" v-model="current" class="inp" type="password" autocomplete="current-password" required />
      </div>
      <div class="field">
        <label :for="fid + 'n'">{{ $t("settings.account.newPassword") }}</label>
        <input :id="fid + 'n'" v-model="next" class="inp" :class="{ err }" type="password" autocomplete="new-password" required />
        <span class="mut text-[13px]">{{ $t("settings.account.passwordHelp") }}</span>
      </div>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    </form>
    <template #footer>
      <button type="button" class="btn ghost" @click="emit('update:modelValue', false)">{{ $t("common.cancel") }}</button>
      <button type="submit" :form="fid" class="btn pri" :disabled="busy">{{ $t("settings.account.passwordTitle") }}</button>
    </template>
  </FxModal>
</template>
