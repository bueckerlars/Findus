<script setup lang="ts">
// One row of the location tree on the tools page (Tools.dc.html). The parent flattens the tree.
defineProps<{
  name: string;
  depth: number;
  checked: boolean;
  /** Not selected itself, but some descendant is. */
  mixed: boolean;
  /** Number of descendants. */
  kids: number;
  /** Selected descendants, shown on mixed rows. */
  pickedKids: number;
  /** Offer "+ mit Unterorten" (unchecked node that has descendants). */
  offerWithKids: boolean;
}>();
defineEmits<{ toggle: []; withKids: [] }>();
</script>

<template>
  <div role="treeitem" :aria-level="depth + 1" :aria-checked="mixed ? 'mixed' : checked" class="tr" :style="{ paddingLeft: 8 + depth * 28 + 'px' }" :class="{ sel: checked && depth > 0 }">
    <input
      type="checkbox"
      class="cb"
      :checked="checked"
      :indeterminate.prop="mixed"
      :aria-label="mixed ? $t('tools.partialAria', { name }) : name"
      @change="$emit('toggle')"
    />
    <span :style="{ fontWeight: mixed || checked ? 600 : 400 }">{{ name }}</span>
    <span v-if="mixed" class="lbl c4" style="height: 22px; font-size: 12px">{{ $t("tools.partial") }}</span>
    <span v-else-if="checked && kids" class="mut" style="font-size: 13px">{{ $t("tools.withKids", { n: kids }, kids) }}</span>
    <button v-if="offerWithKids" type="button" class="btn ghost sm" style="margin-left: auto; height: 28px" @click="$emit('withKids')">{{ $t("tools.plusWithKids") }}</button>
    <span v-else-if="mixed" class="n">{{ $t("tools.pickedOf", { n: pickedKids, total: kids }) }}</span>
    <span v-else-if="kids" class="n">{{ $t("tools.kidsCount", { n: kids }, kids) }}</span>
  </div>
</template>

<style scoped>
.tr { display: flex; align-items: center; gap: 10px; min-height: 36px; padding-right: 8px; border-radius: 8px; font-size: 14px; }
.tr:hover { background: var(--surface-2); }
.tr.sel { background: var(--accent-soft); }
.n { margin-left: auto; font-size: 13px; color: var(--muted); }
</style>
