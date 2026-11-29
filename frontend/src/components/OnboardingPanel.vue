<script setup lang="ts">
import { RouterLink } from "vue-router";
import { useSession } from "../session";
import { useCreateModals } from "../composables/useCreateModals";

const { user } = useSession();
const { openCreateLocation } = useCreateModals();
</script>

<template>
  <div class="wrap" style="max-width: 640px; padding-top: 48px">
    <div>
      <h1 class="h1">{{ $t("onboarding.title", { name: user?.username ?? "" }) }}</h1>
      <p class="help" style="margin-top: 10px; font-size: 14px">{{ $t("onboarding.lead") }}</p>
    </div>
    <ol class="panel" style="list-style: none; margin: 0; padding: 0">
      <li class="line" style="padding: 18px 20px">
        <span class="ob-n" style="border-color: var(--ink)">1</span>
        <span style="flex: 1">
          <span style="display: block; font-weight: 600; font-size: 14px">{{ $t("onboarding.step1") }}</span>
          <span class="mut">{{ $t("onboarding.step1Hint") }}</span>
        </span>
        <button type="button" class="btn pri" @click="openCreateLocation()">{{ $t("onboarding.createLocation") }}</button>
      </li>
      <li v-for="n in [2, 3]" :key="n" class="line" style="padding: 18px 20px; color: var(--muted)">
        <span class="ob-n">{{ n }}</span>
        <span style="flex: 1">
          <span style="display: block; font-weight: 600; font-size: 14px; color: var(--ink-2)">{{ $t(`onboarding.step${n}`) }}</span>
          <span class="mut">{{ $t(`onboarding.step${n}Hint`) }}</span>
        </span>
      </li>
    </ol>
    <p class="help">
      {{ $t("onboarding.haveList") }}
      <RouterLink to="/settings/data" style="color: var(--accent-text); font-weight: 600; text-decoration: underline">{{ $t("onboarding.import") }}</RouterLink>
    </p>
  </div>
</template>

<style scoped>
.ob-n {
  width: 28px;
  height: 28px;
  flex: none;
  border-radius: 50%;
  border: 1.5px solid var(--line-strong);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 14px;
}
</style>
