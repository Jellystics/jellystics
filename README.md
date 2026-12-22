# Jellystics

A modern and lightweight statistics tracker for your [Jellyfin](https://jellyfin.org) server.

<img width="3478" height="2048" alt="image" src="https://github.com/user-attachments/assets/63c06d8f-23a4-412a-83b7-a08fcf0245d2" />

<img width="3478" height="2048" alt="image" src="https://github.com/user-attachments/assets/d75bf2fc-1c79-40b1-aeef-3b2f9b976d7d" />

<img width="3478" height="2048" alt="image" src="https://github.com/user-attachments/assets/2c817106-a2e8-47e0-a9fe-e70236e15be8" />

---

## Features

- **Accurate playback tracking** — the tracker polls Jellyfin `/Sessions` every 5 s and accumulates real watched time (pauses excluded)
- **Clicks vs views** — every play start is a click, a view needs at least 30 s watched; replays are detected
- **Playback quality details** — audio and subtitle language, transcode reasons, bitrate, hardware acceleration, video range, pause count
- **Local vs remote** — playback origin with an IP geolocation cache
- **Overview, history and calendar** — period picker with comparison, history table and calendar view
- **Per-user statistics and recaps** — plays, hours, genres, clients, completion rate, and a recap page per user and period
- **Library and media pages** — libraries, movies, series, episodes, artists and albums (with a track side panel)
- **Real-time sessions** — live view of active playback sessions
- **Insights and discovery** — time patterns, heatmaps, binge detection (3+ episodes in a day), unwatched content
- **Webhooks** — Discord notifications for tasks, backups and API keys
- **Push notifications** — on your phone when a playback starts or stops
- **Backup & restore** — one-click database backups with restore support
- **Prometheus metrics** — full `/metrics` endpoint for Grafana integration
- **Import** — import history from the Jellyfin Playback Reporting plugin
- **Jellyfin-backed login** — sessions follow the Jellyfin token lifetime, are revalidated against Jellyfin, and logout revokes them

---

## Quick Start

**1. Copy the compose file**

```yaml
services:
  jellystics-db:
    image: postgres:18.7
    shm_size: '1gb'
    container_name: jellystics-db
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: mypassword
      POSTGRES_DB: jellystics
    volumes:
      - postgres-data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready --dbname=postgres --username=postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    container_name: jellystics
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: mypassword
      POSTGRES_IP: jellystics-db
      POSTGRES_PORT: 5432
      JWT_SECRET: "change-me-to-a-random-secret"
      TZ: Europe/Paris
    volumes:
      - jellystics-backup-data:/app/data
    ports:
      - "3000:3000"
    depends_on:
      jellystics-db:
        condition: service_healthy

volumes:
  postgres-data:
  jellystics-backup-data:
```

**2. Start**

```bash
docker compose up -d
```

**3. Open** `http://localhost:3000` and follow the setup wizard to connect your Jellyfin server.

---

## Environment Variables

| Variable | Required | Default | Description |
|---|---|---|---|
| `JWT_SECRET` | **Yes** | — | Secret key for session tokens. Use a long random string. |
| `POSTGRES_IP` | No | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | No | `5432` | PostgreSQL port |
| `POSTGRES_USER` | No | `postgres` | PostgreSQL user |
| `POSTGRES_PASSWORD` | No | — | PostgreSQL password |
| `POSTGRES_DB` | No | `jellystics` | PostgreSQL database name |
| `DATABASE_URL` | No | — | Full connection string (overrides individual `POSTGRES_*` vars) |
| `PORT` | No | `3000` | HTTP port Jellystics listens on |
| `TZ` | No | UTC | Timezone (e.g. `Europe/Paris`) |
| `DISABLE_DASHBOARD` | No | `false` | Set to `true` to serve only the API (no frontend) |
| `METRICS_API_KEY` | No | — | Pre-seeds an API key at startup. Required when `DISABLE_DASHBOARD=true` to authenticate `/metrics`. |
| `JF_HOST` | No | — | Jellyfin server URL (e.g. `http://jellyfin:8096`). Applied at startup only when no Jellyfin server is configured yet; a server set from the setup wizard or the settings is never overwritten. Clearing the server URL in the settings lets `JF_HOST` seed it again at the next restart. |
| `JF_API_KEY` | No | — | Jellyfin API key, used with `JF_HOST` under the same rule (only filled when no key is stored). |
| `JELLYSTICS_PUBLIC_URL` | No | auto-detected | Address of Jellystics as seen from the Jellyfin server, sent to the Jellystics plugin for its "My statistics" page. Set it when the guess (`http://<local IP used to reach Jellyfin>:<PORT>`) is wrong, for example in Docker or behind a reverse proxy. |
| `JS_GEOLITE_ACCOUNT_ID` | No | — | MaxMind GeoLite account id. With the license key, remote IPs are located (country and city). |
| `JS_GEOLITE_LICENSE_KEY` | No | — | MaxMind GeoLite license key. |
| `JELLYSTICS_TRUSTED_PROXIES` | No | — | Comma-separated IPs or CIDRs of your reverse proxies (e.g. `172.18.0.0/16`). Jellystics reads the client IP from `X-Forwarded-For` only when the request comes from one of them. Used by the login throttle. An invalid value trusts nobody and is logged. |

### Docker Secrets

All variables support the `FILE__` prefix to load values from a file (useful with Docker Secrets):

```yaml
environment:
  FILE__JWT_SECRET: /run/secrets/jwt_secret
  FILE__POSTGRES_PASSWORD: /run/secrets/db_password
```

---

## Updating

```bash
docker compose pull
docker compose up -d
```

Migrations run automatically on startup — no manual steps required.

Coming from 1.8.0 or earlier, check these first:

- **The container no longer runs as root.** It runs as uid `10001` and takes ownership of `/app/data` (volume or bind mount) at the first start. Files Jellystics reads, such as database TLS certificates, must be readable by that uid. Setups using `user:` / `--user` are unchanged.
- **Empty `POSTGRES_PASSWORD`:** Jellystics used to ignore `POSTGRES_DB` and use the database named after `POSTGRES_USER` (usually `postgres`). Set `POSTGRES_DB=postgres` to keep your data.
- **PostgreSQL 18.7** replaces 18.1 in the compose file (a minor release: change the tag, the data is kept).
- The repository's `docker-compose.yml` publishes PostgreSQL on `127.0.0.1` only.

---

## Grafana

Jellystics exposes a Prometheus-compatible `/metrics` endpoint secured by API key.

**1. Create an API key** — Settings → API Keys in the Jellystics dashboard.

**2. Add a scrape config** to Prometheus:

```yaml
scrape_configs:
  - job_name: jellystics
    static_configs:
      - targets: ['your-jellystics-host:3000']
    authorization:
      credentials: YOUR_API_KEY
    scrape_interval: 60s
```

**3. Import the dashboard** from [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) — 51 panels covering views and watch time over time, users, libraries, playback quality and transcoding, time patterns, library inventory and exporter health. It needs Grafana 11.5 or newer.

---

## Reverse Proxy

Jellystics runs on port `3000`. Example Nginx config:

```nginx
location / {
    proxy_pass http://localhost:3000;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

The `Upgrade` / `Connection` headers are required for WebSocket support (live sessions page).

Behind a reverse proxy, also set `JELLYSTICS_TRUSTED_PROXIES` to the proxy address. Without it every client appears to come from the proxy, so the login throttle (10 failures per user and IP, 50 per IP, 50 per user, over 5 minutes, then `429`) counts them all together.

---

## Webhooks

Webhooks fire when a task starts, completes or fails, when a backup is done, and when an API key is created or deleted (playback events are sent as push notifications, not webhooks). The dashboard creates Discord webhooks only. For another target, such as Home Assistant or ntfy, create the webhook through the API (`POST /webhooks/`) with its own `method`, `headers` and `payload`; the payload is a fixed JSON object, sent instead of the Discord message.

Webhook URLs must be `http://` or `https://`. Link-local and cloud metadata addresses (`169.254.0.0/16`, `fe80::/10`, `fd00:ec2::254`, `100.100.100.200`, `metadata.google.internal`) are refused, when the webhook is saved and again when it is sent, redirects included. Addresses on your own network (`192.168.x.x`, `localhost`, ...) stay allowed. `Test` reports the real answer of the target: a `4xx` or `5xx` from it is shown as an error.

## Backup & restore

A restore is all or nothing: the file is validated first, then written in one transaction, so an invalid file leaves the database untouched. Backups include archived items, the music catalog, `jf_item_info` and the plugin events, and are written with `"version": 2`; older backups and Jellystat exports can still be restored. NUL bytes in text are removed on restore, like on every other write.

Uploaded backups are listed with the others and can be restored, downloaded or deleted. Tables excluded through `/api/setExcludedBackupTable` are left out of new backups.

## Tracking, tasks and logs

Untracked users and libraries (Settings → Configuration) are honoured by every source of plays: the tracker, the Jellystics plugin, the Playback Reporting sync and TSV imports. History already recorded is not touched, and a restore is not filtered.

Task log entries older than the log retention (Settings → Backup, 30 days by default) are deleted once a day. Only one task runs at a time: a manual run is refused while another is in progress, scheduled runs wait their turn.

---

## Stack

- **Backend** — Go, Gin, GORM, PostgreSQL
- **Frontend** — React 19, TypeScript, Vite, React Router 7, TanStack Query and Table, Radix primitives, CSS Modules with design tokens, custom SVG charts (no MUI)
- **Metrics** — Prometheus client

The visual design reference lives in [`design/jellystics-design.html`](design/jellystics-design.html) — open it directly in a browser.

---

## Pages

| Route | Page |
|---|---|
| `/` | Overview |
| `/live` | Live sessions |
| `/history` | History (table and calendar view) |
| `/libraries`, `/libraries/:id` | Libraries |
| `/movies/:id`, `/series/:id`, `/series/:id/episodes/:episodeId` | Movie, series and episode details |
| `/artists/:id`, `/albums/:id` | Artist and album details (`?track=` opens the track side panel) |
| `/users`, `/users/:id`, `/users/:id/recap/:period` | Users and per-user recap |
| `/insights` | Insights |
| `/discover` | Discover |
| `/playback` | Playback quality |
| `/settings/:section` | Settings |

---

## API v2

Statistics are served under `/api/v2/*`. Endpoints accept `from` / `to` (local dates, `to` exclusive), `compare`, `userId`, `libraryId` and `type`.

---

## Development

Requirements: Go, Node with pnpm, Docker (for PostgreSQL) and [Task](https://taskfile.dev).

```bash
task setup      # create backend/.env from backend/.env.example
task install    # install frontend dependencies
task db         # start PostgreSQL (docker-compose maps 5432)
task backend    # Go API on :3000
task frontend   # Vite dev server on :3001, proxying to the backend on :3000
```

The dev database can run on any port: set `POSTGRES_PORT` in `backend/.env`.

Checks:

```bash
cd frontend
pnpm test        # unit tests (Vitest)
pnpm test:e2e    # end-to-end tests (Playwright)
pnpm lint
pnpm build

cd backend
go test ./...    # needs a running PostgreSQL (see POSTGRES_PORT)
```
