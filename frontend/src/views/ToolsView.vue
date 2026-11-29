<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { api, csrfToken, postJson } from "../api";
import { useI18n } from "vue-i18n";
import { toast } from "../composables/useToast";
import FxIcon from "../components/FxIcon.vue";
import FxPageHeader from "../components/primitives/FxPageHeader.vue";
import FxToggle from "../components/primitives/FxToggle.vue";
import LocationSelectorRow from "../components/LocationSelectorRow.vue";
import PrintDialog from "../components/print/PrintDialog.vue";
import { niimbotErrorMessage, niimbotSettings, niimbotSizeValid, useNiimbotPreview } from "../components/print/niimbotSettings";
import {
  connectNiimbot,
  disconnectNiimbot,
  niimbotPrinter,
  niimbotSupport,
  printNiimbotLabels,
  type NiimbotLabel,
  type NiimbotTransport,
} from "../utils/niimbot";

const { t } = useI18n();

// --- Shared layout config ---
const sheet = reactive({
  cols: 2,
  rows: 7,
  margin_top: 10,
  margin_right: 10,
  margin_bottom: 10,
  margin_left: 10,
  hide_border: false,
});
const marginSides = ["top", "right", "bottom", "left"] as const;
// A cleared number input yields "", which the API cannot decode.
const sheetValid = computed(
  () =>
    Number.isInteger(sheet.cols) &&
    Number.isInteger(sheet.rows) &&
    sheet.cols >= 1 &&
    sheet.rows >= 1 &&
    marginSides.every((side) => {
      const v = sheet[`margin_${side}`];
      return Number.isFinite(v) && v >= 0;
    }),
);

const sheetStorageKey = "findus.labelSheet";
try {
  const saved = JSON.parse(localStorage.getItem(sheetStorageKey) ?? "null");
  // Take over only known keys with the expected type, so stale or broken data cannot break the form.
  for (const key of Object.keys(sheet) as (keyof typeof sheet)[]) {
    if (typeof saved?.[key] === typeof sheet[key]) Object.assign(sheet, { [key]: saved[key] });
  }
} catch {
  /* storage unavailable or corrupt: keep defaults */
}
watch(sheet, () => {
  if (!sheetValid.value) return; // keep the last usable layout while a field is being edited
  try {
    localStorage.setItem(sheetStorageKey, JSON.stringify(sheet));
  } catch {
    /* storage unavailable: layout just is not remembered */
  }
});

// --- Mode and output ---
const mode = ref<"free" | "loc">("loc");
const output = ref<"niimbot" | "a4">("niimbot");
const maxBatch = 400; // limit of the backend

// --- Free item labels ---
const from = ref(1);
const to = ref(24);
const rangeCount = computed(() => (Number.isInteger(from.value) && Number.isInteger(to.value) ? to.value - from.value + 1 : 0));

function validateRange(): string {
  if (!Number.isInteger(from.value) || !Number.isInteger(to.value)) return t("tools.rangeInteger");
  if (from.value < 1 || to.value < 1) return t("tools.rangePositive");
  if (from.value > to.value) return t("tools.rangeOrder");
  if (to.value - from.value + 1 > maxBatch) return t("tools.rangeTooLarge", { n: maxBatch });
  return "";
}
const rangeError = computed(() => validateRange());

// --- Locations ---
type LocationTreeNode = { ID: string; Name: string; children: LocationTreeNode[] };
type Row = { id: string; name: string; depth: number; desc: string[] };

const locTree = ref<LocationTreeNode[]>([]);
const locLoading = ref(false);
const selected = ref(new Set<string>());
const autoDescend = ref(true);

const rows = computed<Row[]>(() => {
  const out: Row[] = [];
  const walk = (nodes: LocationTreeNode[], depth: number): string[] => {
    const ids: string[] = [];
    for (const n of nodes) {
      const row: Row = { id: n.ID, name: n.Name, depth, desc: [] };
      out.push(row); // pre-order, so the rows read like the tree
      row.desc = walk(n.children, depth + 1);
      ids.push(n.ID, ...row.desc);
    }
    return ids;
  };
  walk(locTree.value, 0);
  return out;
});

onMounted(async () => {
  locLoading.value = true;
  try {
    locTree.value = (await api<{ tree: LocationTreeNode[] }>("/api/locations")).tree;
  } catch {
    /* ignore: tree stays empty */
  } finally {
    locLoading.value = false;
  }
});

