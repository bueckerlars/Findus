// Label size and density of the Niimbot printer, shared by the printer card and the print dialog.
import { computed, reactive, ref, watch, type Ref } from "vue";
import { useI18n } from "vue-i18n";
import { niimbotPrinter, renderNiimbotLabel, type NiimbotLabel } from "../../utils/niimbot";
import { defaultLabelSize } from "../../utils/niimbotLayout";

export const niimbotSettings = reactive({ widthMm: 50, heightMm: 30, density: 3 });
export const niimbotSizeValid = computed(() =>
  [niimbotSettings.widthMm, niimbotSettings.heightMm].every((mm) => Number.isFinite(mm) && mm >= 10 && mm <= 200),
);

const storageKey = "findus.niimbot";
try {
  const saved = JSON.parse(localStorage.getItem(storageKey) ?? "null");
  for (const key of Object.keys(niimbotSettings) as (keyof typeof niimbotSettings)[]) {
    if (Number.isFinite(saved?.[key])) niimbotSettings[key] = saved[key];
  }
} catch {
  /* storage unavailable or corrupt: keep defaults */
}
watch(niimbotSettings, () => {
  if (!niimbotSizeValid.value) return;
  try {
    localStorage.setItem(storageKey, JSON.stringify(niimbotSettings));
  } catch {
    /* storage unavailable: settings just are not remembered */
  }
});

// Preset the label size when a different model connects; a size changed by hand stays for the same model.
const modelKey = "findus.niimbot.model";
let lastModel = "";
try {
  lastModel = localStorage.getItem(modelKey) ?? "";
} catch {
  /* storage unavailable: preset once per page load */
}
watch(niimbotPrinter, (printer) => {
  if (!printer || printer.model === lastModel) return;
  lastModel = printer.model;
  Object.assign(niimbotSettings, defaultLabelSize(printer.model));
  try {
    localStorage.setItem(modelKey, lastModel);
  } catch {
    /* storage unavailable */
  }
});

export function niimbotErrorMessage(e: unknown, t: ReturnType<typeof useI18n>["t"]): string {
  const raw = e instanceof Error ? e.message : String(e);
  if (raw === "unsupported-model") return t("tools.unsupportedModel");
  if (raw === "label-too-small") return t("tools.labelTooSmall");
  if (raw === "not-connected") return t("tools.notConnected");
  return raw;
}

/** Data URL of `label` rendered with the current settings; empty while unavailable. */
export function useNiimbotPreview(label: Ref<NiimbotLabel | undefined>) {
  const { t } = useI18n();
  const preview = ref("");
  const error = ref("");
  let run = 0;
  async function update() {
    const mine = ++run;
    if (!label.value || !niimbotSizeValid.value) {
      preview.value = "";
      return;
    }
    try {
      const canvas = await renderNiimbotLabel(label.value, niimbotSettings.widthMm, niimbotSettings.heightMm);
      if (mine !== run) return;
      preview.value = canvas.toDataURL("image/png");
      error.value = "";
    } catch (e) {
      if (mine !== run) return;
      preview.value = "";
      error.value = niimbotErrorMessage(e, t);
    }
  }
  watch([label, niimbotSettings, niimbotPrinter], update, { immediate: true });
  return { preview, error };
}
