<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { api, patchJson } from "../../api";
import { confirmAlert } from "../../composables/useAlertDialog";
import { toast } from "../../composables/useToast";
import FxIcon from "../FxIcon.vue";

export type ItemAttachment = {
  ID: string;
  ItemID: string;
  OriginalFilename: string;
  Title: string;
  MimeType: string;
  SizeBytes: number;
  CreatedAt: string;
  DownloadURL: string;
};

const props = defineProps<{ itemId: string; attachments: ItemAttachment[]; canEdit: boolean; editing: boolean }>();
const emit = defineEmits<{ changed: [] }>();
const { t } = useI18n();

const busy = ref(false);
const dragOver = ref(false);
const inputRef = ref<HTMLInputElement | null>(null);

function sizeText(n: number): string {
  if (!Number.isFinite(n) || n < 0) return t("common.emDash");
  if (n < 1024) return `${Math.round(n)} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(n < 10 * 1024 ? 1 : 0)} KB`;
  return `${(n / (1024 * 1024)).toFixed(1)} MB`;
}
function kind(mime: string): string {
  if (mime === "application/pdf") return "PDF";
  if (mime.startsWith("image/")) return t("itemDetail.docImage");
  return t("itemDetail.docFile");
}
function defaultTitle(name: string): string {
  const base = name.trim().replace(/^.*[/\\]/, "");
  return base.replace(/\.(pdf|png|jpe?g|gif|webp)$/i, "").trim() || base || t("itemDetail.documentFallback");
}
function rowTitle(a: ItemAttachment): string {
  return a.Title?.trim() || defaultTitle(a.OriginalFilename);
}

async function upload(file: File) {
  if (busy.value) return;
  busy.value = true;
  try {
    const fd = new FormData();
    fd.append("file", file);
    fd.append("title", defaultTitle(file.name));
    await api("/api/items/" + props.itemId + "/attachments", { method: "POST", body: fd });
    emit("changed");
    toast.success(t("toast.documentUploaded"));
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("toast.documentUploadFailed"));
  } finally {
    busy.value = false;
  }
}
function onPick(e: Event) {
  const input = e.target as HTMLInputElement;
  const f = input.files?.[0];
  input.value = "";
  if (f) void upload(f);
}
function onDrop(e: DragEvent) {
  dragOver.value = false;
  if (!props.canEdit) return;
  const f = e.dataTransfer?.files?.[0];
  if (f) void upload(f);
}
function onDragLeave(e: DragEvent) {
  const rel = e.relatedTarget as Node | null;
  if (rel && (e.currentTarget as HTMLElement).contains(rel)) return;
  dragOver.value = false;
}

async function onTitleBlur(a: ItemAttachment, ev: Event) {
  if (!props.editing || busy.value) return;
  const el = ev.target as HTMLInputElement;
  const next = el.value.trim();
  if (next === rowTitle(a)) return;
  busy.value = true;
  try {
    await patchJson("/api/items/" + props.itemId + "/attachments/" + a.ID, { title: next });
    emit("changed");
    toast.success(t("toast.documentTitleSaved"));
  } catch (e) {
    el.value = rowTitle(a);
    toast.error(e instanceof Error ? e.message : t("toast.documentSaveFailed"));
  } finally {
    busy.value = false;
  }
}

async function remove(a: ItemAttachment) {
  if (busy.value) return;
  const ok = await confirmAlert({
    title: t("itemDetail.documentDeleteTitle"),
    message: t("itemDetail.documentDeleteMsg", { name: a.Title?.trim() || a.OriginalFilename || t("itemDetail.documentFallback") }),
    confirmLabel: t("itemDetail.documentRemove"),
    cancelLabel: t("common.cancel"),
    variant: "danger",
  });
  if (!ok) return;
  busy.value = true;
  try {
    await api("/api/items/" + props.itemId + "/attachments/" + a.ID, { method: "DELETE" });
    emit("changed");
    toast.success(t("toast.documentRemoved"));
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("toast.documentRemoveFailed"));
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <section
    class="panel"
    style="overflow: hidden"
    :style="dragOver ? { outline: '2px dashed var(--accent)', outlineOffset: '-2px', background: 'var(--accent-soft)' } : undefined"
    :aria-busy="busy ? 'true' : 'false'"
    aria-labelledby="item-docs-h"
    @dragenter.prevent="canEdit && (dragOver = true)"
    @dragover.prevent
    @dragleave="onDragLeave"
    @drop.prevent="onDrop"
  >
    <div style="display: flex; align-items: center; padding: 16px 16px 12px">
      <h2 id="item-docs-h" class="h2" style="flex: 1">{{ $t("itemDetail.documentsTitle") }}</h2>
      <template v-if="canEdit">
        <input ref="inputRef" type="file" class="sr-only" tabindex="-1" accept="application/pdf,image/*" :disabled="busy" @change="onPick" />
        <button type="button" class="btn sm" :disabled="busy" @click="inputRef?.click()">{{ $t("itemDetail.documentAdd") }}</button>
      </template>
    </div>
    <div v-for="a in attachments" :key="a.ID" class="doc" style="display: flex; align-items: center; gap: 12px; padding: 12px 16px; border-top: 1px solid var(--line-2)">
      <span class="ic c2" style="width: 34px; height: 34px"><FxIcon name="document" :stroke-width="1.9" /></span>
      <span style="flex: 1; min-width: 0">
        <template v-if="editing && canEdit">
          <input
            :key="a.ID + '-' + a.Title"
            type="text"
            maxlength="120"
            class="inp sm"
            :value="rowTitle(a)"
            :aria-label="$t('itemDetail.documentTitlePh')"
            @blur="onTitleBlur(a, $event)"
            @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
          />
        </template>
        <a v-else :href="a.DownloadURL" target="_blank" rel="noopener" style="display: block; font-weight: 600; color: var(--ink); text-decoration: none" class="break-words">{{ rowTitle(a) }}</a>
        <span class="mut" style="font-size: 13px">{{ kind(a.MimeType) }} · {{ sizeText(a.SizeBytes) }}</span>
      </span>
      <a :href="a.DownloadURL" download target="_blank" rel="noopener" class="btn ghost icon" :aria-label="$t('itemDetail.documentDownload')" :title="$t('itemDetail.documentDownload')">
        <FxIcon name="download" :stroke-width="1.9" />
      </a>
      <button v-if="editing && canEdit" type="button" class="btn ghost icon" style="color: var(--danger-text)" :disabled="busy" :aria-label="$t('itemDetail.documentRemove')" :title="$t('itemDetail.documentRemove')" @click="remove(a)">
        <FxIcon name="close" :stroke-width="2" />
      </button>
    </div>
    <p v-if="!attachments.length" class="help" style="padding: 0 16px 16px">
      {{ canEdit ? $t("itemDetail.documentsEmptyEdit") : $t("itemDetail.documentsEmpty") }}
    </p>
  </section>
</template>
