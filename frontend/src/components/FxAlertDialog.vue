<script setup lang="ts">
import { useId, onMounted, onUnmounted, nextTick, ref } from "vue";

defineProps<{
  title: string;
  message: string;
  confirmLabel: string;
  cancelLabel: string;
  variant: "danger" | "default";
}>();

const emit = defineEmits<{ confirm: []; cancel: [] }>();

const titleId = useId();
const descId = useId();
const panelRef = ref<HTMLElement | null>(null);
const cancelBtnRef = ref<HTMLButtonElement | null>(null);
const tabbableSelector = [
  'button:not([disabled])',
  '[href]',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(", ");

function onBackdropPointerDown() {
  emit("cancel");
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.preventDefault();
    emit("cancel");
    return;
  }
  if (e.key === "Tab") {
    trapFocus(e);
  }
}

function isVisible(el: HTMLElement) {
  return el.offsetParent !== null || el.getClientRects().length > 0;
}

function focusableControls() {
  const root = panelRef.value;
  if (!root) return [];
  return Array.from(root.querySelectorAll<HTMLElement>(tabbableSelector)).filter(isVisible);
}

function trapFocus(e: KeyboardEvent) {
  const controls = focusableControls();
  if (!controls.length) {
    e.preventDefault();
    panelRef.value?.focus();
    return;
  }

  const first = controls[0];
  const last = controls[controls.length - 1];
  const active = document.activeElement;

  if (e.shiftKey && (active === first || !panelRef.value?.contains(active))) {
    e.preventDefault();
    last.focus();
    return;
  }

  if (!e.shiftKey && active === last) {
    e.preventDefault();
    first.focus();
  }
}

onMounted(async () => {
  document.documentElement.classList.add("fx-dialog-open");
  document.addEventListener("keydown", onKeydown, true);
  await nextTick();
  cancelBtnRef.value?.focus();
});

onUnmounted(() => {
  document.documentElement.classList.remove("fx-dialog-open");
  document.removeEventListener("keydown", onKeydown, true);
});
</script>

<template>
  <!-- Confirm dialog per docs/redesign/artboards/Feedback.dc.html -->
  <Teleport to="body">
    <div class="scrim z-[100] max-sm:!p-3" role="presentation" @pointerdown="onBackdropPointerDown">
      <div
        ref="panelRef"
        role="alertdialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        :aria-describedby="message ? descId : undefined"
        tabindex="-1"
        class="dlg max-w-[440px]"
        @pointerdown.stop
      >
        <div class="dlg-h">
          <h2 :id="titleId" class="h3">{{ title }}</h2>
        </div>
        <div v-if="message" class="dlg-b">
          <p :id="descId" class="help !text-sm !text-ink-2">{{ message }}</p>
        </div>
        <div class="dlg-f">
          <button ref="cancelBtnRef" type="button" class="btn ghost" @click="emit('cancel')">
            {{ cancelLabel }}
          </button>
          <button type="button" class="btn" :class="variant === 'danger' ? 'danger' : 'pri'" @click="emit('confirm')">
            {{ confirmLabel }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
