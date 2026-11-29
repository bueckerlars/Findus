<script setup lang="ts">
import { ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { postJson } from "../../api";
import { confirmAlert } from "../../composables/useAlertDialog";
import { useSession } from "../../session";
import { toast } from "../../composables/useToast";
import FxModal from "../FxModal.vue";
import type { GroupRow, UserRow } from "./util";

/** "Mitglied bearbeiten" (SmallDialogs.dc.html): role, groups, active, and deleting the account. */
const props = defineProps<{ modelValue: boolean; user: UserRow | null; groups: GroupRow[] }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; saved: [] }>();
const { t } = useI18n();
const { user: me } = useSession();
const fid = useId();

const role = ref("user");
const active = ref(true);
const gids = ref<string[]>([]);
const err = ref("");
const busy = ref(false);

watch(
  () => [props.modelValue, props.user] as const,
  ([open, u]) => {
    if (!open || !u) return;
    role.value = u.role;
    active.value = u.is_active;
    gids.value = [...(u.group_ids ?? [])];
    err.value = "";
  },
  { immediate: true },
);

async function save() {
  const u = props.user;
  if (!u) return;
  busy.value = true;
  err.value = "";
  try {
    if (role.value !== u.role) await postJson("/api/admin/users/" + u.id + "/role", { role: role.value });
    if (active.value !== u.is_active) await postJson("/api/admin/users/" + u.id + "/active", { active: active.value });
    const old = [...(u.group_ids ?? [])].sort().join();
    if (role.value !== "admin" && [...gids.value].sort().join() !== old) {
      await postJson("/api/admin/users/" + u.id + "/groups", { group_ids: gids.value });
    }
    toast.success(t("settings.members.memberSaved"));
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("toast.updateFailed");
  } finally {
    busy.value = false;
  }
}

async function remove() {
  const u = props.user;
  if (!u) return;
  const ok = await confirmAlert({
    title: t("settings.members.deleteTitle", { name: u.username }),
    message: t("settings.members.deleteMsg"),
    confirmLabel: t("settings.members.delete"),
    variant: "danger",
  });
  if (!ok) return;
  busy.value = true;
  try {
    await postJson("/api/admin/users/" + u.id + "/delete", {});
    toast.success(t("settings.members.deleted"));
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("toast.updateFailed");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="$t('settings.members.editTitle', { name: user?.username ?? '' })" @update:model-value="emit('update:modelValue', $event)">
    <form :id="fid" class="flex flex-col gap-4" @submit.prevent="save">
      <div class="field">
        <span :id="fid + 'r'" class="flabel">{{ $t("settings.members.role") }}</span>
        <div class="seg self-start" role="group" :aria-labelledby="fid + 'r'">
          <button type="button" :aria-pressed="role === 'user'" @click="role = 'user'">{{ $t("role.member") }}</button>
          <button type="button" :aria-pressed="role === 'admin'" @click="role = 'admin'">{{ $t("role.administrator") }}</button>
        </div>
      </div>
      <fieldset v-if="role !== 'admin'" class="m-0 flex flex-col gap-2 border-0 p-0">
        <legend class="flabel mb-2">{{ $t("settings.members.groups") }}</legend>
        <p v-if="!groups.length" class="mut">{{ $t("settings.members.noGroups") }}</p>
        <label v-for="g in groups" :key="g.id" class="flex items-center gap-2.5">
          <input v-model="gids" type="checkbox" class="cb" :value="g.id" /> {{ g.name }}
        </label>
      </fieldset>
      <p v-else class="help">{{ $t("settings.members.adminAll") }}</p>
      <div class="flex items-center gap-3">
        <span class="flex-1"><span class="block font-semibold">{{ $t("settings.members.active") }}</span><span class="mut">{{ $t("settings.members.activeHelp") }}</span></span>
        <button type="button" class="tog" role="switch" :aria-checked="active" :aria-label="$t('settings.members.active')" @click="active = !active" />
      </div>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    </form>
    <template #footer>
      <button v-if="user && user.id !== me?.id" type="button" class="btn ghost mr-auto" style="color: var(--danger-text)" :disabled="busy" @click="remove">{{ $t("settings.members.delete") }}</button>
      <button type="button" class="btn ghost" @click="emit('update:modelValue', false)">{{ $t("common.cancel") }}</button>
      <button type="submit" :form="fid" class="btn pri" :disabled="busy">{{ $t("common.save") }}</button>
    </template>
  </FxModal>
</template>
