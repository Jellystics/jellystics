---
title: Logs
description: Read the task log in the settings and the container log, and know which lines matter when something goes wrong.
---

Jellystics has two logs: the **task log** in the dashboard, for the tasks and the actions you run, and the
**container log**, for everything the server does. When something is wrong, start with the first and go to the
second for details.

## Task log

**Settings → Logs** lists the 50 most recent entries. Entries older than the log retention (30 days by default, set in
**Settings → Backup**) are deleted once a day.

![Settings, logs](shot:settings-logs "The task log with its level filter and search.")

| Column | Meaning |
|---|---|
| **Level** | **Info** (success), **Running** (still running, or interrupted by a restart), **Error** (failed). |
| **Date** | When it started. |
| **Task** | The task or action: *Full Jellyfin Sync*, *Backup*, *Import JSON Backup* (a restore), *Create API Key*… |
| **Message** | The result, for example *Task completed in 48213ms* or *Task failed after 812ms: sync users: …*. |

Use **Search logs** to filter by text, the level switch (**All**, **Info**, **Running**, **Error**) to see only
failures, and **Refresh** to reload.

::: tip Live output
While a task runs, **Settings → Tasks → Task output** shows its progress line by line. The task log only keeps the
final result.
:::

## Container log

Everything else (start-up, the tracker, the plugin sync, sign-in checks) goes to the standard output of the
container:

```bash
docker logs jellystics --tail 200
docker logs -f jellystics            # follow
docker logs jellystics 2>&1 | grep plugin-sync
```

Each line has a prefix telling which part of Jellystics wrote it:

| Prefix | Part | Typical lines |
|---|---|---|
| *(none)* | Start-up | `Jellystics listening on :3000`, `TZ is not set: …`, `METRICS_API_KEY seeded into app_config` |
| `[scheduler]` | Task schedules | `scheduled "Backup" with expression "0 3 * * *"`, `invalid cron expression …` |
| `[task]` | Task runs | `[Backup] Task started`, `[Backup] Task completed in 912ms` |
| `[sync]` | Jellyfin sync | `refreshClient: Jellyfin host not configured in DB` |
| `[tracker]` | Built-in tracker | `recorded 2 finished play(s)`, `1 finished play(s) left to the Jellystics plugin` |
| `[plugin-sync]` | Plugin sync | `Jellystics plugin 1.2.0.0 detected (schema 3)`, `Jellystics plugin no longer detected: the tracker records plays`, `sync recovered` |
| `[plugin-push]` | History save to the plugin | `history push done: 1840 sent, 1812 imported, 28 skipped, 0 rejected` |
| `[auth]` | Dashboard sessions | `cannot reach Jellyfin to revalidate session: …` |
| `[geo]` | IP geolocation | `geolocated 12 IP(s)` |
| `[push]` | Push notifications | `push service answered 403` |
| `[ws]` | Live updates (WebSocket) | `client connected (total=2)` |
| `api v2` | Statistics API errors | `api v2 /api/v2/overview: …` |

The HTTP requests are logged too, one line each (`[GIN] 2026/12/17 - 21:04:12 | 200 | 3.1ms | 172.18.0.1 | GET "/api/v2/overview?…"`).
A `401` on every request means the session is over; a `503` on the API requests usually means the database is unreachable.

## Keep the log small

The default compose file limits the container log with the Docker `json-file` driver:

```yaml title="docker-compose.yml"
    logging:
      driver: "json-file"
      options:
        max-file: "5"
        max-size: "10m"
```

At most 5 files of 10 MB are kept. Add the same block to your own compose file if it does not have one.

## What to include in a bug report

1. The version (**Settings → About**).
2. The failing task line from **Settings → Logs**.
3. The container log around the problem: `docker logs jellystics --since 30m`.
4. Whether the plugin is installed, and its state in **Settings → Configuration**.

Remove the IP addresses and the user names you do not want to share before posting.

## Next steps

::: cards
- [Troubleshooting](/docs/help/troubleshooting) Symptoms, causes and fixes.
- [Tasks](/docs/administration/tasks) What each task does.
:::
