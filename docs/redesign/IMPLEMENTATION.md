# Redesign foundation: how to build on it

The shared base for the redesign: tokens, component classes, theming, the app shell, routing and primitives. Build views on top of it; don't fork it.

## Styles

- `frontend/src/styles/fx.css` is the design system, ported from `docs/redesign/fx.css`. It's imported first in `main.ts`, so Tailwind utilities still override it.
  - Tokens sit on `:root`. `html.dark` switches to dark, and `html[data-accent=blue|coral|violet|berry]` changes the accent (petrol is the default).
  - The design classes are global, with no `.fx` wrapper: `btn` (`pri sun danger ghost sm lg icon`), `inp` (`focus err`, plus the extensions `sm lg`), `field`, `flabel`, `ferr`, `seg`, `tog`, `cb`, `chip` (`on add`), `lbl`, `dot`, `id`, `panel`, `raised`, `line`, `row` (`sel`), `thumb`, `ic`, `c1`…`c6`, `hero`, `hchip`, `note`, `tbl`, `skel`, `tree`, `scrim`, `dlg`, `dlg-h`, `dlg-b`, `dlg-f`, `toast`, `tabbar`, `tab`, `fab`, `sheet`, `grab`, `kbd`, `mono`, `h1`, `h2`, `h3`, `mut`, `help` and `crumb`. The shell classes are `shell`, `side`, `brand`, `nav`, `me`, `av`, `grow`, `main` and `wrap`, plus `fx-menu*` for dropdowns.
  - `.seg`, `.chip` and `.tog` also react to `aria-pressed` and `aria-checked`, so you don't need to toggle an `on` class by hand.
  - Toasts (vue-sonner) are restyled to match `.toast`, so keep using `toast` from `composables/useToast`. `toast.error` stays on screen until the user dismisses it.
- Compact scale (feedback round 2, overrides the artboard sizes): body 14px, secondary (`mut`, `help`, `crumb`, `lbl`) 13px, small labels 12px. `h1` 24/700 (page hero max 26), `h2` 15/650, dialog `h3` 17. Buttons 36px high (`sm` 30, `lg` 42, icon 36), `inp` 38 (`sm` 32, `lg` 44), `chip` 28, `lbl` 24, seg buttons 30. Sidebar 220px, `nav` 36px with 18px icons, `.thumb` 40, `.ic` 34, `.panel` padding 16, `.row`/`.line` 10px vertical, `.wrap` max 1100, `.main` top padding 24, mobile `.tab` 56. Do not hard-code bigger sizes in views; use the classes or these values.
- The old `fx-btn-*`, `fx-input*`, `fx-label`, `fx-card`, `fx-section*`, `fx-alert*`, `fx-badge*`, `fx-empty-state*`, `fx-skeleton*` and `fx-menu*` classes are now aliases of the new rules. `frontend/src/style.css` keeps only legacy view-specific classes (`fx-home-*`, `fx-auth-*`, `fx-command-*`, …), rewritten to use the tokens. Delete a rule there once no view uses it.
- Tailwind (`tailwind.config.js`) reads every color from the tokens:
  - Use the token utilities in new code: `bg-surface`, `bg-surface-2`, `bg-sunken`, `bg-bg`, `text-ink`, `text-ink-2`, `text-muted`, `border-line`, `border-line-strong`, `bg-accent`, `text-accent-text`, `bg-accent-soft`, `bg-sun`, `text-sun-ink`, `bg-tag`, `text-danger-text`, `bg-danger-soft`, `bg-inverse`, and so on. Opacity modifiers work, for example `bg-ink/50`.
  - The legacy palettes are remapped onto the tokens: zinc, slate, gray and stone become a neutral ramp; sky, cyan and indigo follow the accent; red and rose become danger; emerald and green become category 4; amber and yellow become the warning colors. That's how old views get the new look and dark mode. Don't use these palettes in new code.
  - `white` maps to `--surface`. For literal white, write `#fff` or `[color:#fff]`.
  - Other additions: `font-sans` is Schibsted Grotesk, `font-mono` is JetBrains Mono, `shadow-1`, `shadow-2` and `shadow-dlg` map to the shadow tokens, and the `rounded-tag`, `rounded-ctl`, `rounded-tile`, `rounded-card` and `rounded-dlg` radii are 4, 8, 10, 12 and 16 px.
- Fonts are bundled through `@fontsource-variable/schibsted-grotesk` and `@fontsource/jetbrains-mono` (weight 500). Inter is kept only because `utils/niimbot.ts` draws label text with it. The Content Security Policy is `font-src 'self'`, so Vite never inlines fonts.

## Icons and logo

- `<FxIcon name="search|place|item|scan|print|settings|tag|template|document|camera|qr|grid|list|menu|more|drag|plus|close|check|edit|download|upload|arrowRight|chevron*|contrast" />` renders the artboard icon set. The icon inherits `currentColor` and gets its size from CSS (the `.nav`, `.btn` and `.ic` classes already size SVGs). Pass `size` to set it yourself. `FxSvg` (Heroicons) remains for the command palette, `LocationPicker` and the `FxAlert`/`FxEmptyState`/`FxDropdownItem` primitives.
- `<FxLogo :size="30" />` is the accent square with the white F. It's decorative, so always show the name "Findus" next to it.

## Theme API (`composables/useTheme.ts`)

- A theme is `{ mode: "light" | "dark" | "system", accent: "petrol" | "blue" | "coral" | "violet" | "berry" }`. It's stored per user in `users.ui_theme` as `"<mode>-<accent>"`, with `system-petrol` as the default.
- `useTheme()` returns `{ mode, accent, isDark, setTheme, toggleDark }`.
  - `setTheme({ mode?, accent? })` applies the change at once, saves it with `PATCH /api/profile/theme {theme}`, updates `session.user`, and rolls back and throws if saving fails.
  - `toggleDark()` is the shortcut for the command palette.
