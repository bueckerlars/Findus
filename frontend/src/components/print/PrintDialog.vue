<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import FxModal from "../FxModal.vue";
import { toast } from "../../composables/useToast";
import {
  connectNiimbot,
  disconnectNiimbot,
  niimbotPrinter,
  niimbotSupport,
  printNiimbotLabels,
  type NiimbotLabel,
  type NiimbotTransport,
} from "../../utils/niimbot";
import { niimbotErrorMessage, niimbotSettings, niimbotSizeValid, useNiimbotPreview } from "./niimbotSettings";

type Tab = "niimbot" | "qr";

/** Unified print dialog (PrintDialog.dc.html, QrDialog.dc.html). A tab shows only when its input is given. */
const props = defineProps<{
  /** Niimbot tab: loads the labels to print. */
  load?: () => Promise<NiimbotLabel[]>;
  /** QR tab: PNG of the QR code. */
  pngUrl?: string;
  /** QR tab: sanitized for the `findus-{base}-qr.png` download name. */
  downloadName?: string;
  /** QR tab: name under the code. */
  qrName?: string;
  /** QR tab: ID tag under the name. */
  qrId?: string;
  hint?: string;
  /** QR tab: link that "Link kopieren" copies; defaults to the current page. */
  linkUrl?: string;
  initialTab?: Tab;
}>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();

const tabs = computed(() => [...(props.load ? ["niimbot" as const] : []), ...(props.pngUrl ? ["qr" as const] : [])]);
const tab = ref<Tab>(props.initialTab && tabs.value.includes(props.initialTab) ? props.initialTab : tabs.value[0]);

const labels = ref<NiimbotLabel[]>([]);
const loading = ref(false);
const connecting = ref(false);
const printing = ref(false);
const done = ref(0);
const cancelRequested = ref(false);
const loadError = ref("");
const actionError = ref("");

const first = computed(() => labels.value[0]);
const { preview, error: previewError } = useNiimbotPreview(first);
const error = computed(() => actionError.value || loadError.value || previewError.value);

if (props.load) {
  loading.value = true;
  props
    .load()
    .then((l) => (labels.value = l))
    .catch((e) => (loadError.value = niimbotErrorMessage(e, t)))
    .finally(() => (loading.value = false));
}

const title = computed(() =>
  tab.value === "niimbot" && labels.value.length > 1
    ? t("tools.dialogTitleMany", { n: labels.value.length })
    : t("tools.dialogTitle"),
);
const densities = computed(() => {
  const min = niimbotPrinter.value?.densityMin ?? 1;
  const max = niimbotPrinter.value?.densityMax ?? 5;
  return Array.from({ length: max - min + 1 }, (_, i) => min + i);
});
const unsupported = computed(() => !niimbotSupport.bluetooth && !niimbotSupport.serial);

async function connect(transport: NiimbotTransport) {
  actionError.value = "";
  connecting.value = true;
  try {
    await connectNiimbot(transport);
    niimbotSettings.density = niimbotPrinter.value?.densityDefault ?? niimbotSettings.density;
  } catch (e) {
    // Closing the browser's device chooser is not an error.
    if (!(e instanceof DOMException && e.name === "NotFoundError")) actionError.value = niimbotErrorMessage(e, t);
  } finally {
    connecting.value = false;
  }
}

async function print() {
  actionError.value = "";
  done.value = 0;
  cancelRequested.value = false;
  printing.value = true;
  try {
    await printNiimbotLabels(labels.value, {
      ...niimbotSettings,
      onPage: (n) => (done.value = n),
      cancelled: () => cancelRequested.value,
    });
    if (!cancelRequested.value) toast.success(t("tools.printed"));
  } catch (e) {
    actionError.value = `${niimbotErrorMessage(e, t)} (${t("tools.progress", { done: done.value, total: labels.value.length })})`;
  } finally {
    printing.value = false;
  }
}

function close() {
  // Closing mid-job would hide the cancel button while the printer keeps going.
  if (!printing.value) emit("close");
}

const downloadFilename = computed(() => {
  const raw = (props.downloadName || "item").replace(/[^\w\-._\s]+/g, "").trim().replace(/\s+/g, "-");
  return `findus-${raw.length ? raw.slice(0, 80) : "item"}-qr.png`;
});

function downloadPng() {
  const a = document.createElement("a");
  a.href = props.pngUrl!;
  a.download = downloadFilename.value;
  a.rel = "noopener";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(props.linkUrl || window.location.href);
    toast.success(t("tools.linkCopied"));
  } catch {
    toast.error(t("tools.copyFailed"));
  }
}

watch(() => props.pngUrl, () => emit("close"));
</script>

