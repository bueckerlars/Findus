<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { api, inventoryVersion } from "../api";
import { useSession } from "../session";
import { navActive } from "../utils/nav";
import { usernameInitial } from "../utils/initial";
import { NAV_ITEMS, useNavConfig } from "../composables/useNavConfig";
import type { NavId } from "../composables/useNavConfig";
import { openScan } from "../composables/useScan";
import FxIcon from "./FxIcon.vue";
import FxLogo from "./FxLogo.vue";
import SearchPill from "./SearchPill.vue";
import InviteDialog from "./settings/InviteDialog.vue";
import type { GroupRow } from "./settings/util";
import { useTheme } from "../composables/useTheme";
import FxDropdownMenu from "./primitives/FxDropdownMenu.vue";
import FxDropdownItem from "./primitives/FxDropdownItem.vue";
import FxDropdownSeparator from "./primitives/FxDropdownSeparator.vue";

/** Desktop sidebar (>= sm), per docs/redesign/artboards/Main.dc.html. Mobile uses AppTabBar. */
const route = useRoute();
const router = useRouter();
const { user, isAdmin, logout } = useSession();
const { isDark, toggleDark } = useTheme();
const inviteOpen = ref(false);
const groups = ref<GroupRow[]>([]);
async function openInvite() {
  try {
    groups.value = (await api<{ groups: GroupRow[] }>("/api/admin/groups")).groups ?? [];
  } catch {
    /* the dialog still works without the group list */
  }
  inviteOpen.value = true;
}
const { visibleItems } = useNavConfig();

// Settings is pinned to the bottom, so it is rendered separately from the configurable list.
const topItems = computed(() => visibleItems.value.filter((n) => n.id !== "settings"));

const counts = ref<Partial<Record<NavId, number>>>({});
async function loadCounts() {
  try {
    const r = await api<{ item_count: number; location_count: number; label_count: number }>("/api/home");
    counts.value = { items: r.item_count, places: r.location_count, labels: r.label_count };
  } catch {
    /* counts are decoration */
  }
}
onMounted(loadCounts);
// Create, delete and move go through api(); refetch once the burst of writes is over.
let countsTimer: ReturnType<typeof setTimeout> | undefined;
watch(inventoryVersion, () => {
  clearTimeout(countsTimer);
  countsTimer = setTimeout(loadCounts, 300);
});
onUnmounted(() => clearTimeout(countsTimer));

function isOn(to: string | undefined) {
  if (!to) return false;
  // Labels live under settings; do not light up both.
  if (to === "/settings") return navActive(route.path, to) && !navActive(route.path, NAV_ITEMS.labels.to!);
  return navActive(route.path, to);
}

const roleLabel = computed(() => (isAdmin.value ? "role.administrator" : "role.member"));

async function onLogout() {
  await logout();
  await router.push("/login");
}
</script>

<template>
  <nav class="side sticky top-0 h-[100dvh] overflow-y-auto max-sm:!hidden" :aria-label="$t('common.mainNav')">
    <RouterLink to="/" class="brand">
      <FxLogo :size="26" />
      {{ $t("common.findus") }}
    </RouterLink>

    <SearchPill />

    <template v-for="n in topItems" :key="n.id">
      <button v-if="n.id === 'scan'" type="button" class="nav" @click="openScan">
        <FxIcon :name="n.icon" />{{ $t(n.labelKey) }}
      </button>
      <RouterLink v-else :to="n.to!" class="nav" :class="{ on: isOn(n.to) }" :aria-current="isOn(n.to) ? 'page' : undefined">
        <FxIcon :name="n.icon" :stroke-width="isOn(n.to) ? 1.9 : 1.75" />{{ $t(n.labelKey) }}
        <span v-if="counts[n.id] !== undefined" class="cnt">{{ counts[n.id] }}</span>
      </RouterLink>
    </template>

    <div class="grow" />

    <RouterLink
      to="/settings"
      class="nav"
      :class="{ on: isOn('/settings') }"
      :aria-current="isOn('/settings') ? 'page' : undefined"
    >
      <FxIcon name="settings" />{{ $t("nav.settings") }}
    </RouterLink>

    <FxDropdownMenu v-if="user" align="start" side="top" :side-offset="6">
      <template #trigger>
        <button type="button" class="me" :aria-label="$t('common.accountMenu')">
          <span class="av">
            <img v-if="user.avatar_path" :src="'/profile/photo'" alt="" />
            <template v-else>{{ usernameInitial(user.username) }}</template>
          </span>
          <span class="min-w-0 truncate">{{ user.username }}</span>
          <span class="ml-auto text-xs font-medium" style="color: var(--side-muted)">{{ $t(roleLabel) }}</span>
        </button>
      </template>
      <FxDropdownItem v-if="isAdmin" @select="openInvite">
        <template #icon><FxIcon name="userPlus" :size="16" /></template>
        {{ $t("settings.members.invite") }}
      </FxDropdownItem>
      <!-- The icon shows the mode you switch to: sun in dark mode, moon in light mode. -->
      <FxDropdownItem @select="toggleDark">
        <template #icon><FxIcon :name="isDark ? 'sun' : 'moon'" :size="16" /></template>
        {{ isDark ? $t("palette.themeLight") : $t("palette.themeDark") }}
      </FxDropdownItem>
      <FxDropdownSeparator />
      <FxDropdownItem tone="danger" @select="onLogout">
        <template #icon><FxIcon name="logout" :size="16" /></template>
        {{ $t("common.logOut") }}
      </FxDropdownItem>
    </FxDropdownMenu>
  </nav>
  <InviteDialog v-if="isAdmin" v-model="inviteOpen" :groups="groups" />
</template>
