# Routes

HTTP API reference for Findus. All routes follow Go 1.22+ `net/http` `ServeMux` pattern syntax. For exact registration order, see `backend/internal/transport/http/`.

---

## Public routes (no session required)

| Method | Path | Description |
|---|---|---|
| `GET` | `/healthz` | Liveness check — returns `200 ok` |
| `GET` | `/api/bootstrap` | Registration flags consumed by the login/register screen |
| `POST` | `/api/auth/login` | JSON body `{username, password}` — sets session cookie on success |
| `GET` | `/api/auth/invite?token=` | Public. `{valid:false}` for unknown, used, expired or revoked tokens; otherwise `{valid:true, inviter, role, expires_at}`. Rate limited per IP |
| `POST` | `/api/auth/register` | JSON body `{username, password}` — creates an account (subject to registration mode) |

---

## Static / SPA routes

| Method | Path | Description |
|---|---|---|
| `GET` | `/assets/*` | Hashed JS, CSS, and font files from the embedded `frontend/dist/assets/` tree — served with long cache headers |
| `GET` | `/{path...}` | SPA shell — returns `dist/index.html` for any path not matched by a more specific route, enabling client-side navigation via Vue Router |

---

## Authenticated routes (`/api/*`)

All routes below require a valid session cookie. The Vue app calls these with `fetch(..., { credentials: "same-origin" })`.

**CSRF:** Mutating requests (`POST`, `PUT`, `PATCH`, `DELETE`) must include the `X-CSRF-Token` header with the value of the `findus_csrf` cookie (`__Host-findus_csrf` with secure cookies). Form fields are not accepted. Requests without this header are rejected with `403`.

### User & session

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/me` | Current user info — `401` if not authenticated (used by router guards) |
| `POST` | `/api/auth/logout` | Ends all sessions of the user and clears the cookie |
| `GET` | `/api/profile` | Current user's profile |
| `POST` | `/api/profile` | Update profile — `multipart/form-data` (supports avatar upload) |

### Home

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/home` | Dashboard data (recent items, location summary); each `home_locations[]` entry has `sub_location_count` and `item_count` (including sub-locations) |

### Locations

| Method | Path | Notes |
|---|---|---|
| `GET` | `/api/locations` | `{tree}`: nested nodes `{ID, Name, Icon, children, item_count, item_count_recursive}` (direct items, and including all sub-locations) |
| `GET` | `/api/locations/{id}` | Location detail with nested children and items |
| `POST` | `/api/locations` | Create location (`name`, `description`, `parent_id`, optional `icon` key; unknown key is 400) — **admin only** |
| `POST` | `/api/locations/{id}` | Update location (same body; omitted `icon` keeps the stored icon, `""` resets it) — **admin only** |
| `DELETE` | `/api/locations/{id}` | Delete location — **admin only** |

### Items

| Method | Path | Notes |
|---|---|---|
| `GET` | `/api/items` | Filtered, sorted, paged list — see below |
| `GET` | `/api/items/{id}` | Item detail |
| `POST` | `/api/items` | Create item — `multipart/form-data` (photos + template fields) — `items.write` |
| `POST` | `/api/items/{id}` | Update item — `multipart/form-data`; template fields as named fields like on create (only checked when at least one is sent) — `items.write` |
| `POST` | `/api/items/move` | Bulk move — see below — `items.write` |
| `POST` | `/api/items/{id}/move` | Move one item `{location_id}` — `items.write` |
| `POST` | `/api/items/{id}/delete` | Delete item — `items.write` |
| `GET` | `/api/items/new/fields` | Template field metadata — `?template_type=` query param |

**`GET /api/items`** query parameters (all optional):

| Param | Meaning |
|---|---|
| `q` | Full-text search, same engine as `/api/search` (at most the 200 best hits are considered) |
| `location_id` | Only items in this location; with `recursive=1` also in all descendant locations |
| `label` | Label id, repeatable (`?label=a&label=b`). An item matches if it has **any** of them |
| `template` | Template type id |
| `has_photo` | `1` only items with a photo, `0` only items without |
| `updated_since` | Only items updated at or after this instant: RFC3339 (`2026-11-01T00:00:00Z`) or a whole number of days back from now (`7`) |
| `sort` | `name` (default, case-insensitive), `updated`, `created`, `id` |
| `order` | `asc` (default) or `desc` |
| `limit` | Default 100, max 500 |
| `offset` | Default 0 |

Invalid `sort`, `order`, `has_photo`, `updated_since`, `limit` or `offset` give `400`. Response:

```json
{
  "items": [{
    "ID": "...", "Name": "...", "Description": "...", "LocationID": "...", "TemplateType": "standard",
    "PhotoPath": null, "CreatedAt": "...", "UpdatedAt": "...",
    "location_name": "Home / Shelf / Box",
    "location_path": [{"ID": "...", "Name": "Home"}],
    "labels": [{"id": "...", "name": "red", "color": "#f00"}],
    "template_name": "Standard",
    "has_photo": false
  }],
  "total": 42, "limit": 100, "offset": 0
}
```

