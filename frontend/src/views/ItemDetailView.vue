<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { shrinkPhoto } from "../utils/photo";
import { templateFieldError, type RuleField } from "../utils/templateFieldValidation";
import { api, postJson } from "../api";
import { useSession } from "../session";
import { PERM_ITEMS_WRITE, PERM_LABELS_WRITE } from "../permissions";
import { confirmAlert } from "../composables/useAlertDialog";
import { toast } from "../composables/useToast";
import { setItemDetailCommandHandlers } from "../composables/useItemDetailCommandBridge";
import FxIcon from "../components/FxIcon.vue";
import FxQrMenuButton from "../components/FxQrMenuButton.vue";
import NiimbotPrintModal from "../components/NiimbotPrintModal.vue";
import MoveDialog from "../components/MoveDialog.vue";
import FxDropdownMenu from "../components/primitives/FxDropdownMenu.vue";
import FxDropdownItem from "../components/primitives/FxDropdownItem.vue";
import FxDropdownSeparator from "../components/primitives/FxDropdownSeparator.vue";
import FxAlert from "../components/primitives/FxAlert.vue";
import FxSkeleton from "../components/primitives/FxSkeleton.vue";
import ItemDocuments, { type ItemAttachment } from "../components/item/ItemDocuments.vue";
import LabelTokenInput from "../components/item/LabelTokenInput.vue";
import LabelPicker from "../components/item/LabelPicker.vue";
import PhotoViewer from "../components/item/PhotoViewer.vue";
import TemplateFieldInput from "../components/item/TemplateFieldInput.vue";

type Item = {
  ID: string;
  Name: string;
  Description: string;
  LocationID: string;
  TemplateType: string;
  CreatedAt?: string;
  UpdatedAt?: string;
};
type Label = { ID: string; Name: string; Color: string };
type PathEl = { ID: string; Name: string };
type AttrRow = { Key: string; Label: string; DisplayValue: string; RawValue: string };
type KV = { K: string; V: string };

const route = useRoute();
const router = useRouter();
const { isAdmin, can } = useSession();
const canEditItems = computed(() => isAdmin.value || can(PERM_ITEMS_WRITE));
const canCreateLabels = computed(() => isAdmin.value || can(PERM_LABELS_WRITE));
const { t, locale } = useI18n();

const item = ref<Item | null>(null);
const labels = ref<Label[]>([]);
const photoUrl = ref("");
const locationPath = ref<PathEl[]>([]);
const attrRows = ref<AttrRow[]>([]);
const systemRows = ref<{ label: string; value: string }[]>([]);
const attachments = ref<ItemAttachment[]>([]);

const editMode = ref(false);
const editLoading = ref(false);
const saveBusy = ref(false);
const saveErr = ref("");
const loadErr = ref("");

const draftName = ref("");
const draftDesc = ref("");
const allLabelsEdit = ref<Label[]>([]);
const selectedIds = ref<string[]>([]);
const fieldsEdit = ref<RuleField[]>([]);
const fieldValsEdit = ref<Record<string, string>>({});
const addPairsEdit = ref<{ k: string; v: string }[]>([]);
const photoFile = ref<File | null>(null);
const photoPendingPreview = ref<string | null>(null);
const photoRemove = ref(false);
const photoInput = ref<HTMLInputElement | null>(null);
const photoDrag = ref(false);
const base = ref({ name: "", desc: "", labels: [] as string[], fields: {} as Record<string, string>, pairs: [] as { k: string; v: string }[] });

const viewerOpen = ref(false);
const printOpen = ref(false);
const moveOpen = ref(false);
const showAllMobile = ref(false);

const id = computed(() => route.params.id as string);
const qrPngUrl = computed(() => "/items/" + id.value + "/qr.png");
const templateName = computed(() => systemRows.value.find((r) => r.label === "Template")?.value ?? "");
const viewPhotoSrc = computed(() => photoUrl.value);
const thumbSrc = computed(() => (photoUrl.value ? photoUrl.value + "?size=thumb" : ""));
const editPhotoSrc = computed(() => photoPendingPreview.value || (photoRemove.value ? "" : thumbSrc.value));
const attrPreview = computed(() => attrRows.value.slice(0, 4));

function fmtDate(s?: string): string {
  if (!s) return "";
  const d = new Date(s);
  return Number.isNaN(d.getTime()) ? "" : new Intl.DateTimeFormat(locale.value, { dateStyle: "long" }).format(d);
}
const metaLine = computed(() => {
  const c = fmtDate(item.value?.CreatedAt);
  const u = fmtDate(item.value?.UpdatedAt);
  return [c && t("itemDetail.created", { date: c }), u && t("itemDetail.updated", { date: u })].filter(Boolean).join(" ");
});

