# Website screenshots

The screenshots of the website (`site/public/screenshots/<lang>/<name>.jpg`, names and contents listed in
[`shots.json`](shots.json)) are taken from the **real app**: the real backend and frontend, built from this
repository, on a fresh database, connected to a fake Jellyfin server that serves a demo catalogue and a year of
generated viewing history. Nothing here is shipped with Jellystics.

## Run it

Needs Go, Node ≥ 22.21, pnpm, Playwright with Chromium (`require('playwright')` must resolve, e.g. a global
install), and a PostgreSQL server where a superuser can create databases.

```bash
cd site/tools/screenshots
pnpm install                       # pg, sharp
node fetch-media.mjs               # artwork from Wikimedia Commons (needs network, see below)
PGPORT=5432 node run.mjs           # build, seed, capture en / fr / es → site/public/screenshots/
```

`run.mjs` options:

| Option | |
| --- | --- |
| `--no-build` | reuse the previous build (`.work/web`, `.work/jellystics`) |
| `--only=overview,live` | only these shots |
| `--lang=fr` | only these languages |
| `--serve` | seed and keep everything running instead of capturing: <http://127.0.0.1:3300> (log in as `Alice`, any password), « My statistics » at <http://127.0.0.1:8096/Jellystics/Me/> |
| `--version=1.7.0` | version shown in Settings → About |

Environment: `PGHOST` (localhost), `PGPORT` (55432), `PGUSER` (postgres), `PGPASSWORD`; `APP_PORT` (3300, the setup
screen uses APP_PORT + 1), `JF_PORT` (8096); `DEMO_TZ`; `SHOTS_OUT` to write the images elsewhere. The databases
`jellystics_demo` and `jellystics_demo_setup` are dropped and recreated on every run.

With `--serve` running, `node capture.mjs --tz=<zone> [--only=…] [--lang=…]` retakes shots without seeding again
(the zone is printed by `run.mjs`).

## How it works

1. **Build** — the frontend twice (dashboard + « My statistics » page, `vite build --mode me`) into `.work/web`,
   then the backend from a copy of `backend/` with that build embedded (`internal/assets/web`), exactly like the
   Docker image. The repository is not modified.
2. **Fake Jellyfin** ([`fake-jellyfin.mjs`](fake-jellyfin.mjs)) — users, libraries and items (the backend runs its
   real full sync against it), images, live sessions (`/Sessions`), and the Jellystics plugin API: the generated
   plays, library events, played / favourite marks and logins are served by `/Jellystics/Plays`… so the backend
   ingests them through its plugin sync, as on a real server. The plugin link (`POST /Jellystics/Link`) gives it the
   relay secret, so the plugin cards are healthy and `/Jellystics/Me/` serves the real « My statistics » page with
   its API relayed to the backend.
3. **Demo data** ([`media.json`](media.json), [`lib/catalog.mjs`](lib/catalog.mjs),
   [`lib/generate.mjs`](lib/generate.mjs)) — a deterministic year of history for 8 users with their own habits:
   evenings and weekends, a child after school and on Wednesdays, music while working, a student and a grandfather
   watching remotely, trips, holidays, seasons; series binges with resume points, films in two sittings, sampled
   and abandoned films, rewatches, pauses, intro skips, skipped tracks. Clients (Jellyfin Web, Android TV, webOS,
   Swiftfin, Findroid, Infuse, Kodi, Roku, Finamp, Feishin…) direct play, remux or transcode according to their
   capabilities and the source file (HEVC, HDR, DTS / TrueHD, PGS subtitles, remote bitrate limit). Remote
   addresses are documentation ranges (198.51.100.x, 203.0.113.x, 192.0.2.x), geolocated through `ip_geo_cache`.
   This evening is scripted so the Live page and the top of the history look like a busy evening.
4. **Extras** (`run.mjs`) — task schedules and a month of task runs, two backups, Discord webhooks, API keys.
5. **Capture** ([`capture.mjs`](capture.mjs)) — Playwright, 1440×900 at 1×, JPEG 85, dark theme (`overview-light`
   in light), iPhone 14 profile for the `*-mobile` shots, UI language through `i18nextLng` (dashboard) and
   `<userId>-language` (« My statistics », signed in to Jellyfin as Léa). Each page waits for the network, the
   skeletons and the images. The loopback addresses of the demo are shown as LAN addresses (display only).

The time zone is chosen so that it is evening when the pipeline runs (the Live page then shows an evening at
home); force one with `DEMO_TZ=Europe/Paris`.

## Artwork and licences

Only works that can be published: public-domain films, TV series and cartoons, public-domain compositions with
public-domain paintings as covers, and the Creative Commons open movies of the Blender Foundation. No poster of a
copyrighted film.

[`fetch-media.mjs`](fetch-media.mjs) searches Wikimedia Commons for each entry of `media.json` (`image.query`, or
an exact reviewed `image.file`), reads each candidate's licence and author from the Commons API and keeps only
public domain, CC0, CC BY and CC BY-SA files. It writes small resized copies to `media/` (posters 400×600, covers
and portraits 400×400, committed with their credits), `media/credits.json` and [`CREDITS.md`](CREDITS.md), the
attribution the website shows. Without network access it stops with a message and the screenshots use generated
typographic placeholders (`.work/images/`) instead.

Every entry is pinned to a reviewed file (`image.file`): original posters, lobby cards and title cards of the
public-domain films, the official posters of the open movies, press photos or stills of the series, portraits of
the composers and public-domain paintings or real record covers for the albums — never an AI picture, a
streaming-service banner, fan art or a DVD box. Optional keys of `image`: `crop` (`[left, top, width, height]`,
fractions of the original, applied first), `position` (sharp gravity of the cover crop: `north`, `east`,
`centre`…, default `attention`) and `fit: "contain"` (the whole picture on a blurred copy of itself, for a
landscape title card). After changing them, `node fetch-media.mjs --force --only=<key>` redoes that image from
the copy kept in `.work/commons/` without downloading it again. `node fetch-media.mjs --dry` lists the files.

`commons.wikimedia.org` must be reachable, and `upload.wikimedia.org` as a fallback (behind a proxy, the script
re-runs itself with `NODE_USE_ENV_PROXY=1`). Images are scaled by Commons (`thumb.php`) to about the size needed
rather than downloaded in full, the licence metadata of the pinned files is read 40 at a time, and 429 responses
are retried after the delay Wikimedia asks for (`Retry-After`).
