<script setup lang="ts">
import { ref, computed, onMounted, watch } from "vue";
import { useI18n } from "vue-i18n";
import { RouterLink, useRoute, useRouter } from "vue-router";
import AuthFormInput from "../components/AuthFormInput.vue";
import { api, postJson } from "../api";
import { useSession } from "../session";
import {
  REGISTER_PASSWORD_MIN,
  registerEmailFormatOk,
  registerPasswordLengthOk,
  registerUsernameLengthOk,
} from "../utils/registerValidation";
import FxLogo from "../components/FxLogo.vue";
import FxIcon from "../components/FxIcon.vue";
import { usernameInitial } from "../utils/initial";

type Bootstrap = {
  user_count: number;
  has_registration_mode: boolean;
  registration_mode: string;
};

type UsernameRemote = "idle" | "checking" | "available" | "taken" | "invalid_length" | "error";

const route = useRoute();
const router = useRouter();
const { refresh } = useSession();
const { t } = useI18n();

const username = ref("");
const email = ref("");
const password = ref("");
const invite = ref(
  (typeof route.query.token === "string" && route.query.token) ||
    (typeof route.query.invite === "string" && route.query.invite) ||
    "",
);
const err = ref("");
const boot = ref<Bootstrap | null>(null);
const submitting = ref(false);
const attemptedSubmit = ref(false);

type InviteInfo = { valid: boolean; inviter?: string; expires_at?: string };
const inviteInfo = ref<InviteInfo | null>(null);
const inviteLeft = computed(() => {
  if (!inviteInfo.value?.expires_at) return "";
  const hours = Math.max(1, Math.ceil((new Date(inviteInfo.value.expires_at).getTime() - Date.now()) / 3_600_000));
  return hours < 48 ? t("auth.register.inviteHours", { n: hours }) : t("auth.register.inviteDays", Math.ceil(hours / 24));
});

const usernameRemote = ref<UsernameRemote>("idle");
let usernameDebounce: ReturnType<typeof setTimeout> | undefined;

const hasInvite = computed(() => invite.value.trim().length > 0 && !needsSetupToken.value);
// The first account needs the token from the server log; the setup link fills it in.
const needsSetupToken = computed(() => boot.value?.user_count === 0);

const inviteModeHelp = computed(() =>
  boot.value && boot.value.user_count > 0 && boot.value.has_registration_mode && boot.value.registration_mode === "invite" && !hasInvite.value
    ? t("auth.register.helpInvite")
    : "",
);

const passwordMissing = computed(() => Math.max(0, REGISTER_PASSWORD_MIN - password.value.length));
const strengthBars = computed(() => (password.value ? Math.min(4, Math.ceil((password.value.length * 4) / 14)) : 0));
const canSubmit = computed(
  () =>
    registerUsernameLengthOk(username.value) &&
    usernameRemote.value !== "taken" &&
    registerEmailFormatOk(email.value) &&
    registerPasswordLengthOk(password.value),
);

const usernameFieldError = computed(() => {
  const u = username.value;
  if (!attemptedSubmit.value && u.trim() === "") return "";
  if (u.trim() === "") return t("auth.register.validationUsernameRequired");
  if (!registerUsernameLengthOk(u)) return t("auth.register.validationUsernameLength");
  if (usernameRemote.value === "taken") return t("auth.register.validationUsernameTaken");
  return "";
});

const emailFieldError = computed(() => {
  if (!attemptedSubmit.value && email.value.trim() === "") return "";
  if (email.value.trim() === "") return t("auth.register.validationEmailInvalid");
  if (!registerEmailFormatOk(email.value)) return t("auth.register.validationEmailInvalid");
  return "";
});

const showUsernameAvailable = computed(
  () =>
    registerUsernameLengthOk(username.value) &&
    usernameRemote.value === "available" &&
    !usernameFieldError.value,
);

watch(username, () => {
  clearTimeout(usernameDebounce);
  if (!registerUsernameLengthOk(username.value)) {
    usernameRemote.value = "idle";
    return;
  }
  usernameRemote.value = "checking";
  usernameDebounce = setTimeout(async () => {
    if (!registerUsernameLengthOk(username.value)) {
      usernameRemote.value = "idle";
      return;
    }
    try {
      const q = new URLSearchParams({ username: username.value.trim() });
      const r = await api<{ available: boolean; reason?: string }>(`/api/auth/username-available?${q.toString()}`);
      if (r.available) {
        usernameRemote.value = "available";
      } else if (r.reason === "taken") {
        usernameRemote.value = "taken";
      } else {
        usernameRemote.value = "invalid_length";
      }
    } catch {
      usernameRemote.value = "error";
    }
  }, 400);
});

onMounted(async () => {
  try {
    boot.value = await api<Bootstrap>("/api/bootstrap");
  } catch {
    boot.value = { user_count: 0, has_registration_mode: false, registration_mode: "" };
  }
  if (!hasInvite.value) return;
  try {
    inviteInfo.value = await api<InviteInfo>("/api/auth/invite?token=" + encodeURIComponent(invite.value.trim()));
  } catch {
    inviteInfo.value = null; // banner stays hidden; registering still reports a bad link
  }
});

