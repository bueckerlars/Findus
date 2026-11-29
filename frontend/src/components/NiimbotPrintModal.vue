<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import FxModal from "./FxModal.vue";
import FxAlert from "./primitives/FxAlert.vue";
import { toast } from "../composables/useToast";
import {
  connectNiimbot,
  disconnectNiimbot,
  niimbotPrinter,
  niimbotSupport,
  printNiimbotLabels,
  renderNiimbotLabel,
  type NiimbotLabel,
  type NiimbotTransport,
} from "../utils/niimbot";

const props = defineProps<{ load: () => Promise<NiimbotLabel[]> }>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();

const settings = reactive({ widthMm: 50, heightMm: 30, density: 3 });
const storageKey = "findus.niimbot";
try {
  const saved = JSON.parse(localStorage.getItem(storageKey) ?? "null");
  for (const key of Object.keys(settings) as (keyof typeof settings)[]) {
    if (Number.isFinite(saved?.[key])) settings[key] = saved[key];
  }
} catch {
  /* storage unavailable or corrupt: keep defaults */
}

const sizeValid = computed(() =>
  [settings.widthMm, settings.heightMm].every((mm) => Number.isFinite(mm) && mm >= 10 && mm <= 200),
);

const labels = ref<NiimbotLabel[]>([]);
const loading = ref(true);
const connecting = ref(false);
const printing = ref(false);
const done = ref(0);
const cancelRequested = ref(false);
const preview = ref("");
const error = ref("");

function message(e: unknown): string {
  const raw = e instanceof Error ? e.message : String(e);
  if (raw === "unsupported-model") return t("niimbot.unsupportedModel");
  if (raw === "label-too-small") return t("niimbot.labelTooSmall");
  if (raw === "not-connected") return t("niimbot.notConnected");
  return raw;
}

let previewRun = 0;
async function updatePreview() {
  const run = ++previewRun;
  if (!labels.value.length || !sizeValid.value) return;
  try {
    const canvas = await renderNiimbotLabel(labels.value[0], settings.widthMm, settings.heightMm);
    if (run !== previewRun) return;
    preview.value = canvas.toDataURL("image/png");
    error.value = "";
  } catch (e) {
    if (run !== previewRun) return;
    preview.value = "";
    error.value = message(e);
  }
}

watch([settings, niimbotPrinter], () => {
  if (sizeValid.value) {
    try {
      localStorage.setItem(storageKey, JSON.stringify(settings));
    } catch {
      /* storage unavailable: settings just are not remembered */
    }
  }
  void updatePreview();
});

onMounted(async () => {
  try {
    labels.value = await props.load();
    await updatePreview();
  } catch (e) {
    error.value = message(e);
  } finally {
    loading.value = false;
  }
});

async function connect(transport: NiimbotTransport) {
  error.value = "";
  connecting.value = true;
  try {
    await connectNiimbot(transport);
    settings.density = niimbotPrinter.value?.densityDefault ?? settings.density;
  } catch (e) {
    // Closing the browser's device chooser is not an error.
    if (!(e instanceof DOMException && e.name === "NotFoundError")) error.value = message(e);
  } finally {
    connecting.value = false;
  }
}

async function print() {
  error.value = "";
  done.value = 0;
  cancelRequested.value = false;
  printing.value = true;
  try {
    await printNiimbotLabels(labels.value, {
      ...settings,
      onPage: (n) => (done.value = n),
      cancelled: () => cancelRequested.value,
    });
    if (!cancelRequested.value) toast.success(t("niimbot.printed"));
  } catch (e) {
    error.value = `${message(e)} (${t("niimbot.progress", { done: done.value, total: labels.value.length })})`;
  } finally {
    printing.value = false;
  }
}

function close() {
  // Closing mid-job would hide the cancel button while the printer keeps going.
  if (!printing.value) emit("close");
}
</script>

<template>
  <FxModal :model-value="true" :title="$t('niimbot.title')" @close="close">
    <div class="space-y-4">
      <FxAlert v-if="error">{{ error }}</FxAlert>

      <div v-if="niimbotPrinter" class="flex flex-wrap items-center justify-between gap-2 text-sm text-zinc-700">
        <span>{{ $t("niimbot.connectedTo", { name: niimbotPrinter.name }) }}</span>
        <button type="button" class="fx-btn-secondary text-sm" :disabled="printing" @click="disconnectNiimbot">
          {{ $t("niimbot.disconnect") }}
        </button>
      </div>
      <div v-else-if="niimbotSupport.bluetooth || niimbotSupport.serial" class="flex flex-wrap gap-2">
        <button v-if="niimbotSupport.bluetooth" type="button" class="fx-btn-secondary text-sm" :disabled="connecting" @click="connect('bluetooth')">
          {{ $t("niimbot.connectBluetooth") }}
        </button>
        <button v-if="niimbotSupport.serial" type="button" class="fx-btn-secondary text-sm" :disabled="connecting" @click="connect('serial')">
          {{ $t("niimbot.connectUsb") }}
        </button>
        <p v-if="connecting" class="w-full text-xs text-zinc-500">{{ $t("niimbot.connecting") }}</p>
      </div>
      <p v-else class="text-sm text-zinc-600">{{ $t("niimbot.unsupportedBrowser") }}</p>

      <div class="grid grid-cols-3 gap-3 text-sm text-zinc-700">
        <label>
          {{ $t("niimbot.width") }}
          <input v-model.number="settings.widthMm" type="number" min="10" max="200" class="fx-input mt-1 w-full" :disabled="printing" />
        </label>
        <label>
          {{ $t("niimbot.height") }}
          <input v-model.number="settings.heightMm" type="number" min="10" max="200" class="fx-input mt-1 w-full" :disabled="printing" />
        </label>
        <label>
          {{ $t("niimbot.density") }}
          <input
            v-model.number="settings.density"
            type="number"
            :min="niimbotPrinter?.densityMin ?? 1"
            :max="niimbotPrinter?.densityMax ?? 5"
            class="fx-input mt-1 w-full"
            :disabled="printing"
          />
        </label>
      </div>
      <p class="text-xs text-zinc-500">{{ $t("niimbot.sizeHint") }}</p>

      <p v-if="loading" class="text-sm text-zinc-500">{{ $t("niimbot.loading") }}</p>
      <figure v-else-if="preview" class="rounded-lg bg-zinc-100 p-3">
        <img :src="preview" :alt="$t('niimbot.preview')" class="mx-auto max-h-64 max-w-full border border-zinc-300 bg-white" />
        <figcaption class="mt-2 text-center text-xs text-zinc-500">{{ $t("niimbot.count", { n: labels.length }) }}</figcaption>
      </figure>

      <p v-if="printing" class="text-sm text-zinc-700" role="status">
        {{ $t("niimbot.progress", { done, total: labels.length }) }}
      </p>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <button v-if="printing" type="button" class="fx-btn-secondary text-sm" :disabled="cancelRequested" @click="cancelRequested = true">
          {{ $t("niimbot.cancel") }}
        </button>
        <button v-else type="button" class="fx-btn-secondary text-sm" @click="close">{{ $t("niimbot.close") }}</button>
        <button
          type="button"
          class="fx-btn-primary text-sm"
          :disabled="!niimbotPrinter || !preview || !sizeValid || printing"
          @click="print"
        >
          {{ $t("niimbot.print") }}
        </button>
      </div>
    </template>
  </FxModal>
</template>