function setIds(ids: string[], on: boolean) {
  const next = new Set(selected.value);
  for (const id of ids) on ? next.add(id) : next.delete(id);
  selected.value = next;
}
function toggleRow(r: Row) {
  const ids = autoDescend.value ? [r.id, ...r.desc] : [r.id];
  setIds(ids, !selected.value.has(r.id));
}
function toggleAll() {
  const all = rows.value.map((r) => r.id);
  selected.value = selected.value.size === all.length ? new Set() : new Set(all);
}
const isMixed = (r: Row) => !selected.value.has(r.id) && r.desc.some((id) => selected.value.has(id));
const pickedKids = (r: Row) => r.desc.filter((id) => selected.value.has(id)).length;

const count = computed(() => (mode.value === "free" ? Math.max(0, rangeCount.value) : selected.value.size));
const canPrint = computed(() =>
  mode.value === "free" ? !rangeError.value : selected.value.size > 0,
);

// --- Niimbot output ---
const niimbotLoad = ref<(() => Promise<NiimbotLabel[]>) | null>(null);

function locationLabels(): NiimbotLabel[] {
  // Tree order, so the labels come out the way the list reads.
  return rows.value.filter((r) => selected.value.has(r.id)).map((r) => ({ qrUrl: `/locations/${r.id}/qr.png?px=1`, title: r.name }));
}

function printNiimbot() {
  if (mode.value === "free") {
    const range = { from: from.value, to: to.value };
    niimbotLoad.value = async () => {
      const data = await postJson<{ labels: { text: string; qr: string }[] }>("/api/admin/labels/items", range);
      return data.labels.map((l) => ({ qrUrl: l.qr, title: l.text }));
    };
  } else {
    const picked = locationLabels();
    niimbotLoad.value = async () => picked;
  }
}

// --- A4 PDF output ---
const resEl = ref<HTMLElement | null>(null);
const pdfLoading = ref(false);
const pdfUrl = ref("");
const pdfFilename = ref("labels.pdf");
const pdfError = ref("");

onBeforeUnmount(() => {
  if (pdfUrl.value) URL.revokeObjectURL(pdfUrl.value);
});

async function generatePdf() {
  pdfError.value = "";
  const free = mode.value === "free";
  pdfLoading.value = true;
  try {
    const headers = new Headers({ "Content-Type": "application/json" });
    const csrf = csrfToken();
    if (csrf) headers.set("X-CSRF-Token", csrf);
    const res = await fetch(free ? "/api/admin/labels/generate" : "/api/admin/labels/generate-locations", {
      method: "POST",
      credentials: "same-origin",
      headers,
      body: JSON.stringify(free ? { from: from.value, to: to.value, ...sheet } : { location_ids: rows.value.map((r) => r.id).filter((id) => selected.value.has(id)), ...sheet }),
    });
    if (!res.ok) {
      let text = res.statusText;
      try {
        const j = (await res.json()) as { error?: string };
        if (j.error) text = j.error;
      } catch {
        /* ignore */
      }
      throw new Error(text);
    }
    const blob = await res.blob();
    const fallback = free ? `labels-${from.value}-${to.value}.pdf` : "location-labels.pdf";
    if (pdfUrl.value) URL.revokeObjectURL(pdfUrl.value);
    pdfUrl.value = URL.createObjectURL(blob);
    pdfFilename.value = res.headers.get("X-Filename") || fallback;
    toast.success(t("tools.pdfGenerated"));
    await nextTick();
    resEl.value?.scrollIntoView({ behavior: "smooth", block: "start" }); // make the result visible without manual scrolling
  } catch (e) {
    pdfError.value = e instanceof Error ? e.message : t("tools.pdfFailed");
    toast.error(pdfError.value);
  } finally {
    pdfLoading.value = false;
  }
}

function downloadPdf() {
  const a = document.createElement("a");
  a.href = pdfUrl.value;
  a.download = pdfFilename.value;
  a.rel = "noopener";
  a.click();
}

function printNow() {
  if (output.value === "niimbot") printNiimbot();
  else void generatePdf();
}

// --- Printer card ---
const connecting = ref(false);
const printerError = ref("");
const testing = ref(false);
// Sample for preview and test print: the first location, if there is one.
const sample = computed<NiimbotLabel | undefined>(() => {
  const r = rows.value[0];
  return r ? { qrUrl: `/locations/${r.id}/qr.png?px=1`, title: r.name } : undefined;
});
const { preview, error: previewError } = useNiimbotPreview(sample);
const densities = computed(() => {
  const min = niimbotPrinter.value?.densityMin ?? 1;
  const max = niimbotPrinter.value?.densityMax ?? 5;
  return Array.from({ length: max - min + 1 }, (_, i) => min + i);
});