`total` counts all matches ignoring `limit`/`offset`. The item fields (`ID`, `Name`, ...) are the same as before; the rest was added. `location_path` is root first, like `location_path` in `GET /api/items/{id}`.

**`POST /api/items/move`** body `{"item_ids": ["..."], "location_id": "..."}` (1 to 500 ids). All moves run in one transaction. Response `{"moved": 2, "failures": [{"item_id": "...", "error": "not found"}]}`. An unknown or missing `location_id`, or an empty/oversized id list, gives `400` and moves nothing.

### Search

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/search` | Full-text search — `?q=` query param, returns matched items and locations |
| `GET` | `/api/command-search` | Command palette results — `?q=` param. Returns `{"items":[{id,name,location_name}], "locations":[{id,name,icon,path,item_count}]}` (up to 12 items and 5 locations; locations match by name, `path` is `"A / B / C"`, `item_count` counts items directly in it). Empty query: both arrays empty |

### Labels

| Method | Path | Notes |
|---|---|---|
| `GET` | `/api/labels` | `{label_rows}`: each row `{label, chip_href, default_template_title?, item_count}` (`item_count` = items carrying the label) |
| `GET` | `/api/labels/{id}` | Label detail |
| `POST` | `/api/labels` | Create label — **admin only** |
| `POST` | `/api/labels/{id}` | Update label — **admin only** |
| `DELETE` | `/api/labels/{id}` | Delete label — **admin only** |

---

## Authenticated binary / non-JSON routes

| Method | Path | Description |
|---|---|---|
| `GET` | `/q/{token}` | Resolve a QR token — redirects to the matching location or item page; for a printed item label without an item, to `/items/new?qr={token}` to create it |
| `GET` | `/items/{id}/photo` | Item photo (WebP image) |
| `GET` | `/items/{id}/qr.png` | Item QR code as PNG; `?px=1` gives one pixel per module (label printers) |
| `GET` | `/locations/{id}/qr.png` | Location QR code as PNG; same `?px=1` option |
| `POST` | `/api/admin/labels/items` | Pre-print item labels `{from, to}` for NIIMBOT batch printing; reserves the same QR tokens as the PDF — **admin only** |
| `GET` | `/profile/photo` | Current user's avatar |

---

## Admin-only routes

| Method | Path | Description |
|---|---|---|
| `GET` | `/admin/backup.zip` | Download full backup archive (see [Backup & Restore](backup-restore.md)) |
| `GET` | `/api/admin/users` | `{users, invites, registration_mode}`. Each invite has `ID`, `Token` (for building the invite link; admins only), `CreatedBy`, `Role`, `ExpiresAt`, `UsedAt`, `RevokedAt`, `CreatedAt` and `status`: `open`, `used`, `expired` or `revoked` |
| `POST` | `/api/admin/users` | Create a user |
| `POST` | `/api/admin/users/{id}/delete` | Delete a user with their sessions, invites, group links and MCP access; items, locations and labels stay. `409` for yourself or the last admin, `404` if unknown |
| `POST` | `/api/admin/invites` | Generate an invite `{role, ttl_hours, group_ids?}`; the groups are applied to the account that uses it (`400` for unknown groups). Listed invites carry `group_ids` |
| `POST` | `/api/admin/invites/{id}/revoke` | Revoke an open invite — `404` if unknown, `409` if already used or revoked |
| `GET` | `/api/admin/settings` | Get registration mode and other settings |
| `POST` | `/api/admin/settings` | Update settings |
| `GET` | `/api/admin/templates` | List item templates |
| `POST` | `/api/admin/templates` | Create template |
| `POST` | `/api/admin/templates/{id}` | Update template |
| `DELETE` | `/api/admin/templates/{id}` | Delete template |

---

## MCP

| Method | Path | Description |
|---|---|---|
| `POST` | `/mcp` | MCP endpoint (Streamable HTTP) — `X-API-Key` or `Authorization: Bearer` header only, no session or CSRF (see [MCP](mcp.md)) |
| `GET` | `/api/mcp` | Current user's MCP settings (session) |
| `POST` | `/api/mcp/token` | Create or replace the token — returned once |
| `POST` | `/api/mcp/scopes` | JSON body `{scopes}` — set the permission toggles |
| `POST` | `/api/mcp/revoke` | Delete the token and toggles |

---

## Error responses

All JSON endpoints return errors in the form:

```json
{ "error": "human-readable message" }
```

Common status codes:

| Code | Meaning |
|---|---|
| `400` | Invalid request body or query parameter |
| `401` | Not authenticated — session cookie missing or expired |
| `403` | Authenticated but not authorized (wrong role, or missing CSRF token) |
| `404` | Resource not found |
| `500` | Internal server error (details in server logs) |
