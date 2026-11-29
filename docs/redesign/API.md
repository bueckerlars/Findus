# Backend endpoints for the redesign

New or changed endpoints. Field names are exactly what the JSON uses (casing is mixed for compatibility).

## GET /api/items
Optional query params: `q` (full text, same engine as /api/search, top 200 hits), `location_id` + `recursive=1`, `label` (repeatable, matches any), `template`, `has_photo=1|0`, `updated_since=<RFC3339 | days>` (items updated at or after; `7` = last 7 days), `sort=name|updated|created|id`, `order=asc|desc`, `limit` (default 100, max 500), `offset`. Bad values return 400.

```json
{"items":[{"ID":"","Name":"","Description":"","LocationID":"","TemplateType":"","PhotoPath":"","QRToken":"","CreatedAt":"","UpdatedAt":"",
  "location_name":"Home / Shelf / Box",
  "location_path":[{"ID":"","Name":"Home"}],
  "labels":[{"id":"","name":"","color":"#f00"}],
  "template_name":"Standard",
  "has_photo":true}],
 "total":42,"limit":100,"offset":0}
```
Without params only 100 items come back: always page with `limit`/`offset` or pass `limit=500`.

## Item counts
`GET /api/locations` → `tree[]` nodes `{ID, Name, Icon, children[], item_count, item_count_recursive}` (direct items; including all descendants).
`GET /api/labels` → `label_rows[]` rows gain `item_count` (items carrying the label).
`GET /api/home` → `home_locations[]` entries gain `item_count` (including sub-locations) next to `sub_location_count`.
Location icons: optional `icon` (key from `domain.LocationIcons`, mirrored in `frontend/src/utils/placeIcons.ts`; empty or `place` = default) on `POST /api/locations` and `POST /api/locations/{id}` (an update without `icon` keeps the stored one; `""` resets it); an unknown key gives `400`. Returned as `Icon` on location objects (detail, children, edit, `home_locations[].Icon`, tree nodes) and on `location_path[]` entries. Included in JSON and CSV (`locations.csv` column `icon`, optional on import) backups; migration `00013_location_icon.sql`.
The frontend refetches the sidebar counts after any non-GET to `/api/items|locations|labels` (`inventoryVersion` in `api.ts`).

## GET /api/auth/invite?token= (public)
`{"valid":false}` for unknown, used, expired or revoked tokens. Otherwise `{"valid":true,"inviter":"lars","role":"user","expires_at":"…"}`. Rate limited per IP (60 per hour).

## POST /api/admin/invites
`{role, ttl_hours, group_ids?}`. `group_ids` are applied to the new account when the invite is used (groups deleted meanwhile are skipped); unknown ids give 400. `GET /api/admin/users` → `invites[]` carries `group_ids`.

## POST /api/admin/users/{id}/delete (admin)
Removes the account, its sessions, invites it created, group links and MCP access. Items, locations and labels are not owned per user and stay. `409` when deleting yourself or the last admin, `404` for an unknown id.

## POST /api/items/move (items.write)
Request `{"item_ids":["…"],"location_id":"…"}` (1 to 500 ids). Response `{"moved":2,"failures":[{"item_id":"…","error":"not found"}]}`. Unknown location returns 400 and moves nothing.

## GET /api/command-search?q=
`{"items":[{"id","name","location_name"}],"locations":[{"id","name","icon","path","item_count"}]}`. Up to 5 locations; `item_count` counts direct items.

## Invites
`POST /api/admin/invites/{id}/revoke` (admin): 200, 404 unknown, 409 already used or revoked.
`GET /api/admin/users` → `invites[]` with `ID, Token, CreatedBy, Role, ExpiresAt, UsedAt, RevokedAt, CreatedAt, status` where `status` is `open|used|expired|revoked`.

## Existing endpoints worth knowing
- `GET /api/home`: user, counts, `recent_items` (10), `home_locations` (root locations with sub_location_count), `all_labels`.
- `GET /api/locations` (tree), `GET /api/locations/{id}` (direct children + direct items). For a location page grouped by sub-location use `GET /api/items?location_id=…&recursive=1&limit=500` and group by `LocationID`.
- `POST /api/items/{id}/move {location_id}` single move. `GET /api/qr/{token}` resolves a scanned code.
- Labels: `GET /api/labels`, `POST /api/labels`, `POST /api/labels/{id}`, `POST /api/labels/{id}/delete`; body `{name,color,default_template_type}`.
- Templates (admin): `/api/admin/templates…`, fields `key,label,widget(text|select),required,placeholder,pattern,min_int,max_int,max_len,options[{value,label}]`, saved as `fields_json` string.
- Users/groups (admin): `/api/admin/users` (+ `/{id}/role`, `/{id}/active`, `/{id}/groups`), `/api/admin/groups…`, `POST /api/admin/invites {role, ttl_hours}`. Permissions: `items.write`, `labels.write`, `locations.write`.
- Settings (admin): `/api/admin/settings/registration {mode}`, `/api/admin/settings/item-ids {prefix,width}`, `GET /api/admin/inventory-export?format=json|csv`, `POST /api/admin/inventory-import`, `GET /admin/backup.zip`.
- Labels printing (admin): `POST /api/admin/labels/generate {from,to,…layout}` (A4 PDF, max 400), `POST /api/admin/labels/items {from,to}` (data for Niimbot), `POST /api/admin/labels/generate-locations {location_ids[],layout}`. Niimbot printing itself is client side (utils/niimbot.ts, NiimbotPrintModal.vue).
- MCP: `GET /api/mcp`, `POST /api/mcp/token`, `POST /api/mcp/scopes {scopes}`, `POST /api/mcp/revoke`.
- Profile: `GET /api/profile`, `POST /api/profile` (username, email, avatar, remove_avatar, current_password, new_password), `PATCH /api/profile/theme`.
