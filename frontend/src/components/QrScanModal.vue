<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import jsQR from "jsqr";
import { api, postJson } from "../api";
import { toast } from "../composables/useToast";
import { useCreateModals } from "../composables/useCreateModals";
import { openCommandPalette } from "../composables/useCommandPalette";
import { scanTargetId } from "../composables/useScan";
import { useSession } from "../session";
import { PERM_ITEMS_WRITE } from "../permissions";
import { locationChain, pathText, type LocationNode } from "../utils/locationTree";
import FxModal from "./FxModal.vue";
import FxIcon from "./FxIcon.vue";
import LocationPicker from "./LocationPicker.vue";
import ScanPanel, { type LogEntry, type ScanResult } from "./scan/ScanPanel.vue";

// Opened from a location page, that location is the initial target; otherwise the target comes from useScan.
const props = defineProps<{ locationId?: string; locationName?: string }>();
const emit = defineEmits<{ close: []; moved: [] }>();
if (props.locationId) scanTargetId.value = props.locationId;

const router = useRouter();
const { t } = useI18n();
const { isAdmin, can } = useSession();
const canWrite = computed(() => isAdmin.value || can(PERM_ITEMS_WRITE));
const { openCreateItem } = useCreateModals();

const video = ref<HTMLVideoElement | null>(null);
const camError = ref(false);
const loading = ref(false);
const result = ref<ScanResult | null>(null);
const busy = ref(false);
const log = ref<LogEntry[]>([]);
const tree = ref<LocationNode[]>([]);
const pickerOpen = ref(false);
const mobile = ref(window.matchMedia("(max-width: 639px)").matches);

const targetName = computed(() =>
  scanTargetId.value
    ? pathText(locationChain(tree.value, scanTargetId.value)) || props.locationName || ""
    : "",
);
// Short name for buttons ("Regal A"), the full path for the picker pill.
const targetShort = computed(() => targetName.value.split(" › ").pop() ?? "");

const canvas = document.createElement("canvas");
let stream: MediaStream | null = null;
let timer: number | undefined;
// Bumped by stop(), so a camera or request that resolves late is ignored.
let run = 0;
let lastCode = "";
let lastAt = 0;

function stop() {
  run++;
  window.clearTimeout(timer);
  stream?.getTracks().forEach((track) => track.stop());
  stream = null;
}

async function start() {
  stop();
  const mine = run;
  camError.value = false;
  result.value = null;
  try {
    const s = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" } });
    if (mine !== run) {
      s.getTracks().forEach((track) => track.stop());
      return;
    }
    stream = s;
    await nextTick();
    video.value!.srcObject = s;
    await video.value!.play();
    tick(mine);
  } catch {
    // Also covers plain HTTP, where navigator.mediaDevices does not exist.
    if (mine !== run) return;
    stop();
    camError.value = true;
  }
}

// jsQR instead of BarcodeDetector, which Safari and Firefox lack. The camera keeps running between scans.
function tick(mine: number) {
  if (mine !== run) return;
  const v = video.value;
  if (v && v.videoWidth && !result.value && !loading.value) {
    const scale = Math.min(1, 800 / v.videoWidth);
    canvas.width = Math.round(v.videoWidth * scale);
    canvas.height = Math.round(v.videoHeight * scale);
    const ctx = canvas.getContext("2d", { willReadFrequently: true })!;
    ctx.drawImage(v, 0, 0, canvas.width, canvas.height);
    const code = jsQR(ctx.getImageData(0, 0, canvas.width, canvas.height).data, canvas.width, canvas.height);
    // Debounce: the label is still in view right after "continue", so the same code is ignored for 3 s.
    if (code?.data && !(code.data === lastCode && Date.now() - lastAt < 3000)) {
      lastCode = code.data;
      lastAt = Date.now();
      void handle(code.data, mine);
    }
  }
  timer = window.setTimeout(() => tick(mine), 150);
}

function message(title: string, text: string) {
  result.value = { kind: "message", title, text };
}

