<script setup lang="ts">
import { ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../../api";
import { toast } from "../../composables/useToast";
import FxModal from "../FxModal.vue";
import { copyText } from "./util";
import type { GroupRow, InviteRow } from "./util";

/** "Person einladen" (SmallDialogs.dc.html), plus the old "create account directly" form behind a secondary button. */
const props = defineProps<{ modelValue: boolean; groups: GroupRow[] }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; changed: [] }>();
const { t } = useI18n();
const fid = useId();

const role = ref("user");
const groupId = ref("");
const hours = ref(48);
const link = ref("");
const direct = ref(false);
const nu = ref({ username: "", email: "", password: "" });
const err = ref("");
const busy = ref(false);

watch(
  () => props.modelValue,
  (open) => {
    if (!open) return;
    role.value = "user";
    groupId.value = "";
    hours.value = 48;
    link.value = "";
    direct.value = false;
    nu.value = { username: "", email: "", password: "" };
    err.value = "";
  },
);

async function createInvite() {
  err.value = "";
  busy.value = true;
  try {
    const before = new Set((await api<{ invites: InviteRow[] }>("/api/admin/users")).invites.map((i) => i.ID));
    await postJson("/api/admin/invites", { role: role.value, ttl_hours: hours.value, group_ids: role.value === "user" && groupId.value ? [groupId.value] : [] });
    const after = (await api<{ invites: InviteRow[] }>("/api/admin/users")).invites;
    const fresh = after.find((i) => !before.has(i.ID));
    if (!fresh) throw new Error(t("common.saveFailed"));
    link.value = `${window.location.origin}/register?invite=${encodeURIComponent(fresh.Token)}`;
    emit("changed");
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("toast.createFailed");
  } finally {
    busy.value = false;
  }
}

async function createUser() {
  err.value = "";
  busy.value = true;
  try {
    await postJson("/api/admin/users", { ...nu.value, role: role.value });
    toast.success(t("toast.userCreated"));
    emit("changed");
    emit("update:modelValue", false);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("toast.createFailed");
  } finally {
    busy.value = false;
  }
}

async function copy() {
  if (await copyText(link.value)) toast.success(t("mcp.copied"));
  else toast.error(t("mcp.copyFailed"));
}
</script>

<template>
  <FxModal :model-value="modelValue" :title="$t('settings.members.inviteTitle')" @update:model-value="emit('update:modelValue', $event)">
    <form :id="fid" class="flex flex-col gap-4" @submit.prevent="direct ? createUser() : link ? emit('update:modelValue', false) : createInvite()">
      <template v-if="direct">
        <div class="field"><label :for="fid + 'u'">{{ $t("auth.login.username") }}</label><input :id="fid + 'u'" v-model="nu.username" class="inp" required autocomplete="off" /></div>
        <div class="field"><label :for="fid + 'e'">{{ $t("auth.register.email") }}</label><input :id="fid + 'e'" v-model="nu.email" type="email" class="inp" required autocomplete="off" /></div>
        <div class="field"><label :for="fid + 'p'">{{ $t("settings.members.password") }}</label><input :id="fid + 'p'" v-model="nu.password" type="password" class="inp" required autocomplete="new-password" /></div>
      </template>
      <div class="field">
        <label :for="fid + 'r'">{{ $t("settings.members.role") }}</label>
        <select :id="fid + 'r'" v-model="role" class="inp" :disabled="!!link">
          <option value="user">{{ $t("role.member") }}</option>
          <option value="admin">{{ $t("role.administrator") }}</option>
        </select>
      </div>
      <div v-if="!direct && role === 'user' && groups.length" class="field">
        <label :for="fid + 'g'">{{ $t("settings.members.colGroup") }}</label>
        <select :id="fid + 'g'" v-model="groupId" class="inp" :disabled="!!link">
          <option value="">{{ $t("settings.members.noGroup") }}</option>
          <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
        </select>
      </div>
      <div v-if="!direct" class="field">
        <span :id="fid + 'v'" class="flabel">{{ $t("settings.members.validFor") }}</span>
        <div class="seg self-start" role="group" :aria-labelledby="fid + 'v'">
          <button v-for="d in [1, 2, 7]" :key="d" type="button" :aria-pressed="hours === d * 24" :disabled="!!link" @click="hours = d * 24">
            {{ $t("settings.members.days", { n: d }, d) }}
          </button>
        </div>
      </div>
      <div v-if="link" class="field">
        <label :for="fid + 'l'">{{ $t("settings.members.inviteLink") }}</label>
        <div class="flex gap-2">
          <input :id="fid + 'l'" class="inp mono" readonly :value="link" style="font-size: 13px; background: var(--surface-2)" />
          <button type="button" class="btn" @click="copy">{{ $t("settings.copy") }}</button>
        </div>
        <span class="mut text-[13px]">{{ $t("settings.members.inviteHelp") }}</span>
      </div>
      <button v-if="!link" type="button" class="btn ghost sm self-start" @click="direct = !direct">
        {{ direct ? $t("settings.members.backToInvite") : $t("settings.members.createDirect") }}
      </button>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    </form>
    <template #footer>
      <button v-if="!link" type="button" class="btn ghost" @click="emit('update:modelValue', false)">{{ $t("common.cancel") }}</button>
      <button type="submit" :form="fid" class="btn pri" :disabled="busy">
        {{ link ? $t("settings.members.done") : direct ? $t("common.create") : $t("settings.members.createLink") }}
      </button>
    </template>
  </FxModal>
</template>
