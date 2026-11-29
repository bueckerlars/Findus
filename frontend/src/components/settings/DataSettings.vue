<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { csrfToken, postJson } from "../../api";
import { toast } from "../../composables/useToast";
import FxIcon from "../FxIcon.vue";

/** Settings › Daten & Backup: backup zip, export JSON/CSV, import with result feedback (Settings.dc.html). */
type Summary = Record<string, number>;
const { t } = useI18n();
const jsonRef = ref<HTMLInputElement | null>(null);
const zipRef = ref<HTMLInputElement | null>(null);
const summary = ref<Summary | null>(null);
const err = ref("");
const busy = ref(false);

async function errorOf(res: Response): Promise<string> {
  try {
    const j = (await res.json()) as { error?: string };
    if (j.error) return j.error;
  } catch {
    /* not json */
  }
  return res.statusText;
}

async function download(format: "json" | "csv") {
  err.value = "";
  try {
    const res = await fetch(`/api/admin/inventory-export?format=${format}`, { credentials: "same-origin" });
    if (!res.ok) throw new Error(await errorOf(res));
    const url = URL.createObjectURL(await res.blob());
    const a = document.createElement("a");
    a.href = url;
    a.download = format === "json" ? "findus-inventory.json" : "findus-inventory.zip";
    a.rel = "noopener";
    a.click();
    URL.revokeObjectURL(url);
    toast.success(format === "json" ? t("toast.jsonExportDownloaded") : t("toast.csvBundleDownloaded"));
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("toast.exportFailed");
    toast.error(err.value);
  }
}

async function runImport(input: HTMLInputElement, send: (f: File) => Promise<Summary>) {
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  err.value = "";
  summary.value = null;
  busy.value = true;
  try {
    summary.value = await send(file);
    toast.success(t("settings.data.imported"));
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("toast.importFailed");
    toast.error(err.value);
  } finally {
    busy.value = false;
  }
}

const onJson = (ev: Event) =>
  runImport(ev.target as HTMLInputElement, async (f) => postJson<Summary>("/api/admin/inventory-import", JSON.parse(await f.text())));

const onZip = (ev: Event) =>
  runImport(ev.target as HTMLInputElement, async (f) => {
    const fd = new FormData();
    fd.append("file", f);
    const headers = new Headers();
    const csrf = csrfToken();
    if (csrf) headers.set("X-CSRF-Token", csrf);
    const res = await fetch("/api/admin/inventory-import", { method: "POST", credentials: "same-origin", headers, body: fd });
    if (!res.ok) throw new Error(await errorOf(res));
    return (await res.json()) as Summary;
  });

const kinds = ["items", "locations", "labels", "templates"] as const;
</script>

<template>
  <div class="flex flex-col gap-5">
    <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    <div class="panel">
      <div class="line">
        <span class="ic c4" style="width: 36px; height: 36px"><FxIcon name="download" /></span>
        <span class="flex-1"><span class="block font-semibold">{{ $t("settings.data.backup") }}</span><span class="mut">{{ $t("settings.data.backupSub") }}</span></span>
        <a class="btn pri" href="/admin/backup.zip" download>{{ $t("settings.data.download") }}</a>
      </div>
      <div class="line">
        <span class="ic c1" style="width: 36px; height: 36px"><FxIcon name="download" /></span>
        <span class="flex-1"><span class="block font-semibold">{{ $t("settings.data.export") }}</span><span class="mut">{{ $t("settings.data.exportSub") }}</span></span>
        <button type="button" class="btn" @click="download('json')">JSON</button>
        <button type="button" class="btn" @click="download('csv')">CSV</button>
      </div>
      <div class="line">
        <span class="ic c2" style="width: 36px; height: 36px"><FxIcon name="upload" /></span>
        <span class="flex-1"><span class="block font-semibold">{{ $t("settings.data.import") }}</span><span class="mut">{{ $t("settings.data.importSub") }}</span></span>
        <input ref="jsonRef" type="file" accept=".json,application/json" class="sr-only" tabindex="-1" :aria-label="$t('settings.data.importJson')" @change="onJson" />
        <input ref="zipRef" type="file" accept=".zip,application/zip" class="sr-only" tabindex="-1" :aria-label="$t('settings.data.importCsv')" @change="onZip" />
        <button type="button" class="btn" :disabled="busy" @click="jsonRef?.click()">JSON</button>
        <button type="button" class="btn" :disabled="busy" @click="zipRef?.click()">CSV (ZIP)</button>
      </div>
    </div>
    <div v-if="summary" class="panel p-5" role="status">
      <p class="m-0 mb-2 font-semibold">{{ $t("settings.data.result") }}</p>
      <ul class="m-0 flex list-none flex-col gap-1 p-0">
        <li v-for="k in kinds" :key="k" class="mut">
          {{ $t("settings.data.kind." + k) }}: {{ $t("settings.data.created", { n: summary[k + "_created"] ?? 0 }) }}, {{ $t("settings.data.updated", { n: summary[k + "_updated"] ?? 0 }) }}
        </li>
      </ul>
    </div>
    <p class="help">{{ $t("settings.data.note") }}</p>
  </div>
</template>
