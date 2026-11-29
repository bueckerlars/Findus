<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../api";
import { confirmAlert } from "../composables/useAlertDialog";
import { toast } from "../composables/useToast";
import { usernameInitial } from "../utils/initial";
import { PERM_ITEMS_WRITE, PERM_LABELS_WRITE, PERM_LOCATIONS_WRITE } from "../permissions";
import InviteDialog from "../components/settings/InviteDialog.vue";
import MemberDialog from "../components/settings/MemberDialog.vue";
import GroupDialog from "../components/settings/GroupDialog.vue";
import { copyText } from "../components/settings/util";
import { colorClass } from "../utils/colorClass";
import type { GroupRow, InviteRow, UserRow } from "../components/settings/util";

/** Settings › Mitglieder & Rechte: users, open invites and groups (Settings.dc.html, SmallDialogs, AdminDialogs). */
const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const users = ref<UserRow[]>([]);
const invites = ref<InviteRow[]>([]);
const groups = ref<GroupRow[]>([]);
const loading = ref(true);
const err = ref("");

const inviteOpen = ref(false);
const memberOpen = ref(false);
const memberUser = ref<UserRow | null>(null);
const groupOpen = ref(false);
const groupId = ref("");

const openInvites = computed(() => invites.value.filter((i) => i.status === "open"));

async function load() {
  err.value = "";
  try {
    const [j, g] = await Promise.all([
      api<{ users: UserRow[]; invites: InviteRow[] }>("/api/admin/users"),
      api<{ groups: GroupRow[] }>("/api/admin/groups"),
    ]);
    users.value = j.users;
    invites.value = j.invites ?? [];
    groups.value = g.groups ?? [];
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.loadFailed");
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await load();
  // Old /admin/groups/... paths redirect here with ?group=new|<id>.
  const q = route.query.group;
  if (typeof q === "string" && q) {
    openGroup(q === "new" ? "" : q);
    void router.replace({ path: route.path });
  }
});

function groupsOf(u: UserRow): GroupRow[] {
  return groups.value.filter((g) => u.group_ids?.includes(g.id));
}

function editMember(u: UserRow) {
  memberUser.value = u;
  memberOpen.value = true;
}

function openGroup(id: string) {
  groupId.value = id;
  groupOpen.value = true;
}

function groupDesc(g: GroupRow): string {
  const names = [
    [PERM_ITEMS_WRITE, t("settings.members.perm.items")],
    [PERM_LOCATIONS_WRITE, t("settings.members.perm.locations")],
    [PERM_LABELS_WRITE, t("settings.members.perm.labels")],
  ]
    .filter(([k]) => g.permissions?.includes(k!))
    .map(([, n]) => n);
  const what = names.length ? t("settings.members.canEditList", { list: names.join(", ") }) : t("settings.members.readOnly");
  return `${what} · ${t("settings.members.people", { n: g.member_count }, g.member_count)}`;
}

function inviteLink(i: InviteRow) {
  return `${window.location.origin}/register?invite=${encodeURIComponent(i.Token)}`;
}

async function copyInvite(i: InviteRow) {
  if (await copyText(inviteLink(i))) toast.success(t("mcp.copied"));
  else toast.error(t("mcp.copyFailed"));
}

