// Prints labels on NIIMBOT printers straight from the browser (Web Bluetooth or Web Serial).
import { shallowRef } from "vue";
import type { NiimbotAbstractClient } from "@mmote/niimbluelib";
import { labelBoxes, labelDots, toBlackWhite, type PrintDirection } from "./niimbotLayout";

export type NiimbotLabel = { qrUrl: string; title: string; subtitle?: string };
export type NiimbotTransport = "bluetooth" | "serial";

export const niimbotSupport = {
  bluetooth: "bluetooth" in navigator,
  serial: "serial" in navigator,
};

type Printer = { name: string; model: string; dpi: number; direction: PrintDirection; headDots: number; densityMin: number; densityMax: number; densityDefault: number };

// Module state, so the connection survives closing the dialog and moving between pages.
let client: NiimbotAbstractClient | null = null;
export const niimbotPrinter = shallowRef<Printer | null>(null);

export async function connectNiimbot(transport: NiimbotTransport) {
  await disconnectNiimbot();
  // Loaded on demand: most visits never print.
  const lib = await import("@mmote/niimbluelib");
  const next = transport === "bluetooth" ? new lib.NiimbotBluetoothClient() : new lib.NiimbotSerialClient();
  next.setHeartbeatAutoStart(false); // not needed, and it must not interleave with a print job
  next.on("disconnect", () => {
    if (client !== next) return;
    client = null;
    niimbotPrinter.value = null;
  });
  // The browser's device chooser opens here and needs the click that called this function.
  const info = await next.connect();
  const meta = next.getModelMetadata();
  if (!meta || !next.getPrintTaskType()) {
    await next.disconnect();
    throw new Error("unsupported-model");
  }
  client = next;
  niimbotPrinter.value = {
    name: info.deviceName || String(meta.model),
    model: meta.model,
    dpi: meta.dpi,
    direction: meta.printDirection,
    headDots: next.getPrinterInfo().printheadWidth || meta.printheadPixels,
    densityMin: meta.densityMin,
    densityMax: meta.densityMax,
    densityDefault: meta.densityDefault,
  };
}

export async function disconnectNiimbot() {
  const current = client;
  client = null;
  niimbotPrinter.value = null;
  await current?.disconnect();
}

async function loadImage(url: string) {
  const img = new Image();
  img.src = url;
  await img.decode();
  return img;
}

/** Greedy wrap that also breaks words wider than the line. */
function wrap(ctx: CanvasRenderingContext2D, text: string, width: number): string[] {
  const lines: string[] = [];
  let line = "";
  for (const word of text.split(/\s+/).filter(Boolean)) {
    const joined = line ? `${line} ${word}` : word;
    if (ctx.measureText(joined).width <= width) {
      line = joined;
      continue;
    }
    if (line) lines.push(line);
    line = "";
    for (const char of word) {
      if (line && ctx.measureText(line + char).width > width) {
        lines.push(line);
        line = "";
      }
      line += char;
    }
  }
  if (line) lines.push(line);
  return lines;
}

function drawText(ctx: CanvasRenderingContext2D, label: NiimbotLabel, box: { x: number; y: number; w: number; h: number }) {
  const font = (size: number, bold: boolean) => `${bold ? "bold " : ""}${size}px Inter, sans-serif`;
  const minSize = 14;
  // Largest size at which everything fits without splitting a word (IDs must stay readable);
  // at the minimum, words are split and the rest is cut off.
  for (let size = Math.min(40, Math.max(minSize, Math.floor(box.h / 2))); ; size -= 2) {
    const subSize = Math.max(minSize, Math.round(size * 0.7));
    ctx.font = font(size, true);
    const rows = wrap(ctx, label.title, box.w).map((text) => ({ text, size, bold: true }));
    ctx.font = font(subSize, false);
    rows.push(...wrap(ctx, label.subtitle ?? "", box.w).map((text) => ({ text, size: subSize, bold: false })));
    const height = rows.reduce((sum, r) => sum + r.size * 1.15, 0);
    const split = [
      { text: label.title, font: font(size, true) },
      { text: label.subtitle ?? "", font: font(subSize, false) },
    ].some((part) => {
      ctx.font = part.font;
      return part.text.split(/\s+/).some((word) => ctx.measureText(word).width > box.w);
    });
    if ((split || height > box.h) && size - 2 >= minSize) continue;
    let y = box.y + Math.max(0, (box.h - height) / 2);
    for (const r of rows) {
      if (y + r.size > box.y + box.h) break;
      ctx.font = font(r.size, r.bold);
      ctx.fillText(r.text, box.x, y);
      y += r.size * 1.15;
    }
    return;
  }
}

