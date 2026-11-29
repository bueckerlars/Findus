<script setup lang="ts">
import { ref, computed, onMounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../api";
import { toast } from "../composables/useToast";
import LocationPicker from "../components/LocationPicker.vue";
import LocationIconPicker from "../components/LocationIconPicker.vue";

const { t } = useI18n();

type Location = { ID: string; Name: string; Description: string; Icon?: string };

const route = useRoute();
const router = useRouter();
const id = computed(() => route.params.id as string);

const name = ref("");
const description = ref("");
const parentId = ref("");
const icon = ref("");
const err = ref("");

async function load() {
  err.value = "";
  const r = await api<{ location: Location; selected_parent: string }>("/api/locations/" + id.value + "/edit");
  name.value = r.location.Name;
  description.value = r.location.Description;
  icon.value = r.location.Icon ?? "";
  parentId.value = r.selected_parent;
}

onMounted(load);
watch(id, () => {
  void load();
});

async function save() {
  err.value = "";
  try {
    const r = await postJson<{ next: string }>("/api/locations/" + id.value, {
      name: name.value,
      description: description.value,
      icon: icon.value,
      parent_id: parentId.value,
    });
    toast.success(t("toast.locationSaved"));
    // Return to where editing started; r.next covers direct loads and arrivals via login.
    const from = window.history.state?.back;
    if (typeof from === "string" && !from.startsWith("/login")) router.back();
    else await router.push(r.next);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  }
}
</script>

<template>
  <div class="wrap" style="max-width: 520px">
    <form class="dlg" style="max-width: none" aria-labelledby="loc-edit-title" @submit.prevent="save">
      <div class="dlg-h"><h1 id="loc-edit-title" class="h3">{{ t("locations.editTitle") }}</h1></div>
      <div class="dlg-b">
        <p v-if="err" class="note" role="alert">{{ err }}</p>
        <div class="field">
          <label for="ln">{{ t("locations.name") }}</label>
          <input id="ln" v-model="name" class="inp" required />
        </div>
        <div class="field">
          <span id="li" class="flabel">{{ t("placeIcons.icon") }}</span>
          <LocationIconPicker v-model="icon" labelledby="li" />
        </div>
        <div class="field">
          <label for="lp">{{ t("locations.parent") }}</label>
          <LocationPicker id="lp" :key="id" v-model="parentId" :disabled-id="id" disable-subtree :none-label="t('locations.topLevel')" />
        </div>
        <div class="field">
          <label for="ld">{{ t("locations.description") }}</label>
          <textarea id="ld" v-model="description" class="inp" :placeholder="t('locations.descriptionPlaceholder')" style="min-height: 64px" />
        </div>
      </div>
      <div class="dlg-f">
        <button type="button" class="btn ghost" @click="router.back()">{{ t("common.cancel") }}</button>
        <button type="submit" class="btn pri">{{ t("common.save") }}</button>
      </div>
    </form>
  </div>
</template>