watch(id, () => (viewerOpen.value = false));
watch(photoFile, (f) => {
  if (photoPendingPreview.value) URL.revokeObjectURL(photoPendingPreview.value);
  photoPendingPreview.value = f ? URL.createObjectURL(f) : null;
});

async function load() {
  const r = await api<{
    item: Item;
    labels: Label[];
    photo_url: string;
    location_path: PathEl[];
    attr_rows: AttrRow[];
    system_rows: { label: string; value: string }[];
    attachments?: ItemAttachment[];
  }>("/api/items/" + id.value);
  item.value = r.item;
  labels.value = r.labels ?? [];
  photoUrl.value = r.photo_url;
  locationPath.value = r.location_path ?? [];
  attrRows.value = r.attr_rows ?? [];
  systemRows.value = r.system_rows ?? [];
  attachments.value = r.attachments ?? [];
}

async function reload() {
  try {
    await load();
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.couldNotLoadEditor"));
  }
}

function pairsClean() {
  return addPairsEdit.value.filter((r) => r.k.trim() !== "" || r.v.trim() !== "").map((r) => ({ k: r.k, v: r.v }));
}

async function loadEditForm() {
  if (!item.value) return;
  const r = await api<{
    item: Item;
    all_labels: Label[];
    selected_labels: Record<string, boolean>;
    additional_rows: KV[];
  }>("/api/items/" + id.value + "/edit");
  draftName.value = r.item.Name;
  draftDesc.value = r.item.Description;
  allLabelsEdit.value = r.all_labels ?? [];
  selectedIds.value = (r.all_labels ?? []).filter((lb) => r.selected_labels?.[lb.ID]).map((lb) => lb.ID);
  const ft = await api<{ fields: RuleField[] }>("/api/items/new/fields?template_type=" + encodeURIComponent(r.item.TemplateType));
  fieldsEdit.value = ft.fields ?? [];
  const merged = Object.fromEntries((r.additional_rows || []).map((x) => [x.K, x.V]));
  const tplKeys = new Set(fieldsEdit.value.map((f) => f.key));
  fieldValsEdit.value = Object.fromEntries(fieldsEdit.value.map((f) => [f.key, merged[f.key] != null ? String(merged[f.key]) : ""]));
  addPairsEdit.value = (r.additional_rows || []).filter((x) => !tplKeys.has(x.K)).map((x) => ({ k: x.K, v: x.V }));
  photoFile.value = null;
  photoRemove.value = false;
  base.value = {
    name: draftName.value,
    desc: draftDesc.value,
    labels: [...selectedIds.value],
    fields: { ...fieldValsEdit.value },
    pairs: pairsClean(),
  };
}

const fieldErrors = computed(() => {
  const out: Record<string, string> = {};
  for (const f of fieldsEdit.value) {
    const e = templateFieldError(f, fieldValsEdit.value[f.key] ?? "", t);
    if (e) out[f.key] = e;
  }
  return out;
});
const errorCount = computed(() => Object.keys(fieldErrors.value).length);

const changeCount = computed(() => {
  if (!editMode.value) return 0;
  const b = base.value;
  let n = 0;
  if (draftName.value !== b.name) n++;
  if (draftDesc.value !== b.desc) n++;
  const cur = new Set(selectedIds.value);
  const old = new Set(b.labels);
  for (const x of cur) if (!old.has(x)) n++;
  for (const x of old) if (!cur.has(x)) n++;
  for (const f of fieldsEdit.value) if ((fieldValsEdit.value[f.key] ?? "") !== (b.fields[f.key] ?? "")) n++;
  const p = pairsClean();
  for (let i = 0; i < Math.max(p.length, b.pairs.length); i++) {
    if (JSON.stringify(p[i]) !== JSON.stringify(b.pairs[i])) n++;
  }
  if (photoFile.value || photoRemove.value) n++;
  return n;
});
const saveDisabled = computed(() => saveBusy.value || changeCount.value === 0 || errorCount.value > 0 || !draftName.value.trim());
const statusText = computed(() => {
  const parts: string[] = [];
  parts.push(changeCount.value === 0 ? t("itemDetail.noChanges") : t("itemDetail.changes", { n: changeCount.value }, changeCount.value));
  if (errorCount.value) parts.push(t("itemDetail.needsFix", { n: errorCount.value }, errorCount.value));
  return parts.join(", ");
});

async function enterEditMode() {
  if (!canEditItems.value || !item.value || editMode.value) return;
  saveErr.value = "";
  editLoading.value = true;
  try {
    await loadEditForm();
    editMode.value = true;
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.couldNotLoadEditor"));
  } finally {
    editLoading.value = false;
  }
}

