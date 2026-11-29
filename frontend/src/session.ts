import { ref, computed } from "vue";
import type { User } from "./api";
import { api, postJson } from "./api";
import { persistLastUserTheme, resetTheme } from "./composables/useTheme";

const user = ref<User | null | undefined>(undefined);
const permissions = ref<string[]>([]);
const accessGroups = ref<{ id: string; name: string }[]>([]);

type MeResponse = {
  user: User;
  permissions?: string[];
  groups?: { id: string; name: string }[];
};

async function refresh() {
  try {
    const r = await api<MeResponse>("/api/me");
    user.value = r.user;
    permissions.value = r.permissions ?? [];
    accessGroups.value = r.groups ?? [];
  } catch {
    user.value = null;
    permissions.value = [];
    accessGroups.value = [];
  } finally {
    if (typeof document !== "undefined") {
      if (user.value) {
        persistLastUserTheme(user.value.theme);
      } else {
        resetTheme();
      }
    }
  }
}

const isAdmin = computed(() => user.value?.role === "admin");

function can(perm: string): boolean {
  if (user.value?.role === "admin") return true;
  return permissions.value.includes(perm);
}

/** For router guards (non-Vue context). */
export function canAccessAnyPermission(required: string[]): boolean {
  if (!user.value) return false;
  if (user.value.role === "admin") return true;
  return required.some((p) => permissions.value.includes(p));
}

/** Ends the session; the caller navigates (usually to /login). */
async function logout() {
  await postJson("/api/auth/logout", {});
  user.value = null;
  permissions.value = [];
  accessGroups.value = [];
}

export function useSession() {
  return { user, isAdmin, permissions, accessGroups, can, refresh, logout };
}
