# Rules for agents implementing the redesign

Repo `/Users/lbuecker/dev/Findus`, branch `feat/redesign` (already checked out). Never commit, push, stash, reset or switch branches. Several agents work in this checkout at the same time.

## Read first
1. `docs/redesign/IMPLEMENTATION.md`: tokens, design classes, primitives, theme and nav APIs, route table, conventions. Follow it.
2. `docs/redesign/API.md`: backend endpoints and JSON shapes.
3. Your artboards in `docs/redesign/artboards/*.dc.html`. They are the source of truth: layout, spacing, copy, states, colors. Ignore the `<x-dc>`, `<sc-for>`, `<sc-if>` and `{{…}}` templating; data in `renderVals()` is sample data, use real API data. Shared look: `docs/redesign/fx.css` (already ported to `frontend/src/styles/fx.css`).

## Implement 1:1
- Match the artboard: structure, hierarchy, copy (German), states (loading, empty, error, disabled), and responsive behavior. Desktop artboards are 1280 wide, phone artboards 390 wide; every page must also work at phone width.
- Use the design classes and existing primitives (`components/primitives`, `FxModal`, `FxAlertDialog`, `FxIcon`, `FxLogo`, toasts via `useToast`). No new dependencies.
- Keep every existing feature of the view you replace working (permissions, keyboard shortcuts, command-palette bridges, QR, printing, drag and drop of photos, etc.). If the design drops a feature that exists today, keep it reachable (menu, secondary action) and mention it in your report.
- Accessibility: real `<button>`/`<a>`/`<label>`, `aria-label` on icon-only buttons, focus states, dialogs trap focus (FxModal does).

## Shared files (other agents edit them too)
- `frontend/locale/de.json` and `en.json`: add your keys under your own top-level namespace given in your brief. Only use the Edit tool with small, unique anchors, never rewrite the whole file. If an Edit fails because the file changed, re-read the relevant part and retry. German first, "du" form, sentence case, no em dashes. Keep en.json in sync.
- `frontend/src/router/index.ts`: only change the lines for your routes and the comment block entries for them.
- Do not edit files owned by another agent (listed in your brief). If you need a change there, describe it in your report.

## Finish
- Delete files that your new views made obsolete (only within your scope) and remove their now-unused locale keys.
- Run `cd frontend && npx vue-tsc --noEmit` and `npm run build`. Errors in files owned by other agents are not yours: note them and move on. If you touched Go code, run `go build ./... && go test ./...`.
- Report back in under 40 lines: files changed, what matches the design, deviations and why, open issues, anything another agent must do.
