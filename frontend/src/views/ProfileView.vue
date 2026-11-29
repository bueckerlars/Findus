<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../api";
import type { User } from "../api";
import { toast } from "../composables/useToast";
import { useSession } from "../session";
import { bcp47ForUiLocale, isSupportedLocale, localeMenuLabel, SUPPORTED_LOCALES, type SupportedLocale } from "../locale/constants";
import { usernameInitial } from "../utils/initial";
import PasswordDialog from "../components/settings/PasswordDialog.vue";

/** Settings › Konto per Settings.dc.html: profile panel, password dialog, logout. */
const router = useRouter();
const { t, locale } = useI18n();
const { refresh, accessGroups, isAdmin, logout } = useSession();

const u = ref<User | null>(null);
const username = ref("");
const email = ref("");
const removeAvatar = ref(false);
const avatar = ref<File | null>(null);
const avatarPreviewUrl = ref<string | null>(null);
const err = ref("");
const saving = ref(false);
const curPw = ref("");
// The server asks for the password only when the name or e-mail changes.
const needPw = computed(() => !!u.value && (username.value.trim() !== u.value.username || email.value.trim().toLowerCase() !== u.value.email.toLowerCase()));
const pwOpen = ref(false);
const fileInputRef = ref<HTMLInputElement | null>(null);

async function load() {
  const r = await api<{ user: User }>("/api/profile");
  u.value = r.user;
  username.value = r.user.username;
  email.value = r.user.email;
}

onMounted(async () => {
  await refresh();
  try {
    await load();
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.loadFailed");
  }
});

onUnmounted(() => {
  if (avatarPreviewUrl.value) URL.revokeObjectURL(avatarPreviewUrl.value);
});

watch(avatar, (f) => {
  if (avatarPreviewUrl.value) URL.revokeObjectURL(avatarPreviewUrl.value);
  avatarPreviewUrl.value = f ? URL.createObjectURL(f) : null;
});

const avatarImgSrc = computed(() => {
  if (avatarPreviewUrl.value) return avatarPreviewUrl.value;
  if (removeAvatar.value || !u.value?.avatar_path) return "";
  return "/profile/photo?t=" + encodeURIComponent(u.value.updated_at || u.value.id);
});

function sinceText() {
  const d = u.value?.created_at ? new Date(u.value.created_at) : null;
  const role = isAdmin.value ? t("role.administrator") : t("role.member");
  if (!d || Number.isNaN(d.getTime())) return role;
  const date = d.toLocaleDateString(bcp47ForUiLocale(locale.value as SupportedLocale), { year: "numeric", month: "long" });
  return t("settings.account.roleSince", { role, date });
}

function onLocaleChange(e: Event) {
  const v = (e.target as HTMLSelectElement).value;
  if (isSupportedLocale(v)) locale.value = v;
}

function pickImageFile(f: File | undefined) {
  if (!f || !f.type.startsWith("image/")) return;
  avatar.value = f;
  removeAvatar.value = false;
}

function onAv(e: Event) {
  pickImageFile((e.target as HTMLInputElement).files?.[0]);
}

function clearPhoto() {
  avatar.value = null;
  removeAvatar.value = true;
  if (fileInputRef.value) fileInputRef.value.value = "";
}

async function save() {
  err.value = "";
  saving.value = true;
  try {
    if (avatar.value) {
      const fd = new FormData();
      fd.append("username", username.value);
      fd.append("email", email.value);
      fd.append("current_password", needPw.value ? curPw.value : "");
      fd.append("new_password", "");
      fd.append("avatar", avatar.value);
      await api("/api/profile", { method: "POST", body: fd });
    } else {
      await postJson("/api/profile", {
        username: username.value,
        email: email.value,
        current_password: needPw.value ? curPw.value : "",
        new_password: "",
        remove_avatar: removeAvatar.value,
      });
    }
    await refresh();
    await load();
    removeAvatar.value = false;
    curPw.value = "";
    avatar.value = null;
    if (fileInputRef.value) fileInputRef.value.value = "";
    toast.success(t("settings.account.updated"));
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.couldNotSave");
  } finally {
    saving.value = false;
  }
}

