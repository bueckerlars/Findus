<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { shrinkPhoto } from "../utils/photo";
import { templateFieldError, type RuleField } from "../utils/templateFieldValidation";
import { api } from "../api";
import { useSession } from "../session";
import { PERM_LABELS_WRITE } from "../permissions";
import { toast } from "../composables/useToast";
import FxModal from "./FxModal.vue";
import FxIcon from "./FxIcon.vue";
import LocationPicker from "./LocationPicker.vue";
import FxAlert from "./primitives/FxAlert.vue";
import LabelTokenInput from "./item/LabelTokenInput.vue";
import TemplateFieldInput from "./item/TemplateFieldInput.vue";

const { t } = useI18n();
const { isAdmin, can } = useSession();
const canCreateLabels = computed(() => isAdmin.value || can(PERM_LABELS_WRITE));

type Label = { ID: string; Name: string; Color: string; DefaultTemplateType?: string | null };
type ItemTemplate = { ID: string; DisplayName: string };

const props = defineProps<{
  modelValue: boolean;
  initialLocationId?: string;
  initialName?: string;
  qrToken?: string;
}>();
const emit = defineEmits<{ "update:modelValue": [boolean] }>();
const router = useRouter();

const name = ref("");
const description = ref("");
const locationId = ref("");
const templateType = ref("");
const templateTouched = ref(false);
const templateHint = ref("");
const templates = ref<ItemTemplate[]>([]);
const allLabels = ref<Label[]>([]);
const selectedIds = ref<string[]>([]);
const fields = ref<RuleField[]>([]);
const fieldVals = ref<Record<string, string>>({});
const addPairs = ref<{ k: string; v: string }[]>([]);
const photo = ref<File | null>(null);
const photoPreviewUrl = ref<string | null>(null);
const photoInputRef = ref<HTMLInputElement | null>(null);
const cameraInputRef = ref<HTMLInputElement | null>(null);
const nameInput = ref<HTMLInputElement | null>(null);
const hasTouchCamera = window.matchMedia("(pointer: coarse)").matches;
const phoneMq = window.matchMedia("(max-width: 639px)");
const isPhone = ref(phoneMq.matches);
const photoDragging = ref(false);
const err = ref("");
const noLocations = ref(false);
const busy = ref(false);
const tried = ref(false);
const createAnother = ref(false);
const extrasOpen = ref(false);
const labelAdd = ref(false);
async function showLabelInput() {
  labelAdd.value = true;
  await nextTick();
  (document.querySelector("#fx-create-item-form input[role=combobox]") as HTMLInputElement | null)?.focus();
}

const fieldErrors = computed(() => {
  const out: Record<string, string> = {};
  for (const f of fields.value) {
    const e = templateFieldError(f, fieldVals.value[f.key] ?? "", t);
    if (e) out[f.key] = e;
  }
  return out;
});
const shownErrors = computed(() => (tried.value ? fieldErrors.value : {}));
const qrShort = computed(() => (props.qrToken ?? "").slice(0, 8));

async function loadFields() {
  if (!templateType.value) {
    fields.value = [];
    fieldVals.value = {};
    return;
  }
  const r = await api<{ fields: RuleField[] }>("/api/items/new/fields?template_type=" + encodeURIComponent(templateType.value));
  fields.value = r.fields ?? [];
  fieldVals.value = Object.fromEntries(fields.value.map((f) => [f.key, fieldVals.value[f.key] ?? ""]));
}

async function onTplChange() {
  templateTouched.value = true;
  templateHint.value = "";
  fieldVals.value = {};
  tried.value = false;
  await loadFields();
}

/** The first selected label with a default template suggests it, unless the user picked a template themselves. */
watch(selectedIds, async (ids) => {
  if (templateTouched.value) return;
  const lb = ids.map((i) => allLabels.value.find((l) => l.ID === i)).find((l) => l?.DefaultTemplateType);
  if (lb?.DefaultTemplateType && lb.DefaultTemplateType !== templateType.value && templates.value.some((x) => x.ID === lb.DefaultTemplateType)) {
    templateType.value = lb.DefaultTemplateType;
    fieldVals.value = {};
    await loadFields();
  }
  const last = ids.length ? allLabels.value.find((l) => l.ID === ids[ids.length - 1]) : undefined;
  templateHint.value = !ids.length
    ? ""
    : lb?.DefaultTemplateType
      ? t("createItem.templateSuggested", { label: lb.Name })
      : t("createItem.templateNoSuggestion", { label: last?.Name ?? "" });
});

