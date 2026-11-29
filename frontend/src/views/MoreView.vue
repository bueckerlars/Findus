<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { useSession } from "../session";
import { usernameInitial } from "../utils/initial";
import { useNavConfig } from "../composables/useNavConfig";
import FxIcon from "../components/FxIcon.vue";

/** Mobile "Mehr" screen per docs/redesign/artboards/MobileMore.dc.html: everything the tab bar has no room for. */
const router = useRouter();
const { user, isAdmin, logout } = useSession();
const { visibleItems } = useNavConfig();

// The tab bar already shows search, places and scan; items read "Alle Artikel" here.
const links = computed(() => visibleItems.value.filter((n) => n.to && !["search", "places"].includes(n.id)));

async function onLogout() {
  await logout();
  await router.push("/login");
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <div v-if="user" class="flex items-center gap-3.5">
      <span class="av !h-11 !w-11 !text-base" style="background: var(--inverse); color: var(--inverse-ink)">
        <img v-if="user.avatar_path" :src="'/profile/photo'" alt="" />
        <template v-else>{{ usernameInitial(user.username) }}</template>
      </span>
      <span>
        <span class="block text-[17px] font-bold">{{ user.username }}</span>
        <span class="mut">{{ $t(isAdmin ? "role.administrator" : "role.member") }}</span>
      </span>
    </div>
    <h1 class="sr-only">{{ $t("more.title") }}</h1>
    <nav class="panel overflow-hidden" :aria-label="$t('more.sectionsAria')">
      <RouterLink v-for="n in links" :key="n.id" :to="n.to!" class="ml">
        <FxIcon :name="n.icon" />
        {{ n.id === "items" ? $t("more.allItems") : $t(n.labelKey) }}
        <FxIcon name="chevronRight" class="ch" :stroke-width="2" />
      </RouterLink>
    </nav>
    <p class="help">{{ $t("more.hint") }}</p>
    <button type="button" class="btn lg" @click="onLogout">{{ $t("common.logOut") }}</button>
  </div>
</template>

<style scoped>
.ml {
  display: flex;
  align-items: center;
  gap: 14px;
  height: 48px;
  padding: 0 16px;
  border-top: 1px solid var(--line-2);
  font-size: 14px;
  font-weight: 500;
  color: var(--ink);
  text-decoration: none;
}
.ml:first-child {
  border-top: 0;
}
.ml svg {
  width: 20px;
  height: 20px;
  flex: none;
  color: var(--muted);
}
.ml .ch {
  margin-left: auto;
  width: 16px;
  height: 16px;
}
</style>
