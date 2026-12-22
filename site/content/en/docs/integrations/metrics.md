---
title: Metrics reference
description: Every metric Jellystics exposes at /metrics, with its labels, definition and PromQL examples.
---

All metrics are computed from the same SQL definitions as the dashboard (see the [glossary](/docs/help/glossary)).
Only Jellystics metrics are exported: no Go runtime or process metrics. There are two families:

- `jellystics_*`: the current metrics, used by the [Grafana dashboard](/docs/integrations/grafana);
- `jellyfin_*`: the first version of the exporter, still exported so existing dashboards and alerts keep working.

## How to read them

- **Views** are plays with at least 30 seconds watched. **Clicks** are every playback attempt.
- **Watch time** counts every play, short ones included.
- Most metrics are **all-time** totals. They are recomputed from the database, so a purge, a restore or a re-import can
  make them go **down**. To get a value over a period, subtract: `metric - metric offset 24h`. Do not use `increase()`
  or `rate()`, which treat a decrease as a counter reset.
- The values are computed at most once every 30 seconds; scraping more often brings nothing.
- Hours and weekdays are in the `TZ` time zone of Jellystics.
- Only movies, episodes and music tracks count.
- When two users or two libraries share a name, each gets the start of its id in parentheses, so their series stay
  distinct.

## Totals

All `jellystics_*` metrics are gauges.

| Metric | Description |
|---|---|
| `jellystics_views` | Views, all time. |
| `jellystics_clicks` | Playback attempts, all time. |
| `jellystics_watch_seconds` | Watch time, in seconds. |
| `jellystics_paused_seconds` | Time spent paused, in seconds. |
| `jellystics_pauses` | Number of pauses. |
| `jellystics_seeks` | Number of seeks (plays recorded by the plugin only). |
| `jellystics_last_play_timestamp_seconds` | End of the most recent play (Unix time). |
| `jellystics_playback_rows` | Rows in the playback history. |
| `jellystics_database_size_bytes` | Size of the PostgreSQL database. |

## Per user, library, type, client and method

Each line has a `_views` and a `_watch_seconds` metric.

| Metrics | Labels | Description |
|---|---|---|
| `jellystics_user_views`, `jellystics_user_watch_seconds` | `user` | Per user (top 500). |
| `jellystics_library_views`, `jellystics_library_watch_seconds` | `library` | Per library (top 100, archived libraries excluded). |
| `jellystics_media_type_views`, `jellystics_media_type_watch_seconds` | `type` | `Movie`, `Series` (episodes), `Audio`. |
| `jellystics_client_views`, `jellystics_client_watch_seconds` | `client` | Per client application (top 50). |
| `jellystics_play_method_views`, `jellystics_play_method_watch_seconds` | `method` | `DirectPlay`, `DirectStream`, `Transcode`. |
| `jellystics_user_play_method_views` | `user`, `method` | Views per user and play method. |

## Playback quality

Views, split by a detail of the playback. Plays recorded before these details were captured count as `unknown` or
`none`.

| Metric | Labels | Description |
|---|---|---|
| `jellystics_origin_views` | `origin` | `local`, `remote` or `unknown`. |
| `jellystics_hw_accel_views` | `hw_accel` | Hardware acceleration, `none` when not used. |
| `jellystics_video_range_views` | `video_range` | SDR, HDR10, Dolby Vision… |
| `jellystics_audio_language_views` | `language` | Audio language. |
| `jellystics_subtitle_language_views` | `language` | Subtitle language, `none` when off. |
| `jellystics_transcode_reason_views` | `reason` | A view can count under several reasons. |
| `jellystics_bitrate_avg_bps` | `play_method` | Average bitrate, in bit/s. |
| `jellystics_source_views` | `source` | Where the play comes from: tracker, plugin or import. |

## Live and exporter health