async function connect(transport: NiimbotTransport) {
  printerError.value = "";
  connecting.value = true;
  try {
    await connectNiimbot(transport);
    niimbotSettings.density = niimbotPrinter.value?.densityDefault ?? niimbotSettings.density;
  } catch (e) {
    if (!(e instanceof DOMException && e.name === "NotFoundError")) printerError.value = niimbotErrorMessage(e, t);
  } finally {
    connecting.value = false;
  }
}

async function testPrint() {
  if (!sample.value) return;
  printerError.value = "";
  testing.value = true;
  try {
    await printNiimbotLabels([sample.value], { ...niimbotSettings, onPage: () => {}, cancelled: () => false });
    toast.success(t("tools.printed"));
  } catch (e) {
    printerError.value = niimbotErrorMessage(e, t);
  } finally {
    testing.value = false;
  }
}
</script>

<template>
  <div class="wrap">
    <FxPageHeader :title="$t('tools.title')" :subtitle="$t('tools.subtitle')" />

    <div class="tl-grid">
      <!-- WHAT + selection -->
      <section class="panel tl-sel" aria-labelledby="what">
        <h2 id="what" class="h2">{{ $t("tools.whatTitle") }}</h2>
        <div class="tl-choices" role="group" :aria-labelledby="'what'">
          <button type="button" class="tl-choice" :aria-pressed="mode === 'free'" @click="mode = 'free'">
            <span class="ic c2"><FxIcon name="qr" /></span>
            <span class="tl-ct"><strong>{{ $t("tools.freeLabels") }}</strong><small>{{ $t("tools.freeDesc") }}</small></span>
          </button>
          <button type="button" class="tl-choice" :aria-pressed="mode === 'loc'" @click="mode = 'loc'">
            <span class="ic c1"><FxIcon name="place" /></span>
            <span class="tl-ct"><strong>{{ $t("tools.places") }}</strong><small>{{ $t("tools.placesDesc") }}</small></span>
          </button>
        </div>

        <div v-if="mode === 'free'" style="display: flex; flex-direction: column; gap: 12px; padding-top: 14px; border-top: 1px solid var(--line-2)">
          <p class="help">{{ $t("tools.freeHelp") }}</p>
          <div style="display: flex; flex-wrap: wrap; gap: 12px; align-items: flex-end">
            <div class="field" style="width: 120px">
              <label for="from">{{ $t("tools.from") }}</label>
              <input id="from" v-model.number="from" type="number" min="1" class="inp mono" />
            </div>
            <div class="field" style="width: 120px">
              <label for="to">{{ $t("tools.to") }}</label>
              <input id="to" v-model.number="to" type="number" min="1" class="inp mono" />
            </div>
            <span class="mut" style="min-height: 38px; display: flex; align-items: center" :style="rangeError ? 'color: var(--danger-text)' : ''" role="status">
              {{ rangeError || $t("tools.rangeCount", { n: rangeCount, max: maxBatch }) }}
            </span>
          </div>
        </div>

        <div v-else style="display: flex; flex-direction: column; gap: 10px; padding-top: 14px; border-top: 1px solid var(--line-2)">
          <div style="display: flex; flex-wrap: wrap; align-items: center; gap: 10px">
            <label style="display: flex; align-items: center; gap: 10px; flex: 1; font-size: 14px; font-weight: 500">
              <FxToggle v-model="autoDescend" :aria-label="$t('tools.autoDescendAria')" />
              {{ $t("tools.autoDescend") }}
            </label>
            <span class="mut" role="status">{{ $t("tools.selected", { n: selected.size, total: rows.length }) }}</span>
            <button type="button" class="btn ghost sm" :disabled="!rows.length" @click="toggleAll">
              {{ rows.length && selected.size === rows.length ? $t("tools.none") : $t("tools.all") }}
            </button>
          </div>
          <p v-if="locLoading" class="help">{{ $t("tools.loadingPlaces") }}</p>
          <p v-else-if="!rows.length" class="help">{{ $t("tools.noPlaces") }}</p>
          <div v-else role="tree" :aria-label="$t('tools.places')" aria-multiselectable="true" class="tl-tree">
            <LocationSelectorRow
              v-for="r in rows"
              :key="r.id"
              :name="r.name"
              :depth="r.depth"
              :checked="selected.has(r.id)"
              :mixed="isMixed(r)"
              :kids="r.desc.length"
              :picked-kids="pickedKids(r)"
              :offer-with-kids="!selected.has(r.id) && !isMixed(r) && r.desc.length > 0"
              @toggle="toggleRow(r)"
              @with-kids="setIds([r.id, ...r.desc], true)"
            />
          </div>
          <p class="help" style="font-size: 13px">{{ $t("tools.treeHelp") }}</p>
        </div>
      </section>

      <!-- WHERE + settings of the chosen output -->
      <section class="panel tl-where" aria-labelledby="where">
        <h2 id="where" class="h2">{{ $t("tools.whereTitle") }}</h2>
        <div class="tl-choices" role="group" aria-labelledby="where">
          <button type="button" class="tl-choice" :aria-pressed="output === 'niimbot'" @click="output = 'niimbot'">
            <span class="ic" style="background: var(--sun); color: var(--sun-ink)"><FxIcon name="print" /></span>
            <span class="tl-ct"><strong>Niimbot</strong><small>{{ $t("tools.niimbotDesc") }}</small></span>
          </button>
          <button type="button" class="tl-choice" :aria-pressed="output === 'a4'" @click="output = 'a4'">
            <span class="ic c1"><FxIcon name="document" /></span>
            <span class="tl-ct"><strong>{{ $t("tools.a4Pdf") }}</strong><small>{{ $t("tools.a4Desc") }}</small></span>
          </button>
        </div>

        <div v-if="output === 'niimbot'" class="tl-set">
          <div v-if="printerError || previewError" role="alert" class="note" style="background: var(--danger-soft); color: var(--danger-text)">{{ printerError || previewError }}</div>
          <div v-if="niimbotPrinter" style="display: flex; align-items: center; gap: 10px; padding: 8px 12px; border-radius: 10px; background: var(--accent-soft)">
            <span style="width: 10px; height: 10px; border-radius: 50%; background: var(--accent)" aria-hidden="true"></span>
            <span style="flex: 1; min-width: 0">
              <span style="display: block; font-weight: 650">{{ niimbotPrinter.name }}</span>
              <span style="font-size: 13px; color: var(--accent-text)">{{ $t("tools.connected") }}</span>
            </span>
            <button type="button" class="btn ghost sm" @click="disconnectNiimbot">{{ $t("tools.disconnect") }}</button>
          </div>
          <div v-else-if="niimbotSupport.bluetooth || niimbotSupport.serial" style="display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 10px; background: var(--surface-2)">
            <span style="flex: 1 1 180px">
              <span style="display: block; font-weight: 600">{{ $t("tools.noPrinter") }}</span>
              <span class="help" style="font-size: 13px">{{ $t("tools.noPrinterHelp") }}</span>
            </span>
            <button v-if="niimbotSupport.bluetooth" type="button" class="btn pri sm" :disabled="connecting" @click="connect('bluetooth')">{{ $t("tools.connectBluetooth") }}</button>
            <button v-if="niimbotSupport.serial" type="button" class="btn sm" :disabled="connecting" @click="connect('serial')">{{ $t("tools.connectUsb") }}</button>
            <span v-if="connecting" class="help" role="status">{{ $t("tools.connecting") }}</span>
          </div>
          <div v-else class="note" style="background: var(--danger-soft); color: var(--danger-text)">{{ $t("tools.unsupportedBrowser") }}</div>

          <div class="tl-fields">
            <div class="field">
              <label for="nw">{{ $t("tools.width") }}</label>
              <input id="nw" v-model.number="niimbotSettings.widthMm" type="number" min="10" max="200" class="inp" />
            </div>
            <div class="field">
              <label for="nh">{{ $t("tools.height") }}</label>
              <input id="nh" v-model.number="niimbotSettings.heightMm" type="number" min="10" max="200" class="inp" />
            </div>
            <div class="field">
              <label for="nd">{{ $t("tools.density") }}</label>
              <select id="nd" v-model.number="niimbotSettings.density" class="inp">
                <option v-for="d in densities" :key="d" :value="d">{{ d }}</option>
              </select>
            </div>
          </div>
          <p class="help" style="font-size: 13px">{{ $t("tools.sizeHint") }}</p>
        </div>

        <div v-else class="tl-set">
          <div class="tl-fields">
            <div class="field">
              <label for="c">{{ $t("tools.cols") }}</label>
              <input id="c" v-model.number="sheet.cols" type="number" min="1" max="10" class="inp" />
            </div>
            <div class="field">
              <label for="r">{{ $t("tools.rows") }}</label>
              <input id="r" v-model.number="sheet.rows" type="number" min="1" max="19" class="inp" />
            </div>
          </div>
          <details>
            <summary style="cursor: pointer; font-size: 14px; font-weight: 600">{{ $t("tools.marginsAndBorder") }}</summary>
            <div class="tl-fields" style="margin-top: 10px">
              <div v-for="side in marginSides" :key="side" class="field">
                <label :for="'m-' + side">{{ $t("tools.margin_" + side) }}</label>
                <input :id="'m-' + side" v-model.number="sheet[`margin_${side}`]" type="number" min="0" step="0.1" class="inp" />
              </div>
            </div>
            <label style="display: flex; align-items: center; gap: 10px; margin-top: 10px; font-size: 14px; font-weight: 500">
              <FxToggle v-model="sheet.hide_border" :aria-label="$t('tools.hideBorder')" />
              {{ $t("tools.hideBorder") }}
            </label>
          </details>
          <p class="help" style="font-size: 13px">{{ $t("tools.sheetHint") }}</p>
        </div>
      </section>

      <!-- Result: preview or PDF plus the primary action -->
      <section ref="resEl" class="panel tl-res" aria-labelledby="res">
        <h2 id="res" class="h2">{{ $t("tools.result") }}</h2>
        <button type="button" class="btn pri lg" style="width: 100%" :disabled="!canPrint || pdfLoading || (output === 'a4' && !sheetValid)" @click="printNow">
          {{ pdfLoading ? $t("tools.generating") : mode === "free" ? $t("tools.printCount", { n: count }, count) : $t("tools.printPlaces", { n: count }, count) }}
        </button>
        <div role="alert" v-if="pdfError" class="note" style="background: var(--danger-soft); color: var(--danger-text)">{{ pdfError }}</div>

        <template v-if="output === 'niimbot'">
          <div v-if="preview" style="display: flex; justify-content: center; padding: 14px; background: var(--sunken); border-radius: 10px">
            <img :src="preview" :alt="$t('tools.preview')" style="max-width: 100%; max-height: 160px; background: #fff; border-radius: 4px; box-shadow: var(--sh-2)" />
          </div>
          <p v-else class="help">{{ $t("tools.previewEmpty") }}</p>
          <button type="button" class="btn" :disabled="!niimbotPrinter || !sample || !preview || !niimbotSizeValid || testing" @click="testPrint">{{ $t("tools.testPrint") }}</button>
        </template>
        <template v-else>
          <template v-if="pdfUrl">
            <iframe :src="pdfUrl" :title="pdfFilename" class="tl-pdf" />
            <div style="display: flex; align-items: center; gap: 10px">
              <span class="mut" style="flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap">{{ pdfFilename }}</span>
              <button type="button" class="btn" @click="downloadPdf"><FxIcon name="download" />{{ $t("tools.downloadPdf") }}</button>
            </div>
          </template>
          <p v-else class="help">{{ $t("tools.resultEmpty") }}</p>
        </template>

      </section>
    </div>

    <PrintDialog v-if="niimbotLoad" :load="niimbotLoad" @close="niimbotLoad = null" />
  </div>
