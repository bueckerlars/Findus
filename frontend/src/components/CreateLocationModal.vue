<script setup lang="ts">
import { ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { postJson } from "../api";
import { toast } from "../composables/useToast";
import FxModal from "./FxModal.vue";
import LocationPicker from "./LocationPicker.vue";
import LocationIconPicker from "./LocationIconPicker.vue";
import { suggestPlaceIcon } from "../utils/placeIcons";

const { t } = useI18n();

const props = defineProps<{
  modelValue: boolean;
  initialParentId?: string;
}>();

const emit = defineEmits<{ "update:modelValue": [boolean] }>();

const router = useRouter();

const name = ref("");
const description = ref("");
const parentId = ref("");
const icon = ref("");
const iconPicked = ref(false); // until the user picks, the icon follows the typed name
const err = ref("");
const busy = ref(false);

function load() {
  if (!props.modelValue) return;
  err.value = "";
  parentId.value = props.initialParentId?.trim() || "";
  name.value = "";
  description.value = "";
  icon.value = "";
  iconPicked.value = false;
}

watch(name, (n) => {
  if (!iconPicked.value) icon.value = suggestPlaceIcon(n);
});

watch(
  () => props.modelValue,
  (open) => {
    if (open) load();
  },
);

watch(
  () => props.initialParentId,
  () => {
    load();
  },
);

function close() {
  emit("update:modelValue", false);
}

async function save() {
  err.value = "";
  busy.value = true;
  try {
    const r = await postJson<{ next: string }>("/api/locations", {
      name: name.value,
      description: description.value,
      icon: icon.value,
      parent_id: parentId.value,
    });
    toast.success(t("toast.locationCreated"));
    close();
    await router.push(r.next);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="t('locations.newTitle')" @update:model-value="emit('update:modelValue', $event)">
    <p v-if="err" class="note" role="alert">{{ err }}</p>
    <form id="fx-create-location-form" class="contents" @submit.prevent="save">
      <div class="field">
        <label for="fx-create-loc-name">{{ t("locations.name") }}</label>
        <input id="fx-create-loc-name" v-model="name" class="inp" required />
      </div>
      <div class="field">
        <span id="fx-create-loc-icon" class="flabel">{{ t("placeIcons.icon") }}</span>
        <LocationIconPicker :model-value="icon" labelledby="fx-create-loc-icon" @update:model-value="icon = $event" @pick="iconPicked = true" />
      </div>
      <div class="field">
        <label for="fx-create-loc-parent">{{ t("locations.parent") }}</label>
        <LocationPicker id="fx-create-loc-parent" v-model="parentId" :none-label="t('locations.topLevel')" />
      </div>
      <div class="field">
        <label for="fx-create-loc-desc">{{ t("locations.description") }}</label>
        <textarea id="fx-create-loc-desc" v-model="description" class="inp" :placeholder="t('locations.descriptionPlaceholder')" style="min-height: 64px" />
      </div>
    </form>
    <template #footer>
      <button type="button" class="btn ghost" :disabled="busy" @click="close">{{ t("common.cancel") }}</button>
      <button type="submit" form="fx-create-location-form" class="btn pri" :disabled="busy" :aria-busy="busy || undefined">{{ t("locations.create") }}</button>
    </template>
  </FxModal>
</template>
