<script setup lang="ts">
import FxSkeleton from "./FxSkeleton.vue";

withDefaults(
  defineProps<{
    rows?: number;
    ariaLabel?: string;
  }>(),
  { rows: 5, ariaLabel: undefined },
);
</script>

<template>
  <!-- Loading rows per docs/redesign/artboards/Feedback.dc.html -->
  <ul class="m-0 list-none p-0" role="list" :aria-busy="true" :aria-label="ariaLabel">
    <li v-for="n in rows" :key="n" class="row">
      <FxSkeleton width="48px" height="48px" class="!rounded-[10px]" />
      <span class="flex min-w-0 flex-1 flex-col gap-2">
        <FxSkeleton :width="n % 2 ? '60%' : '48%'" height="12px" />
        <FxSkeleton :width="n % 2 ? '40%' : '32%'" height="10px" />
      </span>
    </li>
  </ul>
</template>
