<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { useSession } from "../session";
import { navActive } from "../utils/nav";
import { useNavConfig } from "../composables/useNavConfig";
import { useCreateModals } from "../composables/useCreateModals";
import { openScan } from "../composables/useScan";
import { PERM_ITEMS_WRITE } from "../permissions";
import FxIcon from "./FxIcon.vue";

/**
 * Mobile bottom bar (< sm), per docs/redesign/artboards/MobileHome.dc.html:
 * Suchen, Orte, yellow Scan button, Neu, Mehr. Orte and Scan follow the nav preference;
 * everything else the user enabled is listed on /more.
 */
const route = useRoute();
const { can } = useSession();
const { visibleItems } = useNavConfig();
const { openCreateItem } = useCreateModals();

const showPlaces = computed(() => visibleItems.value.some((n) => n.id === "places"));
const showScan = computed(() => visibleItems.value.some((n) => n.id === "scan"));
const canCreate = computed(() => can(PERM_ITEMS_WRITE));
</script>

<template>
  <nav class="tabbar fixed inset-x-0 bottom-0 z-40 sm:!hidden" :aria-label="$t('common.mainNav')">
    <RouterLink to="/" class="tab" :class="{ on: navActive(route.path, '/') }" :aria-current="navActive(route.path, '/') ? 'page' : undefined">
      <FxIcon name="home" :stroke-width="2" />{{ $t("nav.search") }}
    </RouterLink>
    <RouterLink
      v-if="showPlaces"
      to="/locations"
      class="tab"
      :class="{ on: navActive(route.path, '/locations') }"
      :aria-current="navActive(route.path, '/locations') ? 'page' : undefined"
    >
      <FxIcon name="place" />{{ $t("nav.places") }}
    </RouterLink>
    <button v-if="showScan" type="button" class="fab" :aria-label="$t('nav.scan')" @click="openScan">
      <FxIcon name="scan" :size="30" :stroke-width="2" />
    </button>
    <button v-if="canCreate" type="button" class="tab" @click="openCreateItem()">
      <FxIcon name="plus" />{{ $t("nav.new") }}
    </button>
    <RouterLink to="/more" class="tab" :class="{ on: navActive(route.path, '/more') }" :aria-current="navActive(route.path, '/more') ? 'page' : undefined">
      <FxIcon name="menu" />{{ $t("nav.more") }}
    </RouterLink>
  </nav>
</template>
