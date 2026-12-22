---
title: HTTP API
description: The HTTP routes of Jellystics, how to authenticate, the common parameters of the statistics API and an example script.
---

The dashboard is a client of the same HTTP API you can call yourself. This page lists the routes of the server,
grouped by purpose, with the authentication each one needs.

::: warning Not a stable public API
These routes are made for the dashboard. They can change between versions. For long-lived integrations, prefer
[Prometheus metrics](/docs/integrations/metrics), which are meant to be stable.
:::

## Authentication

| Kind | How | Used by |
|---|---|---|
| **Public** | Nothing. | Health check, sign-in, posters. |
| **Session** | `Authorization: Bearer <session token>`. The token comes from signing in with a Jellyfin administrator. | Everything the dashboard does. |
| **API key** | `Authorization: Bearer <api key>` (**Settings → API keys**). | `/metrics` only. |
| **Plugin** | `X-Jellystics-Secret` and `X-Jellystics-User` headers, set by the Jellystics plugin. | `/api/me/*` only. |

An API key does **not** open the session routes, and a session token does not open `/metrics`.

### Get a session token for a script

```bash
curl -s -X POST http://jellystics:3000/auth/jellyfin-login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"…","deviceId":"my-script","deviceName":"Stats export script"}'
```

```json
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9…"}
```

- The account must be a Jellyfin administrator (`403 {"error":"Admin access required"}` otherwise).
- Jellyfin lists the session as a device named after `deviceName`. Keep the same `deviceId` from one run to the
  next: signing in again with it replaces the previous token instead of adding a device.
- The token is valid until `POST /auth/logout`, until Jellyfin revokes it, or after 400 days without use. See
  [sign-in and sessions](/docs/administration/sign-in-and-sessions).

### Status codes

| Code | Meaning |
|---|---|
| `400` | A parameter is invalid: `{"error":"invalid from"}`, `{"error":"from must be before to"}`… |
| `401` | No token, or the session is over. Jellystics' own 401s carry the header `X-Jellystics-Auth: invalid`. |
| `403` | Signed in, but not allowed (`admin only`). |
| `404` | Unknown id: `{"error":"not found"}`. |
| `503` | The session could not be checked (database down): `{"error":"session check unavailable, retry later"}`. Retry; the session is kept. |

## Statistics: `/api/v2`

All routes need a **session**. They answer JSON (`history.csv` answers CSV).

### Common parameters

| Parameter | Format | Default | Description |
|---|---|---|---|
| `from` | `YYYY-MM-DD` | 30 days before `to` | First day, included, at local midnight (server time zone). |
| `to` | `YYYY-MM-DD` | tomorrow | Last day, **excluded**. `from=2026-11-01&to=2026-12-01` is the month of November. |
| `compare` | `1`, `true` | off | Adds the previous period of the same number of days, ending at `from`. |
| `userId` | Jellyfin user id | all | Only the plays of this user. |
| `libraryId` | Jellyfin library id | all | Only the plays of this library. |
| `type` | `movie`, `series`, `music` | all | Only one type. `movies`, `tvshows`, `episode` and `audio` are accepted too. |
| `page` | integer ≥ 1 | `1` | Page of a paged list. |
| `pageSize` | integer ≥ 1 | `25` | Rows per page, at most `200`. |
| `sort`, `desc` | see the route | | Sort column and direction of a list. |
| `q` | text | | Text filter of a list. |

- `to` is capped one year in the future, `from` at 1970.
- A range longer than 366 days starts at the first recorded play (so "all time" does not return decades of empty
  days).
- Media pages (movie, series, episode, artist, album, track) use the range and `userId` only.

### Routes

