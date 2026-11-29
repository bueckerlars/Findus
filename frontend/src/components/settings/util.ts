import { ref } from "vue";

/** Bumped whenever a label is created, saved or deleted so open lists reload (the create dialog lives in the shell). */
export const labelsVersion = ref(0);

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}

export const LABEL_COLORS = [
  { id: "blue", hex: "#33537A" },
  { id: "brown", hex: "#7A4A2B" },
  { id: "olive", hex: "#5E5420" },
  { id: "green", hex: "#2D5E4C" },
  { id: "plum", hex: "#5B3F6B" },
  { id: "red", hex: "#9C2F2F" },
  { id: "gray", hex: "#4A4A44" },
] as const;

export type UserRow = { id: string; username: string; email: string; role: string; is_active: boolean; group_ids?: string[] };
export type InviteRow = { ID: string; Token: string; Role: string; ExpiresAt: string; CreatedAt?: string; status: string };
export type GroupRow = { id: string; name: string; permissions: string[]; member_count: number };
