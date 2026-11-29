<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { api, postJson } from "../api";
import { confirmAlert } from "../composables/useAlertDialog";
import { toast } from "../composables/useToast";
import FxModal from "./FxModal.vue";
import { copyText } from "./settings/util";

/** Settings › KI-Zugriff per Settings.dc.html (table) and SmallDialogs.dc.html (Token erstellt). */
type McpSettings = {
  configured: boolean;
  scopes: string[];
  available: string[];
  all_scopes: string[];
  url: string;
  token?: string;
  token_created_at?: string;
};

const ACTIONS = ["read", "create", "update", "delete"] as const;

const { t } = useI18n();
const state = ref<McpSettings | null>(null);
const token = ref("");
const tokenOpen = ref(false);
const err = ref("");
const busy = ref(false);

const resources = computed(() => [...new Set((state.value?.all_scopes ?? []).map((s) => s.split(".")[0]!))]);
const clientCommand = computed(() => `claude mcp add --transport http findus ${state.value?.url ?? ""} --header "X-API-Key: ${token.value}"`);

async function run(request: () => Promise<McpSettings>, success?: string) {
  busy.value = true;
  err.value = "";
  try {
    const r = await request();
    state.value = r;
    // The token is only returned right after it was generated.
    if (r.token) {
      token.value = r.token;
      tokenOpen.value = true;
    }
    if (!r.configured) token.value = "";
    if (success) toast.success(success);
  } catch (e) {
    err.value = e instanceof Error ? e.message : t("common.saveFailed");
    toast.error(err.value);
  } finally {
    busy.value = false;
  }
}

onMounted(() => run(() => api<McpSettings>("/api/mcp")));

async function generate() {
  if (state.value?.configured) {
    const ok = await confirmAlert({ title: t("mcp.regenerate") + "?", message: t("mcp.confirmRegenerate"), confirmLabel: t("mcp.regenerate"), variant: "danger" });
    if (!ok) return;
  }
  await run(() => postJson<McpSettings>("/api/mcp/token", {}));
}

async function revoke() {
  const ok = await confirmAlert({ title: t("mcp.revoke") + "?", message: t("mcp.confirmRevoke"), confirmLabel: t("mcp.revoke"), variant: "danger" });
  if (!ok) return;
  await run(() => postJson<McpSettings>("/api/mcp/revoke", {}), t("mcp.revoked"));
}

function setScope(scope: string, on: boolean) {
  const rest = (state.value?.scopes ?? []).filter((s) => s !== scope);
  void run(() => postJson<McpSettings>("/api/mcp/scopes", { scopes: on ? [...rest, scope] : rest }), t("mcp.saved"));
}

async function copy(text: string) {
  if (await copyText(text)) toast.success(t("mcp.copied"));
  else toast.error(t("mcp.copyFailed"));
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <p class="panel help px-4 py-3">{{ $t("mcp.help") }}</p>
    <p v-if="err" class="ferr" role="alert">{{ err }}</p>
    <template v-if="state">
      <div class="panel flex flex-wrap items-end gap-3 p-5">
        <div class="field min-w-[240px] flex-[1_1_320px]">
          <label for="mcp-ep">{{ $t("mcp.endpoint") }}</label>
          <input id="mcp-ep" class="inp mono" readonly :value="state.url" style="font-size: 14px; background: var(--surface-2)" />
        </div>
        <button type="button" class="btn" @click="copy(state.url)">{{ $t("settings.copy") }}</button>
        <button type="button" class="btn" :class="state.configured ? '' : 'pri'" :disabled="busy" @click="generate">
          {{ state.configured ? $t("mcp.regenerate") : $t("mcp.generate") }}
        </button>
      </div>

      <template v-if="state.configured">
        <div class="panel overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th scope="col">{{ $t("mcp.resource") }}</th>
                <th v-for="a in ACTIONS" :key="a" scope="col">{{ $t("mcp.actions." + a) }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="res in resources" :key="res">
                <th scope="row" class="!text-ink !text-sm !font-semibold">{{ $t("mcp.resources." + res) }}</th>
                <td v-for="a in ACTIONS" :key="a">
                  <input
                    type="checkbox"
                    class="cb"
                    :checked="state.scopes.includes(res + '.' + a) && state.available.includes(res + '.' + a)"
                    :disabled="busy || !state.available.includes(res + '.' + a)"
                    :aria-label="$t('mcp.resources.' + res) + ': ' + $t('mcp.actions.' + a)"
                    @change="setScope(res + '.' + a, ($event.target as HTMLInputElement).checked)"
                  />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="help">{{ $t("mcp.permissionsHelp") }}</p>
        <div>
          <button type="button" class="btn" style="color: var(--danger-text)" :disabled="busy" @click="revoke">{{ $t("mcp.revoke") }}</button>
        </div>
      </template>
      <p v-else class="help">{{ $t("settings.mcpNone") }}</p>
    </template>
    <div v-else-if="!err" class="panel p-5" aria-busy="true"><span class="skel block h-9 w-full" /></div>

    <FxModal :model-value="tokenOpen" :title="$t('settings.mcpTokenTitle')" :closable="false" @update:model-value="tokenOpen = true">
      <div class="flex flex-col gap-4">
        <div class="note">{{ $t("mcp.tokenOnce") }}</div>
        <div class="field">
          <label for="mcp-tk">{{ $t("settings.mcpToken") }}</label>
          <div class="flex gap-2">
            <input id="mcp-tk" class="inp mono" readonly :value="token" style="font-size: 13px; background: var(--surface-2)" />
            <button type="button" class="btn" @click="copy(token)">{{ $t("settings.copy") }}</button>
          </div>
        </div>
        <div class="field">
          <label for="mcp-cc">{{ $t("settings.mcpForClaude") }}</label>
          <div class="flex gap-2">
            <input id="mcp-cc" class="inp mono" readonly :value="clientCommand" style="font-size: 13px; background: var(--surface-2)" />
            <button type="button" class="btn" @click="copy(clientCommand)">{{ $t("settings.copy") }}</button>
          </div>
        </div>
      </div>
      <template #footer>
        <button type="button" class="btn pri" @click="tokenOpen = false; token = ''">{{ $t("settings.mcpDone") }}</button>
      </template>
    </FxModal>
  </div>
</template>
