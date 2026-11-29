<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { RouterView } from "vue-router";
import { Toaster } from "vue-sonner";
import "vue-sonner/style.css";
import FxAlertDialogHost from "./components/FxAlertDialogHost.vue";
import { isDark } from "./composables/useTheme";

// Design: bottom right; on phones above the tab bar.
type SonnerPosition = "bottom-center" | "bottom-right";

const sonnerPosition = ref<SonnerPosition>("bottom-right");

let removeToastMqListener: (() => void) | undefined;

function updateToastPosition() {
  sonnerPosition.value = window.matchMedia("(max-width: 639px)").matches ? "bottom-center" : "bottom-right";
}

onMounted(() => {
  const mq = window.matchMedia("(max-width: 639px)");
  updateToastPosition();
  mq.addEventListener("change", updateToastPosition);
  removeToastMqListener = () => mq.removeEventListener("change", updateToastPosition);
});

onUnmounted(() => {
  removeToastMqListener?.();
});
</script>

<template>
  <RouterView />
  <FxAlertDialogHost />
  <!-- Colors come from tokens (styles/fx.css, [data-sonner-toaster] block); theme only flips sonner internals. -->
  <Toaster
    :position="sonnerPosition"
    :duration="5000"
    :rich-colors="true"
    :theme="isDark ? 'dark' : 'light'"
    :mobile-offset="{ bottom: 'calc(96px + env(safe-area-inset-bottom, 0px))' }"
  />
</template>
