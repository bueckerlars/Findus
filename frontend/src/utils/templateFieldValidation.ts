export type RuleField = {
  key: string;
  label: string;
  widget: string;
  required: boolean;
  placeholder?: string;
  pattern?: string;
  min_int?: number;
  max_int?: number;
  max_len?: number;
  options?: { value: string; label: string }[];
};

type T = (key: string, params?: Record<string, unknown>) => string;

/** Mirrors domain.NormalizeTemplateDataFromFields; returns "" when the value is fine. */
export function templateFieldError(f: RuleField, raw: string, t: T): string {
  const v = (raw ?? "").trim();
  if (v === "") return f.required ? t("itemDetail.err.required") : "";
  if (f.widget === "select") {
    return (f.options ?? []).some((o) => o.value === v) ? "" : t("itemDetail.err.option");
  }
  const maxLen = f.max_len && f.max_len > 0 ? f.max_len : 512;
  if ([...v].length > maxLen) return t("itemDetail.err.maxLen", { n: maxLen });
  if (f.pattern) {
    try {
      if (!new RegExp(f.pattern).test(v)) return t("itemDetail.err.pattern");
    } catch {
      /* invalid pattern is the template author's problem; the server decides */
    }
  }
  if (f.min_int != null || f.max_int != null) {
    if (!/^[+-]?\d+$/.test(v)) return t("itemDetail.err.int");
    const n = Number(v);
    if ((f.min_int != null && n < f.min_int) || (f.max_int != null && n > f.max_int)) {
      if (f.min_int != null && f.max_int != null) return t("itemDetail.err.range", { min: f.min_int, max: f.max_int });
      return f.min_int != null ? t("itemDetail.err.min", { n: f.min_int }) : t("itemDetail.err.max", { n: f.max_int });
    }
  }
  return "";
}
