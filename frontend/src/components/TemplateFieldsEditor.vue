<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import FxIcon from "./FxIcon.vue";
import type { ParseFieldsIssue, TemplateField, TemplateWidget } from "../types/templateFields";
import { emptyTemplateField, parseTemplateFieldsJson, serializeTemplateFields } from "../types/templateFields";
import { formatParseFieldsIssue } from "../utils/fieldValidationMessages";

/** Template field rows per AdminDialogs.dc.html (label / key / type, then options or pattern + range). v-model is the `fields_json` string. */
const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const { t, locale } = useI18n();

const rows = ref<TemplateField[]>([]);
const parseIssue = ref<ParseFieldsIssue | null>(null);
const syncingFromParent = ref(false);
const newOption = ref<Record<number, string>>({});

const parseErrorText = computed(() => (parseIssue.value ? formatParseFieldsIssue(parseIssue.value, t) : ""));
/** Row indexes whose key repeats an earlier row. */
const duplicateAt = computed(() => {
  const seen = new Set<string>();
  const dup = new Set<number>();
  rows.value.forEach((f, i) => {
    const k = f.key.trim();
    if (k && seen.has(k)) dup.add(i);
    seen.add(k);
  });
  return dup;
});

function loadFromProp(s: string) {
  const r = parseTemplateFieldsJson(s);
  if (!r.ok) {
    parseIssue.value = r.issue;
    return;
  }
  parseIssue.value = null;
  syncingFromParent.value = true;
  rows.value = r.fields;
  nextTick(() => {
    syncingFromParent.value = false;
  });
}

watch(
  () => props.modelValue,
  (s) => {
    if (serializeTemplateFields(rows.value) === s) return;
    loadFromProp(s);
  },
  { immediate: true },
);

watch(
  () => locale.value,
  () => {
    if (parseIssue.value) parseIssue.value = { ...parseIssue.value };
  },
);

watch(
  rows,
  () => {
    if (syncingFromParent.value) return;
    parseIssue.value = null;
    emit("update:modelValue", serializeTemplateFields(rows.value));
  },
  { deep: true },
);

function addField() {
  rows.value = [...rows.value, emptyTemplateField()];
}

function removeField(index: number) {
  rows.value = rows.value.filter((_, i) => i !== index);
}

function moveField(index: number, delta: number) {
  const j = index + delta;
  if (j < 0 || j >= rows.value.length) return;
  const next = rows.value.slice();
  [next[index], next[j]] = [next[j]!, next[index]!];
  rows.value = next;
}

function onWidgetChange(f: TemplateField, w: TemplateWidget) {
  f.widget = w;
  if (w === "text") {
    f.options = [];
  } else {
    f.pattern = "";
    f.min_int = undefined;
    f.max_int = undefined;
    f.max_len = undefined;
    f.options = [];
  }
}

function addOption(f: TemplateField, i: number) {
  const v = (newOption.value[i] ?? "").trim();
  if (!v) return;
  if (!f.options) f.options = [];
  if (!f.options.some((o) => o.value === v)) f.options.push({ value: v, label: v });
  newOption.value[i] = "";
}

function removeOption(f: TemplateField, oi: number) {
  f.options = (f.options ?? []).filter((_, i) => i !== oi);
}

/** Empty string clears the number; `positive` rejects zero and below (max length). */
function numInput(raw: string, positive = false): number | undefined {
  const s = raw.trim();
  if (s === "") return undefined;
  const n = Number(s);
  if (!Number.isFinite(n) || (positive && n <= 0)) return undefined;
  return Math.trunc(n);
}
</script>

