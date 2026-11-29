import { ref } from "vue";
import { i18n } from "./i18n";

export function csrfToken(): string {
  // Behind HTTPS the server uses the __Host- name; it wins, because only the unprefixed cookie can be planted.
  const m =
    document.cookie.match(/(?:^|; )__Host-findus_csrf=([^;]*)/) ?? document.cookie.match(/(?:^|; )findus_csrf=([^;]*)/);
  return m ? decodeURIComponent(m[1]) : "";
}

export async function postJson<T>(path: string, body: unknown): Promise<T> {
  return api<T>(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export async function patchJson<T>(path: string, body: unknown): Promise<T> {
  return api<T>(path, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

/** Bumped after every successful write to items, locations or labels, so counts elsewhere can refetch. */
export const inventoryVersion = ref(0);

// Backend errors are English; map the known ones to locale keys here, everything else to a generic message by status.
const API_ERRORS: Record<string, string> = {
  "Registration is closed.": "registrationClosed",
  "Current password is incorrect.": "wrongPassword",
  "Invalid credentials": "invalidCredentials",
  "Invalid or expired invite.": "invalidInvite",
  "That username or email is already in use.": "conflict",
  "That username is already taken.": "conflict",
  "That email is already registered.": "conflict",
  "Too many attempts. Please try again later.": "tooMany",
  "unauthorized": "unauthorized",
  "forbidden": "forbidden",
  "not found": "notFound",
  "server error": "server",
};

export function localizeApiError(msg: string, status: number): string {
  const key =
    API_ERRORS[msg] ??
    (status === 403 ? "forbidden" : status === 404 ? "notFound" : status === 429 ? "tooMany" : status >= 500 ? "server" : status === 409 ? "conflict" : status === 400 || status === 422 ? "invalid" : "generic");
  return (i18n.global as unknown as { t: (k: string) => string }).t("apiErr." + key);
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const method = (init.method || "GET").toUpperCase();
  if (method !== "GET" && method !== "HEAD" && method !== "OPTIONS") {
    const t = csrfToken();
    if (t) headers.set("X-CSRF-Token", t);
  }
  const res = await fetch(path, {
    ...init,
    credentials: "same-origin",
    headers,
  });
  if (res.status === 401) {
    const skipRedirect =
      path.startsWith("/api/me") ||
      path.startsWith("/api/auth/login") ||
      path.startsWith("/api/auth/register") ||
      path.startsWith("/api/auth/username-available");
    if (!skipRedirect) {
      const next = encodeURIComponent(location.pathname + location.search);
      window.location.href = "/login?next=" + next;
    }
    let msg = "";
    const ct401 = res.headers.get("Content-Type") || "";
    if (ct401.includes("application/json")) {
      try {
        const j = (await res.json()) as { error?: string };
        if (j.error) msg = j.error;
      } catch {
        /* ignore */
      }
    }
    throw new Error(localizeApiError(msg, 401));
  }
  const ct = res.headers.get("Content-Type") || "";
  if (!res.ok) {
    let msg = res.statusText;
    if (ct.includes("application/json")) {
      try {
        const j = (await res.json()) as { error?: string };
        if (j.error) msg = j.error;
      } catch {
        /* ignore */
      }
    }
    throw new Error(localizeApiError(msg, res.status));
  }
  if (method !== "GET" && /^\/api\/(items|locations|labels)/.test(path)) inventoryVersion.value++;
  if (ct.includes("application/json")) {
    return (await res.json()) as T;
  }
  return undefined as T;
}

export type User = {
  id: string;
  username: string;
  email: string;
  role: string;
  is_active: boolean;
  theme?: string;
  /** Sidebar / tab bar preference, see composables/useNavConfig.ts. */
  nav?: string;
  avatar_path?: string | null;
  created_at?: string;
  updated_at?: string;
  group_ids?: string[];
};