<template>
  <FxModal :model-value="true" :title="title" max-width-class="max-w-[520px]" @close="close">
    <div v-if="tabs.length > 1" class="seg" role="group" :aria-label="$t('tools.output')" style="align-self: flex-start">
      <button type="button" :aria-pressed="tab === 'niimbot'" :disabled="printing" @click="tab = 'niimbot'">Niimbot</button>
      <button type="button" :aria-pressed="tab === 'qr'" :disabled="printing" @click="tab = 'qr'">{{ $t("tools.qrImage") }}</button>
    </div>

    <template v-if="tab === 'niimbot'">
      <div v-if="error" class="note" role="alert" style="background: var(--danger-soft); color: var(--danger-text)">{{ error }}</div>

      <template v-if="niimbotPrinter">
        <div style="display: flex; align-items: center; gap: 10px">
          <span style="width: 10px; height: 10px; border-radius: 50%; background: var(--accent)" aria-hidden="true"></span>
          <span style="flex: 1; font-weight: 600">{{ niimbotPrinter.name }}</span>
          <button type="button" class="btn ghost sm" :disabled="printing" @click="disconnectNiimbot">{{ $t("tools.disconnect") }}</button>
        </div>
        <p v-if="loading" class="help">{{ $t("tools.loadingLabels") }}</p>
        <div v-else-if="preview" style="display: flex; justify-content: center; padding: 20px; background: var(--sunken); border-radius: 8px">
          <img :src="preview" :alt="$t('tools.preview')" style="max-width: 100%; max-height: 220px; background: #fff; border-radius: 4px; box-shadow: var(--sh-2)" />
        </div>
        <div style="display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px">
          <div class="field">
            <label for="pd-w">{{ $t("tools.widthMm") }}</label>
            <input id="pd-w" v-model.number="niimbotSettings.widthMm" type="number" min="10" max="200" class="inp" :disabled="printing" />
          </div>
          <div class="field">
            <label for="pd-h">{{ $t("tools.heightMm") }}</label>
            <input id="pd-h" v-model.number="niimbotSettings.heightMm" type="number" min="10" max="200" class="inp" :disabled="printing" />
          </div>
          <div class="field">
            <label for="pd-d">{{ $t("tools.density") }}</label>
            <select id="pd-d" v-model.number="niimbotSettings.density" class="inp" :disabled="printing">
              <option v-for="d in densities" :key="d" :value="d">{{ d }}</option>
            </select>
          </div>
        </div>
        <div v-if="printing" style="display: flex; flex-direction: column; gap: 6px">
          <div style="display: flex; justify-content: space-between; font-size: 14px" role="status">
            <span style="font-weight: 600">{{ $t("tools.printing") }}</span>
            <span class="mut">{{ $t("tools.progress", { done, total: labels.length }) }}</span>
          </div>
          <div role="progressbar" aria-valuemin="0" :aria-valuemax="labels.length" :aria-valuenow="done" :aria-label="$t('tools.printProgress')" style="height: 8px; border-radius: 4px; background: var(--sunken); overflow: hidden">
            <div :style="{ width: (labels.length ? (done / labels.length) * 100 : 0) + '%', height: '100%', background: 'var(--accent)' }"></div>
          </div>
        </div>
      </template>

      <div v-else-if="!unsupported" class="panel" style="padding: 18px; display: flex; flex-direction: column; gap: 12px; background: var(--surface-2)">
        <span style="font-weight: 600">{{ $t("tools.noPrinter") }}</span>
        <span class="help">{{ $t("tools.noPrinterHelp") }}</span>
        <div style="display: flex; gap: 8px; flex-wrap: wrap">
          <button v-if="niimbotSupport.bluetooth" type="button" class="btn pri" :disabled="connecting" @click="connect('bluetooth')">{{ $t("tools.connectBluetooth") }}</button>
          <button v-if="niimbotSupport.serial" type="button" class="btn" :disabled="connecting" @click="connect('serial')">{{ $t("tools.connectUsb") }}</button>
        </div>
        <span v-if="connecting" class="help" role="status">{{ $t("tools.connecting") }}</span>
      </div>
      <div v-else class="note" style="background: var(--danger-soft); color: var(--danger-text)">{{ $t("tools.unsupportedBrowser") }}</div>
    </template>

    <template v-else>
      <div style="display: flex; flex-direction: column; align-items: center; gap: 16px">
        <div style="padding: 20px; background: #fff; border-radius: 10px; border: 1px solid var(--line)">
          <img :src="pngUrl" width="220" height="220" :alt="$t('tools.qrFor', { name: qrName || '' })" style="display: block; width: 220px; height: 220px; max-width: 100%; object-fit: contain" />
        </div>
        <div v-if="qrName || qrId" style="text-align: center">
          <span v-if="qrName" style="display: block; font-weight: 600">{{ qrName }}</span>
          <span v-if="qrId" class="id" style="display: inline-block; margin-top: 6px">{{ qrId }}</span>
        </div>
        <p class="help" style="text-align: center">{{ hint || $t("tools.qrHintGeneric") }}</p>
      </div>
    </template>

    <template #footer>
      <template v-if="tab === 'niimbot'">
        <button v-if="printing" type="button" class="btn" :disabled="cancelRequested" @click="cancelRequested = true">{{ $t("tools.cancelPrint") }}</button>
        <template v-else>
          <button type="button" class="btn ghost" @click="close">{{ $t("tools.cancel") }}</button>
          <button type="button" class="btn pri" :disabled="!niimbotPrinter || !preview || !niimbotSizeValid" @click="print">{{ $t("tools.print") }}</button>
        </template>
      </template>
      <template v-else>
        <button type="button" class="btn" @click="copyLink">{{ $t("tools.copyLink") }}</button>
        <button type="button" class="btn pri" @click="downloadPng">{{ $t("tools.downloadPng") }}</button>
      </template>
    </template>
  </FxModal>
</template>
