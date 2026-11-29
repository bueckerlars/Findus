<script setup lang="ts">
// Thin wrapper kept for existing callers: Niimbot tab only. New code uses print/PrintDialog.vue.
import PrintDialog from "./print/PrintDialog.vue";
import type { NiimbotLabel } from "../utils/niimbot";

defineProps<{ load: () => Promise<NiimbotLabel[]> }>();
defineEmits<{ close: [] }>();
</script>

<template>
  <PrintDialog :load="load" @close="$emit('close')" />
</template>