/** Deep link / command palette: `/items/:id?edit=1`. */
async function applyRouteEditIntent() {
  if (route.query.edit !== "1" || !canEditItems.value || !item.value) return;
  await router.replace({ path: "/items/" + id.value, query: {} });
  await enterEditMode();
}

/** Command palette: `/items/:id?print=1` opens the label print dialog. */
async function applyRoutePrintIntent() {
  if (route.query.print !== "1" || !item.value) return;
  await router.replace({ path: "/items/" + id.value, query: {} });
  printOpen.value = true;
}

async function exitEditMode() {
  if (changeCount.value > 0) {
    const ok = await confirmAlert({
      title: t("itemDetail.discardTitle"),
      message: t("itemDetail.discardMsg"),
      confirmLabel: t("common.discard"),
      variant: "default",
    });
    if (!ok) return;
  }
  editMode.value = false;
  saveErr.value = "";
  photoFile.value = null;
  photoRemove.value = false;
  await reload();
}

async function saveItem() {
  if (!item.value || saveDisabled.value) return;
  saveErr.value = "";
  saveBusy.value = true;
  const fd = new FormData();
  fd.append("name", draftName.value.trim());
  fd.append("description", draftDesc.value);
  fd.append("location_id", item.value.LocationID);
  fd.append("template_type", item.value.TemplateType);
  for (const lid of selectedIds.value) fd.append("label_id", lid);
  for (const row of addPairsEdit.value) {
    const k = row.k.trim();
    if (k !== "") {
      fd.append("add_k", k);
      fd.append("add_v", row.v);
    }
  }
  for (const f of fieldsEdit.value) fd.append(f.key, fieldValsEdit.value[f.key] ?? "");
  try {
    if (photoFile.value) fd.append("photo", await shrinkPhoto(photoFile.value), photoFile.value.name);
    else if (photoRemove.value) fd.append("remove_photo", "1");
    await api<{ next: string }>("/api/items/" + id.value, { method: "POST", body: fd });
    editMode.value = false;
    photoFile.value = null;
    photoRemove.value = false;
    await load();
    toast.success(t("toast.itemSaved"));
  } catch (e) {
    saveErr.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    saveBusy.value = false;
  }
}

function onPaste(e: ClipboardEvent) {
  if (!editMode.value) return;
  const f = Array.from(e.clipboardData?.files ?? []).find((x) => x.type.startsWith("image/"));
  if (f) setPhoto(f);
}
onMounted(async () => {
  document.addEventListener("paste", onPaste);
  try {
    await load();
  } catch (e) {
    loadErr.value = e instanceof Error ? e.message : t("common.couldNotLoadEditor");
    return;
  }
  await applyRouteEditIntent();
  await applyRoutePrintIntent();
});
onUnmounted(() => {
  document.removeEventListener("paste", onPaste);
  setItemDetailCommandHandlers(null);
  if (photoPendingPreview.value) URL.revokeObjectURL(photoPendingPreview.value);
});

watch(
  () => ({ it: item.value, ed: editMode.value, ad: canEditItems.value }),
  () => {
    if (!item.value) {
      setItemDetailCommandHandlers(null);
      return;
    }
    const shared = { downloadQrPng, copyPageLink: copyItemPageLink };
    if (!canEditItems.value) setItemDetailCommandHandlers(shared);
    else if (editMode.value) setItemDetailCommandHandlers({ ...shared, save: () => saveItem(), cancel: () => exitEditMode() });
    else setItemDetailCommandHandlers({ ...shared, deleteItem: () => del() });
  },
  { flush: "post" },
);

watch(id, async () => {
  editMode.value = false;
  photoFile.value = null;
  photoRemove.value = false;
  showAllMobile.value = false;
  await reload();
  await applyRouteEditIntent();
  await applyRoutePrintIntent();
});
watch(
  () => route.query.edit,
  async (edit) => {
    if (edit === "1") await applyRouteEditIntent();
  },
);
watch(
  () => route.query.print,
  async (p) => {
    if (p === "1") await applyRoutePrintIntent();
  },
);

