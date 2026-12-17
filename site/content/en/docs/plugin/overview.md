---
title: Why the plugin
description: What the Jellystics plugin for Jellyfin records, why it is more precise than polling, and how it works with Jellystics.
---

The Jellystics plugin runs inside Jellyfin. It records every playback from the server's own events, keeps the
complete history in its own database, and gives every Jellyfin user a **My statistics** page in the Jellyfin menu.

Jellystics works without it. The plugin is what turns good statistics into exact ones.

## Polling versus events

Without the plugin, Jellystics **polls**: every 5 seconds it asks Jellyfin which sessions are playing and where they
are. It is accurate, but it only sees snapshots:

- what happens between two snapshots is inferred (a seek, a short pause, the moment of the stop);
- when Jellystics is stopped or restarting, nobody is watching: plays in that window are missed;
- what is not a playback session is invisible: a file added to a library, a login, an episode marked as played by hand.

With the plugin, Jellyfin **pushes** each event to it as it happens: playback start, every progress report, stop,
library changes, logins, played and favourite marks. The plugin is inside Jellyfin, so it never misses one, even when
Jellystics is down.

## What the plugin adds

| | Without the plugin | With the plugin |
|---|---|---|
| Source | `/Sessions` polled every 5 s | Jellyfin events, in real time |
| Watch time | Accurate to a few seconds | Exact, from playback events |
| Pauses | Excluded from watch time | Excluded, counted and timed |
| Seeks and skipped time | – | Counted, with the time skipped forward (intro skipping) |
| Audio and subtitle changes | Track at the time of the poll | Every change, with the track watched the longest |
| “Played to the end” | Estimated (≥ 90 % of the runtime) | Reported by Jellyfin |
| Jellystics stopped or updating | Plays missed | Nothing missed |
| Jellyfin crash | Play closed when it disappears | At most about 15 s lost |
| Library additions and removals | Catalog dates (approximate) | Real events |
| Logins, including failed ones | – | Recorded |
| Marked as played by hand | – | Recorded, with the reason |
| History copy inside Jellyfin | – | Full history in `jellystics.db` |
| My statistics for users | – | Yes |

Where it shows in the dashboard:

- **Insights**: the most skipped intros.
- **Movie pages**: played to the end as Jellyfin measures it, and who marked the movie as played by hand.
- **Episode pages**: the same, plus forward skips.
- **Series pages**: forward skips across the episodes.
- **User pages**: logins, failed logins included.
- **Library statistics**: real additions and removals, delay from addition to first view.
- **Settings → Configuration → Data quality**: how much of the period comes from the plugin.

## How the two work together

```txt title="Who records what"
Jellyfin events ──► plugin ──► jellystics.db ──(Jellystics reads every 30 s)──► Jellystics
Jellyfin /Sessions ─────────────(Jellystics polls every 5 s)──────────────────► Jellystics
```

- Jellystics **pulls** from the plugin every 30 seconds, using the Jellyfin API key it already has. The plugin never
  sends data to Jellystics on its own.
- While the plugin answers (**healthy**), its plays are the source of truth and the Jellystics tracker only feeds the
  live page and the notifications.
- If the plugin stops answering for 2 minutes, the tracker records plays again. When the plugin comes back, its
  version of each play replaces the tracker's: no gap, no duplicate.

Details: [Sync with Jellystics](/docs/plugin/sync).

## The plugin and Playback Reporting

The plugin is based on the official **Playback Reporting** plugin (GPL-3), with its own identity:

- both can be installed side by side;
- the Jellystics plugin can **import** Playback Reporting's history, with impossible durations repaired;
- once the Jellystics plugin is detected, Jellystics stops importing Playback Reporting itself, to avoid duplicates.

See [Import Playback Reporting](/docs/integrations/import-playback-reporting) to choose the right import.

## Light on your server

Events are handled in memory and written by a single background writer, so playback is never slowed down. Open plays
are saved every 15 seconds. A play takes about 1 KB in the database; nothing is deleted automatically.

## Requirements

- Jellyfin **10.11**.
- Jellystics connected to that Jellyfin server.
- For **My statistics** only: Jellyfin must reach Jellystics over HTTP.

## Next steps

::: cards
- [Install the plugin](/docs/plugin/install) From the plugin repository, step by step.
- [How plays are measured](/docs/plugin/tracking) The exact rules.
- [My statistics](/docs/plugin/my-statistics) The page every user gets.
:::
