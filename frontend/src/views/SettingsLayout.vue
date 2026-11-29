<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, RouterView, useRoute } from "vue-router";
import { useSession } from "../session";
import { navActive } from "../utils/nav";
import FxIcon from "../components/FxIcon.vue";

/** Settings shell per docs/redesign/artboards/Settings.dc.html: section nav on the left, section view on the right. */
const route = useRoute();
const { isAdmin } = useSession();

const mine = ["account", "appearance", "ai"];
const icons: Record<string, "user" | "contrast" | "link" | "users" | "tag" | "template" | "settings" | "download"> = {
  account: "user", appearance: "contrast", ai: "link", members: "users", labels: "tag", templates: "template", general: "settings", data: "download",
};
const household = computed(() =>
  // Labels stay open to everyone (as the old /labels page was); the rest is admin-only (router guards it too).
  isAdmin.value ? ["members", "labels", "templates", "general", "data"] : ["labels"],
);
</script>

<template>
  <div class="wrap">
    <h1 class="h1">{{ $t("settings.title") }}</h1>
    <div class="flex flex-wrap items-start gap-4">
      <nav class="panel set-nav flex max-w-[232px] flex-[1_1_210px] flex-col gap-0.5 max-sm:max-w-none" :aria-label="$t('settings.navAria')">
        <p class="grp mt-0">{{ $t("settings.groupMine") }}</p>
        <RouterLink
          v-for="id in mine"
          :key="id"
          :to="'/settings/' + id"
          class="sn"
          :class="{ on: navActive(route.path, '/settings/' + id) }"
          :aria-current="navActive(route.path, '/settings/' + id) ? 'page' : undefined"
          ><FxIcon :name="icons[id]" :size="17" />{{ $t("settings.sections." + id) }}</RouterLink
        >
        <p class="grp">{{ $t("settings.groupAdmin") }}</p>
        <RouterLink
          v-for="id in household"
          :key="id"
          :to="'/settings/' + id"
          class="sn"
          :class="{ on: navActive(route.path, '/settings/' + id) }"
          :aria-current="navActive(route.path, '/settings/' + id) ? 'page' : undefined"
          ><FxIcon :name="icons[id]" :size="17" />{{ $t("settings.sections." + id) }}</RouterLink
        >
      </nav>
      <div class="flex min-w-0 flex-[999_1_520px] flex-col gap-5">
        <RouterView />
      </div>
    </div>
  </div>
</template>

<style scoped>
.sn {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  height: 36px;
  padding: 0 12px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  color: var(--ink-2);
  text-decoration: none;
}
.sn :deep(svg) {
  flex: none;
  color: var(--muted);
}
.sn:hover {
  background: var(--sunken);
  color: var(--ink);
}
.sn.on {
  background: var(--accent-soft);
  color: var(--accent-text);
  font-weight: 650;
}
.sn.on :deep(svg) {
  color: var(--accent-text);
}
/* Card around the section nav so it reads as one navigation block; stays in view while the section scrolls. */
.set-nav {
  padding: 8px;
  position: sticky;
  top: 24px;
}
@media (max-width: 639px) {
  .set-nav { position: static; }
}
.grp {
  margin: 14px 12px 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}
.grp.mt-0 {
  margin-top: 6px;
}
</style>