async function onLogout() {
  await logout();
  await router.push("/login");
}
</script>

<template>
  <div v-if="!u" class="panel flex flex-col gap-5 p-6" aria-busy="true" :aria-label="$t('common.loadingAria')">
    <div class="flex items-center gap-4">
      <span class="skel h-14 w-14 rounded-full" />
      <span class="flex flex-1 flex-col gap-2"><span class="skel h-4 w-40" /><span class="skel h-3 w-28" /></span>
    </div>
    <span class="skel h-9 w-full" />
  </div>
  <div v-else class="flex flex-col gap-5">
    <form class="panel flex flex-col gap-5 p-6" @submit.prevent="save">
      <div class="flex flex-wrap items-center gap-4" @dragover.prevent @drop.prevent="pickImageFile($event.dataTransfer?.files?.[0])">
        <span class="av" style="width: 56px; height: 56px; font-size: 22px">
          <img v-if="avatarImgSrc" :src="avatarImgSrc" alt="" />
          <template v-else>{{ usernameInitial(username) }}</template>
        </span>
        <span class="min-w-0 flex-1">
          <span class="block truncate text-[17px] font-bold">{{ username }}</span>
          <span class="mut">{{ sinceText() }}</span>
        </span>
        <input ref="fileInputRef" type="file" accept="image/*" class="sr-only" tabindex="-1" :aria-label="$t('settings.account.changePhoto')" @change="onAv" />
        <button type="button" class="btn" @click="fileInputRef?.click()">{{ $t("settings.account.changePhoto") }}</button>
        <button v-if="avatarImgSrc" type="button" class="btn ghost" @click="clearPhoto">{{ $t("settings.account.removePhoto") }}</button>
      </div>
      <p v-if="removeAvatar || avatar" class="help">{{ avatar ? $t("settings.account.photoPending") : $t("settings.account.removedOnSave") }}</p>
      <div class="grid gap-4" style="grid-template-columns: repeat(auto-fit, minmax(220px, 1fr))">
        <div class="field">
          <label for="acc-u">{{ $t("auth.login.username") }}</label>
          <input id="acc-u" v-model="username" class="inp" required autocomplete="username" />
        </div>
        <div class="field">
          <label for="acc-e">{{ $t("auth.register.email") }}</label>
          <input id="acc-e" v-model="email" type="email" class="inp" required autocomplete="email" />
        </div>
        <div class="field">
          <label for="acc-l">{{ $t("settings.account.language") }}</label>
          <select id="acc-l" class="inp" :value="locale" @change="onLocaleChange">
            <option v-for="code in SUPPORTED_LOCALES" :key="code" :value="code">{{ localeMenuLabel(code) }}</option>
          </select>
        </div>
      </div>
      <div v-if="needPw" class="field" style="max-width: 320px">
        <label for="acc-cp">{{ $t("settings.account.currentPassword") }}</label>
        <input id="acc-cp" v-model="curPw" type="password" class="inp" required autocomplete="current-password" />
      </div>
      <p v-if="!isAdmin" class="help">
        {{ accessGroups.length ? $t("settings.account.groups", { names: accessGroups.map((g) => g.name).join(", ") }) : $t("settings.account.groupsNone") }}
      </p>
      <p v-if="err" class="ferr" role="alert">{{ err }}</p>
      <div class="flex justify-end">
        <button type="submit" class="btn pri" :disabled="saving">{{ $t("common.save") }}</button>
      </div>
    </form>

    <div class="panel">
      <div class="line">
        <span class="flex-1"><span class="block font-semibold">{{ $t("settings.account.password") }}</span><span class="mut">{{ $t("settings.account.passwordSub") }}</span></span>
        <button type="button" class="btn" @click="pwOpen = true">{{ $t("settings.account.passwordTitle") }}</button>
      </div>
      <div class="line">
        <span class="flex-1"><span class="block font-semibold">{{ $t("common.logOut") }}</span><span class="mut">{{ $t("settings.account.logoutSub") }}</span></span>
        <button type="button" class="btn" @click="onLogout">{{ $t("common.logOut") }}</button>
      </div>
    </div>
    <PasswordDialog v-model="pwOpen" :username="u.username" :email="u.email" />
  </div>
</template>
