<script setup lang="ts">
import { computed, ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../../api";
import { confirmAlert } from "../../composables/useAlertDialog";
import { toast } from "../../composables/useToast";
import { parseTemplateFieldsJson, validateTemplateFields } from "../../types/templateFields";
import { formatParseFieldsIssue, formatValidateFieldsIssue } from "../../utils/fieldValidationMessages";
import FxModal from "../FxModal.vue";
import TemplateFieldsEditor from "../TemplateFieldsEditor.vue";

/** "Vorlage bearbeiten" (AdminDialogs.dc.html). `templateId` empty = new template. */
const props = defineProps<{ modelValue: boolean; templateId?: string }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; saved: [] }>();
const { t } = useI18n();
const fid = useId();

const key = ref("");
const displayName = ref("");
const sortOrder = ref(10);
const fieldsJson = ref("[]");
const err = ref("");
const busy = ref(false);
const isNew = computed(() => !props.templateId);

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) return;
    err.value = "";
    key.value = "";
    displayName.value = "";
    try {
      if (isNew.value) {
        const r = await api<{ sort_order: number; fields_json: string }>("/api/admin/templates/new");
        sortOrder.value = r.sort_order;
        fieldsJson.value = r.fields_json;
      } else {
        const r = await api<{ template: { ID: string; DisplayName: string; SortOrder: number }; fields_json: string }>("/api/admin/templates/" + props.templateId);
        key.value = r.template.ID;
        displayName.value = r.template.DisplayName;
        sortOrder.value = r.template.SortOrder;
        fieldsJson.value = r.fields_json;
      }
    } catch (e) {
      err.value = e instanceof Error ? e.message : t("common.loadFailed");
    }
  },
  { immediate: true },
);

async function save() {
  err.value = "";
  const parsed = parseTemplateFieldsJson(fieldsJson.value);
  if (!parsed.ok) {
    err.value = formatParseFieldsIssue(parsed.issue, t);
    return;
  }
  const ve = validateTemplateFields(parsed.fields);
  if (ve) {
    err.value = formatValidateFieldsIssue(ve, t);
    return;
  }
  busy.value = true;
  try {
    const body = { id: isNew.value ? key.value.trim() : props.templateId, display_name: displayName.value.trim(), fields_json: fieldsJson.value, sort_order: sortOrder.value };
    await postJson(isNew.value ? "/api/admin/templates" : "/api/admin/templates/" + props.templateId, body);
    toast.success(t("toast.templateSaved"));
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    busy.value = false;
  }
}

async function remove() {
  const ok = await confirmAlert({ title: t("settings.templates.deleteTitle"), message: t("settings.templates.deleteMsg"), confirmLabel: t("settings.templates.deleteConfirm"), variant: "danger" });
  if (!ok) return;
  try {
    await postJson("/api/admin/templates/" + props.templateId + "/delete", {});
    toast.success(t("toast.templateDeleted"));
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.deleteFailed");
  }
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="isNew ? $t('settings.templates.newTitle') : $t('settings.templates.editTitle')" max-width-class="max-w-[860px]" @update:model-value="emit('update:modelValue', $event)">
    <form :id="fid" class="flex flex-col gap-4" @submit.prevent="save">
      <div class="field">
        <label :for="fid + 'n'">{{ $t("settings.templates.name") }}</label>
        <input :id="fid + 'n'" v-model="displayName" class="inp" required />
      </div>
      <div v-if="isNew" class="field">
        <label :for="fid + 'k'">{{ $t("settings.templates.id") }}</label>
        <input :id="fid + 'k'" v-model="key" class="inp mono" required :placeholder="$t('settings.templates.idPh')" spellcheck="false" />
      </div>
      <TemplateFieldsEditor v-model="fieldsJson" />
      <p class="help">{{ $t("settings.templates.keyHelp") }}</p>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    </form>
    <template #footer>
      <div class="flex w-full items-center" :class="isNew ? 'justify-end' : 'justify-between'">
        <button v-if="!isNew" type="button" class="btn ghost" style="color: var(--danger-text)" @click="remove">{{ $t("settings.templates.delete") }}</button>
        <span class="flex gap-2">
          <button type="button" class="btn ghost" @click="emit('update:modelValue', false)">{{ $t("common.cancel") }}</button>
          <button type="submit" :form="fid" class="btn pri" :disabled="busy">{{ $t("common.save") }}</button>
        </span>
      </div>
    </template>
  </FxModal>
</template>
