<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../api";
import { toast } from "../composables/useToast";

/** Settings › Allgemein: registration mode and item ID format (Settings.dc.html). */
const { t } = useI18n();
const modes = ["admin_only", "invite", "open"] as const;
const mode = ref<string>("invite");
const prefix = ref("item");
const width = ref(4);
const itemCount = ref(0);
const err = ref("");
const busy = ref(false);

const example = computed(() => {
  const w = Math.min(12, Math.max(1, Number(width.value) || 1));
  const p = prefix.value.trim();
  return (p ? p + "-" : "") + "42".padStart(w, "0");
});

async function load() {
  try {
    const [reg, ids] = await Promise.all([
      api<{ registration_mode: string }>("/api/admin/settings/registration"),
      api<{ policy: { prefix?: string; width?: number }; item_count: number }>("/api/admin/settings/item-ids"),
    ]);
    mode.value = reg.registration_mode;
    prefix.value = ids.policy.prefix ?? "item";
    width.value = ids.policy.width && ids.policy.width > 0 ? ids.policy.width : 4;
    itemCount.value = ids.item_count;
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.loadFailed");
  }
}
onMounted(load);

async function setMode(m: string) {
  const old = mode.value;
  mode.value = m;
  try {
    await postJson("/api/admin/settings/registration", { mode: m });
    toast.success(t("toast.registrationModeSaved"));
  } catch (e) {
    mode.value = old;
    toast.error(e instanceof Error ? e.message : t("common.saveFailed"));
  }
}

async function saveIds() {
  busy.value = true;
  try {
    await postJson("/api/admin/settings/item-ids", { prefix: prefix.value.trim(), width: Number(width.value) || 4 });
    toast.success(t("toast.itemIdPolicySaved"));
    await load();
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("common.saveFailed"));
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    <div class="panel flex flex-col gap-2.5 p-6">
      <span id="gen-reg" class="flabel">{{ $t("settings.general.regTitle") }}</span>
      <div class="seg self-start" role="group" aria-labelledby="gen-reg">
        <button v-for="m in modes" :key="m" type="button" :aria-pressed="mode === m" @click="setMode(m)">{{ $t("settings.general.reg." + m) }}</button>
      </div>
    </div>
    <form class="panel flex flex-col gap-4 p-6" @submit.prevent="saveIds">
      <span class="flabel">{{ $t("settings.general.idsTitle") }}</span>
      <div class="flex flex-wrap items-end gap-3">
        <div class="field"><label for="gen-p">{{ $t("settings.general.prefix") }}</label><input id="gen-p" v-model="prefix" class="inp" style="width: 140px" /></div>
        <div class="field"><label for="gen-w">{{ $t("settings.general.digits") }}</label><input id="gen-w" v-model.number="width" type="number" min="1" max="12" class="inp" style="width: 80px" /></div>
        <span class="mut flex h-9 items-center gap-2">{{ $t("settings.general.example") }} <span class="id">{{ example }}</span></span>
      </div>
      <p class="note m-0">{{ $t("settings.general.idsWarning", { n: itemCount }) }}</p>
      <div><button type="submit" class="btn pri" :disabled="busy">{{ $t("settings.general.apply") }}</button></div>
    </form>
  </div>
</template>