| Metric | Labels | Description |
|---|---|---|
| `jellystics_live_sessions` | `user`, `client`, `play_method`, `state` | Sessions in progress, `state` is `playing` or `paused`. No series when nothing is playing. |
| `jellystics_exporter_cache_age_seconds` | – | Age of the values served by this scrape. |
| `jellystics_exporter_collect_seconds` | – | Time the last computation took. |
| `jellystics_exporter_query_errors` | `section` | Failed queries in the last computation (0 = healthy). A failed section exports no series. |

## Version 1 metrics

Kept for compatibility. The counters are recomputed from the database too: treat them like gauges.

| Metric | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_total_plays` | counter | – | Views, all time. |
| `jellyfin_total_duration_seconds` | counter | – | Watch time of all plays, in seconds. |
| `jellyfin_total_users` | gauge | – | Number of users. |
| `jellyfin_total_libraries` | gauge | – | Number of libraries (archived ones excluded). |
| `jellyfin_plays_by_user_total`, `jellyfin_hours_by_user_total` | counter | `user` | Views and watch hours per user (top 500). |
| `jellyfin_plays_by_library_total` | counter | `library` | Views per library (top 100). |
| `jellyfin_plays_by_media_type_total` | counter | `type` | Views per type: `Movie`, `Series`, `Audio`. |
| `jellyfin_plays_by_client_total` | counter | `client` | Views per client application (top 50). |
| `jellyfin_plays_by_playback_method_total` | counter | `method` | Views per play method. |
| `jellyfin_plays_by_hour` | gauge | `hour` (0–23) | Views per hour of the day, all time. |
| `jellyfin_plays_by_day_of_week` | gauge | `day` (0 = Sunday … 6 = Saturday) | Views per weekday, all time. |
| `jellyfin_heatmap_plays` | gauge | `day`, `hour` | Views per weekday and hour. |
| `jellyfin_item_play_count` | gauge | `name`, `type` | Views of the 50 most viewed titles, at movie, series or album level. |
| `jellyfin_items_by_type_total` | gauge | `type` | Items in the libraries: `Movie`, `Series`, `Episode`, `Audio`. |
| `jellyfin_unwatched_items_by_type` | gauge | `type` | Items never viewed, per type. |
| `jellyfin_completed_plays_total` | counter | – | Finished completion units: ≥ 90 %, or Jellyfin's “played to completion” for plugin plays. One unit = one user, title and local day. |
| `jellyfin_abandoned_plays_total` | counter | – | Completion units under 90 %. |
| `jellyfin_completion_rate_percent` | gauge | – | `completed ÷ (completed + abandoned) × 100`. |
| `jellyfin_binge_sessions_total` | counter | – | (user, series, day) with at least 3 distinct episodes viewed. |
| `jellyfin_active_sessions` | gauge | – | Movies, episodes and tracks being played right now. |

## Sample output

```txt title="GET /metrics (excerpt)"
# HELP jellystics_views Counted views (>= 30 s watched), all time
# TYPE jellystics_views gauge
jellystics_views 4507
# HELP jellystics_media_type_views Views per type
# TYPE jellystics_media_type_views gauge
jellystics_media_type_views{type="Audio"} 612
jellystics_media_type_views{type="Movie"} 980
jellystics_media_type_views{type="Series"} 2915
```

## PromQL examples

```txt title="PromQL"
# Views over the last 24 hours
jellystics_views - jellystics_views offset 24h

# Hours watched over the last 7 days, per user
(jellystics_user_watch_seconds - jellystics_user_watch_seconds offset 7d) / 3600

# Top 5 users by views
topk(5, jellystics_user_views)

# Transcode share of views (%)
100 * jellystics_play_method_views{method="Transcode"}
  / ignoring(method) sum without(method) (jellystics_play_method_views)

# Share of the catalog never watched, per type (%)
100 * jellyfin_unwatched_items_by_type / jellyfin_items_by_type_total

# Streams playing right now
sum(jellystics_live_sessions{state="playing"})
```

## Next steps

::: cards
- [Grafana](/docs/integrations/grafana) The ready-made dashboard.
- [Glossary](/docs/help/glossary) The exact definition of each notion.
:::