async function revoke(i: InviteRow) {
  const ok = await confirmAlert({
    title: t("settings.members.revokeTitle"),
    message: t("settings.members.revokeMsg"),
    confirmLabel: t("settings.members.revoke"),
    variant: "danger",
  });
  if (!ok) return;
  try {
    await postJson("/api/admin/invites/" + i.ID + "/revoke", {});
    toast.success(t("settings.members.revoked"));
    await load();
  } catch (e) {
    toast.error(e instanceof Error ? e.message : t("toast.updateFailed"));
  }
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="panel flex flex-wrap items-center justify-between gap-3 px-4 py-3">
      <p class="help">{{ $t("settings.members.help") }}</p>
      <button type="button" class="btn pri" @click="inviteOpen = true">{{ $t("settings.members.invite") }}</button>
    </div>
    <p v-if="err" class="ferr" role="alert">{{ err }}</p>

    <div v-if="loading" class="panel" aria-busy="true" :aria-label="$t('common.loadingAria')">
      <div v-for="n in 3" :key="n" class="row"><span class="skel h-7 w-7 rounded-full" /><span class="skel h-3 w-1/3" /></div>
    </div>
    <div v-else class="panel overflow-x-auto">
      <table class="tbl">
        <thead>
          <tr>
            <th scope="col">{{ $t("settings.members.colName") }}</th>
            <th scope="col">{{ $t("settings.members.colGroup") }}</th>
            <th scope="col">{{ $t("settings.members.colStatus") }}</th>
            <th scope="col"><span class="sr-only">{{ $t("settings.members.colActions") }}</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>
              <span class="flex items-center gap-2.5 font-semibold" :class="{ 'text-muted': !u.is_active }">
                <span class="av" :class="colorClass(u.id)" style="width: 28px; height: 28px; font-size: 12px">{{ usernameInitial(u.username) }}</span>
                <span class="min-w-0"><span class="block truncate">{{ u.username }}</span><span class="mut block truncate text-[13px] font-normal">{{ u.email }}</span></span>
              </span>
            </td>
            <td>
              <span v-if="u.role === 'admin'" class="lbl c4">{{ $t("settings.members.admin") }}</span>
              <span v-else class="flex flex-wrap gap-1.5">
                <span v-for="g in groupsOf(u)" :key="g.id" class="lbl" :class="colorClass(g.id)">{{ g.name }}</span>
                <span v-if="!groupsOf(u).length" class="mut">{{ $t("common.emDash") }}</span>
              </span>
            </td>
            <td :class="{ mut: !u.is_active }">{{ u.is_active ? $t("common.active") : $t("common.inactive") }}</td>
            <td class="text-right"><button type="button" class="btn sm" @click="editMember(u)">{{ $t("common.edit") }}</button></td>
          </tr>
          <tr v-for="i in openInvites" :key="i.ID">
            <td>
              <span class="flex items-center gap-2.5 font-semibold text-muted">
                <span class="av" style="width: 28px; height: 28px; font-size: 12px; background: var(--sunken); color: var(--muted)">?</span>
                {{ $t("settings.members.inviteRow", { role: i.Role === "admin" ? $t("role.administrator") : $t("role.member") }) }}
              </span>
            </td>
            <td><span v-if="i.Role === 'admin'" class="lbl c4">{{ $t("settings.members.admin") }}</span></td>
            <td class="mut">{{ $t("settings.members.inviteOpen") }}</td>
            <td class="text-right">
              <span class="inline-flex gap-2">
                <button type="button" class="btn sm" @click="copyInvite(i)">{{ $t("settings.members.copyLink") }}</button>
                <button type="button" class="btn sm ghost" @click="revoke(i)">{{ $t("settings.members.revoke") }}</button>
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="!loading" class="panel">
      <div v-for="g in groups" :key="g.id" class="line">
        <span class="lbl" :class="colorClass(g.id)">{{ g.name }}</span>
        <span class="mut flex-1">{{ groupDesc(g) }}</span>
        <button type="button" class="btn sm" @click="openGroup(g.id)">{{ $t("settings.members.rights") }}</button>
      </div>
      <div class="line">
        <button type="button" class="btn sm" style="border-style: dashed; box-shadow: none" @click="openGroup('')">{{ $t("settings.members.newGroup") }}</button>
      </div>
    </div>

    <InviteDialog v-model="inviteOpen" :groups="groups" @changed="load" />
    <MemberDialog v-model="memberOpen" :user="memberUser" :groups="groups" @saved="load" />
    <GroupDialog v-model="groupOpen" :group-id="groupId" :users="users" @saved="load" />
  </div>
</template>
