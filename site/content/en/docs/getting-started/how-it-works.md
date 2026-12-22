---
title: How it works
description: The path of a playback from the moment someone presses Play until it shows up in a chart, in Prometheus and on the user's own page.
---

You do not need this page to install Jellystics, but it explains most of what you will see later: why a play appears
a few seconds after it starts, why the plugin matters, and why the time zone setting is important.

## The big picture

```txt title="Data flow"
                 ┌─────────────────────── Jellyfin server ────────────────────────────┐
  Jellyfin apps  │  playback events ──► Jellystics plugin ──► jellystics.db (SQLite)  │
  (TV, phone,  ──┤                                                                    │
   browser…)     │  /Sessions (current playbacks)                                     │
                 └───────────┬───────────────────────────────┬────────────────────────┘
                             │ every 5 s (tracker)           │ every 30 s (plugin sync)
                             ▼                               ▼
                 ┌──────────────────────────── Jellystics ────────────────────┐
                 │   one table of plays (PostgreSQL)  ──►  statistics in SQL  │
                 └───────┬──────────────┬──────────────┬──────────────┬───────┘
                         ▼              ▼              ▼              ▼
                     Dashboard      /metrics      Webhooks, push   My statistics
                    (admins)     (Prometheus)    notifications    (via the plugin)
```

## 1. Recording a playback

Jellystics has two recorders. Only one writes plays at a time.

| | Built-in tracker | Jellystics plugin |
|---|---|---|
| Runs in | Jellystics | Jellyfin |
| How | Asks Jellyfin `/Sessions` every **5 seconds** | Receives Jellyfin's playback events (start, progress, stop) in real time |
| Watch time | Accurate to a few seconds | Exact |
| Pauses, seeks, skipped time | Pauses excluded | Counted, with the time skipped |
| “Played to the end” | Estimated (stopped at ≥ 90 % of the runtime) | Reported by Jellyfin |
| If Jellystics is stopped | Nothing is recorded meanwhile | Nothing is lost: the plugin keeps recording |
| Library events, logins, played marks | – | Recorded |

Both apply the same accounting: watched time never exceeds the real time elapsed, and pauses, buffering and backward
seeks add nothing. Only movies, episodes and music tracks are tracked; trailers, extras and theme songs are ignored.

When the plugin is **healthy** (it answered less than 2 minutes ago), it owns the plays and the tracker only watches
sessions for the live page and notifications. When the plugin stops answering, the tracker takes over automatically,
and duplicates are removed when the plugin comes back. Details: [Playback tracking](/docs/plugin/tracking) and
[Sync with Jellystics](/docs/plugin/sync).

## 2. Libraries, items and users

Jellystics also copies your catalog and your users from the Jellyfin API, so it can show posters, runtimes, series and
seasons, and items that were never watched:

- **Full Jellyfin Sync**: every library, item, season, episode, track and user. It is meant to run every night (see
  [Tasks](/docs/administration/tasks)).
- **Recently Added Sync**: only the newest items of each type in each library. Off by default; turn it on to see new
  items within the hour.

::: note
A user exists in Jellystics after a full sync. Run it once right after installing, and again after creating new
Jellyfin users if you do not want to wait for the night: [first steps](/docs/getting-started/first-steps).
:::

## 3. From plays to statistics

All plays, whatever recorded them, land in one table. Every statistic is computed from it in SQL when you open a page,
so the dashboard, the API and `/metrics` always agree.

| Notion | Rule |
|---|---|
| Click | Any recorded play. |
| View | A play with at least **30 seconds** really watched. |
| Watch time | Sum of the watched time of all plays. |
| Completion | How far the play went, compared with the runtime, per user, title and day. |
| Finished | Completion of at least **90 %**, or Jellyfin's “played to completion” for plays measured by the plugin. |
| Binge | At least **3 distinct episodes** of one series by one user on one day. |

Days, hours and weekdays are computed in the time zone set with the `TZ` variable. Without it, everything is in UTC.
The full list of definitions is in the [glossary](/docs/help/glossary).

## 4. Where the data goes

- The **dashboard** is for Jellyfin administrators. It reads the `/api/v2` HTTP API and receives live sessions over a
  WebSocket.
- **Prometheus** reads [`/metrics`](/docs/integrations/metrics) with an API key.
- **Discord webhooks** and **push notifications** tell you about tasks, backups and playbacks:
  [webhooks](/docs/integrations/webhooks), [push notifications](/docs/integrations/push-notifications).
- **Every Jellyfin user** opens **My statistics** from the Jellyfin menu. The browser only talks to Jellyfin; the
  plugin relays the request to Jellystics with a shared secret: [My statistics](/docs/plugin/my-statistics).

## Next steps

::: cards
- [Requirements](/docs/getting-started/requirements) Check what you need.
- [Install Jellystics](/docs/getting-started/install) Run it with Docker Compose.
:::
