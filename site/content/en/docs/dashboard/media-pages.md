---
title: Movie, series and music pages
description: What the page of a movie, a series, an episode, an artist, an album and a track shows, and how to read each chart.
---

Every title has its own page. It answers **"is this title watched, by whom, to the end, and how?"** Open one from a
library, from a chart, from the history, or with <kbd>Ctrl</kbd> <kbd>K</kbd>.

All media pages follow the period picker. Type and library filters do not apply: the page is already about one title.

## Movie

![Movie page](shot:movie "A movie page: tiles, completion funnel, where people stop, sittings and viewers.")

### Tiles

| Tile | Meaning |
|---|---|
| **Views** | Views of the period, with the number of clicks under it. |
| **Viewers** | Distinct people, with their total watch time. |
| **Finished views** | Share of views watched to the end (see below), with *"12 of 15 views"*. |
| **Transcoded** | Share of plays the server had to re-encode. |

**Finished views** uses Jellyfin's own "played to the end" when the [plugin](/docs/plugin/overview) recorded the
play (movies and episodes of 5 minutes or more). Otherwise a view is finished when it stopped at 90 % of the runtime
or later. The note under the tile says how many views were measured and how many estimated.

### Completion funnel

Four steps, from left to right:

1. **Clicks**: every play started;
2. **Views (≥ 30 s)**: plays with at least 30 seconds watched;
3. **Reached half**: people who got past 50 %;
4. **Finished (≥ 90 %)**: people who reached the end.

The last two steps count *one person × one day*: watching in two sittings the same day counts once. A big drop
between **Clicks** and **Views** means false starts (a file that fails, a wrong audio track); a drop between
**Reached half** and **Finished** means people give up.

### Where people stop

The runtime is cut into equal slices, and each bar counts the views that stopped in that slice. A peak at the very
end is normal (end credits). A peak at 20 % on a horror movie tells its own story.

### Sittings to finish the movie

*Is a movie watched in one go?* For each finished viewing in the period: **Once**, **Twice**, **3 times** or **4 +**
sittings since that person last finished it. Earlier sittings can be before the period.

### Marked as played

With the plugin only: who marked the movie as played **By hand**, at the **End of playback**, or **Other** (an
import, a third-party app), and who set it back to "unplayed". Useful to spot titles marked as watched without any
recorded view.

### Viewers and History tabs

**Viewers** lists each person with their views, best completion and last viewing date. **History** lists the plays
of this movie.

## Series

![Series page](shot:series "A series page: retention per episode, binges, and the Episodes tab.")

### Tiles

| Tile | Meaning |
|---|---|
| **Watch time** | All episodes together. |
| **Views** | Episode views, with the number of viewers. |
| **Clicks** | Episode plays started, with the share of clicks without a view. |
| **Retention** | Viewers of the last episode ÷ viewers of S1E1 (specials excluded). 40 % means 4 people out of 10 who started the series reached the last episode. |
| **Binges** | Days where one person watched **3 or more different episodes** of this series. |

### Retention per episode

One bar per episode, in order: how many different people watched it. A slow decline is normal; a cliff after an
episode is where the series lost its audience. **Click a bar** to open the episode.

### Forward skips

With the plugin only: **Short skip at the start (probably the intro)**, **Plays with a skip** and **Average time
skipped**. A "short skip at the start" is a jump forward of 10 s to 15 % of the runtime (3 min at most) in a play
started from the beginning. The plugin measures how much was skipped, not where: this is an estimate.

### Episodes tab

Pick a season (or **Specials**). Per episode: **Views**, **Viewers**, average completion, **Drop-offs** (viewings that
stopped before the end), and intro skips with the plugin.

### Cadence between episodes

*How long do people wait before the next episode?* Each transition from one episode to the next by the same person
is put in a bucket: **< 1 min** (autoplay), **1–15 min**, **15–60 min**, **same day**, **next day**, **2–7 d**,
**> 7 d**. Mostly "< 1 min" means binge-watching.

### Release → watch delay

*Watched on release or caught up later?* The delay between the air date of the episode and the first view:
**< 24 h** up to **> 1 yr**. Episodes without an air date are left out.

## Episode

![Episode page](shot:episode "An episode page, with the previous and next buttons.")

An episode page has **Previous** and **Next** buttons (across seasons; specials link only to other specials) and:

- **Views**, **Viewers**, **Average completion**, **Finished views** and **Pauses** (average time paused per view);
- the **Funnel**;
- **Stop positions**: the final peak is the end credits; a peak a few minutes before the end often marks the
  start of the credits;
- **Forward skips** and **Marked as played** with the plugin;
- **Who watched**.

## Artist

![Artist page](shot:artist "An artist page: top tracks, albums and skips by hour.")

For music, a **listen** is a play of at least 30 seconds, and a **skip** is a play stopped before.

| Tile | Meaning |
|---|---|
| **Listens** | Listens of the period. |
| **Listening time** | Time listened. |
| **Listeners** | Distinct people. |
| **Skip rate** | Clicks that never became a listen ÷ clicks. In the track tables, a skip rate above 30 % is highlighted. |

**Top tracks** lists the most played tracks with their skips (*skip = clicks − listens*); click a row to open the
track panel. **Albums** shows each album with its tracks and listens. **Skips by hour** answers *do people skip more
at certain times?*

## Album and tracks

![Album page](shot:album "An album page with its tracks.")

| Tile | Meaning |
|---|---|
| **Listens** | Listens of the tracks of the album. |
| **Full listens** | Share of listens that reached 90 % of the track, with *"whole album: 3 times"*: days where one person listened to every track of the album. |
| **Listeners** | Distinct people. |
| **Skip rate** | As on the artist page. |

**Tracks** lists the tracks in order with their length, listens and skips. **Click a row** to open the track panel
on the side: listens and clicks, skip rate, listeners and **Latest listens**. The panel is in the address
(`?track=…`), so you can share it.

![Album with the track panel](shot:album-tracks "The track side panel: listens, skips, listeners and latest listens.")

## Tips

- On a series, compare **Retention per episode** with **Cadence between episodes**: a series watched mostly
  "< 1 min" apart and with high retention is a binge favourite.
- On a movie, a high **Transcoded** share is often one client: open the history filtered on that movie and on
  **Method: Transcode** to see which one.

## Next steps

::: cards
- [Users](/docs/dashboard/users) The same depth of detail, per person.
- [Glossary](/docs/help/glossary) Funnel, retention, binge, skip rate and the other terms.
:::
