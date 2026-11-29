<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { api } from "../api";
import FxIcon from "../components/FxIcon.vue";
import TemplateDialog from "../components/settings/TemplateDialog.vue";
import { colorClass } from "../utils/colorClass";

/** Settings › Vorlagen: list plus editor dialog (Settings.dc.html, AdminDialogs.dc.html). */
type Row = { template: { ID: string; DisplayName: string; Fields?: unknown[] | null }; count: number };

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const rows = ref<Row[]>([]);
const loading = ref(true);
const err = ref("");
const dialogOpen = ref(false);
const editId = ref("");

async function load() {
  try {
    rows.value = (await api<{ rows: Row[] }>("/api/admin/templates")).rows ?? [];
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.loadFailed");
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
  // Old /admin/templates/new and /:id/edit redirect here with ?edit=new|<id>.
  const q = route.query.edit;
  if (typeof q === "string" && q) {
    edit(q === "new" ? "" : q);
    void router.replace({ path: route.path });
  }
});
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="panel flex flex-wrap items-center justify-between gap-3 px-4 py-3">
      <p class="help">{{ $t("settings.templates.help") }}</p>
      <button type="button" class="btn pri" @click="edit('')">{{ $t("settings.templates.new") }}</button>
    </div>
    <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    <div v-if="loading" class="panel" aria-busy="true" :aria-label="$t('common.loadingAria')">
      <div v-for="n in 3" :key="n" class="row"><span class="skel h-9 w-9" /><span class="skel h-3 w-1/3" /></div>
    </div>
    <div v-else-if="rows.length" class="panel">
      <div v-for="r in rows" :key="r.template.ID" class="line">
        <span class="ic" :class="colorClass(r.template.ID)" style="width: 34px; height: 34px"><FxIcon name="template" /></span>
        <span class="flex-1 font-semibold">{{ r.template.DisplayName || r.template.ID }}</span>
        <span class="mut">{{ $t("settings.templates.meta", { fields: r.template.Fields?.length ?? 0, items: r.count ?? 0 }) }}</span>
        <button type="button" class="btn sm" @click="edit(r.template.ID)">{{ $t("common.edit") }}</button>
      </div>
    </div>
    <div v-else class="panel p-7"><span class="font-semibold">{{ $t("settings.templates.empty") }}</span></div>
    <TemplateDialog v-model="dialogOpen" :template-id="editId" @saved="load" />
  </div>
</template>
