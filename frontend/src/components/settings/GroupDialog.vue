<script setup lang="ts">
import { computed, ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../../api";
import { confirmAlert } from "../../composables/useAlertDialog";
import { toast } from "../../composables/useToast";
import { PERM_ITEMS_WRITE, PERM_LABELS_WRITE, PERM_LOCATIONS_WRITE } from "../../permissions";
import FxModal from "../FxModal.vue";
import type { GroupRow, UserRow } from "./util";

/** "Gruppe bearbeiten" (AdminDialogs.dc.html): name, write permissions, members. `groupId` empty = new group. */
const props = defineProps<{ modelValue: boolean; groupId?: string; users: UserRow[] }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; saved: [] }>();
const { t } = useI18n();
const fid = useId();

const perms = [
  { key: PERM_ITEMS_WRITE, label: "items" },
  { key: PERM_LOCATIONS_WRITE, label: "locations" },
  { key: PERM_LABELS_WRITE, label: "labels" },
];
const name = ref("");
const selected = ref<string[]>([]);
const members = ref<string[]>([]);
const addId = ref("");
const err = ref("");
const busy = ref(false);
const isNew = computed(() => !props.groupId);
const people = computed(() => props.users.filter((u) => u.role !== "admin"));
const candidates = computed(() => people.value.filter((u) => !members.value.includes(u.id)));

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) return;
    err.value = "";
    addId.value = "";
    name.value = "";
    selected.value = [];
    members.value = props.groupId ? props.users.filter((u) => u.group_ids?.includes(props.groupId!)).map((u) => u.id) : [];
    if (!props.groupId) return;
    try {
      const j = await api<{ group: GroupRow }>("/api/admin/groups/" + props.groupId);
      name.value = j.group.name;
      selected.value = j.group.permissions ?? [];
    } catch (e) {
      err.value = e instanceof Error ? e.message : t("common.loadFailed");
    }
  },
  { immediate: true },
);

function toggle(key: string) {
  selected.value = selected.value.includes(key) ? selected.value.filter((k) => k !== key) : [...selected.value, key];
}

async function save() {
  busy.value = true;
  err.value = "";
  try {
    const body = { name: name.value.trim(), permissions: selected.value };
    let id = props.groupId ?? "";
    if (isNew.value) id = (await postJson<{ id: string }>("/api/admin/groups", body)).id;
    else await postJson("/api/admin/groups/" + id, body);
    for (const u of people.value) {
      const had = u.group_ids?.includes(id) ?? false;
      const has = members.value.includes(u.id);
      if (had === has) continue;
      const ids = has ? [...(u.group_ids ?? []), id] : (u.group_ids ?? []).filter((x) => x !== id);
      await postJson("/api/admin/users/" + u.id + "/groups", { group_ids: ids });
    }
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
  } finally {
    busy.value = false;
  }
}

async function remove() {
  const ok = await confirmAlert({ title: t("settings.members.deleteGroupTitle"), message: t("settings.members.deleteGroupMsg"), confirmLabel: t("common.delete"), variant: "danger" });
  if (!ok) return;
  try {
    await postJson("/api/admin/groups/" + props.groupId + "/delete", {});
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.deleteFailed");
  }
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="isNew ? $t('settings.members.newGroup') : $t('settings.members.groupTitle', { name })" @update:model-value="emit('update:modelValue', $event)">
    <form :id="fid" class="flex flex-col gap-4" @submit.prevent="save">
      <div class="field">
        <label :for="fid + 'n'">{{ $t("settings.members.groupName") }}</label>
        <input :id="fid + 'n'" v-model="name" class="inp" required maxlength="128" />
      </div>
      <div class="flex flex-col">
        <span class="flabel mb-1">{{ $t("settings.members.canEdit") }}</span>
        <span class="help mb-2">{{ $t("settings.members.canEditHelp") }}</span>
        <div v-for="(p, i) in perms" :key="p.key" class="line !px-0 !py-3" :class="{ '!border-t': i > 0 }">
          <span class="flex-1 font-medium">{{ $t("settings.members.perm." + p.label) }}</span>
          <button type="button" class="tog" role="switch" :aria-checked="selected.includes(p.key)" :aria-label="$t('settings.members.permAria', { name: $t('settings.members.perm.' + p.label) })" @click="toggle(p.key)" />
        </div>
      </div>
      <div class="field">
        <span class="flabel">{{ $t("settings.members.members") }}</span>
        <div class="flex flex-wrap items-center gap-1.5">
          <span v-for="id in members" :key="id" class="lbl">
            {{ users.find((u) => u.id === id)?.username }}
            <button type="button" class="ml-1 cursor-pointer border-0 bg-transparent p-0 text-inherit" :aria-label="$t('settings.members.removeMember', { name: users.find((u) => u.id === id)?.username ?? '' })" @click="members = members.filter((x) => x !== id)">×</button>
          </span>
          <select v-if="candidates.length" v-model="addId" class="inp" style="width: 150px; height: 28px; font-size: 14px" :aria-label="$t('settings.members.addPerson')" @change="addId && members.push(addId); addId = ''">
            <option value="">+ {{ $t("settings.members.person") }}</option>
            <option v-for="u in candidates" :key="u.id" :value="u.id">{{ u.username }}</option>
          </select>
        </div>
      </div>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    </form>
    <template #footer>
      <div class="flex w-full items-center" :class="isNew ? 'justify-end' : 'justify-between'">
        <button v-if="!isNew" type="button" class="btn ghost" style="color: var(--danger-text)" @click="remove">{{ $t("settings.members.deleteGroup") }}</button>
        <span class="flex gap-2">
          <button type="button" class="btn ghost" @click="emit('update:modelValue', false)">{{ $t("common.cancel") }}</button>
          <button type="submit" :form="fid" class="btn pri" :disabled="busy">{{ $t("common.save") }}</button>
        </span>
      </div>
    </template>
  </FxModal>
</template>