</template>

<style scoped>
.tl-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; align-items: start; }
.tl-grid > .panel { padding: 16px; display: flex; flex-direction: column; gap: 14px; min-width: 0; }
.tl-choices { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.tl-choice { display: flex; align-items: center; gap: 10px; padding: 10px; text-align: left; font: inherit; color: var(--ink); background: var(--surface); border: 1.5px solid var(--line); border-radius: 10px; cursor: pointer; min-width: 0; }
.tl-choice[aria-pressed="true"] { border-color: var(--accent); background: var(--accent-soft); }
.tl-choice:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.tl-ct { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.tl-ct strong { font-size: 14px; font-weight: 650; }
.tl-ct small { font-size: 13px; color: var(--ink-2); line-height: 1.3; }
.tl-set { display: flex; flex-direction: column; gap: 12px; padding-top: 14px; border-top: 1px solid var(--line-2); }
.tl-fields { display: grid; grid-template-columns: repeat(auto-fit, minmax(110px, 1fr)); gap: 10px; }
.tl-tree { border: 1px solid var(--line); border-radius: 10px; padding: 6px; max-height: min(60vh, 520px); overflow-y: auto; }
.tl-pdf { width: 100%; height: clamp(240px, 46vh, 520px); border: 1px solid var(--line); border-radius: 8px; }
@media (max-width: 520px) {
  .tl-choices { grid-template-columns: minmax(0, 1fr); }
}
@media (min-width: 920px) {
  .tl-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); grid-template-areas: "sel where" "sel res"; }
  .tl-sel { grid-area: sel; }
  .tl-where { grid-area: where; }
  .tl-res { grid-area: res; position: sticky; top: 16px; }
}
</style>
