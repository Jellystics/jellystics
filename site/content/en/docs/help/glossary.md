---
title: Glossary
description: Every term used in the Jellystics numbers, defined exactly as Jellystics computes it.
---

These definitions are the same everywhere: the dashboard, the [My statistics](/docs/plugin/my-statistics) page and
the [Prometheus metrics](/docs/integrations/metrics). Days, hours and weekdays are those of the server time zone
(`TZ`).

## Plays

| Term | Definition |
|---|---|
| **Play** | One playback of one movie, episode or music track by one person on one device, from start to stop. One row of the [history](/docs/dashboard/history). Trailers, extras and theme media are never counted. |
| **Click** | Any play, whatever its length. |
| **View** | A play with at least **30 seconds** really watched (pauses excluded). For music, a view is called a **listen**. |
| **False start** | A click that never became a view: stopped before 30 s. |
| **Skip** (music) | A track click that never became a listen. |
| **Skip rate** | Skips ÷ clicks. |
| **Watch time** | The sum of the time really watched over all plays, clicks included. Pauses, buffering and backward seeks add nothing. |
| **Active user** | A person with at least one play in the period. |
| **Viewers**, **listeners** | Distinct people who viewed or listened to a title. |

## Completion

| Term | Definition |
|---|---|
| **Completion** | The furthest point reached ÷ the runtime, capped at 100 %. The furthest point is the larger of the stop position and the time watched. Unknown when the runtime is unknown, and while a plugin play is still in progress. |
| **Viewing unit** | One person × one title × one day. Completion, funnels and finished views count units: watching an episode in two sittings the same day is one unit, with its best completion. |
| **Average completion** | The mean completion of the viewing units of the period. |
| **Finished view** | A unit with completion ≥ **90 %**. For movies and episodes of 5 minutes or more recorded by the plugin, Jellyfin's own "played to the end" decides instead. Plays in progress never count. |
| **Reached half** | A unit with completion ≥ 50 % (funnel step). |
| **Drop-off** | A viewing unit of an episode that did not finish. |
| **Abandoned** (Discover) | A movie whose best completion by a person is between **10 % and 80 %**, or a series with 10 to 80 % of its episodes viewed by a person, last played more than **60 days** ago. |
| **Full listen** (album) | A track listen that reached 90 %. *Whole album*: one person listened to every track of the album on the same day. |

## Habits

| Term | Definition |
|---|---|
| **Binge** | One person watching at least **3 different episodes** of the same series on the same day. |
| **Resumed** | A view that started **30 seconds or more** into the title. |
| **Rewatch** | The same movie or episode viewed by the same person on two or more different days; for a track, two or more listens. |
| **Session length** | The duration of a view; false starts are left out. |
| **Streak** | Consecutive days with at least one play. The **current streak** ends today or yesterday. |
| **Active days** | Days with at least one play. |
| **Cadence** | The delay between the end of one episode and the start of the next one by the same person. |
| **Release → watch delay** | The delay between the air date of an episode and its first view. |
| **Time to watch** | Days between the date a title was added to the catalog and its first view. |

## People

| Term | Definition |
|---|---|
| **Regularity** | Active days ÷ days of the period. |
| **Discovery** | Share of the views of the period on titles the person had never viewed before the period. |
| **Concentration** | Share of the views of the period on the person's top 3 titles. |
| **User retention** | For each of the last 8 weeks: of the people active that week (W0), how many are active again 1, 2, 3… weeks later. |
| **Series retention** | Viewers of the last regular episode ÷ viewers of the first episode (specials excluded). |
| **Original or dubbed** | *Original* when the audio track played is in the language of the first main audio track of the file. Files with a single audio language are not counted. |
| **Outdated device** | An app version older than the newest version seen for the same app. |

## Playback

| Term | Definition |
|---|---|
| **Direct play** | The file is sent as is. |
| **Direct stream** | The file is repackaged in another container; codecs unchanged. |
| **Transcode** | The server re-encodes the video and/or the audio. |
| **Tone mapping** | Converting HDR video to SDR during a transcode. |
| **Concurrent streams** | The largest number of plays running at the same moment. The Live page counts it per 15-minute slot. |
| **Local / remote** | From the client address reported by Jellyfin: private addresses (RFC 1918, IPv6 ULA), loopback and link-local are local; everything else is remote, CGNAT (100.64.0.0/10, e.g. Tailscale) included. |
| **Short skip at the start** | With the plugin: a forward jump of 10 s to 15 % of the runtime (3 min at most) in a play started from the beginning. Probably the intro: an estimate. |

## Sources

| Term | Definition |
|---|---|
| **Plugin** | The [Jellystics plugin](/docs/plugin/overview) inside Jellyfin: it records plays from Jellyfin's playback events. |
| **Tracker** | The recorder built into Jellystics: it reads the Jellyfin sessions every 5 seconds. It stays quiet while the plugin is healthy. |
| **Healthy** (plugin) | The plugin answered a sync less than 2 minutes ago. |
| **Same play** | Two records of the same playback by two sources: same person, same title, starts within about 2 minutes (less for short tracks), and similar durations (within 60 s or 20 %). Imports and restores skip them, so a play is never counted twice. |
| **Archived** | A title or library removed from Jellyfin. Its plays stay in the history. |
| **Catalog** | The libraries, titles, seasons, episodes, albums and tracks read from Jellyfin by the sync. |

## Next steps

::: cards
- [How it works](/docs/getting-started/how-it-works) From a press on Play to a chart.
- [Collected data](/docs/plugin/collected-data) What each source records.
:::
