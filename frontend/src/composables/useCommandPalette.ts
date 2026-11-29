import { ref } from "vue";

/** Bumped to ask the mounted CommandPalette to open (e.g. from the home search field). */
export const commandPaletteRequests = ref(0);

export function openCommandPalette() {
  commandPaletteRequests.value++;
}
