<script setup lang="ts">
import { computed, ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../../api";
import { confirmAlert } from "../../composables/useAlertDialog";
import { toast } from "../../composables/useToast";
import FxModal from "../FxModal.vue";
import { LABEL_COLORS, labelsVersion } from "./util";

/** Label dialog (SmallDialogs.dc.html "Label bearbeiten"): create when `labelId` is empty, otherwise edit. */
const props = defineProps<{ modelValue: boolean; labelId?: string }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; saved: [] }>();

const { t } = useI18n();
type Tpl = { ID: string; DisplayName: string };
const fid = useId();
const name = ref("");
const color = ref<string>(LABEL_COLORS[0].hex);
const tpl = ref("");
const templates = ref<Tpl[]>([]);
const err = ref("");
const busy = ref(false);
const isNew = computed(() => !props.labelId);

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) return;
    err.value = "";
    name.value = "";
    color.value = LABEL_COLORS[0].hex;
    tpl.value = "";
    try {
      if (isNew.value) {
        templates.value = (await api<{ templates: Tpl[] }>("/api/labels/new")).templates ?? [];
      } else {
        const r = await api<{ label: { Name: string; Color: string }; templates: Tpl[]; selected_template: string }>(
          "/api/labels/" + props.labelId + "/edit",
        );
        name.value = r.label.Name;
        color.value = r.label.Color;
        templates.value = r.templates ?? [];
        tpl.value = r.selected_template || "";
      }
    } catch (e) {
      err.value = e instanceof Error ? e.message : t("common.loadFailed");
    }
  },
  { immediate: true },
);

function close() {
  emit("update:modelValue", false);
}

async function save() {
  err.value = "";
  busy.value = true;
  try {
    const body = { name: name.value.trim(), color: color.value, default_template_type: tpl.value };
    await postJson(isNew.value ? "/api/labels" : "/api/labels/" + props.labelId, body);
    toast.success(isNew.value ? t("toast.labelCreated") : t("toast.labelSaved"));
    labelsVersion.value++;
    emit("saved");
    close();
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    busy.value = false;
  }
}

async function remove() {
  const ok = await confirmAlert({
    title: t("settings.labels.deleteTitle"),
    message: t("settings.labels.deleteMsg"),
    confirmLabel: t("common.delete"),
    variant: "danger",
  });
  if (!ok) return;
  try {
    await postJson("/api/labels/" + props.labelId + "/delete", {});
    toast.success(t("toast.labelDeleted"));
    labelsVersion.value++;
    emit("saved");
    close();
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.deleteFailed"));
  }
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="isNew ? $t('settings.labels.newTitle') : $t('settings.labels.editTitle')" @update:model-value="emit('update:modelValue', $event)">
    <form :id="fid" class="flex flex-col gap-4" @submit.prevent="save">
      <div class="field">
        <label :for="fid + 'n'">{{ $t("settings.labels.name") }}</label>
        <input :id="fid + 'n'" v-model="name" class="inp" required maxlength="128" />
      </div>
      <div class="field">
        <span :id="fid + 'c'" class="flabel">{{ $t("settings.labels.color") }}</span>
        <div class="flex flex-wrap gap-2.5" role="group" :aria-labelledby="fid + 'c'">
          <button
            v-for="c in LABEL_COLORS"
            :key="c.id"
            type="button"
            class="h-8 w-8 cursor-pointer rounded-full border-0"
            :style="{ background: c.hex, outline: color.toLowerCase() === c.hex.toLowerCase() ? '2px solid var(--ink)' : undefined, outlineOffset: '3px' }"
            :aria-pressed="color.toLowerCase() === c.hex.toLowerCase()"
            :aria-label="color.toLowerCase() === c.hex.toLowerCase() ? $t('appearance.selected', { name: $t('settings.labels.colors.' + c.id) }) : $t('settings.labels.colors.' + c.id)"
            @click="color = c.hex"
          />
        </div>
      </div>
      <div class="field">
        <label :for="fid + 't'">{{ $t("settings.labels.suggestTemplate") }}</label>
        <select :id="fid + 't'" v-model="tpl" class="inp">
          <option value="">{{ $t("settings.labels.noTemplate") }}</option>
          <option v-for="x in templates" :key="x.ID" :value="x.ID">{{ x.DisplayName || x.ID }}</option>
        </select>
        <span class="mut text-[13px]">{{ $t("settings.labels.suggestHelp") }}</span>
      </div>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    </form>
    <template #footer>
      <div class="flex w-full items-center" :class="isNew ? 'justify-end' : 'justify-between'">
        <button v-if="!isNew" type="button" class="btn ghost" style="color: var(--danger-text)" @click="remove">{{ $t("common.delete") }}</button>
        <span class="flex gap-2">
          <button type="button" class="btn ghost" @click="close">{{ $t("common.cancel") }}</button>
          <button type="submit" :form="fid" class="btn pri" :disabled="busy">{{ $t("common.save") }}</button>
        </span>
      </div>
    </template>
  </FxModal>
</template>
