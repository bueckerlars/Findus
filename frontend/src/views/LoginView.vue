<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import AuthFormInput from "../components/AuthFormInput.vue";
import FxLogo from "../components/FxLogo.vue";
import { postJson } from "../api";
import { useSession } from "../session";

const route = useRoute();
const router = useRouter();
const { refresh } = useSession();
const { t } = useI18n();

const username = ref("");
const password = ref("");
const err = ref("");
const submitting = ref(false);

async function submit() {
  if (submitting.value) return;
  err.value = "";
  const next = typeof route.query.next === "string" ? route.query.next : "/";
  submitting.value = true;
  try {
    const r = await postJson<{ next: string }>("/api/auth/login", {
      username: username.value,
      password: password.value,
      next: next || "/",
    });
    await refresh();
    await router.push(r.next || "/");
  } catch (e) {
    const raw = e instanceof Error ? e.message : "";
    const norm = raw.trim().toLowerCase();
    err.value =
      norm === "unauthorized" || norm === "invalid credentials"
        ? t("auth.login.invalidCredentials")
        : raw || t("common.signInFailed");
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-bg text-ink font-sans" style="padding: 48px 16px">
    <div style="width: 100%; max-width: 380px; display: flex; flex-direction: column; align-items: center; gap: 24px">
      <FxLogo :size="52" />
      <h1 class="h1" style="font-size: 24px; text-align: center">{{ $t("auth.login.title") }}</h1>
      <form
        class="panel raised"
        style="width: 100%; padding: 20px; display: flex; flex-direction: column; gap: 16px"
        :aria-busy="submitting"
        @submit.prevent="submit"
      >
        <div v-if="err" role="alert" class="note" style="background: var(--danger-soft); color: var(--danger-text)">{{ err }}</div>
        <AuthFormInput id="username" v-model="username" :label="$t('auth.login.username')" autocomplete="username" :disabled="submitting" />
        <AuthFormInput
          id="password"
          v-model="password"
          password
          :label="$t('auth.login.password')"
          autocomplete="current-password"
          :disabled="submitting"
        />
        <button type="submit" class="btn pri lg" style="width: 100%; margin-top: 4px" :disabled="submitting">
          {{ submitting ? $t("auth.login.submitting") : $t("auth.login.submit") }}
        </button>
      </form>
      <p class="help" style="text-align: center">
        {{ $t("auth.login.footerPrompt") }}
        <RouterLink to="/register" style="color: var(--accent-text); font-weight: 650">{{ $t("auth.login.footerLink") }}</RouterLink>
      </p>
    </div>
  </div>
</template>
