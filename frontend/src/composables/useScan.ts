import { ref } from "vue";

/** Global QR scan modal (mounted once in BaseLayout); opened from the sidebar, tab bar FAB or any view. */
export const scanOpen = ref(false);
/** Location that scanned items are moved into; empty means no target yet. */
export const scanTargetId = ref("");

// Used as a click handler too, so ignore anything that is not an options object.
export function openScan(opts?: { locationId?: string } | Event) {
  scanTargetId.value = (opts && "locationId" in opts && opts.locationId) || "";
  scanOpen.value = true;
}
