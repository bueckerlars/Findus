<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { api } from "../api";
import { useSession } from "../session";
import { PERM_ITEMS_WRITE, PERM_LOCATIONS_WRITE } from "../permissions";
import { useCreateModals } from "../composables/useCreateModals";
import { openScan } from "../composables/useScan";
import FxIcon from "../components/FxIcon.vue";
import PlaceIcon from "../components/PlaceIcon.vue";
import FxLogo from "../components/FxLogo.vue";
import OnboardingPanel from "../components/OnboardingPanel.vue";
import { colorClass } from "../utils/colorClass";
import { pathText } from "../utils/locationTree";
import { usernameInitial } from "../utils/initial";

type Recent = {
  ID: string;
  Name: string;
  has_photo: boolean;
  location_name: string;
  location_path: { Name: string }[];
  labels: { id: string; name: string; color: string }[];
};
type Home = {
  item_count: number;
  location_count: number;
  recent_items?: unknown[];
  home_locations: { location: { ID: string; Name: string; Icon?: string }; sub_location_count: number; item_count: number }[] | null;
  all_labels: { ID: string; Name: string; Color: string }[] | null;
};

const { t } = useI18n();
const router = useRouter();
const { user, isAdmin, can } = useSession();
const { openCreateItem, openCreateLocation } = useCreateModals();
const canItem = computed(() => isAdmin.value || can(PERM_ITEMS_WRITE));
const canLoc = computed(() => isAdmin.value || can(PERM_LOCATIONS_WRITE));

const home = ref<Home | null>(null);
const recent = ref<Recent[]>([]);
const loading = ref(true);
const q = ref("");

onMounted(async () => {
  const [h, r] = await Promise.allSettled([
    api<Home>("/api/home"),
    api<{ items: Recent[] }>("/api/items?sort=updated&order=desc&limit=6"),
  ]);
  if (h.status === "fulfilled") home.value = h.value;
  if (r.status === "fulfilled") recent.value = r.value.items ?? [];
  loading.value = false;
});

function search() {
  void router.push({ path: "/items", query: q.value.trim() ? { q: q.value.trim() } : {} });
}
function placeMeta(p: { sub_location_count: number; item_count: number }) {
  const parts = [];
  if (p.sub_location_count) parts.push(p.sub_location_count === 1 ? t("home.subPlaceOne") : t("home.subPlaces", { n: p.sub_location_count }));
  parts.push(t("locations.itemCount", { n: p.item_count }));
  return parts.join(" · ");
}
const labels = computed(() => (home.value?.all_labels ?? []).slice(0, 8));
const pathOf = (it: Recent) => pathText(it.location_path) || it.location_name;
const initial = computed(() => usernameInitial(user.value?.username ?? ""));
</script>