- `ACCENTS` (with swatches) and `THEME_MODES` drive the pickers. The parsing lives in `utils/uiPrefs.ts`; run `node src/utils/uiPrefs.check.mjs` to check it.
- Old theme names (`forest`, `rose-night`, …) are still accepted and mapped on the server and in the client. `default` becomes `system-petrol`.

## Nav config API (`composables/useNavConfig.ts`)

- The preference is stored per user in `users.ui_nav` (migration `00011_user_ui_nav.sql`), for example `"places,items,scan,tools,!labels"`. The order is the display order, and `!` marks a hidden entry.
- Search and Settings are always shown and never stored. The value is set with `PATCH /api/profile/theme {nav}`, and the request may also send `theme`. `GET /api/me` returns `user.nav`, normalized.
- `useNavConfig()` returns:
  - `entries`, every row including the fixed ones, for the settings list.
  - `visibleItems`, the `NavItem[]` the sidebar shows, already filtered for admin-only entries.
  - `setVisible(id, bool)` and `move(id, -1 | 1)`. Both save immediately.
- `NAV_ITEMS` holds the label key, hint key, icon and route for each entry. Scan has no route; call `openScan()` from `composables/useScan.ts`.

## Shell

- `layouts/BaseLayout.vue` renders `.shell`, which holds `AppSidebar` (sm and up), `<main class="main">`, `AppTabBar` (mobile), `CommandPalette`, `CreateModalsHost` and the global `QrScanModal`.
  - `QrScanModal` works without a location: a scanned item or location opens directly.
  - `.main` has no max width, so wrap page content in `<div class="wrap">`, which caps it at 1100 px and spaces sections 20 px apart.
  - On phones, `.main` adds bottom padding for the tab bar.
- On phones, the tab bar shows Start (home icon), Orte, the scan FAB, Neu (opens Create item) and Mehr (`/more`). Orte and the FAB follow the nav preference.
- Command palette trigger: `components/SearchPill.vue`, a "Suche  ⌘K" (Ctrl K off Mac) pill at the top of the sidebar under the logo. On phones the start page keeps its own search box (submit goes to `/items?q=`); every other page gets a slim sticky top bar in `BaseLayout` with a search icon button.
- Start page: the first nav item is "Start" (home icon, `/`). Desktop has only a greeting line, quick actions, recent items and places; the label chips live on the items page. The phone hero (search box, horizontally scrolling label chips) is `sm:hidden`.
- Sidebar account menu: "Person einladen" (admins, opens `settings/InviteDialog`), "Darstellung: hell/dunkel" (`toggleDark`), "Abmelden". No settings links (the Einstellungen nav item covers them).
- `openCommandPalette()` (`composables/useCommandPalette.ts`) opens the palette from anywhere, for example from the start page's search field.
- `session.logout()` ends the session. The caller then navigates to `/login`.

## Routes

The table with the view each route renders is the comment block at the top of `frontend/src/router/index.ts`. In short:

- Main routes: `/` (Start; with `?q=` it redirects to `/items?q=`), `/items`, `/items/:id`, `/locations`, `/locations/:id`, `/tools` (admin) and `/more`.
- Settings: `/settings/{account,appearance,ai,members,labels,templates,general,data}` inside `views/SettingsLayout.vue`.
  - members, templates, general and data are admin-only. labels is open to everyone, and editing labels needs the labels write permission.
  - Dialogs open by query (`?group=`, `?edit=`); the old sub-page paths `members/groups[/new|/:id/edit]`, `labels/:id/edit` and `templates/new|:id/edit` redirect there.
- Old paths redirect: `/search`, `/profile`, `/labels/*` and `/admin/*`.
- When you replace a view, change the route's `component` and update the comment block.

## Primitives

- `FxToggle` renders `.tog`. The `size` prop is ignored, because the design has one switch size.
- `FxPageHeader` uses `.h1`.
- `FxAlert` renders a `.note`-style box with tones. `FxEmptyState` is a panel with the content aligned left.
- `FxSkeleton` and `FxSkeletonList` use `.skel` and the loading rows from Feedback.dc.html.
- `FxDropdownMenu`, `FxDropdownItem` and `FxDropdownSeparator` use the `fx-menu` classes.
- `FxModal` renders `.scrim > .dlg` with a header close button (`closable`, true by default). `FxAlertDialog` follows Feedback.dc.html: ghost cancel, then danger or primary confirm.
- Buttons, inputs, fields and badges have no wrapper component: use the `.btn`, `.inp`, `.field` and `.lbl` classes directly.
- `utils/colorClass.ts` gives an id its stable tint class (`c1`..`c6`); `pathText()` in `utils/locationTree.ts` formats a location path as "Home › Shelf".

## Conventions for later agents

- Copy goes in both `frontend/locale/de.json` and `en.json`. The German is the main text, in informal "du" form as in the artboards. Use sentence case. Never use an em dash in copy, and never show IDs or technical terms to users.
- Accessibility: use real `<button>` and `<a>`/`RouterLink` elements. Every input gets a `<label>`. Icon-only buttons need an `aria-label`. Use `aria-current="page"` for the active nav item and `aria-pressed`/`aria-checked` for toggles. Dialogs use `role="dialog"`, or `role="alertdialog"` with `aria-modal`.
- Use the token and class vocabulary above, never hard-coded hex. Use petrol (the accent) for primary actions and focus. Use sun only for scanning and pick or move actions. Use the hero colors only on the start page.
- Don't remove `CommandPalette`, `CreateModalsHost` or the global scan modal from the shell. Open them through their composables.
