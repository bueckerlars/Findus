<script setup lang="ts">
import { useI18n } from "vue-i18n";
import FxIcon from "../FxIcon.vue";
import PlaceIcon from "../PlaceIcon.vue";

export type ScanResult =
  | { kind: "item"; id: string; name: string; from: string; here: boolean }
  | { kind: "location"; id: string; name: string; icon?: string; path: string }
  | { kind: "free"; token: string }
  | { kind: "message"; title: string; text: string };
export type LogEntry = { name: string; what: "moved" | "created" };

defineProps<{ result: ScanResult; target: string; canWrite: boolean; busy: boolean }>();
defineEmits<{ move: []; open: []; next: []; create: []; setTarget: []; retry: [] }>();
const { t } = useI18n();
</script>

<template>
  <template v-if="result.kind === 'item'">
    <div class="flex items-center gap-3">
      <span class="thumb c1" style="width: 44px; height: 44px"><FxIcon name="item" /></span>
      <span class="flex min-w-0 flex-1 flex-col gap-1">
        <h2 class="h3 break-words">{{ result.name }}</h2>
        <span class="mut">{{ result.here ? t("qrScan.alreadyHere") : t("qrScan.liesIn", { from: result.from }) }}</span>
      </span>
    </div>
    <button v-if="target && !result.here && canWrite" type="button" class="btn pri lg" :disabled="busy" @click="$emit('move')">
      {{ t("qrScan.moveTo", { to: target }) }}
    </button>
    <p v-else-if="!target && canWrite" class="help">{{ t("qrScan.pickTargetHint") }}</p>
    <div class="flex gap-2">
      <button type="button" class="btn flex-1" :class="{ pri: !(target && !result.here && canWrite) }" style="height: 42px" @click="$emit('open')">
        {{ t("qrScan.openItem") }}
      </button>
      <button type="button" class="btn flex-1" style="height: 42px" @click="$emit('next')">{{ t("qrScan.next") }}</button>
    </div>
  </template>

  <template v-else-if="result.kind === 'location'">
    <span class="mut">{{ t("qrScan.place") }}</span>
    <h2 class="h3 flex items-center gap-2 break-words"><PlaceIcon :name="result.icon" :size="22" class="shrink-0" />{{ result.name }}</h2>
    <button type="button" class="btn pri lg" @click="$emit('setTarget')">{{ t("qrScan.setTarget") }}</button>
    <button type="button" class="btn lg" @click="$emit('open')">{{ t("qrScan.openLocation") }}</button>
    <p class="help" style="font-size: 13px">{{ t("qrScan.setTargetHelp") }}</p>
  </template>

  <template v-else-if="result.kind === 'free'">
    <div class="flex items-center gap-2.5">
      <span class="id" style="font-size: 14px">{{ result.token.slice(0, 8) }}</span>
      <span class="mut">{{ t("qrScan.freeLabel") }}</span>
    </div>
    <h2 class="h3">{{ t("qrScan.createTitle") }}</h2>
    <p class="help" style="margin-top: -6px">{{ target ? t("qrScan.createLands", { to: target }) : t("qrScan.createNoTarget") }}</p>
    <button type="button" class="btn pri lg" @click="$emit('create')">{{ t("qrScan.create") }}</button>
    <button type="button" class="btn lg" @click="$emit('next')">{{ t("qrScan.next") }}</button>
  </template>

  <template v-else>
    <h2 class="h3">{{ result.title }}</h2>
    <p class="help" style="margin-top: -6px">{{ result.text }}</p>
    <button type="button" class="btn pri lg" @click="$emit('next')">{{ t("qrScan.again") }}</button>
  </template>
</template>
