// Self-check, no test runner needed: node src/utils/niimbotLayout.check.mjs (Node 22.18+)
import assert from "node:assert/strict";
import { labelBoxes, labelDots, toBlackWhite } from "./niimbotLayout.ts";

// B1, 50 x 30 mm: the 400 dot width is capped to the 384 dot printhead.
assert.deepEqual(labelDots(50, 30, 203, "top", 384), { width: 384, height: 240 });
// D110, 40 x 12 mm: the printhead is along the height.
assert.deepEqual(labelDots(40, 12, 203, "left", 96), { width: 320, height: 96 });
assert.equal(labelDots(30, 15, 203, "left", 96).height, 96);
assert.equal(labelDots(75, 30, 300, "top", 591).width % 8, 0);

for (const [w, h] of [[320, 96], [384, 240], [240, 384]]) {
  const { qr, text } = labelBoxes(w, h, 41);
  assert.equal(qr.side % 41, 0, "whole dots per module");
  assert.ok(qr.x >= 0 && qr.y >= 0 && qr.x + qr.side <= w && qr.y + qr.side <= h);
  assert.ok(text.x + text.w <= w && text.y + text.h <= h && text.w > 0 && text.h > 0);
}
assert.equal(labelBoxes(320, 32, 41), null);
// Readback noise (off by a few levels) must not survive, or the encoder prints it black.
const px = new Uint8ClampedArray([254, 255, 253, 254, 2, 1, 0, 255]);
toBlackWhite(px);
assert.deepEqual([...px], [255, 255, 255, 255, 0, 0, 0, 255]);
console.log("niimbotLayout ok");
