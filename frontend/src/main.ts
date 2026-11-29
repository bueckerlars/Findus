import type { WritableComputedRef } from "vue";
import { createApp, watch } from "vue";
import App from "./App.vue";
import { i18n, persistLocale, syncHtmlLang } from "./i18n";
import type { SupportedLocale } from "./locale/constants";
import { resetTheme } from "./composables/useTheme";
import { router } from "./router";
// Fonts are bundled: loading them from Google would send every visitor's IP there.
import "@fontsource-variable/schibsted-grotesk/wght.css";
import "@fontsource/jetbrains-mono/500.css";
// Inter is only used to render NIIMBOT label text on a canvas (utils/niimbot.ts).
import "@fontsource/inter/400.css";
import "@fontsource/inter/700.css";
import "./styles/fx.css";
import "./style.css";

// Last user's theme from this browser until /api/me answers (avoids a flash).
resetTheme();

const app = createApp(App);
app.use(i18n);
app.use(router);
watch(
  () => (i18n.global.locale as WritableComputedRef<string>).value,
  (loc) => {
    const s = String(loc);
    syncHtmlLang(s);
    persistLocale(s as SupportedLocale);
  },
  { immediate: true },
);
app.mount("#app");