function downloadQrPng() {
  const raw = (item.value?.Name || "item").replace(/[^\w\-._\s]+/g, "").trim().replace(/\s+/g, "-");
  const a = document.createElement("a");
  a.href = qrPngUrl.value;
  a.download = `findus-${raw.length ? raw.slice(0, 80) : "item"}-qr.png`;
  a.rel = "noopener";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

async function copyItemPageLink() {
  try {
    await navigator.clipboard.writeText(window.location.href);
    toast.success(t("itemDetail.linkCopied"));
  } catch {
    toast.error(t("apiErr.generic")); // clipboard blocked (insecure origin or permission)
  }
}

async function del() {
  const ok = await confirmAlert({
    title: t("itemDetail.deleteTitle"),
    message: t("itemDetail.deleteMsg", { name: item.value?.Name ?? "" }),
    confirmLabel: t("itemDetail.deleteConfirm"),
    variant: "danger",
  });
  if (!ok) return;
  try {
    await postJson("/api/items/" + id.value + "/delete", {});
    toast.success(t("toast.itemDeleted"));
    await router.push("/items");
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.deleteFailed"));
  }
}

async function loadPrintLabel() {
  return [{ qrUrl: `${qrPngUrl.value}?px=1`, title: item.value?.Name ?? "", subtitle: item.value?.ID ?? "" }];
}

function setPhoto(f: File | null | undefined) {
  if (!f || !f.type.startsWith("image/")) return;
  photoFile.value = f;
  photoRemove.value = false;
}
function onPhotoPick(e: Event) {
  const input = e.target as HTMLInputElement;
  setPhoto(input.files?.[0]);
  input.value = "";
}
function onPhotoDrop(e: DragEvent) {
  photoDrag.value = false;
  setPhoto(e.dataTransfer?.files?.[0]);
}
function removePhoto() {
  if (photoFile.value) photoFile.value = null;
  else photoRemove.value = true;
}
async function replaceFromViewer() {
  viewerOpen.value = false;
  await enterEditMode();
  await nextTick();
  photoInput.value?.click();
}

function onMoved(p: { locationName: string }) {
  moveOpen.value = false;
  toast.success(t("itemDetail.movedTo", { name: p.locationName }));
  void reload();
}

function addPair() {
  addPairsEdit.value = [...addPairsEdit.value, { k: "", v: "" }];
}
function removePair(i: number) {
  addPairsEdit.value = addPairsEdit.value.filter((_, j) => j !== i);
}
// View-mode label picker: every change is saved right away (optimistic, rolled back on error).
const pickerLabels = ref<Label[]>([]);
const pickerBusy = ref(false);
let labelChain: Promise<void> = Promise.resolve();

async function loadPicker() {
  pickerBusy.value = true;
  try {
    pickerLabels.value = (await api<{ all_labels: Label[] }>("/api/items/" + id.value + "/edit")).all_labels ?? [];
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.couldNotLoadEditor"));
  } finally {
    pickerBusy.value = false;
  }
}

/** The item API only takes the whole item, so re-send the current values with the new label set. */
async function persistLabels(ids: string[]) {
  const r = await api<{ item: Item; additional_rows: KV[] }>("/api/items/" + id.value + "/edit");
  const fd = new FormData();
  fd.append("name", r.item.Name);
  fd.append("description", r.item.Description);
  fd.append("location_id", r.item.LocationID);
  fd.append("template_type", r.item.TemplateType);
  for (const lid of ids) fd.append("label_id", lid);
  for (const row of r.additional_rows ?? []) {
    fd.append("add_k", row.K);
    fd.append("add_v", row.V);
  }
  await api("/api/items/" + id.value, { method: "POST", body: fd });
}

function applyLabels(next: Label[]) {
  const prev = labels.value;
  labels.value = next;
  labelChain = labelChain.then(async () => {
    try {
      await persistLabels(next.map((l) => l.ID));
    } catch (e) {
      labels.value = prev;
      toast.error(e instanceof Error ? e.message : t("common.saveFailed"));
    }
  });
}

function toggleLabel(lb: Label) {
  if (!canEditItems.value) return;
  applyLabels(labels.value.some((l) => l.ID === lb.ID) ? labels.value.filter((l) => l.ID !== lb.ID) : [...labels.value, lb]);
}

async function createLabel(name: string) {
  try {
    await postJson("/api/labels", { name, color: "#6366f1", default_template_type: "" });
    const r = await api<{ label_rows: { label: Label }[] }>("/api/labels");
    const lb = r.label_rows.map((x) => x.label).find((l) => l.Name === name);
    if (!lb) return;
    pickerLabels.value = [...pickerLabels.value, lb];
    toggleLabel(lb);
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.saveFailed"));
  }
}

function onLabelCreated(lb: Label) {
  allLabelsEdit.value = [...allLabelsEdit.value, lb];
}
</script>

<template>
  <div v-if="loadErr" class="wrap"><FxAlert>{{ loadErr }}</FxAlert></div>
  <div v-else-if="!item" class="wrap" :aria-label="$t('common.loadingAria')" aria-busy="true">
    <FxSkeleton width="8rem" height="0.9rem" />
    <div class="panel raised" style="padding: 16px; display: flex; gap: 16px; flex-wrap: wrap">
      <FxSkeleton width="120px" height="120px" />
      <div style="flex: 1 1 320px; display: flex; flex-direction: column; gap: 12px">
        <FxSkeleton width="40%" height="0.9rem" />
        <FxSkeleton width="75%" height="2rem" />
        <FxSkeleton width="50%" height="1.75rem" />
      </div>
    </div>
  </div>

  <!-- Edit mode (ItemEdit.dc.html) -->
  <div v-else-if="editMode" class="flex min-h-full flex-col">
    <form class="wrap w-full flex-1" style="padding-bottom: 40px" @submit.prevent="saveItem">
      <div style="display: flex; align-items: center; gap: 10px">
        <span class="id">{{ item.ID }}</span>
        <span class="mut">{{ $t("itemDetail.editing") }}</span>
      </div>
      <FxAlert v-if="saveErr">{{ saveErr }}</FxAlert>

      <div style="display: flex; flex-wrap: wrap; gap: 40px; align-items: flex-start">
        <div
          style="flex: 0 0 200px; max-width: 200px; display: flex; flex-direction: column; gap: 10px"
          class="max-sm:!max-w-none max-sm:!flex-[1_1_100%]"
          @dragenter.prevent="photoDrag = true"
          @dragover.prevent
          @dragleave.prevent="photoDrag = false"
          @drop.prevent="onPhotoDrop"
        >
          <div
            class="c1"
            role="img"
            :aria-label="editPhotoSrc ? $t('itemDetail.photoAlt', { name: item.Name }) : $t('itemDetail.noPhoto')"
            style="aspect-ratio: 1 / 1; border-radius: 10px; display: flex; align-items: center; justify-content: center; overflow: hidden"
            :style="photoDrag ? { outline: '2px dashed var(--accent)', outlineOffset: '2px' } : undefined"
          >
            <img v-if="editPhotoSrc" :src="editPhotoSrc" alt="" style="width: 100%; height: 100%; object-fit: cover" />
            <FxIcon v-else name="item" :size="64" :stroke-width="1.1" />
          </div>
          <div style="display: flex; gap: 8px">
            <input ref="photoInput" type="file" accept="image/*" class="sr-only" tabindex="-1" @change="onPhotoPick" />
            <button type="button" class="btn" style="flex: 1" @click="photoInput?.click()">
              {{ editPhotoSrc ? $t("itemDetail.replacePhoto") : $t("itemDetail.addPhoto") }}
            </button>
            <button v-if="editPhotoSrc" type="button" class="btn ghost" style="color: var(--danger-text)" @click="removePhoto">{{ $t("common.remove") }}</button>
            <button v-else-if="photoRemove" type="button" class="btn ghost" @click="photoRemove = false">{{ $t("itemDetail.keepPhoto") }}</button>
          </div>
          <p class="help">{{ $t("itemDetail.photoHelp") }}</p>
        </div>

        <div style="flex: 1 1 420px; min-width: 0; display: flex; flex-direction: column; gap: 22px">
          <div class="field">
            <label for="item-name">{{ $t("itemDetail.name") }}</label>
            <input id="item-name" v-model="draftName" class="inp" required :placeholder="$t('itemDetail.itemNamePh')" style="height: 38px; font-weight: 600" />
          </div>

          <div class="field">
            <span class="flabel">{{ $t("itemDetail.labels") }}</span>
            <LabelTokenInput v-model="selectedIds" :labels="allLabelsEdit" :can-create="canCreateLabels" @created="onLabelCreated" />
          </div>

          <div class="field">
            <label for="item-desc">{{ $t("itemDetail.description") }}</label>
            <textarea id="item-desc" v-model="draftDesc" class="inp" :placeholder="$t('itemDetail.descPlaceholder')" />
          </div>

          <section v-if="fieldsEdit.length" aria-labelledby="item-props-h" style="display: flex; flex-direction: column; gap: 14px; padding-top: 18px; border-top: 1px solid var(--line)">
            <div style="display: flex; align-items: flex-end; gap: 12px; flex-wrap: wrap">
              <h2 id="item-props-h" class="h2" style="flex: 1">{{ $t("itemDetail.properties") }}</h2>
              <p class="mut" style="margin: 0">{{ $t("itemDetail.template") }}: {{ templateName }}</p>
            </div>
            <div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 14px 18px">
              <TemplateFieldInput
                v-for="f in fieldsEdit"
                :key="f.key"
                v-model="fieldValsEdit[f.key]"
                :field="f"
                :error="fieldErrors[f.key]"
              />
            </div>
          </section>

          <section aria-labelledby="item-extra-h" style="display: flex; flex-direction: column; gap: 10px">
            <h2 id="item-extra-h" class="h2">{{ $t("itemDetail.customAttrs") }}</h2>
            <p class="help" style="margin-top: -4px">{{ $t("itemDetail.customAttrsHelp") }}</p>
            <div v-for="(row, i) in addPairsEdit" :key="i" style="display: flex; gap: 8px; align-items: center">
              <input v-model="row.k" class="inp" style="flex: 1" :aria-label="$t('itemDetail.keyPh')" :placeholder="$t('itemDetail.keyPh')" />
              <input v-model="row.v" class="inp" style="flex: 2" :aria-label="$t('itemDetail.valuePh')" :placeholder="$t('itemDetail.valuePh')" />
              <button type="button" class="btn ghost icon" :aria-label="$t('itemDetail.removeField', { name: row.k || String(i + 1) })" @click="removePair(i)">
                <FxIcon name="close" :stroke-width="2" />
              </button>
            </div>
            <button type="button" class="btn ghost sm" style="align-self: flex-start" @click="addPair">+ {{ $t("itemDetail.addField") }}</button>
          </section>

          <ItemDocuments :item-id="item.ID" :attachments="attachments" :can-edit="canEditItems" editing @changed="reload" />
        </div>
      </div>
    </form>

    <div
      class="sticky bottom-0 z-30 flex flex-wrap items-center gap-2.5 max-sm:bottom-[calc(56px+env(safe-area-inset-bottom,0px))] max-sm:!mx-[-16px] max-sm:!px-4"
      style="margin: 0 calc(-1 * clamp(20px, 4vw, 56px)); padding: 14px clamp(20px, 4vw, 56px); background: var(--surface); border-top: 1px solid var(--line)"
    >
      <span class="mut" style="flex: 1" role="status">{{ statusText }}</span>
      <button type="button" class="btn ghost" @click="exitEditMode">{{ $t("common.discard") }}</button>
      <button type="button" class="btn pri" :disabled="saveDisabled" @click="saveItem">{{ $t("common.save") }}</button>
    </div>
  </div>

  <!-- View mode (Item.dc.html, MobileItem.dc.html) -->
  <div v-else class="wrap" style="gap: 20px">
    <nav :aria-label="$t('common.breadcrumb')" class="crumb" style="flex-wrap: nowrap; min-width: 0">
      <RouterLink to="/locations" style="flex: none">{{ $t("locations.title") }}</RouterLink>
      <span v-if="locationPath.length > 2" class="sm:hidden" aria-hidden="true">/ …</span>
      <template v-for="(p, i) in locationPath" :key="p.ID">
        <span :class="i < locationPath.length - 2 ? 'contents max-sm:hidden' : 'contents'"><span aria-hidden="true">/</span><RouterLink :to="'/locations/' + p.ID" class="crumb-t">{{ p.Name }}</RouterLink></span>
      </template>
      <span aria-hidden="true">/</span><span aria-current="page" class="crumb-t" style="color: var(--ink)">{{ item.ID }}</span>
    </nav>

    <section class="panel raised" aria-labelledby="item-title">
      <!-- phone hero -->
      <div class="c1 flex items-center justify-center sm:hidden" style="position: relative; height: 220px; border-radius: 11px 11px 0 0; overflow: hidden">
        <button v-if="viewPhotoSrc" type="button" style="position: absolute; inset: 0; border: 0; padding: 0; background: none; cursor: zoom-in" :aria-label="$t('itemDetail.viewPhoto')" @click="viewerOpen = true">
          <img :src="viewPhotoSrc" alt="" style="width: 100%; height: 100%; object-fit: cover" />
        </button>
        <FxIcon v-else name="item" :size="64" :stroke-width="1.1" />
        <RouterLink to="/items" class="btn icon" :aria-label="$t('common.back')" style="position: absolute; top: 12px; left: 12px; width: 40px; height: 40px; border-radius: 50%"><FxIcon name="chevronLeft" :stroke-width="2" /></RouterLink>
        <FxDropdownMenu>
          <template #trigger>
            <button type="button" class="btn icon" :aria-label="$t('itemDetail.moreActions')" style="position: absolute; top: 12px; right: 12px; width: 40px; height: 40px; border-radius: 50%"><FxIcon name="more" /></button>
          </template>
          <FxDropdownItem @select="downloadQrPng">{{ $t("itemDetail.qrDownload") }}</FxDropdownItem>
          <FxDropdownItem @select="copyItemPageLink">{{ $t("itemDetail.copyLink") }}</FxDropdownItem>
          <template v-if="canEditItems">
            <FxDropdownSeparator />
            <FxDropdownItem tone="danger" @select="del">{{ $t("common.delete") }}</FxDropdownItem>
          </template>
        </FxDropdownMenu>
      </div>

      <div style="display: flex; flex-wrap: wrap; gap: 16px; padding: 16px">
        <button
          type="button"
          class="c1 max-sm:!hidden"
          :aria-label="viewPhotoSrc ? $t('itemDetail.viewPhoto') : $t('itemDetail.noPhoto')"
          :disabled="!viewPhotoSrc"
          style="position: relative; width: 120px; height: 120px; flex: none; border: 0; padding: 0; border-radius: 10px; display: flex; align-items: center; justify-content: center; overflow: hidden"
          :style="{ cursor: viewPhotoSrc ? 'zoom-in' : 'default' }"
          @click="viewerOpen = true"
        >
          <img v-if="thumbSrc" :src="thumbSrc" alt="" style="width: 100%; height: 100%; object-fit: cover" />
          <FxIcon v-else name="item" :size="44" :stroke-width="1.2" />
          <span v-if="viewPhotoSrc" style="position: absolute; right: 8px; bottom: 8px; width: 28px; height: 28px; border-radius: 8px; background: var(--surface); color: var(--ink); display: flex; align-items: center; justify-content: center; box-shadow: var(--sh-1)" aria-hidden="true">
            <FxIcon name="camera" :size="16" :stroke-width="2" />
          </span>
        </button>
        <div style="flex: 1 1 360px; min-width: 0; display: flex; flex-direction: column; gap: 12px">
          <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
            <span class="id">{{ item.ID }}</span>
            <span v-if="templateName" class="mut">{{ $t("itemDetail.templateName", { name: templateName }) }}</span>
          </div>
          <h1 id="item-title" class="h1">{{ item.Name }}</h1>
          <div v-if="labels.length || canEditItems" style="display: flex; flex-wrap: wrap; gap: 6px">
            <span v-for="lb in labels" :key="lb.ID" class="lbl lbl-x"><span class="dot" :style="{ color: lb.Color }"></span>{{ lb.Name }}<button v-if="canEditItems" type="button" class="lbl-rm" :aria-label="$t('itemDetail.removeLabel', { name: lb.Name })" @click="toggleLabel(lb)"><FxIcon name="close" :size="12" :stroke-width="2.4" /></button></span>
            <LabelPicker v-if="canEditItems" :labels="pickerLabels" :model-value="labels.map((l) => l.ID)" :can-create="canCreateLabels" :busy="pickerBusy" @open="loadPicker" @toggle="toggleLabel" @create="createLabel" />
          </div>
          <div class="flex max-sm:hidden" style="flex-wrap: wrap; gap: 8px; margin-top: auto">
            <button v-if="canEditItems" type="button" class="btn" :disabled="editLoading" @click="enterEditMode"><FxIcon name="edit" :stroke-width="1.9" />{{ $t("common.edit") }}</button>
            <button type="button" class="btn" @click="printOpen = true"><FxIcon name="print" :stroke-width="1.9" />{{ $t("itemDetail.printLabel") }}</button>
            <FxQrMenuButton :png-url="qrPngUrl" :download-name="item.Name" :label-title="item.Name" :label-subtitle="item.ID" :hint="$t('itemDetail.qrHint')" />
            <FxDropdownMenu>
              <template #trigger>
                <button type="button" class="btn icon" :aria-label="$t('itemDetail.moreActions')"><FxIcon name="more" /></button>
              </template>
              <FxDropdownItem @select="downloadQrPng">{{ $t("itemDetail.qrDownload") }}</FxDropdownItem>
              <FxDropdownItem @select="copyItemPageLink">{{ $t("itemDetail.copyLink") }}</FxDropdownItem>
              <template v-if="canEditItems">
                <FxDropdownSeparator />
                <FxDropdownItem tone="danger" @select="del">{{ $t("common.delete") }}</FxDropdownItem>
              </template>
            </FxDropdownMenu>
          </div>
        </div>
      </div>

      <div style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 12px 16px; background: var(--accent-soft); border-radius: 0 0 11px 11px">
        <span class="ic" style="width: 32px; height: 32px; background: var(--accent); color: var(--accent-ink)"><FxIcon name="place" :stroke-width="1.9" /></span>
        <span style="flex: 1; min-width: 0">
          <span style="display: block; font-size: 12px; color: var(--accent-text)">{{ $t("itemDetail.storedIn") }}</span>
          <span style="font-weight: 650">
            <template v-for="(p, i) in locationPath" :key="p.ID">
              <span v-if="i > 0" aria-hidden="true"> › </span>
              <RouterLink :to="'/locations/' + p.ID">{{ p.Name }}</RouterLink>
            </template>
            <span v-if="!locationPath.length" class="mut">{{ $t("common.emDash") }}</span>
          </span>
        </span>
        <button v-if="canEditItems" type="button" class="btn pri" @click="moveOpen = true"><FxIcon name="arrowRight" :stroke-width="2" />{{ $t("itemDetail.move") }}</button>
      </div>
    </section>

    <!-- phone: short property preview -->
    <div class="flex flex-col gap-3.5 sm:hidden">
      <dl v-if="attrPreview.length" style="margin: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px 16px">
        <div v-for="(row, i) in attrPreview" :key="i" style="min-width: 0">
          <dt style="font-size: 12px; color: var(--muted)">{{ row.Label }}</dt>
          <dd style="margin: 2px 0 0; font-weight: 500" class="break-words">{{ row.DisplayValue }}</dd>
        </div>
      </dl>
      <button type="button" class="btn ghost sm" style="align-self: flex-start; margin-left: -12px" :aria-expanded="showAllMobile ? 'true' : 'false'" @click="showAllMobile = !showAllMobile">
        {{ showAllMobile ? $t("itemDetail.showLess") : $t("itemDetail.showAll", { n: attachments.length }, attachments.length) }}
      </button>
    </div>

    <div :class="showAllMobile ? 'flex' : 'flex max-sm:hidden'" style="flex-wrap: wrap; gap: 20px; align-items: flex-start">
      <div style="flex: 2 1 460px; min-width: 0; display: flex; flex-direction: column; gap: 20px">
        <section v-if="attrRows.length" class="panel" aria-labelledby="item-props-h" style="padding: 16px; display: flex; flex-direction: column; gap: 16px">
          <h2 id="item-props-h" class="h2">{{ $t("itemDetail.properties") }}</h2>
          <dl style="margin: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); gap: 18px 24px">
            <div v-for="(row, i) in attrRows" :key="i" style="min-width: 0">
              <dt style="font-size: 12px; color: var(--muted); margin: 0">{{ row.Label }}</dt>
              <dd style="margin: 3px 0 0; font-weight: 600" class="break-words">{{ row.DisplayValue }}</dd>
            </div>
          </dl>
        </section>
        <section v-if="item.Description" class="panel" aria-labelledby="item-desc-h" style="padding: 16px; display: flex; flex-direction: column; gap: 10px">
          <h2 id="item-desc-h" class="h2">{{ $t("itemDetail.description") }}</h2>
          <p style="margin: 0; line-height: 1.55; color: var(--ink-2); max-width: 64ch; white-space: pre-wrap">{{ item.Description }}</p>
        </section>
        <p v-if="!attrRows.length && !item.Description" class="help">{{ $t("itemDetail.nothingElse") }}</p>
      </div>
      <div style="flex: 1 1 280px; min-width: 0; display: flex; flex-direction: column; gap: 20px">
        <ItemDocuments :item-id="item.ID" :attachments="attachments" :can-edit="canEditItems" :editing="false" @changed="reload" />
        <p v-if="metaLine" class="help" style="padding: 0 4px">{{ metaLine }}</p>
      </div>
    </div>

    <!-- phone action bar -->
    <div
      class="sticky bottom-[calc(56px+env(safe-area-inset-bottom,0px))] z-30 flex gap-2 sm:hidden"
      style="margin: 0 -16px; padding: 10px 16px; background: var(--surface); border-top: 1px solid var(--line)"
    >
      <button v-if="canEditItems" type="button" class="btn" style="flex: 1" :disabled="editLoading" @click="enterEditMode">{{ $t("common.edit") }}</button>
      <button type="button" class="btn" style="flex: 1" @click="printOpen = true">{{ $t("itemDetail.printLabel") }}</button>
    </div>
  </div>

  <PhotoViewer v-if="item" v-model="viewerOpen" :src="viewPhotoSrc" :title="item.Name" :download-name="item.Name" :can-replace="canEditItems" @replace="replaceFromViewer" />
  <NiimbotPrintModal v-if="printOpen" :load="loadPrintLabel" @close="printOpen = false" />
  <MoveDialog v-if="moveOpen && item" :item-ids="[item.ID]" :item-names="[item.Name]" :current-location-id="item.LocationID" @close="moveOpen = false" @moved="onMoved" />
</template>

<style scoped>
.crumb-t { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.lbl-x { position: relative; }
.lbl-rm { display: none; width: 16px; height: 16px; margin: 0 -4px 0 -2px; padding: 0; border: 0; border-radius: 50%; background: transparent; color: var(--muted); cursor: pointer; align-items: center; justify-content: center; }
.lbl-rm:hover { background: var(--line); color: var(--ink); }
.lbl-x:hover .lbl-rm, .lbl-x:focus-within .lbl-rm { display: inline-flex; }
@media (hover: none) { .lbl-rm { display: inline-flex; } }
</style>
