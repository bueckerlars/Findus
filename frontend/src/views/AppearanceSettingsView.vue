<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { ACCENTS, THEME_MODES, useTheme } from "../composables/useTheme";
import type { Theme } from "../composables/useTheme";
import { NAV_ITEMS, useNavConfig } from "../composables/useNavConfig";
import { toast } from "../composables/useToast";
import FxIcon from "../components/FxIcon.vue";

/** Settings › Darstellung per docs/redesign/artboards/Settings.dc.html. Every change applies and saves at once. */
const { t } = useI18n();
const { mode, accent, setTheme } = useTheme();
const { entries, setVisible, move } = useNavConfig();

function fail(e: unknown) {
  toast.error(e instanceof Error && e.message ? e.message : t("appearance.saveFailed"));
}

function pick(change: Partial<Theme>) {
  setTheme(change).catch(fail);
}

const label = (id: keyof typeof NAV_ITEMS) => t(NAV_ITEMS[id].labelKey);
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="panel flex flex-col gap-6 p-6">
      <div class="field">
        <span id="appearance-mode" class="flabel">{{ $t("appearance.mode") }}</span>
        <div class="seg self-start" role="group" aria-labelledby="appearance-mode">
          <button v-for="m in THEME_MODES" :key="m" type="button" :aria-pressed="mode === m" @click="pick({ mode: m })">
            {{ $t("appearance.modes." + m) }}
          </button>
        </div>
      </div>
      <div class="field">
        <span id="appearance-accent" class="flabel">{{ $t("appearance.accent") }}</span>
        <div class="flex flex-wrap gap-3" role="group" aria-labelledby="appearance-accent">
          <button
            v-for="a in ACCENTS"
            :key="a.id"
            type="button"
            class="h-9 w-9 cursor-pointer rounded-full border-0"
            :style="{ background: a.swatch, outline: accent === a.id ? '2px solid var(--ink)' : undefined, outlineOffset: '3px' }"
            :aria-pressed="accent === a.id"
            :aria-label="accent === a.id ? $t('appearance.selected', { name: $t('appearance.accents.' + a.id) }) : $t('appearance.accents.' + a.id)"
            @click="pick({ accent: a.id })"
          />
        </div>
      </div>
    </div>

    <div class="panel">
      <div class="line flex-col !items-start !gap-1">
        <h2 class="h2">{{ $t("appearance.sidebar") }}</h2>
        <p class="help">{{ $t("appearance.sidebarHelp") }}</p>
      </div>
      <div v-for="(e, i) in entries" :key="e.id" class="line">
        <span class="flex-1 font-medium">
          {{ label(e.id) }}
          <span v-if="NAV_ITEMS[e.id].hintKey" class="mut ml-2">{{ $t(NAV_ITEMS[e.id].hintKey!) }}</span>
        </span>
        <template v-if="!e.fixed">
          <button
            type="button"
            class="btn ghost icon sm"
            :disabled="entries[i - 1]?.fixed"
            :aria-label="$t('nav.moveUp', { name: label(e.id) })"
            @click="move(e.id, -1).catch(fail)"
          >
            <FxIcon name="chevronUp" />
          </button>
          <button
            type="button"
            class="btn ghost icon sm"
            :disabled="entries[i + 1]?.fixed"
            :aria-label="$t('nav.moveDown', { name: label(e.id) })"
            @click="move(e.id, 1).catch(fail)"
          >
            <FxIcon name="chevronDown" />
          </button>
        </template>
        <button
          type="button"
          class="tog"
          role="switch"
          :aria-checked="e.visible"
          :aria-label="$t('nav.show', { name: label(e.id) })"
          :disabled="e.fixed"
          @click="setVisible(e.id, !e.visible).catch(fail)"
        />
      </div>
    </div>
  </div>
</template>