async function handle(text: string, mine: number) {
  // Only the token counts; the host on a printed label may differ from the one in use.
  const token = text.trim().match(/\/q\/([A-Za-z0-9_-]+)\/?$/)?.[1];
  if (!token) return message(t("qrScan.unknownTitle"), t("qrScan.unknown"));
  loading.value = true;
  try {
    const { target } = await api<{ target: string }>("/api/qr/" + token);
    if (mine !== run) return;
    const url = new URL(target, window.location.origin);
    if (url.pathname === "/items/new") {
      if (!canWrite.value) return message(t("qrScan.noCreateTitle"), t("qrScan.noCreate"));
      result.value = { kind: "free", token: url.searchParams.get("qr") ?? token };
    } else if (url.pathname.startsWith("/locations/")) {
      const id = url.pathname.split("/")[2];
      const chain = locationChain(tree.value, id);
      if (!chain.length) return open(url.pathname);
      result.value = { kind: "location", id, name: chain[chain.length - 1].Name, icon: chain[chain.length - 1].Icon, path: url.pathname };
    } else {
      const r = await api<{ item: { ID: string; Name: string; LocationID: string }; location_path: { Name: string }[] }>(
        "/api" + url.pathname,
      );
      if (mine !== run) return;
      result.value = {
        kind: "item",
        id: r.item.ID,
        name: r.item.Name,
        from: pathText(r.location_path),
        here: !!scanTargetId.value && r.item.LocationID === scanTargetId.value,
      };
    }
  } catch (e) {
    if (mine !== run) return;
    const msg = e instanceof Error ? e.message : "";
    if (!msg || msg === "not found") message(t("qrScan.unknownTitle"), t("qrScan.unknown"));
    else message(t("qrScan.errorTitle"), msg);
  } finally {
    loading.value = false;
  }
}

async function move() {
  const r = result.value;
  if (r?.kind !== "item") return;
  busy.value = true;
  try {
    await postJson(`/api/items/${r.id}/move`, { location_id: scanTargetId.value });
    toast.success(t("qrScan.moved"));
    log.value.unshift({ name: r.name, what: "moved" });
    emit("moved");
    result.value = null;
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.saveFailed"));
  } finally {
    busy.value = false;
  }
}

function create() {
  if (result.value?.kind !== "free") return;
  const qrToken = result.value.token;
  emit("close");
  openCreateItem({ locationId: scanTargetId.value || undefined, qrToken });
}

function openResult() {
  const r = result.value;
  if (r?.kind === "item") open("/items/" + r.id);
  else if (r?.kind === "location") open(r.path);
}

function setTarget() {
  if (result.value?.kind === "location") scanTargetId.value = result.value.id;
  result.value = null;
}

function open(path: string) {
  emit("close");
  void router.push(path);
}

function search() {
  emit("close");
  openCommandPalette();
}

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape" && mobile.value && !pickerOpen.value) emit("close");
}

onMounted(() => {
  void start();
  document.addEventListener("keydown", onKey);
  api<{ tree: LocationNode[] | null }>("/api/locations")
    .then((r) => (tree.value = r.tree ?? []))
    .catch(() => {});
});
onUnmounted(() => {
  stop();
  document.removeEventListener("keydown", onKey);
});
</script>