async function load() {
  err.value = "";
  if (!props.modelValue) return;
  const locQ = props.initialLocationId?.trim() || "";
  const r = await api<{
    no_locations?: boolean;
    selected_location?: string;
    all_labels?: Label[];
    templates?: ItemTemplate[];
    default_template_id?: string;
  }>("/api/items/new" + (locQ ? "?location_id=" + encodeURIComponent(locQ) : ""));
  if (r.no_locations) {
    noLocations.value = true;
    return;
  }
  noLocations.value = false;
  locationId.value = r.selected_location || locQ || "";
  allLabels.value = r.all_labels || [];
  templates.value = r.templates || [];
  templateType.value = r.default_template_id || r.templates?.[0]?.ID || "";
  templateTouched.value = false;
  templateHint.value = "";
  selectedIds.value = [];
  fieldVals.value = {};
  await loadFields();
  resetEntry();
  name.value = props.initialName ?? "";
}

function resetEntry() {
  addPairs.value = [];
  name.value = "";
  description.value = "";
  fieldVals.value = Object.fromEntries(fields.value.map((f) => [f.key, ""]));
  tried.value = false;
  extrasOpen.value = false;
  labelAdd.value = false;
  clearPhoto();
}

function revokePhotoPreview() {
  if (photoPreviewUrl.value) {
    URL.revokeObjectURL(photoPreviewUrl.value);
    photoPreviewUrl.value = null;
  }
}
function onMq() {
  isPhone.value = phoneMq.matches;
}
onMounted(() => phoneMq.addEventListener("change", onMq));
onUnmounted(() => {
  phoneMq.removeEventListener("change", onMq);
  revokePhotoPreview();
});

watch(
  () => props.modelValue,
  (open) => {
    if (open) void load();
  },
);
watch(
  () => props.initialLocationId,
  () => {
    if (props.modelValue) void load();
  },
);

function setPhotoFromFile(file: File | undefined | null) {
  if (!file || !file.type.startsWith("image/")) return;
  revokePhotoPreview();
  photo.value = file;
  photoPreviewUrl.value = URL.createObjectURL(file);
}
function onPhotoDrop(e: DragEvent) {
  photoDragging.value = false;
  setPhotoFromFile(e.dataTransfer?.files?.[0]);
}
function onPhoto(e: Event) {
  const input = e.target as HTMLInputElement;
  setPhotoFromFile(input.files?.[0]);
  input.value = "";
}
function onPaste(e: ClipboardEvent) {
  if (!props.modelValue) return;
  setPhotoFromFile(Array.from(e.clipboardData?.files ?? []).find((f) => f.type.startsWith("image/")));
}
onMounted(() => document.addEventListener("paste", onPaste));
onUnmounted(() => document.removeEventListener("paste", onPaste));

function clearPhoto() {
  revokePhotoPreview();
  photo.value = null;
  photoDragging.value = false;
  if (photoInputRef.value) photoInputRef.value.value = "";
}

function close() {
  emit("update:modelValue", false);
}

