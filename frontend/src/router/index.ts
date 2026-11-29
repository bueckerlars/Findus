import { createRouter, createWebHistory } from "vue-router";
import type { RouteLocation } from "vue-router";
import { useCreateModals } from "../composables/useCreateModals";
import { canAccessAnyPermission, useSession } from "../session";
import { PERM_ITEMS_WRITE, PERM_LABELS_WRITE, PERM_LOCATIONS_WRITE } from "../permissions";

/*
 * Route table (redesign IA). "→" = view rendered today; views marked (old) are pre-redesign and get replaced.
 *
 *   /                          Start / Suchen   → HomeView; /?q= redirects to /items?q=
 *   /items                     Artikel          → ItemsListView (filters, sort, view and page live in the query)
 *   /items/:id                 Artikel-Detail   → ItemDetailView (old), ?edit=1 opens editing
 *   /locations                 Orte             → LocationsListView
 *   /locations/:id             Ort-Detail       → LocationDetailView; /locations/:id/edit → LocationFormView
 *   /tools                     Werkzeuge        → ToolsView, admin
 *   /settings                  → /settings/account, layout SettingsLayout
 *     account                  Konto            → ProfileView
 *     appearance               Darstellung      → AppearanceSettingsView
 *     ai                       KI-Zugriff       → McpSettings
 *     members                  Mitglieder       → AdminUsersView, admin; members/groups[/new|/:id/edit] redirect to members?group=new|<id> (dialog)
 *     labels                   Labels           → LabelsListView; labels/:id/edit redirects to labels?edit=<id> (dialog)
 *     templates                Vorlagen         → AdminTemplatesView, admin; templates/new, templates/:id/edit redirect to templates?edit=new|<id> (dialog)
 *     general                  Allgemein        → AdminSettingsView, admin
 *     data                     Daten & Backup   → components/settings/DataSettings, admin
 *   /more                      Mehr (mobile)    → MoreView
 *   /login, /register          guest            → LoginView, RegisterView (old)
 *
 * Create shortcuts (/items/new, /locations/new, /labels/new) open the create modals.
 * Old paths redirect: /search, /profile, /labels/*, /admin/*.
 */