async function checkUsernameNow(): Promise<boolean> {
  if (!registerUsernameLengthOk(username.value)) return false;
  try {
    const q = new URLSearchParams({ username: username.value.trim() });
    const r = await api<{ available: boolean; reason?: string }>(`/api/auth/username-available?${q.toString()}`);
    if (r.available) {
      usernameRemote.value = "available";
      return true;
    }
    usernameRemote.value = r.reason === "taken" ? "taken" : "invalid_length";
    return false;
  } catch {
    usernameRemote.value = "error";
    return false;
  }
}

async function submit() {
  if (submitting.value) return;
  err.value = "";
  attemptedSubmit.value = true;

  if (!registerUsernameLengthOk(username.value)) return;
  if (!registerEmailFormatOk(email.value)) return;
  if (!registerPasswordLengthOk(password.value)) return;

  const nameFree = await checkUsernameNow();
  if (!nameFree) return;

  submitting.value = true;
  try {
    const r = await postJson<{ next: string }>("/api/auth/register", {
      username: username.value.trim(),
      email: email.value.trim(),
      password: password.value,
      invite: invite.value,
    });
    await refresh();
    await router.push(r.next || "/");
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.registrationFailed");
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-bg text-ink font-sans" style="padding: 48px 16px">
    <div style="width: 100%; max-width: 380px; display: flex; flex-direction: column; align-items: center; gap: 24px">
      <FxLogo :size="52" />
      <h1 class="h1" style="font-size: 24px; text-align: center">{{ $t("auth.register.title") }}</h1>
      <form class="panel raised" style="width: 100%; overflow: hidden; display: flex; flex-direction: column" :aria-busy="submitting" @submit.prevent="submit">
        <div
          v-if="inviteInfo?.valid"
          role="status"
          style="display: flex; align-items: center; gap: 10px; padding: 12px 24px; background: var(--accent-soft); color: var(--accent-text); font-size: 14px"
        >
          <span class="av" style="width: 26px; height: 26px; font-size: 12px">{{ usernameInitial(inviteInfo.inviter ?? "") }}</span>
          <span><strong style="font-weight: 650">{{ inviteInfo.inviter }}</strong> {{ $t("auth.register.inviteFrom", { left: inviteLeft }) }}</span>
        </div>
        <div v-else-if="hasInvite && inviteInfo" role="alert" class="note" style="margin: 16px 24px 0; background: var(--danger-soft); color: var(--danger-text)">
          {{ $t("auth.register.inviteInvalid") }}
        </div>
        <div style="padding: 20px; display: flex; flex-direction: column; gap: 16px">
          <div v-if="err" role="alert" class="note" style="background: var(--danger-soft); color: var(--danger-text)">{{ err }}</div>
          <div v-if="needsSetupToken" class="note">{{ $t("auth.register.helpFirstAdmin") }}</div>
          <p v-else-if="inviteModeHelp" class="help">{{ inviteModeHelp }}</p>
          <AuthFormInput
            id="reg-user"
            v-model="username"
            :label="$t('auth.register.username')"
            autocomplete="username"
            :disabled="submitting"
            :error-message="usernameFieldError"
          >
            <span
              v-if="showUsernameAvailable"
              style="display: flex; align-items: center; gap: 6px; font-size: 13px; color: var(--accent-text)"
            >
              <FxIcon name="check" :size="14" />{{ $t("auth.register.usernameAvailable") }}
            </span>
            <span v-else-if="usernameRemote === 'checking' && registerUsernameLengthOk(username)" class="mut" style="font-size: 13px">
              {{ $t("auth.register.checkingUsername") }}
            </span>
          </AuthFormInput>
          <AuthFormInput
            id="reg-email"
            v-model="email"
            type="email"
            :label="$t('auth.register.email')"
            autocomplete="email"
            :disabled="submitting"
            :error-message="emailFieldError"
          />
          <AuthFormInput
            id="reg-pass"
            v-model="password"
            password
            :label="$t('auth.register.password')"
            autocomplete="new-password"
            :disabled="submitting"
          >
            <div aria-hidden="true" style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 4px">
              <span
                v-for="n in 4"
                :key="n"
                style="height: 4px; border-radius: 2px"
                :style="{ background: n <= strengthBars ? (passwordMissing ? 'var(--sun)' : 'var(--accent)') : 'var(--sunken)' }"
              />
            </div>
            <span class="mut" style="font-size: 13px">
              {{ passwordMissing ? $t("auth.register.passwordMissing", { n: passwordMissing }) : $t("auth.register.passwordHint") }}
            </span>
          </AuthFormInput>
          <AuthFormInput v-if="needsSetupToken" id="reg-setup-token" v-model="invite" :label="$t('auth.register.setupToken')" autocomplete="off" :disabled="submitting" />
          <button type="submit" class="btn pri lg" style="width: 100%; margin-top: 4px" :disabled="submitting || !canSubmit">
            {{ submitting ? $t("auth.register.submitting") : $t("auth.register.submit") }}
          </button>
        </div>
      </form>
      <p class="help" style="text-align: center">
        {{ $t("auth.register.footerPrompt") }}
        <RouterLink to="/login" style="color: var(--accent-text); font-weight: 650">{{ $t("auth.register.footerLink") }}</RouterLink>
      </p>
    </div>
  </div>
</template>