| Group | Route | Description |
|---|---|---|
| Overview | `GET /api/v2/overview` | Tiles, daily series (weekly beyond 400 days), top content, top users, play methods, weekday × hour grid, peak concurrent streams, on this day. |
| | `GET /api/v2/overview/plays` | One point per play, the 5,000 most recent of the range. |
| | `GET /api/v2/overview/libraries-daily` | Views per day (or week) and library. |
| History | `GET /api/v2/history` | Paged plays. Extra filters: `seriesId`, `client`, `device`, `method` (`direct`, `stream`, `transcode`), `views=1` (views only), `q`. `sort`: `startedAt` (default), `watchSeconds`, `completion`; newest first unless `desc=0`. |
| | `GET /api/v2/history.csv` | The same, every row, as CSV. |
| | `GET /api/v2/history/calendar` | `month=YYYY-MM` (default: this month): views and up to 6 titles per day. Ignores `from` / `to`. |
| Search | `GET /api/v2/search` | `q` (100 characters at most): up to 8 titles and 8 users. |
| Media | `GET /api/v2/movies/:id` | Movie page. |
| | `GET /api/v2/movies/:id/sittings` | Sittings to finish the movie. |
| | `GET /api/v2/series/:id` | Series page. |
| | `GET /api/v2/episodes/:id` | Episode page. |
| | `GET /api/v2/artists/:id` | Artist page. |
| | `GET /api/v2/albums/:id` | Album page. |
| | `GET /api/v2/albums/:id/full-listens` | Albums listened to in full. |
| | `GET /api/v2/tracks/:id` | Track side panel. |
| | `GET /api/v2/items/:id/route` | Which page an id belongs to. |
| | `GET /api/v2/items/:id/marks` | "Marked as played" (plugin data). All time. |
| Libraries | `GET /api/v2/libraries` | One card per library. |
| | `GET /api/v2/libraries/:id` | Library card, paged items (`q`; `sort`: `name`, `views`, `viewers`, `watchSeconds`), genres, methods, never watched, time to watch. |
| | `GET /api/v2/libraries/:id/decades` | Decades watched vs catalog. |
| | `GET /api/v2/libraries/:id/growth` | Growth vs consumption. |
| | `GET /api/v2/libraries/:id/first-view-delay` | Delay from addition to first view (plugin data). |
| Users | `GET /api/v2/users` | Every user with their totals. |
| | `GET /api/v2/users/:id` | User page. |
| | `GET /api/v2/users/retention` | Weekly retention. |
| | `GET /api/v2/users/share` | Share of watch time over time. |
| | `GET /api/v2/users/:id/languages` | Original or dubbed. |
| | `GET /api/v2/users/:id/logins` | Logins (plugin data). |
| | `GET /api/v2/concurrency` | `date=YYYY-MM-DD` (default today): sessions of the day and concurrent streams per 15-minute slot. |
| | `GET /api/v2/recap/:userId/:period` | Recap; `period` is `YYYY` or `YYYY-MM`. |
| Insights | `GET /api/v2/insights/completion`, `sessions`, `resumes`, `rewatches`, `genres`, `moments`, `pauses`, `binges`, `rhythm`, `skips` | One route per card of the [Insights page](/docs/dashboard/insights). |
| Discover | `GET /api/v2/discover/unwatched`, `abandoned`, `added`, `storage` | One route per card of the [Discover page](/docs/dashboard/discover). |
| Playback | `GET /api/v2/playback/methods`, `clients`, `quality`, `network` | The [Playback page](/docs/dashboard/playback). |
| Sources | `GET /api/v2/data-quality` | Sources of the plays and details captured. |

### Example

```bash
TOKEN="eyJhbGciOi…"

# November 2026, compared with October
curl -s -H "Authorization: Bearer $TOKEN" \
  "http://jellystics:3000/api/v2/overview?from=2026-11-01&to=2026-12-01&compare=1"

# Every view of one user in 2026, as CSV
curl -s -H "Authorization: Bearer $TOKEN" -o alice-2026.csv \
  "http://jellystics:3000/api/v2/history.csv?from=2026-01-01&to=2027-01-01&userId=<id>&views=1"
```

## Prometheus: `/metrics`

`GET /metrics` with an **API key**. See [Prometheus](/docs/integrations/prometheus) and the
[metrics reference](/docs/integrations/metrics).

## Authentication routes

| Route | Auth | Description |
|---|---|---|
| `GET /auth/isConfigured` | Public | `{"state":0}` before setup, `{"state":1,"jellyfinUrl":…,"timezone":…}` after; `503` when the database is down. Used by the container health check. |
| `POST /auth/check-server` | Public | Pings Jellyfin and returns its name. Before setup it pings the `url` of the body; after, only the configured server. |
| `POST /auth/configSetup` | Public before setup, admin after | Saves the Jellyfin URL and API key (`JF_HOST`, `JF_API_KEY`). |
| `POST /auth/jellyfin-login` | Public | Signs in: `username`, `password`, `deviceId`, `deviceName`. Returns `token`. |
| `GET /auth/session` | Token or cookie | Returns the token (restored from the HttpOnly cookie if the browser lost it) and renews the cookie. |
| `GET /auth/me` | Session | `userId`, `userName`, `isAdmin`. |
| `POST /auth/logout` | Session | Ends the session and revokes its Jellyfin token. `204`. |

