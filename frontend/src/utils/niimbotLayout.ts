// Pure label geometry, kept free of browser and printer APIs so niimbotLayout.check.mjs can test it.

export type PrintDirection = "left" | "top";

/**
 * Canvas size in dots for a label as it is read. "top" printers have the printhead along the width,
 * "left" printers (D11, D110, ...) along the height. That side is capped to the printhead and has to
 * be a multiple of 8.
 */
export function labelDots(widthMm: number, heightMm: number, dpi: number, direction: PrintDirection, headDots?: number) {
  const dots = (mm: number) => Math.round((mm * dpi) / 25.4);
  let width = dots(widthMm);
  let height = dots(heightMm);
  const head = (n: number) => Math.floor(Math.min(n, headDots ?? n) / 8) * 8;
  if (direction === "top") width = head(width);
  else height = head(height);
  return { width, height };
}

/**
 * Places the QR code (modules x modules, one source pixel each) and the text area. The QR is only
 * scaled by whole factors, otherwise modules get uneven and small codes stop scanning.
 * Returns null when not even one dot per module fits.
 */
export function labelBoxes(width: number, height: number, modules: number) {
  const landscape = width >= height;
  const maxSide = landscape ? Math.min(height, Math.floor(width * 0.6)) : Math.min(width, Math.floor(height * 0.7));
  const scale = Math.floor(maxSide / modules);
  if (scale < 1) return null;
  const side = scale * modules;
  const qr = landscape
    ? { x: 0, y: Math.floor((height - side) / 2), side }
    : { x: Math.floor((width - side) / 2), y: 0, side };
  const pad = 4;
  const text = landscape
    ? { x: side + pad, y: pad, w: width - side - 2 * pad, h: height - 2 * pad }
    : { x: pad, y: side + pad, w: width - 2 * pad, h: height - side - 2 * pad };
  return { qr, text };
}

/** Snaps RGBA pixels to opaque pure black or white, in place. */
export function toBlackWhite(d: Uint8ClampedArray) {
  for (let i = 0; i < d.length; i += 4) {
    d[i] = d[i + 1] = d[i + 2] = d[i] * 0.299 + d[i + 1] * 0.587 + d[i + 2] * 0.114 < 128 ? 0 : 255;
    d[i + 3] = 255;
  }
}

// Label each model usually ships with, as it is read. The printer does not report the size of its roll, and
// NIIMBOT publishes no list: D110_M is verified on hardware, the rest comes from retailer listings.
const DEFAULT_LABELS: [widthMm: number, heightMm: number, models: string[]][] = [
  [40, 12, ["D11", "D11S", "D11_H", "D11_PRO", "D101", "D110_M"]],
  [30, 15, ["D110"]],
  [50, 30, ["B1", "B1_PRO", "B1_SE", "B21", "B21S", "B21S_C2B", "B21_C2B", "B21_L2B", "B21_PRO", "K3", "K3_W", "M2_H"]],
];

/** `model` is the library's model name; undefined if no default is known for it. */
export function defaultLabelSize(model: string) {
  const hit = DEFAULT_LABELS.find(([, , models]) => models.includes(model));
  return hit && { widthMm: hit[0], heightMm: hit[1] };
}
