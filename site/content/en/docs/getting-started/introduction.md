---
title: Introduction
description: What Jellystics is, what it measures on your Jellyfin server, and how its two parts fit together.
---

Jellystics is a statistics dashboard for [Jellyfin](https://jellyfin.org). It records every playback on your server and
answers the questions Jellyfin itself does not: *who watches what, when, on which device, how far, and how well it
streams*. The history is kept in your own database, for as long as you want.

![Overview page](shot:overview "The overview: key figures of the period, watch time per day, every play and the split by library.")

## What you get

| Area | What it shows |
|---|---|
| Overview | Watch time, views, clicks and active users for any period, compared with the previous one. |
| Live | Who is playing what right now, direct play or transcode, bitrate, concurrent streams. |
| History | Every play, in a filterable table or a calendar. |
| Libraries and media | Per library, movie, series, episode, artist and album: viewers, completion, where people stop. |
| Users | Per-user statistics, taste, comparisons and yearly recaps. |
| Insights, Discover, Playback | Habits and binges, abandoned or never watched titles, transcode reasons and stream quality. |
| Integrations | Prometheus `/metrics`, a Grafana dashboard, Discord webhooks, push notifications on your phone. |

Every number follows precise, documented rules: a *click* is any play, a *view* is a play with at least 30 seconds
really watched, a title is *finished* at 90 %. See the [glossary](/docs/help/glossary).

## The two parts

Jellystics is made of a dashboard and an optional plugin that runs inside Jellyfin.

| Part | Where it runs | Role |
|---|---|---|
| **Jellystics** | A Docker container, next to a PostgreSQL database | Stores the history, computes the statistics, serves the dashboard, the API, `/metrics`, webhooks and backups. |
| **Jellystics plugin** | Inside Jellyfin 10.11 | Records every playback from Jellyfin's own events, keeps a full copy of the history, and gives every Jellyfin user a **My statistics** page. |

Jellystics works on its own: it asks Jellyfin for the current sessions every 5 seconds. The plugin makes the data
exact (pauses, seeks, skipped intros, “played to the end” as Jellyfin sees it) and adds what polling cannot see:
library additions and removals, logins, played marks set by hand.

::: tip Start simple
Install Jellystics first, check that plays show up, then add the plugin. Jellystics switches to the plugin by itself
as soon as it detects it, and back to its own tracker if the plugin stops answering.
:::

## Who it is for

- **Server owners** who want to know how their server is used, plan storage, and spot transcoding problems.
- **Families and friends** sharing a server: every Jellyfin user can open their own **My statistics** page from the
  Jellyfin menu, without a Jellystics account.
- **Homelab users** who already run Prometheus and Grafana.

Only Jellyfin **administrators** can sign in to the dashboard. Your data stays on your server: Jellystics only talks to
Jellyfin, and to the Internet for the optional features you turn on (update check, Discord, push notifications, IP
geolocation).

## Next steps

::: cards
- [How it works](/docs/getting-started/how-it-works) Follow a playback from *Play* to the charts.
- [Requirements](/docs/getting-started/requirements) What you need before installing.
- [Install Jellystics](/docs/getting-started/install) Docker Compose, step by step.
- [The Jellyfin plugin](/docs/plugin/overview) Why and when to add it.
:::