## Administration routes

All need a **session**.

| Group | Routes |
|---|---|
| Configuration | `GET /api/getconfig`, `POST /api/setconfig`, `GET /api/TrackedLibraries`, `POST /api/setExcludedLibraries`, `GET /api/UntrackedUsers`, `POST /api/setUntrackedUsers`, `GET /api/CheckForUpdates` (`check_failed: true` when GitHub cannot be reached) |
| API keys | `GET /api/keys`, `POST /api/keys` (`{"name":…}`), `DELETE /api/keys` (`{"key":…}`) |
| Tasks | `GET /api/getTasks`, `POST /api/runTask/:name` (task name, e.g. `Full%20Jellyfin%20Sync`), `GET /api/getTaskSettings`, `POST /api/setTaskSettings` (`taskname`, `cronExpression`, `enabled`) (`409` while a task runs or waits) |
| Sync | `POST /sync/full`, `POST /sync/libraries`, `POST /sync/users`, `GET /sync/status`, `POST /sync/fetchItem`, `POST /sync/importPlaybackBackup` (multipart `file`, Playback Reporting TSV) (`full` and `libraries` answer `409` while a task runs or waits) |
| Plugin (admin) | `GET /api/plugin/status`, `POST /api/plugin/push-history`, `GET /api/plugin/push-history/status`, `POST /api/plugin/resync` |
| Backups | `GET /backup/files`, `GET /backup/files/:name` (download), `GET /backup/beginBackup` (create), `GET /backup/restore/:filename`, `POST /backup/upload` (multipart `file`), `DELETE /backup/files/:name`, `GET /api/getBackupTables`, `POST /api/setExcludedBackupTable` (`{"table": …}`, toggles it) |
| Data | `POST /api/deletePlaybackActivity` (`{"ids":[…]}`), `DELETE /api/item/purge`, `DELETE /api/library/purge`, `DELETE /api/libraryItems/purge` (`{"id":…,"withActivity":true}`) |
| Webhooks | `GET /webhooks/`, `POST /webhooks/`, `GET /webhooks/:id`, `PUT /webhooks/:id`, `DELETE /webhooks/:id`, `POST /webhooks/:id/test`, `GET /webhooks/event-status`, `POST /webhooks/toggle-event/:eventType` |
| Push | `GET /push/vapid-key`, `POST /push/subscribe`, `DELETE /push/subscribe`, `POST /push/test` |
| Logs | `GET /logs/getLogs` (the 50 latest entries) |
| Users | `GET /api/users`, `GET /api/users/:id` |
| Live | `GET /sessions/current` (the Jellyfin sessions) |

::: danger Deleting data
`/api/deletePlaybackActivity` and the `purge` routes delete rows for good. Make a
[backup](/docs/administration/backup-restore) first.
:::

## Live updates: Socket.IO

`/socket.io/` serves Socket.IO 4 (Engine.IO 4, polling then WebSocket). The client sends its session token in the
connection `auth` (`{"token": "…"}`). Events:

| Event | Payload |
|---|---|
| `sessions` | The Jellyfin sessions, every 5 seconds. |
| `TaskLog` | One line of task output. |

## Images: `/proxy`

`GET /proxy/Items/Images/Primary?id=<item id>` (also `Backdrop`, `Thumb`, `Logo`, `Banner`, `Art`, and
`/proxy/Users/Images/Primary`) returns a Jellyfin image through Jellystics. Public, so `<img>` tags work; only image
paths and well-formed ids are accepted. Size parameters (`fillWidth`, `fillHeight`, `maxWidth`, `maxHeight`, `width`,
`height`, `quality`, `tag`, `format`) are passed on.

## My statistics: `/api/me`

Called only by the Jellystics plugin, on behalf of the Jellyfin user, with the plugin headers: `health`, `profile`,
`overview`, `top`, `history`, `types`, `habits`, `devices`, `scatter`. Dashboard sessions are not accepted. See
[plugin API](/docs/plugin/api).

## Next steps

::: cards
- [Development](/docs/reference/development) Run Jellystics from the source.
- [Metrics](/docs/integrations/metrics) The stable way to read Jellystics from other tools.
:::
