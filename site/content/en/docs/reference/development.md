---
title: Development
description: Run Jellystics from the source, run the tests, build the image, work on the plugin and on this website.
---

Jellystics is a Go server with an embedded React dashboard, in one repository:
[Jellystics/Jellystics](https://github.com/Jellystics/Jellystics). The plugin lives in its own repository.

| Folder | Content |
|---|---|
| `backend/` | Go API (Gin, GORM, PostgreSQL), the tracker, the plugin sync, the scheduler, the Socket.IO hub, the SQL migrations. |
| `frontend/` | React 19 + TypeScript dashboard (Vite, React Router, TanStack Query), and the "My statistics" app served to the plugin. |
| `site/` | This website. |
| `design/` | The visual design reference (`jellystics-design.html`, open it in a browser). |

## Requirements

- **Go** (the version of `backend/go.mod`),
- **Node** with **pnpm**,
- **Docker**, for PostgreSQL,
- **[Task](https://taskfile.dev)**, the task runner used by the repository.

A Nix flake (`flake.nix`) provides Node, pnpm and Task: `nix develop`.

## Run it locally

::: steps
### Create the environment file
```bash
task setup
```
It copies `backend/.env.example` to `backend/.env`. Edit it: `JWT_SECRET`, the database, `TZ`, and optionally
`JF_HOST` / `JF_API_KEY` to point to a Jellyfin server.

### Install the frontend dependencies
```bash
task install
```

### Start PostgreSQL
```bash
task db
```
It starts the `jellystics-db` container of `docker-compose.yml` and waits until it is ready. The database can run on
any port: set `POSTGRES_PORT` in `backend/.env`.

### Start the backend
```bash
task backend
```
The Go API listens on `:3000`. Migrations run at start-up. The version shown in **Settings → About** is the latest
git tag.

### Start the frontend
In another terminal:

```bash
task frontend
```
Vite serves the dashboard on `http://localhost:3001` with hot reload, and proxies `/api`, `/auth`, `/sync`,
`/backup`, `/logs`, `/webhooks`, `/proxy`, `/push`, `/sessions` and the WebSocket `/socket.io` to the backend on
`:3000`.
:::

`task --list` shows every task (`db:stop`, `db:logs`, `backend:build`, `backend:tidy`, `clean`, …).

## Tests and checks

```bash
cd frontend
pnpm test        # unit tests (Vitest)
pnpm test:e2e    # end-to-end tests (Playwright), against mocked API responses
pnpm lint        # ESLint, no warnings allowed
pnpm build       # type check + production build of the dashboard and of the "My statistics" app

cd ../backend
go test ./...    # needs a running PostgreSQL
```

The backend integration tests create a throwaway database on the PostgreSQL of `POSTGRES_IP` / `POSTGRES_PORT` /
`POSTGRES_USER` / `POSTGRES_PASSWORD`, run every migration on it and drop it at the end. Without a reachable
PostgreSQL, they are skipped.

## Build

```bash
task build                   # frontend + Go binary with the dashboard embedded, in dist/jellystics
docker build -t jellystics .  # the Docker image
```

The Docker build has three stages: the frontend (Node), the Go binary with the frontend embedded (`CGO_ENABLED=0`),
and a small Debian runtime. Pass `--build-arg APP_VERSION=1.7.0` to set the version shown in **Settings → About**.

## Database migrations

Migrations are plain SQL files in `backend/internal/migrations/sql/`, numbered (`020_….up.sql` and
`020_….down.sql`). They are embedded in the binary and applied at start-up. Add a new pair with the next number;
never edit a migration that was released.

## Releases

Releases are built by GitHub Actions from tags:

| Tag | Workflow | Image tags |
|---|---|---|
| `v1.7.0` | `release.yml` | `ghcr.io/jellystics/jellystics:v1.7.0` and `:latest` |
| `v1.8.0-beta.1`, `v1.8.0-rc.1` | `beta-release.yml` | the exact tag and `:beta` |

Images are built for `linux/amd64` and `linux/arm64`.

## The plugin

Repository: [Jellystics/jellystics-plugin-playbackreporting](https://github.com/Jellystics/jellystics-plugin-playbackreporting).
It is a .NET plugin for Jellyfin 10.11. Its repository has its own dev shell, Taskfile and a development Jellyfin in
Docker; see its README. How the plugin talks to Jellystics is described in [plugin API](/docs/plugin/api).

## This website

The website is in `site/`: a small static site generator (`build.mjs`), no documentation framework.

```bash
cd site
pnpm install
pnpm dev      # build, watch and serve on http://localhost:4173/jellystics/
pnpm build    # write the site to dist/
```

| Path | Content |
|---|---|
| `content/<lang>/nav.json` | Sections and page order of the documentation. |
| `content/<lang>/docs/<section>/<page>.md` | One page. English is the reference; a page missing in French or Spanish falls back to English. |
| `content/<lang>/strings.json` | Interface strings and landing page text. |
| `src/` | Templates, styles and browser scripts. |
| `public/` | Static files: logo, screenshots, images. |
| `tools/screenshots/` | The demo data and the script that takes the screenshots. |

`site/README.md` documents the page format: frontmatter, callouts, steps, tabs, cards, screenshots and links. Every
page also exists as Markdown (`<page>.md`), and the build writes `llms.txt` and `llms-full.txt` for LLMs.

## Contributing

- The dashboard is translated in English, French and Spanish: a new label goes in the three
  `frontend/public/locales/<lang>/translation.json` files.
- Run the checks above before opening a pull request.

## Next steps

::: cards
- [HTTP API](/docs/reference/http-api) The routes of the server.
- [How it works](/docs/getting-started/how-it-works) The architecture in one page.
:::