<template>
  <!-- Phones: full-screen camera with a bottom sheet. Desktop: centered dialog. -->
  <div v-if="mobile" class="fixed inset-0 z-[100] overflow-hidden" style="background: #1e2523; color: #fff" role="dialog" aria-modal="true" :aria-label="t('qrScan.title')">
    <template v-if="!camError">
      <video ref="video" class="absolute inset-0 h-full w-full object-cover" muted playsinline />
      <svg aria-hidden="true" class="pointer-events-none absolute left-1/2 top-[22%] -translate-x-1/2" width="240" height="240" viewBox="0 0 240 240" fill="none" :stroke="result?.kind === 'message' ? '#F2877E' : '#F7C948'" stroke-width="5" stroke-linecap="round"><path d="M3 48V12a9 9 0 0 1 9-9h36M192 3h36a9 9 0 0 1 9 9v36M237 192v36a9 9 0 0 1-9 9h-36M48 237H12a9 9 0 0 1-9-9v-36" /></svg>
      <p v-if="!result" class="absolute left-0 right-0 top-[calc(22%+256px)] text-center text-sm" style="color: #d5ddd8" aria-live="polite">
        {{ loading ? t("qrScan.loading") : t("qrScan.aim") }}
      </p>
      <div class="absolute left-4 right-4 flex items-center gap-2.5" style="top: max(16px, env(safe-area-inset-top))">
        <button type="button" class="flex h-11 w-11 flex-none items-center justify-center rounded-full text-white" style="background: rgba(10, 16, 15, 0.72)" :aria-label="t('qrScan.close')" @click="emit('close')">
          <FxIcon name="close" :stroke-width="2" />
        </button>
        <button type="button" class="flex h-11 min-w-0 flex-1 items-center gap-2 rounded-full px-3.5 text-left text-sm text-white" style="background: rgba(10, 16, 15, 0.72)" aria-haspopup="dialog" @click="pickerOpen = true">
          <span style="color: #a9c2bc">{{ t("qrScan.intoLabel") }}</span>
          <span class="truncate font-semibold">{{ targetName || t("qrScan.noTarget") }}</span>
          <FxIcon name="chevronDown" class="ml-auto flex-none" :size="16" :stroke-width="2" />
        </button>
      </div>
      <div v-if="result || log.length" class="sheet" role="dialog" :aria-label="t('qrScan.title')" style="max-height: 70%; overflow: auto">
        <span class="grab" aria-hidden="true" />
        <ScanPanel v-if="result" :result="result" :target="targetShort" :can-write="canWrite" :busy="busy" @move="move" @open="openResult" @next="result = null" @create="create" @set-target="setTarget" />
        <div v-if="log.length" class="flex flex-col gap-2" :class="result ? 'border-t pt-3' : ''" style="border-color: var(--line-2)">
          <span class="mut" style="font-size: 13px; font-weight: 600">{{ t("qrScan.round") }}</span>
          <span v-for="(l, i) in log" :key="i" class="flex items-center gap-2.5 text-sm">
            <span class="ic c4" style="width: 24px; height: 24px; border-radius: 6px"><FxIcon name="check" :size="13" :stroke-width="3" /></span>
            <span class="min-w-0 truncate">{{ l.name }}</span>
            <span class="mut ml-auto flex-none">{{ t("qrScan.logMoved") }}</span>
          </span>
        </div>
      </div>
    </template>
    <div v-else class="absolute inset-0 flex flex-col gap-4 px-6 pt-[120px]" style="background: var(--bg); color: var(--ink)">
      <FxIcon name="camera" :size="40" class="mut" />
      <h2 class="h3">{{ t("qrScan.noCameraTitle") }}</h2>
      <p class="help" style="font-size: 14px">{{ t("qrScan.noCamera") }}</p>
      <button type="button" class="btn pri lg" @click="start">{{ t("qrScan.retry") }}</button>
      <button type="button" class="btn lg" @click="search">{{ t("qrScan.search") }}</button>
      <button type="button" class="btn ghost" @click="emit('close')">{{ t("qrScan.close") }}</button>
    </div>

    <FxModal v-model="pickerOpen" :title="t('qrScan.intoLabel')">
      <LocationPicker id="scan-target-m" :model-value="scanTargetId" :none-label="t('qrScan.noTarget')" @update:model-value="scanTargetId = $event; pickerOpen = false" />
    </FxModal>
  </div>

  <FxModal v-else :model-value="true" :title="t('qrScan.title')" @update:model-value="emit('close')">
    <div v-if="camError" class="flex flex-col gap-3">
      <FxIcon name="camera" :size="40" class="mut" />
      <h3 class="h3">{{ t("qrScan.noCameraTitle") }}</h3>
      <p class="help">{{ t("qrScan.noCamera") }}</p>
      <div class="flex gap-2">
        <button type="button" class="btn pri" @click="start">{{ t("qrScan.retry") }}</button>
        <button type="button" class="btn" @click="search">{{ t("qrScan.search") }}</button>
      </div>
    </div>
    <template v-else>
      <div class="field">
        <label class="flabel" for="scan-target">{{ t("qrScan.intoLabel") }}</label>
        <LocationPicker id="scan-target" v-model="scanTargetId" :none-label="t('qrScan.noTarget')" />
      </div>
      <div class="relative overflow-hidden rounded-xl" style="background: #1e2523">
        <video ref="video" class="aspect-[4/3] w-full object-cover" muted playsinline />
        <svg aria-hidden="true" class="pointer-events-none absolute left-1/2 top-1/2 h-[55%] -translate-x-1/2 -translate-y-1/2" viewBox="0 0 240 240" fill="none" :stroke="result?.kind === 'message' ? '#F2877E' : '#F7C948'" stroke-width="5" stroke-linecap="round"><path d="M3 48V12a9 9 0 0 1 9-9h36M192 3h36a9 9 0 0 1 9 9v36M237 192v36a9 9 0 0 1-9 9h-36M48 237H12a9 9 0 0 1-9-9v-36" /></svg>
      </div>
      <div class="flex flex-col gap-3.5" aria-live="polite">
        <p v-if="loading" class="help">{{ t("qrScan.loading") }}</p>
        <ScanPanel v-else-if="result" :result="result" :target="targetShort" :can-write="canWrite" :busy="busy" @move="move" @open="openResult" @next="result = null" @create="create" @set-target="setTarget" />
        <p v-else class="help">{{ t("qrScan.aim") }}</p>
      </div>
      <div v-if="log.length" class="flex flex-col gap-2 border-t pt-3" style="border-color: var(--line-2)">
        <span class="mut" style="font-size: 13px; font-weight: 600">{{ t("qrScan.round") }}</span>
        <span v-for="(l, i) in log" :key="i" class="flex items-center gap-2.5 text-sm">
          <span class="ic c4" style="width: 24px; height: 24px; border-radius: 6px"><FxIcon name="check" :size="13" :stroke-width="3" /></span>
          <span class="min-w-0 truncate">{{ l.name }}</span>
          <span class="mut ml-auto flex-none">{{ t("qrScan.logMoved") }}</span>
        </span>
      </div>
    </template>
  </FxModal>
</template>