async function submit(another = false) {
  tried.value = true;
  err.value = "";
  if (!name.value.trim()) {
    nameInput.value?.focus();
    return;
  }
  if (Object.keys(fieldErrors.value).length) {
    extrasOpen.value = true;
    return;
  }
  busy.value = true;
  const fd = new FormData();
  fd.append("name", name.value.trim());
  if (props.qrToken) fd.append("qr_token", props.qrToken);
  fd.append("description", description.value);
  fd.append("location_id", locationId.value);
  fd.append("template_type", templateType.value);
  for (const lid of selectedIds.value) fd.append("label_id", lid);
  for (const row of addPairs.value) {
    const k = row.k.trim();
    if (k !== "") {
      fd.append("add_k", k);
      fd.append("add_v", row.v);
    }
  }
  for (const f of fields.value) fd.append(f.key, fieldVals.value[f.key] ?? "");
  try {
    if (photo.value) fd.append("photo", await shrinkPhoto(photo.value), photo.value.name);
    const r = await api<{ next: string }>("/api/items", { method: "POST", body: fd });
    toast.success(t("toast.itemCreated"));
    if (another && !props.qrToken) {
      resetEntry();
      await nextTick();
      nameInput.value?.focus();
    } else {
      close();
      await router.push(r.next);
    }
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <!-- Phone: MobileAdd.dc.html full-screen sheet; desktop: dialog below. -->
  <Teleport v-if="isPhone" to="body">
    <div v-if="modelValue" class="ma" role="dialog" aria-modal="true" aria-labelledby="ma-title" @keydown.esc="close">
      <header class="ma-h">
        <button type="button" class="btn ghost" @click="close">{{ $t("common.cancel") }}</button>
        <h1 id="ma-title" class="h2">{{ t("createItem.title") }}</h1>
        <span class="ma-badge"><span v-if="qrToken" class="id">{{ qrShort }}</span></span>
      </header>
      <FxAlert v-if="noLocations" tone="warning" class="m-4">{{ $t("createItem.needLocationFirst") }}</FxAlert>
      <form v-else id="fx-create-item-form" class="ma-b" novalidate @submit.prevent="submit(false)">
        <FxAlert v-if="err">{{ err }}</FxAlert>
        <input ref="photoInputRef" type="file" accept="image/*" class="sr-only" tabindex="-1" @change="onPhoto" />
        <input ref="cameraInputRef" type="file" accept="image/*" capture="environment" class="sr-only" tabindex="-1" @change="onPhoto" />
        <button type="button" class="c4 ma-photo" :aria-label="photo ? $t('createItem.photoReplaceAria') : $t('createItem.photoAddAria')" @click="(hasTouchCamera ? cameraInputRef : photoInputRef)?.click()">
          <img v-if="photoPreviewUrl" :src="photoPreviewUrl" alt="" style="position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover" />
          <template v-else>
            <span class="ic" style="width: 44px; height: 44px; border-radius: 12px; background: var(--surface); color: var(--accent); box-shadow: var(--sh-2)"><FxIcon name="camera" :size="22" /></span>
            {{ $t("createItem.takePhoto") }}
            <span style="font-size: 13px; font-weight: 500; opacity: 0.8">{{ $t("createItem.orGallery") }}</span>
          </template>
        </button>
        <div v-if="photo || hasTouchCamera" class="flex gap-2">
          <button v-if="hasTouchCamera" type="button" class="btn sm" @click="photoInputRef?.click()">{{ $t("createItem.orGalleryShort") }}</button>
          <button v-if="photo" type="button" class="btn ghost sm" style="color: var(--danger-text)" @click="clearPhoto">{{ $t("common.remove") }}</button>
        </div>
        <div class="field">
          <label for="fx-create-item-name">{{ $t("labelForm.name") }}</label>
          <input id="fx-create-item-name" ref="nameInput" v-model="name" class="inp" :class="{ err: tried && !name.trim() }" :placeholder="$t('createItem.namePh')" style="height: 42px; font-size: 15px" autocomplete="off" />
          <span v-if="tried && !name.trim()" class="ferr" role="alert">{{ $t("createItem.nameRequired") }}</span>
        </div>
        <div class="panel" style="overflow: visible">
          <div class="ma-row">
            <label for="fx-create-item-loc" class="mut" style="font-size: 12px">{{ $t("createItem.location") }}</label>
            <LocationPicker id="fx-create-item-loc" v-model="locationId" :change-label="$t('createItem.change')" />
          </div>
          <div class="ma-row" style="border-top: 1px solid var(--line-2)">
            <button v-if="!selectedIds.length && !labelAdd" type="button" class="chip add" style="align-self: flex-start; height: 28px" @click="showLabelInput">+ {{ $t("createItem.addLabel") }}</button>
            <LabelTokenInput v-else v-model="selectedIds" :labels="allLabels" :can-create="canCreateLabels" @created="allLabels = [...allLabels, $event]" />
          </div>
        </div>
        <div class="panel ma-more">
          <details>
            <summary>{{ $t("createItem.template") }}<span class="v">{{ templates.find((x) => x.ID === templateType)?.DisplayName || templateType }}</span></summary>
            <div class="ma-d">
              <select id="fx-create-item-tpl" v-model="templateType" class="inp" :aria-label="$t('createItem.template')" @change="onTplChange">
                <option v-for="tpl in templates" :key="tpl.ID" :value="tpl.ID">{{ tpl.DisplayName || tpl.ID }}</option>
              </select>
              <span v-if="templateHint" class="mut" style="font-size: 13px">{{ templateHint }}</span>
              <TemplateFieldInput v-for="f in fields" :key="f.key" v-model="fieldVals[f.key]" :field="f" :error="shownErrors[f.key]" />
            </div>
          </details>
          <details>
            <summary>{{ $t("itemDetail.description") }}<span class="v">{{ description ? "" : $t("createItem.optional") }}</span></summary>
            <div class="ma-d"><textarea v-model="description" class="inp" :aria-label="$t('itemDetail.description')" /></div>
          </details>
          <details>
            <summary>{{ $t("itemDetail.customAttrs") }}<span class="v">{{ addPairs.length ? addPairs.length : $t("createItem.optional") }}</span></summary>
            <div class="ma-d">
              <div v-for="(row, i) in addPairs" :key="i" class="flex items-center gap-2">
                <input v-model="row.k" class="inp" style="flex: 1" :aria-label="$t('itemDetail.keyPh')" :placeholder="$t('itemDetail.keyPh')" />
                <input v-model="row.v" class="inp" style="flex: 2" :aria-label="$t('itemDetail.valuePh')" :placeholder="$t('itemDetail.valuePh')" />
                <button type="button" class="btn ghost icon" :aria-label="$t('itemDetail.removeField', { name: row.k || String(i + 1) })" @click="addPairs = addPairs.filter((_, j) => j !== i)"><FxIcon name="close" :stroke-width="2" /></button>
              </div>
              <button type="button" class="btn ghost sm" style="align-self: flex-start" @click="addPairs = [...addPairs, { k: '', v: '' }]">+ {{ $t("itemDetail.addField") }}</button>
            </div>
          </details>
        </div>
      </form>
      <div class="ma-f">
        <button type="button" class="btn lg" style="flex: 1" :disabled="busy || noLocations || !!qrToken" @click="submit(true)">{{ $t("createItem.saveNext") }}</button>
        <button type="button" class="btn pri lg" style="flex: 1" :disabled="busy || noLocations" @click="submit(false)">{{ $t("common.save") }}</button>
      </div>
    </div>
  </Teleport>
  <FxModal
    v-else
    :model-value="modelValue"
    :title="t('createItem.title')"
    max-width-class="max-w-[760px] max-sm:!h-full max-sm:!max-h-full max-sm:!rounded-none"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <FxAlert v-if="noLocations" tone="warning">{{ $t("createItem.needLocationFirst") }}</FxAlert>
    <form v-else id="fx-create-item-form" style="display: flex; flex-direction: column; gap: 16px" novalidate @submit.prevent="submit(createAnother)">
      <FxAlert v-if="err">{{ err }}</FxAlert>
      <p v-if="qrToken" class="mut" style="margin: 0; display: flex; align-items: center; gap: 8px">
        {{ $t("createItem.withLabel") }} <span class="id">{{ qrShort }}</span>
      </p>
      <div style="display: flex; flex-wrap: wrap; gap: 24px; align-items: flex-start">
        <div
          :style="{ flex: isPhone ? '1 1 100%' : '1 1 220px', maxWidth: isPhone ? 'none' : '260px', display: 'flex', flexDirection: 'column', gap: '8px' }"
          @dragenter.prevent="photoDragging = true"
          @dragover.prevent
          @dragleave.prevent="photoDragging = false"
          @drop.prevent="onPhotoDrop"
        >
          <input ref="photoInputRef" type="file" accept="image/*" class="sr-only" tabindex="-1" @change="onPhoto" />
          <button
            type="button"
            :aria-label="photo ? $t('createItem.photoReplaceAria') : $t('createItem.photoAddAria')"
            :style="{
              width: '100%',
              aspectRatio: isPhone ? 'auto' : '1 / 1',
              height: isPhone ? '180px' : 'auto',
              border: photoDragging ? '1.5px dashed var(--accent)' : '1.5px dashed var(--line-hover)',
              borderRadius: '10px',
              background: photoDragging ? 'var(--accent-soft)' : 'var(--surface-2)',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              gap: '8px',
              fontSize: '15px',
              fontWeight: 600,
              color: 'var(--ink)',
              cursor: 'pointer',
              overflow: 'hidden',
              padding: 0,
            }"
            @click="photoInputRef?.click()"
          >
            <img v-if="photoPreviewUrl" :src="photoPreviewUrl" alt="" style="width: 100%; height: 100%; object-fit: cover" />
            <template v-else>
              <FxIcon name="camera" :size="32" :stroke-width="1.5" />
              {{ $t("createItem.photoAdd") }}
              <span class="mut" style="font-weight: 400; text-align: center; padding: 0 16px">{{ $t("createItem.photoHint") }}</span>
            </template>
          </button>
          <div v-if="photo || hasTouchCamera" style="display: flex; gap: 8px; flex-wrap: wrap">
            <template v-if="hasTouchCamera">
              <input ref="cameraInputRef" type="file" accept="image/*" capture="environment" class="sr-only" tabindex="-1" @change="onPhoto" />
              <button type="button" class="btn sm" @click="cameraInputRef?.click()">{{ $t("createItem.takePhoto") }}</button>
            </template>
            <button v-if="photo" type="button" class="btn ghost sm" style="color: var(--danger-text)" @click="clearPhoto">{{ $t("common.remove") }}</button>
          </div>
        </div>

        <div style="flex: 1 1 340px; min-width: 0; display: flex; flex-direction: column; gap: 16px">
          <div class="field">
            <label for="fx-create-item-name">{{ $t("labelForm.name") }}</label>
            <input
              id="fx-create-item-name"
              ref="nameInput"
              v-model="name"
              class="inp"
              :class="{ err: tried && !name.trim() }"
              :placeholder="$t('createItem.namePh')"
              :style="isPhone ? { height: '50px', fontSize: '17px' } : undefined"
              autocomplete="off"
            />
            <span v-if="tried && !name.trim()" class="ferr" role="alert">{{ $t("createItem.nameRequired") }}</span>
          </div>
          <div class="field">
            <label for="fx-create-item-loc">{{ $t("createItem.location") }}</label>
            <LocationPicker id="fx-create-item-loc" v-model="locationId" :change-label="$t('createItem.change')" />
            <span v-if="initialLocationId" class="mut" style="font-size: 13px">{{ $t("createItem.locationPrefilled") }}</span>
          </div>
          <div class="field">
            <span class="flabel">{{ $t("createItem.labelsSection") }}</span>
            <button v-if="!selectedIds.length && !labelAdd" type="button" class="chip add" style="align-self: flex-start; height: 28px" @click="showLabelInput">+ {{ $t("createItem.addLabel") }}</button>
            <LabelTokenInput v-else v-model="selectedIds" :labels="allLabels" :can-create="canCreateLabels" @created="allLabels = [...allLabels, $event]" />
          </div>
          <div class="field">
            <label for="fx-create-item-tpl">{{ $t("createItem.template") }}</label>
            <select id="fx-create-item-tpl" v-model="templateType" class="inp" @change="onTplChange">
              <option v-for="tpl in templates" :key="tpl.ID" :value="tpl.ID">{{ tpl.DisplayName || tpl.ID }}</option>
            </select>
            <span v-if="templateHint" class="mut" style="font-size: 13px">{{ templateHint }}</span>
          </div>
          <div v-if="fields.length" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 14px 18px">
            <TemplateFieldInput v-for="f in fields" :key="f.key" v-model="fieldVals[f.key]" :field="f" :error="shownErrors[f.key]" />
          </div>
          <details :open="extrasOpen" style="border-top: 1px solid var(--line-2); padding-top: 12px" @toggle="extrasOpen = ($event.target as HTMLDetailsElement).open">
            <summary style="cursor: pointer; font-weight: 600; font-size: 14px">{{ $t("createItem.extras") }}</summary>
            <div style="display: flex; flex-direction: column; gap: 14px; padding-top: 14px">
              <div class="field">
                <label for="fx-create-item-desc">{{ $t("itemDetail.description") }}</label>
                <textarea id="fx-create-item-desc" v-model="description" class="inp" />
              </div>
              <div style="display: flex; flex-direction: column; gap: 8px">
                <span class="flabel">{{ $t("itemDetail.customAttrs") }}</span>
                <p class="help">{{ $t("itemDetail.customAttrsHelp") }}</p>
                <div v-for="(row, i) in addPairs" :key="i" style="display: flex; gap: 8px; align-items: center">
                  <input v-model="row.k" class="inp" style="flex: 1" :aria-label="$t('itemDetail.keyPh')" :placeholder="$t('itemDetail.keyPh')" />
                  <input v-model="row.v" class="inp" style="flex: 2" :aria-label="$t('itemDetail.valuePh')" :placeholder="$t('itemDetail.valuePh')" />
                  <button type="button" class="btn ghost icon" :aria-label="$t('itemDetail.removeField', { name: row.k || String(i + 1) })" @click="addPairs = addPairs.filter((_, j) => j !== i)">
                    <FxIcon name="close" :stroke-width="2" />
                  </button>
                </div>
                <button type="button" class="btn ghost sm" style="align-self: flex-start" @click="addPairs = [...addPairs, { k: '', v: '' }]">+ {{ $t("itemDetail.addField") }}</button>
              </div>
            </div>
          </details>
        </div>
      </div>
    </form>

    <template #footer>
      <div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px; width: 100%">
        <template v-if="isPhone">
          <button type="button" class="btn lg" style="flex: 1" :disabled="busy || noLocations || !!qrToken" @click="submit(true)">{{ $t("createItem.saveNext") }}</button>
          <button type="button" class="btn pri lg" style="flex: 1" :disabled="busy || noLocations" @click="submit(false)">{{ $t("common.save") }}</button>
        </template>
        <template v-else>
          <label v-if="!qrToken && !noLocations" style="display: flex; align-items: center; gap: 8px; margin-right: auto; font-size: 14px">
            <input v-model="createAnother" type="checkbox" class="cb" /> {{ $t("createItem.another") }}
          </label>
          <span v-else style="margin-right: auto"></span>
          <button type="button" class="btn ghost" :disabled="busy" @click="close">{{ $t("common.cancel") }}</button>
          <button v-if="!noLocations" type="submit" form="fx-create-item-form" class="btn pri" :disabled="busy">{{ $t("createItem.create") }}</button>
        </template>
      </div>
    </template>
  </FxModal>
</template>

<style scoped>
.ma { position: fixed; inset: 0; z-index: 60; display: flex; flex-direction: column; background: var(--bg); color: var(--ink); }
.ma-h { flex: none; display: flex; align-items: center; justify-content: space-between; padding: calc(8px + env(safe-area-inset-top, 0px)) 8px 8px; }
.ma-badge { width: 96px; display: flex; justify-content: flex-end; padding-right: 10px; }
.ma-b { flex: 1; overflow-y: auto; padding: 4px 16px 16px; display: flex; flex-direction: column; gap: 14px; }
.ma-photo { position: relative; flex: none; height: 150px; border: 0; border-radius: 14px; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; font-size: 15px; font-weight: 650; cursor: pointer; overflow: hidden; box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.05); }
.ma-row { padding: 12px 14px; display: flex; flex-direction: column; gap: 6px; }
.ma-more summary { display: flex; align-items: center; gap: 12px; min-height: 44px; padding: 0 14px; font-size: 14px; font-weight: 500; cursor: pointer; list-style: none; }
.ma-more summary::-webkit-details-marker { display: none; }
.ma-more details + details { border-top: 1px solid var(--line-2); }
.ma-more .v { margin-left: auto; color: var(--muted); font-weight: 400; }
.ma-d { display: flex; flex-direction: column; gap: 10px; padding: 0 14px 14px; }
.ma-f { flex: none; display: flex; gap: 8px; padding: 12px 16px calc(12px + env(safe-area-inset-bottom, 0px)); background: var(--surface); border-top: 1px solid var(--line); box-shadow: 0 -4px 16px rgba(20, 48, 44, 0.06); }
</style>