export async function renderNiimbotLabel(label: NiimbotLabel, widthMm: number, heightMm: number): Promise<HTMLCanvasElement> {
  // Without a printer the preview assumes the common 203 dpi.
  const p = niimbotPrinter.value;
  const { width, height } = labelDots(widthMm, heightMm, p?.dpi ?? 203, p?.direction ?? "top", p?.headDots);
  const qr = await loadImage(label.qrUrl);
  // Inter is no longer the UI font, so it is not loaded by the page: load it before measuring text.
  await Promise.all([document.fonts.load("16px Inter"), document.fonts.load("bold 16px Inter")]);
  const boxes = labelBoxes(width, height, qr.naturalWidth);
  if (!boxes) throw new Error("label-too-small");

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d", { willReadFrequently: true })!;
  ctx.fillStyle = "#fff";
  ctx.fillRect(0, 0, width, height);
  ctx.fillStyle = "#000";
  ctx.textBaseline = "top";
  drawText(ctx, label, boxes.text);
  ctx.imageSmoothingEnabled = false;
  ctx.drawImage(qr, boxes.qr.x, boxes.qr.y, boxes.qr.side, boxes.qr.side);

  // So the preview shows what will be printed.
  const image = ctx.getImageData(0, 0, width, height);
  toBlackWhite(image.data);
  ctx.putImageData(image, 0, 0);
  return canvas;
}

export async function printNiimbotLabels(
  labels: NiimbotLabel[],
  options: { widthMm: number; heightMm: number; density: number; onPage: (done: number) => void; cancelled: () => boolean },
) {
  const current = client;
  const printer = niimbotPrinter.value;
  if (!current || !printer) throw new Error("not-connected");
  const lib = await import("@mmote/niimbluelib");
  // shortcut: die-cut labels with gaps only; add a label type setting for continuous or black mark stock.
  const task = current.protocol.newPrintTask(current.getPrintTaskType()!, {
    totalPages: labels.length,
    density: Math.min(printer.densityMax, Math.max(printer.densityMin, options.density)),
    labelType: lib.LabelType.WithGaps,
    statusPollIntervalMs: 100,
    statusTimeoutMs: 8_000,
  });
  try {
    await task.printInit();
    for (const [i, label] of labels.entries()) {
      if (options.cancelled()) return;
      const canvas = await renderNiimbotLabel(label, options.widthMm, options.heightMm);
      // The encoder prints every non-white pixel black, and some browsers add noise to each canvas readback
      // (fingerprinting protection): threshold the very pixels it gets, not a canvas it reads again.
      const image = canvas.getContext("2d")!.getImageData(0, 0, canvas.width, canvas.height);
      toBlackWhite(image.data);
      // encodeCanvas only uses these members; this hands it the thresholded pixels without another readback.
      const source = { width: canvas.width, height: canvas.height, getContext: () => ({ getImageData: () => image }) };
      await task.printPage(lib.ImageEncoder.encodeCanvas(source as unknown as HTMLCanvasElement, lib.PageColorType.SingleColor, printer.direction), 1);
      await task.waitForPageFinished();
      options.onPage(i + 1);
    }
    await task.waitForFinished();
  } finally {
    // A failing printEnd must not hide the error that got us here.
    await task.printEnd().catch((e) => console.warn("niimbot printEnd failed", e));
  }
}
