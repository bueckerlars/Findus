<script setup lang="ts">
import { RouterLink, RouterView, useRoute } from "vue-router";
import FxIcon from "../components/FxIcon.vue";
import FxLogo from "../components/FxLogo.vue";
import { openCommandPalette } from "../composables/useCommandPalette";
import AppSidebar from "../components/AppSidebar.vue";
import AppTabBar from "../components/AppTabBar.vue";
import CommandPalette from "../components/CommandPalette.vue";
import CreateModalsHost from "../components/CreateModalsHost.vue";
import QrScanModal from "../components/QrScanModal.vue";
import { scanOpen } from "../composables/useScan";

const route = useRoute();
</script>

<template>
  <!-- App shell per docs/redesign/artboards/Main.dc.html: sidebar >= sm, bottom tab bar below. -->
  <div class="shell min-h-[100dvh]">
    <AppSidebar />
    <main class="main max-sm:!px-4 max-sm:!pt-5 max-sm:!pb-[calc(112px+env(safe-area-inset-bottom,0px))]">
      <!-- Phones: the home page has its own search box; other pages get a slim top bar with a search button. -->
      <header v-if="route.path !== '/'" class="sticky top-0 z-30 -mx-4 -mt-5 mb-3 flex h-12 items-center gap-2 border-b px-4 sm:hidden" style="background: var(--bg); border-color: var(--line)">
        <RouterLink to="/" class="flex flex-1 items-center gap-2 font-bold" style="color: var(--brand-ink)"><FxLogo :size="24" />{{ $t("common.findus") }}</RouterLink>
        <button type="button" class="btn icon ghost" :aria-label="$t('palette.pill')" @click="openCommandPalette"><FxIcon name="search" /></button>
      </header>
      <RouterView />
    </main>
    <AppTabBar />
    <CommandPalette />
    <CreateModalsHost />
    <QrScanModal v-if="scanOpen" @close="scanOpen = false" />
  </div>
</template>