<template>
  <OnboardingPanel v-if="home && home.location_count === 0" />
  <div v-else class="wrap">
    <h1 id="home-title" class="h1 max-sm:sr-only">{{ t("home.hello", { name: user?.username ?? "" }) }}</h1>
    <section class="hero home-hero sm:hidden" aria-labelledby="home-title">
      <div class="flex items-center gap-2.5">
        <FxLogo :size="28" />
        <span class="flex-1 text-lg font-bold">Findus</span>
        <RouterLink to="/more" :aria-label="t('home.account')" class="av" style="width: 34px; height: 34px">{{ initial }}</RouterLink>
      </div>
      <form role="search" @submit.prevent="search">
        <label for="home-q" class="home-search">
          <FxIcon name="search" :size="18" style="color: var(--accent)" />
          <input id="home-q" v-model="q" type="search" autocomplete="off" :placeholder="t('home.searchPlaceholderPhone')" :aria-label="t('home.searchLabel')" />
        </label>
      </form>
      <div v-if="labels.length" class="home-chips">
        <RouterLink v-for="l in labels" :key="l.ID" :to="{ path: '/items', query: { label: l.ID } }" class="hchip">
          <span class="dot" :style="{ color: l.Color }"></span>{{ l.Name }}
        </RouterLink>
      </div>
    </section>

    <div class="grid gap-3 max-sm:hidden" style="grid-template-columns: repeat(auto-fit, minmax(190px, 1fr))" :aria-label="t('home.quickActions')">
      <button type="button" class="qa" @click="openScan()">
        <span class="ic" style="background: var(--sun); color: var(--sun-ink)"><FxIcon name="scan" :stroke-width="2" /></span>
        <span><span class="block font-semibold">{{ t("home.scan") }}</span><span class="mut">{{ t("home.scanHint") }}</span></span>
      </button>
      <button v-if="canItem" type="button" class="qa" @click="openCreateItem()">
        <span class="ic c4"><FxIcon name="plus" :stroke-width="2" /></span>
        <span><span class="block font-semibold">{{ t("home.addItem") }}</span><span class="mut">{{ t("home.addItemHint") }}</span></span>
      </button>
      <button v-if="canLoc" type="button" class="qa" @click="openCreateLocation()">
        <span class="ic c1"><FxIcon name="place" /></span>
        <span><span class="block font-semibold">{{ t("home.addLocation") }}</span><span class="mut">{{ t("home.addLocationHint") }}</span></span>
      </button>
      <RouterLink v-if="isAdmin" to="/tools" class="qa">
        <span class="ic c2"><FxIcon name="print" /></span>
        <span><span class="block font-semibold">{{ t("home.printLabels") }}</span><span class="mut">{{ t("home.printLabelsHint") }}</span></span>
      </RouterLink>
    </div>

    <div class="flex flex-wrap items-start gap-5">
      <section aria-labelledby="home-recent" class="panel home-recent min-w-0 overflow-hidden max-sm:w-full" style="flex: 2 1 520px">
        <div class="flex items-baseline justify-between px-4 pb-2 pt-3.5 max-sm:pt-3.5">
          <h2 id="home-recent" class="h2">{{ t("home.recentItems") }}</h2>
          <RouterLink to="/items" class="text-sm font-semibold" style="color: var(--accent-text)">{{ t("home.allItems", { n: home?.item_count ?? "" }) }}</RouterLink>
        </div>
        <div class="home-rows"><div v-if="loading" aria-busy="true" :aria-label="t('common.loadingAria')">
          <div v-for="n in 4" :key="n" class="row">
            <span class="skel" style="width: 40px; height: 40px"></span>
            <span class="flex flex-1 flex-col gap-2"><span class="skel" style="width: 55%; height: 12px"></span><span class="skel" style="width: 35%; height: 10px"></span></span>
          </div>
        </div>
        <p v-else-if="!recent.length" class="help px-4 pb-5">{{ t("home.noItems") }}</p>
        <RouterLink v-for="it in recent" :key="it.ID" :to="'/items/' + it.ID" class="row home-row">
          <span class="thumb" :class="colorClass(it.ID)">
            <img v-if="it.has_photo" :src="'/items/' + it.ID + '/photo?size=thumb'" alt="" loading="lazy" class="h-full w-full object-cover" />
            <FxIcon v-else name="item" />
          </span>
          <span class="flex min-w-0 flex-1 flex-col gap-1">
            <span class="truncate text-sm font-semibold">{{ it.Name }}</span>
            <span class="mut truncate">{{ pathOf(it) }}</span>
          </span>
          <span v-if="it.labels[0]" class="lbl max-md:hidden"><span class="dot" :style="{ color: it.labels[0].color }"></span>{{ it.labels[0].name }}</span>
          <span class="id">{{ it.ID }}</span>
        </RouterLink>
        </div>
      </section>

      <section aria-labelledby="home-places" class="panel min-w-0 overflow-hidden max-sm:hidden" style="flex: 1 1 280px">
        <div class="flex items-baseline justify-between px-4 pb-2 pt-3.5">
          <h2 id="home-places" class="h2">{{ t("home.places") }}</h2>
          <RouterLink to="/locations" class="text-sm font-semibold" style="color: var(--accent-text)">{{ t("home.allPlaces") }}</RouterLink>
        </div>
        <p v-if="!loading && !home?.home_locations?.length" class="help px-4 pb-5">{{ t("home.noPlaces") }}</p>
        <RouterLink
          v-for="p in (home?.home_locations ?? []).slice(0, 6)"
          :key="p.location.ID"
          :to="'/locations/' + p.location.ID"
          class="row home-row"
        >
          <span class="thumb" :class="colorClass(p.location.ID)"><PlaceIcon :name="p.location.Icon" :stroke-width="1.9" /></span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-sm font-semibold">{{ p.location.Name }}</span>
            <span class="mut mt-0.5 block" style="font-size: 13px">{{ placeMeta(p) }}</span>
          </span>
          <FxIcon name="chevronRight" :size="18" style="color: var(--muted)" />
        </RouterLink>
      </section>
    </div>
  </div>
</template>

<style scoped>
.home-hero { padding: 16px; display: flex; flex-direction: column; gap: 12px; min-width: 0; overflow: hidden; margin: -20px -16px 0; padding-top: 16px; border-radius: 0 0 20px 20px; box-shadow: var(--sh-2); border-width: 0; }
.home-search { display: flex; align-items: center; gap: 10px; height: 42px; padding: 0 12px; background: var(--surface); color: var(--ink); border-radius: 10px; box-shadow: var(--sh-1); }
.home-search input { flex: 1; min-width: 0; border: 0; outline: 0; font-size: 15px; color: var(--ink); background: transparent; }
/* Full-bleed sideways scroller: chips run to the screen edge so a cut-off chip hints there is more. */
.home-chips { display: flex; flex-wrap: nowrap; gap: 8px; align-items: center; min-width: 0; margin: 0 -16px; padding: 0 16px 2px; overflow-x: auto; overscroll-behavior-x: contain; scroll-snap-type: x proximity; scroll-padding-inline: 16px; scrollbar-width: none; touch-action: pan-x; }
.home-chips::-webkit-scrollbar { display: none; }
.home-chips::after { content: ""; flex: 0 0 8px; }
.home-chips .hchip { scroll-snap-align: start; max-width: none; }
/* Mouse and trackpad users get a thin scrollbar, since they cannot swipe. */
@media (pointer: fine) {
  .home-chips { scrollbar-width: thin; padding-bottom: 6px; }
  .home-chips::-webkit-scrollbar { display: block; height: 6px; }
  .home-chips::-webkit-scrollbar-thumb { background: var(--hero-chip-line); border-radius: 3px; }
}
/* Same row height in "Zuletzt bearbeitet" and "Orte" so both cards line up. */
.home-row { height: 64px; padding-top: 0; padding-bottom: 0; }
/* Desktop: divider between card heading and first row in both cards (phones show the heading outside the card). */
@media (min-width: 640px) { .home-row:first-child { border-top: 1px solid var(--line-2); } }
.qa { display: flex; align-items: center; gap: 12px; padding: 12px; border-radius: 12px; background: var(--surface); border: 1px solid var(--line); box-shadow: var(--sh-1); text-align: left; font: inherit; font-size: 14px; color: inherit; cursor: pointer; text-decoration: none; }
.qa:hover { box-shadow: var(--sh-2); }
@media (min-width: 640px) { .home-hero { display: none; } }
@media (max-width: 639px) {
  .home-recent { background: none; border: 0; box-shadow: none; overflow: visible; }
  .home-recent > div:first-child { padding: 0 0 8px; }
  .home-rows { overflow: hidden; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--sh-1); }
}
</style>
