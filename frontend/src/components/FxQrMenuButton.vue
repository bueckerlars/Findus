<script setup lang="ts">
// QR button that opens the unified print dialog (QR image / Niimbot). Props and emits are unchanged.
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import FxIcon from "./FxIcon.vue";
import PrintDialog from "./print/PrintDialog.vue";

const { t } = useI18n();

const props = withDefaults(
  defineProps<{
    pngUrl: string;
    /** Sanitized for `findus-{base}-qr.png` download filename. */
    downloadName?: string;
    hint?: string;
    /** Text printed next to the QR code on a NIIMBOT label. */
    labelTitle: string;
    labelSubtitle?: string;
  }>(),
  { downloadName: "", hint: "", labelSubtitle: "" },
);

const emit = defineEmits<{
  /** Fired when the dialog opens (e.g. close other popovers). */
  open: [];
}>();

const open = ref(false);

async function loadLabel() {
  return [{ qrUrl: `${props.pngUrl}?px=1`, title: props.labelTitle, subtitle: props.labelSubtitle }];
}

function show() {
  emit("open");
  open.value = true;
}

defineExpose({ close: () => (open.value = false) });
</script>

<template>
  <button type="button" class="fx-icon-btn" :aria-label="t('tools.qrCode')" :title="t('tools.qrCode')" aria-haspopup="dialog" @click="show">
    <FxIcon name="qr" />
  </button>
  <PrintDialog
    v-if="open"
    initial-tab="qr"
    :load="loadLabel"
    :png-url="pngUrl"
    :download-name="downloadName"
    :qr-name="labelTitle"
    :qr-id="labelSubtitle"
    :hint="hint"
    @close="open = false"
  />
</template>
