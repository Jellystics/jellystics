---
title: Libraries
description: One card per Jellyfin library, then the items, the activity and the statistics of each library.
---

The libraries pages answer **"what is in my catalog, and what of it is actually watched?"** Start from the list of
libraries, open one, then open any title from it.

## The list of libraries

![Libraries page](shot:libraries "One card per library: catalog size, disk size, and the activity of the period.")

Jellystics shows one card per Jellyfin library of type **movies**, **shows** or **music**. Other library types (home
videos, photos, books, mixed folders) are skipped by the sync and never appear.

Each card shows:

- the name and the type badge;
- the catalog: number of movies, series or albums, and the size on disk;
- for the selected period: **Watch time**, **Views** and **Viewers** (distinct people).

Click a card to open the library.

::: note A new library is missing?
Libraries and their content come from the Jellyfin sync. A library added in Jellyfin appears after the next
**Full Jellyfin Sync** (every night by default) or after you run it from **Settings → Tasks** or with
<kbd>Ctrl</kbd> <kbd>K</kbd> → **Sync**.
:::

## One library

![A movie library](shot:library "The Items tab of a movie library, in the table layout.")

### The tiles

| Tile | Meaning |
|---|---|
| **Watch time** | Time watched in this library over the period. |
| **Views** | Views of the period, with the number of viewers under it. |
| **Never watched** | Titles nobody has ever watched (all time, every user), and their share of the catalog. |
| **Average completion** | Average completion of the views of the period. |

### Items tab

The catalog of the library, with for each title its **Views**, **Viewers**, **Watch time** in the period and a
**Last 14 days** sparkline.

- **Search this library** filters by name.
- **Layout** switches between **Table** and **Grid** (posters).
- Click a column header to sort by name, views, viewers or watch time. The default is the most viewed first.
- In a shows library, **Retention S1E1 → end** tells, for each series, how many of the people who watched the first
  episode also watched the last one.

Click a title to open its page: see [media pages](/docs/dashboard/media-pages).

### Activity tab

The history of this library only, with the same columns as the [History page](/docs/dashboard/history).

### Statistics tab

![Library statistics](shot:library-stats "The Statistics tab: genres, play method, time to watch, decades and growth.")

| Card | Question it answers | How it is computed |
|---|---|---|
| **Genres** | Which genres are watched? | Watch time of the period per genre. |
| **Playback method** | Does this library stream well? | Share of views in **Direct**, **Direct stream** and **Transcode**. |
| **Time to watch** | How long does a new title wait before someone watches it? | Days between the date the title was added and its first view, for titles first viewed in the period. **Median** (half of the titles waited less), **Average**, and **Items watched**. |
| **Delay from addition to first view** | Same question, with real dates. | Needs the [plugin](/docs/plugin/overview): titles really added in the period, grouped by delay (< 1 h, 1–24 h, 1–7 d, 1–4 wk, > 4 wk), plus how many are not viewed yet. |
| **Decades watched vs catalog** | Do people watch recent or old titles? | Per release decade, the share of the views of the period next to the share of the catalog. A decade with many more views than titles is popular. Titles without a release year are left out. |
| **Growth vs consumption** | Does the library grow faster than it is watched? | Per day, week, month or year (depending on the period): titles **Added** against titles **First watched**. With the plugin, **Removed** titles too. |
| **Never watched** | What is gathering dust? | Titles never watched by anyone, with the date they were added. |

::: tip Real or approximate additions?
Without the plugin, Jellystics only knows the "date created" of the titles still in the catalog: a title added then
deleted is invisible, and a replaced file looks new. With the plugin, additions and removals are recorded as they
happen. The **Growth vs consumption** card says which source it uses, and from which date the real data starts.
:::

## Tips

- Sort the **Items** tab by views with a period of **Last 90 days** to find what is popular right now; sort by name
  in the **Grid** layout to browse like in Jellyfin.
- A library where **Never watched** is above 50 % is a good candidate for a clean-up. The
  [Discover page](/docs/dashboard/discover) lists the biggest unwatched files across all libraries.

## Next steps

::: cards
- [Media pages](/docs/dashboard/media-pages) Movie, series, episode, artist and album pages.
- [Discover](/docs/dashboard/discover) Forgotten and abandoned titles, and the disk space they take.
:::