const keepQuery = (path: string) => (to: RouteLocation) => ({ path, query: to.query, hash: to.hash });
const admin = { requiresAdmin: true };

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/login", component: () => import("../views/LoginView.vue"), meta: { guestOnly: true } },
    { path: "/register", component: () => import("../views/RegisterView.vue"), meta: { guestOnly: true } },
    {
      path: "/",
      component: () => import("../layouts/BaseLayout.vue"),
      children: [
        {
          path: "",
          component: () => import("../views/HomeView.vue"),
          beforeEnter: (to) => (to.query.q !== undefined ? { path: "/items", query: to.query, replace: true } : true),
        },
        { path: "more", component: () => import("../views/MoreView.vue") },
        { path: "locations", component: () => import("../views/LocationsListView.vue") },
        {
          path: "locations/new",
          meta: { requiresAnyPermission: [PERM_LOCATIONS_WRITE] },
          redirect: (to) => {
            const { setPending } = useCreateModals();
            const pid = to.query.parent_id;
            setPending({
              kind: "location",
              parentId: typeof pid === "string" ? pid : undefined,
            });
            return { path: "/locations", replace: true };
          },
        },
        { path: "locations/:id", component: () => import("../views/LocationDetailView.vue") },
        { path: "locations/:id/edit", component: () => import("../views/LocationFormView.vue"), meta: { requiresAnyPermission: [PERM_LOCATIONS_WRITE] } },
        { path: "items", component: () => import("../views/ItemsListView.vue") },
        {
          path: "items/new",
          meta: { requiresAnyPermission: [PERM_ITEMS_WRITE] },
          redirect: (to) => {
            const { setPending } = useCreateModals();
            const loc = to.query.location_id;
            const qr = to.query.qr;
            setPending({
              kind: "item",
              qrToken: typeof qr === "string" ? qr : undefined,
              locationId: typeof loc === "string" ? loc : undefined,
            });
            return { path: "/items", replace: true };
          },
        },
        { path: "items/:id", component: () => import("../views/ItemDetailView.vue") },
        {
          path: "items/:id/edit",
          meta: { requiresAnyPermission: [PERM_ITEMS_WRITE] },
          redirect: (to) => ({
            path: `/items/${String(to.params.id)}`,
            query: { ...to.query, edit: "1" },
          }),
        },
        { path: "tools", component: () => import("../views/ToolsView.vue"), meta: admin },
        {
          path: "settings",
          component: () => import("../views/SettingsLayout.vue"),
          redirect: "/settings/account",
          children: [
            { path: "account", component: () => import("../views/ProfileView.vue") },
            { path: "appearance", component: () => import("../views/AppearanceSettingsView.vue") },
            { path: "ai", component: () => import("../components/McpSettings.vue") },
            { path: "members", component: () => import("../views/AdminUsersView.vue"), meta: admin },
            { path: "labels", component: () => import("../views/LabelsListView.vue") },
            { path: "members/groups", redirect: "/settings/members?group=new" },
            { path: "members/groups/new", redirect: "/settings/members?group=new" },
            { path: "members/groups/:id/edit", redirect: (to) => `/settings/members?group=${String(to.params.id)}` },
            { path: "labels/:id/edit", redirect: (to) => `/settings/labels?edit=${String(to.params.id)}` },
            { path: "templates/new", redirect: "/settings/templates?edit=new" },
            { path: "templates/:id/edit", redirect: (to) => `/settings/templates?edit=${String(to.params.id)}` },
            { path: "templates", component: () => import("../views/AdminTemplatesView.vue"), meta: admin },
            { path: "general", component: () => import("../views/AdminSettingsView.vue"), meta: admin },
            { path: "data", component: () => import("../components/settings/DataSettings.vue"), meta: admin },
          ],
        },

        // ---- old paths ----
        { path: "search", redirect: keepQuery("/items") },
        { path: "profile", redirect: "/settings/account" },
        { path: "labels", redirect: keepQuery("/settings/labels") },
        {
          path: "labels/new",
          meta: { requiresAnyPermission: [PERM_LABELS_WRITE] },
          redirect: () => {
            const { setPending } = useCreateModals();
            setPending({ kind: "label" });
            return { path: "/settings/labels", replace: true };
          },
        },
        { path: "labels/:id/edit", redirect: (to) => `/settings/labels?edit=${String(to.params.id)}` },
        { path: "admin", redirect: "/settings/members" },
        { path: "admin/users", redirect: "/settings/members" },
        { path: "admin/groups", redirect: "/settings/members" },
        { path: "admin/groups/new", redirect: "/settings/members?group=new" },
        { path: "admin/groups/:id/edit", redirect: (to) => `/settings/members?group=${String(to.params.id)}` },
        { path: "admin/settings", redirect: "/settings/general" },
        { path: "admin/label-generator", redirect: "/tools" },
        { path: "admin/templates", redirect: "/settings/templates" },
        { path: "admin/templates/new", redirect: "/settings/templates?edit=new" },
        { path: "admin/templates/:id/edit", redirect: (to) => `/settings/templates?edit=${String(to.params.id)}` },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});

router.beforeEach(async (to) => {
  const { user, refresh } = useSession();
  if (user.value === undefined) {
    await refresh();
  }
  const needAuth = !to.meta.guestOnly;
  if (needAuth && !user.value) {
    return { path: "/login", query: { next: to.fullPath } };
  }
  if (to.matched.some((r) => r.meta.requiresAdmin) && user.value?.role !== "admin") {
    return { path: "/" };
  }
  if (
    to.matched.some((r) => {
      const req = r.meta.requiresAnyPermission as string[] | undefined;
      return !!req?.length && !canAccessAnyPermission(req);
    })
  ) {
    return { path: "/" };
  }
  if (to.meta.guestOnly && user.value) {
    return { path: "/" };
  }
  return true;
});

export { router };
