<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api } from "../api";
import { useSession } from "../session";
import { PERM_LABELS_WRITE } from "../permissions";
import LabelDialog from "../components/settings/LabelDialog.vue";
import { labelsVersion } from "../components/settings/util";

/** Settings › Labels: list plus edit dialog (Settings.dc.html, SmallDialogs.dc.html). Non-writers see a read-only list. */
type Row = { label: { ID: string; Name: string; Color: string }; default_template_title?: string; item_count?: number };

const route = useRoute();
const router = useRouter();
const rows = ref<Row[]>([]);
const loading = ref(true);
const err = ref("");
const { isAdmin, can } = useSession();
const canManage = computed(() => isAdmin.value || can(PERM_LABELS_WRITE));
const dialogOpen = ref(false);
const editId = ref("");

async function load() {
  try {
    rows.value = (await api<{ label_rows: Row[] }>("/api/labels")).label_rows ?? [];
  } catch (e) {
    err.value = e instanceof Error ? e.message : "";
  } finally {
    loading.value = false;
  }
}

function edit(id: string) {
  editId.value = id;
  dialogOpen.value = true;
}

onMounted(async () => {
  await load();
  // Old /labels/:id/edit redirects here with ?edit=<id>.
  const q = route.query.edit;
  if (typeof q === "string" && q && canManage.value) {
    edit(q);
    void router.replace({ path: route.path });
  }
});
watch(labelsVersion, load);
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="panel flex flex-wrap items-center justify-between gap-3 px-4 py-3">
      <p class="help">{{ $t("settings.labels.help") }}</p>
      <button v-if="canManage" type="button" class="btn pri" @click="edit('')">{{ $t("settings.labels.new") }}</button>
    </div>
    <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    <div v-if="loading" class="panel" aria-busy="true" :aria-label="$t('common.loadingAria')">
      <div v-for="n in 4" :key="n" class="row"><span class="skel h-7 w-28 rounded-full" /></div>
    </div>
    <div v-else-if="rows.length" class="panel">
      <div v-for="r in rows" :key="r.label.ID" class="line">
        <span class="lbl"><span class="dot" :style="{ background: r.label.Color }" />{{ r.label.Name }}</span>
        <span class="mut">{{ $t("settings.labels.items", { n: r.item_count ?? 0 }) }}</span>
        <span class="mut flex-1">{{ r.default_template_title ? $t("settings.labels.suggests", { name: r.default_template_title }) : "" }}</span>
        <button v-if="canManage" type="button" class="btn sm" @click="edit(r.label.ID)">{{ $t("common.edit") }}</button>
      </div>
    </div>
    <div v-else class="panel flex flex-col items-start gap-3 p-7">
      <span class="font-semibold">{{ $t("settings.labels.none") }}</span>
      <button v-if="canManage" type="button" class="btn sm" @click="edit('')">{{ $t("settings.labels.createFirst") }}</button>
    </div>
    <LabelDialog v-model="dialogOpen" :label-id="editId" @saved="load" />
  </div>
</template>
