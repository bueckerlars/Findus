<div align="center">

# Findus

**Remember where everything lives.**

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue 3](https://img.shields.io/badge/Vue-3-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![SQLite](https://img.shields.io/badge/SQLite-embedded-003B57?logo=sqlite&logoColor=white)](https://www.sqlite.org/)

Findus is a self-hosted home inventory. Items live in nested places (apartment, cellar, shelf, box). Search finds them, QR labels lead you back to them. One Go binary, SQLite, no external services.

[Documentation](docs/README.md) · [Quick start](#quick-start) · [Configuration](#configuration) · [Contributing](#contributing)

<p>
  <img src="docs/screenshots/start-desktop.png" alt="Findus start page on desktop" width="720">
  <img src="docs/screenshots/start-mobile.png" alt="Findus start page on a phone" width="190">
</p>

</div>

---

## Features

**Finding things**
- Search-first start page and a command palette (`⌘K` / `Ctrl K`) that jumps to items, places and actions.
- Items as table or gallery, with filters for place, labels, template, photo and last change, plus sorting.
- Full-text search over names, descriptions and custom fields (SQLite FTS5 with a LIKE fallback).

**Places and items**
- Nested places without depth limit, each with its own icon. A place page groups all items by sub-place.
- Bulk move of items to another place, with undo.
- Templates with typed fields (text, select, required, pattern, number range) and labels with colors.
- Photos and documents per item. Photos are converted to WebP.

**QR labels and printing**
- Every item and place has a QR code that opens its page. On the phone, scan into a target place to file items quickly (camera access needs HTTPS or localhost).
- In Werkzeuge: print directly on a NIIMBOT printer from the browser (Bluetooth or USB, Chrome or Edge, HTTPS or localhost) or generate A4 label sheets as PDF.

**People and access**
- Members with groups and permissions (`items.write`, `labels.write`, `locations.write`) and invite links. Registration mode: open, invite or admin only.
- Light, dark or system theme with accent colors, per user. Configurable sidebar.
- MCP server for AI agents with per-user permission toggles ([MCP](docs/mcp.md)).

**Data**
- Export and import as JSON or CSV, and a ZIP backup (SQLite snapshot plus images) from the admin settings.

---

## Quick start

### Docker Compose

Requires Docker with the Compose plugin (v2).

```bash
cp .env.example .env
docker compose pull
docker compose up -d
```

The port is bound to `127.0.0.1:8080`. For access from other devices, put an HTTPS reverse proxy in front and set `FINDUS_BASE_URL` and `FINDUS_TRUST_PROXY` ([setup](docs/configuration.md#https-and-reverse-proxies)).

Data lives in the named volume `findus_data` (`/data` in the container). `docker compose down` keeps it, `docker compose down -v` deletes it.

### From source

Requires Go 1.26+ and Node.js with npm.

```bash
make build      # builds the frontend, then ./bin/findus
./bin/findus    # listens on :8080, data in ./data
```

For development, `make dev` runs the server with debug logs and hot reload (Air); `make run` starts it with `go run`. More in [Development](docs/development.md).

### First run

The first account becomes the admin and needs a setup token. Without `FINDUS_SETUP_TOKEN`, Findus generates one and writes a one-time link to the log:

```bash
docker compose logs findus | grep setup_token
```

Open the link (`/register?invite=…`) and create the account. Later sign-ups follow the registration mode in the admin settings (default: admin only).

Health check: `GET /healthz` returns `200 ok`.

---

## Configuration

All settings are environment variables. [`.env.example`](.env.example) is a starting point.

| Variable | Default | Description |
|---|---|---|
| `FINDUS_PORT` | `8080` | TCP port |
| `FINDUS_DATA_DIR` | `./data` (`/data` in Docker) | SQLite database and `images/` |
| `FINDUS_BASE_URL` | `http://localhost:8080` | Public URL, embedded in every QR code |
| `FINDUS_JWT_SECRET` | generated | Session signing secret; if empty, stored in `$DATA_DIR/.jwt_secret` |
| `FINDUS_COOKIE_SECURE` | `true` for `https://` base URLs | Secure cookies and HSTS |
| `FINDUS_TRUST_PROXY` | `false` | Read the client IP from `X-Forwarded-For`; only behind a proxy |
| `FINDUS_SETUP_TOKEN` | random, logged | Token for creating the first account |
| `FINDUS_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `FINDUS_LOG_FORMAT` | `text` | `text` or `json` |

If a scanned QR code opens the wrong host, check `FINDUS_BASE_URL` first. Full reference: [Configuration](docs/configuration.md).

---

## Backup and restore

Admins download a ZIP (`findus.db` plus `images/`) from the admin settings or at `/admin/backup.zip`. To restore, stop Findus, extract the ZIP into the data directory and start it again. Details: [Backup and restore](docs/backup-restore.md).

---

## Documentation

| Page | Contents |
|---|---|
| [Architecture](docs/architecture.md) | Go layers, Vue SPA, SQLite, security model |
| [Configuration](docs/configuration.md) | Environment variables, HTTPS, reverse proxies |
| [Development](docs/development.md) | Toolchain, Makefile targets, tests |
| [Routes](docs/routes.md) | HTTP API |
| [MCP](docs/mcp.md) | Connecting AI agents |
| [Backup and restore](docs/backup-restore.md) | Backup contents and restore |
| [Redesign notes](docs/redesign/IMPLEMENTATION.md) | Design system, theme, navigation, shell |

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT, see [LICENSE](LICENSE).
