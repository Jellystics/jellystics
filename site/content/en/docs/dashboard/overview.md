---
title: Overview
description: The home page of Jellystics, tile by tile and chart by chart, with how each number is computed.
---

The overview answers **"how much is my server used, by whom, and for what?"** over the selected period. It is the
first page after sign-in and the one to look at once a week.

![Overview, last 30 days](shot:overview "The overview over the last 30 days: the tiles, watch time per day, all plays and plays by library.")

The subtitle under the title sums it up, for example *1,284 views · 9 active users in this period*.

## The five tiles

| Tile | What it counts | How to read it |
|---|---|---|
| **Watch time** | The time really spent watching or listening, pauses excluded, summed over every play (even plays shorter than 30 s). | The best measure of how much the server is used. |
| **Views** | Plays with at least **30 seconds** really watched. | "How many times something was actually watched." |
| **Clicks** | Every play started, whatever its length. | Clicks minus views = false starts: someone pressed play, then changed their mind. |
| **Active users** | People with at least one play in the period. | |
| **Average completion** | How far people go in what they start, on average (see below). | 70 % means people watch on average 70 % of what they open. |

Each of the first three tiles has a small curve (its daily trend). **Click a tile** to choose what the big chart
below shows: watch time, views or clicks. The choice is kept in the address (`?metric=views`).

### How completion is computed

For one play, completion = the furthest point reached ÷ the length of the title, capped at 100 %. "Furthest point" is
the larger of the stop position and the time watched, so skipping the end credits still counts as finished.

A person who watches the same episode in two sittings on the same day counts **once**, with their best value: the
average is made over *one person × one title × one day*. Titles without a known length are left out.

::: note
Plays still in progress (open plays recorded by the plugin) are not counted in the completion until they end.
:::

## Watch time, views or clicks per day

The big chart shows the selected metric (**Watch time per day**, **Views per day** or **Clicks per day**) for each
day of the period. Periods longer than about 13 months are drawn per week instead, so the chart stays readable.

With [Compare to previous period](/docs/dashboard/navigation) on, the previous period is drawn as a grey line on top,
aligned day by day: the first day of this period against the first day of the previous one.

## All plays

One dot per play: horizontally **when it started**, vertically **how many minutes were watched**, coloured by type
(movie, series, music). It shows at a glance:

- the evening and weekend clusters;
- long movie nights (dots high up) against short music plays (dots near the bottom);
- false starts (a line of dots at zero).

Hover a dot to see the title, the user and the duration. **Click a dot** to open the title. The chart shows the 5,000
most recent plays of the period at most; a note says so when the limit is reached.

## Plays by library

Views per day (per week on long periods) and per library, as stacked areas. Use it to see which library drives the
activity: a new season in *Shows*, a music phase, the kids' library on Wednesday afternoons.

## Top content

The 8 titles with the most views, then the most watch time. The switch at the top filters **All**, **Movies**,
**Series** or **Music**. A series counts the views of all its episodes; music is grouped by album. Click a bar to open
the title.

## Live

The first two playbacks running right now, updated in real time, with a **See all →** link to the
[Live page](/docs/dashboard/live).

## Users

The 8 people with the most watch time in the period. Click a name to open their page.

## By type

Two bars:

1. the share of **watch time** per type (series, movies, music);
2. the share of **views** per play method: **Direct** (the file is sent as is), **Direct stream** (repackaged, same
   codecs), **Transcode** (re-encoded by the server).

A large transcode share is the first hint of a client or bandwidth problem. The [Playback page](/docs/dashboard/playback)
explains why.

## When

A grid of the 7 days of the week by the 24 hours of the day. The darker a cell, the more views started in that hour.
Hours are those of the server time zone.

## Peak concurrent streams

For each day, the largest number of plays running at the same time. A play running across midnight is counted on
both days. Use it to size your server: if the peak is often 4 and two of them transcode, your CPU or GPU must handle
two transcodes at once.

## On this day

What was watched on today's date in earlier years, with who watched it and the year. A small nostalgia card: it
ignores the period picker.

## Tips

- Switch the main chart to **Clicks** and compare with **Views**: a gap that grows means more false starts, often a
  client that fails to play a file.
- **Last 7 days** with **Compare to previous period** is the quickest weekly check.
- Every chart has a **CSV** button to get its numbers.

## Next steps

::: cards
- [Live](/docs/dashboard/live) What is playing right now, and how it streams.
- [History](/docs/dashboard/history) Every play, one row each, with filters.
- [Glossary](/docs/help/glossary) All the definitions in one table.
:::