<template>
  <div class="flex flex-col">
    <p v-if="parseErrorText" class="note mb-2">{{ parseErrorText }}</p>
    <div v-if="rows.length" class="tfe-row tfe-head" aria-hidden="true">
      <span /><span>{{ $t("templateEditor.label") }}</span><span>{{ $t("templateEditor.key") }}</span><span>{{ $t("templateEditor.type") }}</span><span />
    </div>
    <p v-else class="help py-2">{{ $t("templateEditor.empty") }}</p>

    <template v-for="(f, i) in rows" :key="i">
      <div class="tfe-row">
        <span class="flex flex-col">
          <button type="button" class="btn ghost icon sm !h-5 !w-7" :disabled="i === 0" :aria-label="$t('templateEditor.moveUp')" @click="moveField(i, -1)"><FxIcon name="chevronUp" :size="14" /></button>
          <button type="button" class="btn ghost icon sm !h-5 !w-7" :disabled="i === rows.length - 1" :aria-label="$t('templateEditor.moveDown')" @click="moveField(i, 1)"><FxIcon name="chevronDown" :size="14" /></button>
        </span>
        <input v-model="f.label" class="inp" :aria-label="$t('templateEditor.label') + ' ' + (i + 1)" :placeholder="$t('templateEditor.labelPh')" />
        <input v-model="f.key" class="inp mono" :class="{ err: duplicateAt.has(i) }" style="font-size: 14px" :aria-label="$t('templateEditor.key') + ' ' + (i + 1)" :placeholder="$t('templateEditor.keyPh')" spellcheck="false" />
        <select class="inp" :value="f.widget" :aria-label="$t('templateEditor.type') + ' ' + (i + 1)" @change="onWidgetChange(f, ($event.target as HTMLSelectElement).value as TemplateWidget)">
          <option value="text">{{ $t("templateEditor.widgetText") }}</option>
          <option value="select">{{ $t("templateEditor.widgetSelect") }}</option>
        </select>
        <button type="button" class="btn ghost icon" :aria-label="$t('templateEditor.removeField', { n: i + 1 })" @click="removeField(i)"><FxIcon name="close" /></button>
      </div>
      <p v-if="duplicateAt.has(i)" class="ferr tfe-sub !mt-0">{{ $t("templateEditor.duplicateKey", { key: f.key.trim() }) }}</p>
      <div class="tfe-sub tfe-panel">
        <template v-if="f.widget === 'select'">
          <span class="flabel text-[13px]">{{ $t("templateEditor.options") }}</span>
          <div class="flex flex-wrap items-center gap-1.5">
            <span v-for="(o, oi) in f.options || []" v-show="o.value || o.label" :key="oi" class="lbl">
              {{ o.label || o.value }}
              <button type="button" class="cursor-pointer border-0 bg-transparent p-0 text-inherit" :aria-label="$t('templateEditor.removeOption', { name: o.label || o.value })" @click="removeOption(f, oi)">×</button>
            </span>
            <input
              v-model="newOption[i]"
              class="inp"
              style="width: 160px; height: 28px; font-size: 14px"
              :aria-label="$t('templateEditor.addValue')"
              :placeholder="$t('templateEditor.addValue')"
              @keydown.enter.prevent="addOption(f, i)"
              @blur="addOption(f, i)"
            />
          </div>
        </template>
        <div v-else class="grid grid-cols-3 gap-2.5">
          <div class="field col-span-3">
            <label class="!text-[13px]" :for="`tfpat-${i}`">{{ $t("templateEditor.pattern") }}</label>
            <input :id="`tfpat-${i}`" v-model="f.pattern" class="inp mono" style="font-size: 13px" spellcheck="false" />
          </div>
          <div class="field">
            <label class="!text-[13px]" :for="`tfmin-${i}`">{{ $t("templateEditor.minInt") }}</label>
            <input :id="`tfmin-${i}`" class="inp" inputmode="numeric" placeholder="–" :value="f.min_int ?? ''" @input="f.min_int = numInput(($event.target as HTMLInputElement).value)" />
          </div>
          <div class="field">
            <label class="!text-[13px]" :for="`tfmax-${i}`">{{ $t("templateEditor.maxInt") }}</label>
            <input :id="`tfmax-${i}`" class="inp" inputmode="numeric" placeholder="–" :value="f.max_int ?? ''" @input="f.max_int = numInput(($event.target as HTMLInputElement).value)" />
          </div>
          <div class="field">
            <label class="!text-[13px]" :for="`tfml-${i}`">{{ $t("templateEditor.maxLen") }}</label>
            <input :id="`tfml-${i}`" class="inp" inputmode="numeric" placeholder="–" :value="f.max_len ?? ''" @input="f.max_len = numInput(($event.target as HTMLInputElement).value, true)" />
          </div>
        </div>
        <label class="flex items-center gap-2.5 text-[14px]"><input v-model="f.required" type="checkbox" class="cb" /> {{ $t("common.required") }}</label>
      </div>
    </template>

    <div><button type="button" class="btn ghost sm" @click="addField">+ {{ $t("templateEditor.addField") }}</button></div>
  </div>
</template>

<style scoped>
.tfe-row {
  display: grid;
  grid-template-columns: 28px minmax(0, 2fr) minmax(0, 1.4fr) minmax(0, 1.2fr) 40px;
  gap: 10px;
  align-items: center;
  padding: 10px 0;
  border-top: 1px solid var(--line-2);
}
.tfe-head {
  border-top: 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--muted);
}
.tfe-sub {
  margin: 0 0 10px 38px;
}
.tfe-panel {
  padding: 12px 14px;
  background: var(--surface-2);
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
@media (max-width: 640px) {
  .tfe-row {
    grid-template-columns: 28px minmax(0, 1fr) 40px;
  }
  .tfe-row > :nth-child(3),
  .tfe-row > :nth-child(4) {
    grid-column: 2 / 3;
  }
  .tfe-head {
    display: none;
  }
  .tfe-sub {
    margin-left: 0;
  }
}
</style>
