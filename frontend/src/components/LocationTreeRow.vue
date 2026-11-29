<script setup lang="ts">
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import FxIcon from "./FxIcon.vue";
import PlaceIcon from "./PlaceIcon.vue";
import type { LocationRow } from "../utils/locationTree";

const { t } = useI18n();

/** One row of the Orte tree (Places.dc.html). The view flattens the tree with locationRows(). */
defineProps<{ row: LocationRow; open: boolean; count: number; meta?: string; flat?: boolean }>();
defineEmits<{ toggle: [] }>();
</script>

<template>
  <div
    role="treeitem"
    :aria-level="row.depth + 1"
    :aria-expanded="row.hasKids && !flat ? open : undefined"
    class="flex items-center gap-1 rounded-md hover:bg-surface-2"
    :style="{ height: '48px', paddingLeft: flat ? '8px' : row.depth * 28 + 'px' }"
  >
    <button
      v-if="row.hasKids && !flat"
      type="button"
      class="btn ghost icon sm"
      style="width: 32px; height: 32px"
      :aria-label="t('locations.toggle', { name: row.name })"
      @click="$emit('toggle')"
    >
      <FxIcon name="chevronRight" :stroke-width="2" :class="open ? 'rotate-90' : ''" />
    </button>
    <span v-else-if="!flat" class="shrink-0" style="width: 32px" aria-hidden="true"></span>
    <RouterLink
      :to="'/locations/' + row.id"
      class="flex min-w-0 flex-1 items-baseline gap-2.5"
      :style="{ fontSize: '16px', fontWeight: row.depth === 0 ? 600 : 500 }"
    >
      <PlaceIcon :name="row.icon" :size="18" class="shrink-0 self-center" style="color: var(--muted)" />
      <span class="truncate">{{ flat ? row.path : row.name }}</span>
      <span v-if="meta" class="mut max-sm:hidden">{{ meta }}</span>
    </RouterLink>
    <span class="mut text-right max-sm:!w-16" style="width: 90px; padding-right: 12px">{{ t("locations.itemCount", { n: count }) }}</span>
  </div>
</template>
