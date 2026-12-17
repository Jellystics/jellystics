---
title: Live
description: What is playing right now on your Jellyfin server, how each stream is delivered, and today's activity.
---

The Live page answers **"who is watching what right now, and is the server keeping up?"** It updates on its own:
Jellystics reads the Jellyfin sessions every 5 seconds and pushes them to the page over a WebSocket. There is
nothing to refresh.

![Live page](shot:live "Three people watching: one direct play, one direct stream, one transcode.")

The period picker is hidden: this page is always about now and today.

## The four tiles

| Tile | Meaning |
|---|---|
| **Now playing** | Number of active playbacks. |
| **Transcodes** | Playbacks the server is re-encoding. The note under it says how many use **hardware acceleration** (a GPU, Quick Sync, VAAPI…). |
| **Outgoing bitrate** | Sum of the bitrates of the active streams, in Mb/s: what your upload must carry right now. For a transcode it is the output bitrate; otherwise the bitrate of the file. |
| **Today's peak** | The highest number of simultaneous playbacks today, and at what time. |

## One card per playback

Each card shows the poster, the title (with *S2 · E4* for an episode), the user, the device and the app, the play
method badge (**Direct**, **Direct stream**, **Transcode**), a **Paused** badge when paused, and the progress bar.
Click the title or the user to open their page.

::: tip Spot a struggling client
A **Transcode** card on a TV that should play everything directly usually means a subtitle format the TV cannot
display (the server burns it into the picture) or an audio codec it does not support. The
[Playback page](/docs/dashboard/playback) lists the reasons Jellyfin reports.
:::

## Live outgoing bitrate

One line per active stream, the heaviest first, with its play method and its bitrate. Use it to find the 4K remux
that saturates a remote connection.

## Concurrent streams

Today's activity in 15-minute slots: each bar is the largest number of plays running at the same time in that slot.
The tallest bar is highlighted. The chart starts at the first active hour (8:00 at the latest).

## Today's timeline

One row per person, one bar per play, from start to end. Overlapping bars show when streams ran at the same time.
Plays still running extend to now.

Both charts are refreshed every minute and have a **CSV** button.

## Nothing appears?

- **Nothing playing** with *Sessions show up here as soon as playback starts*: nobody is playing, or Jellystics
  cannot reach Jellyfin. Start a video and wait 5 seconds.
- If the tiles stay at **—**, the page cannot reach Jellystics. If cards never update while the rest of the dashboard
  works, your reverse proxy probably blocks WebSockets: see [reverse proxy](/docs/administration/reverse-proxy).

## What gets recorded

The Live page shows every session Jellyfin reports as playing. What goes into the history is recorded separately: by
the [Jellystics plugin](/docs/plugin/tracking) when it is installed, by the built-in tracker otherwise (the tracker
writes a play when it ends). Only movies, episodes and music tracks are recorded: a trailer or an extra can show up
here but never in the statistics.

## Next steps

::: cards
- [History](/docs/dashboard/history) Every finished play, with filters and CSV export.
- [Push notifications](/docs/integrations/push-notifications) Get a notification on your phone when a play starts.
:::
