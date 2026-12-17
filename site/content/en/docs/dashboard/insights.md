---
title: Insights
description: How people watch: completion, binges, pauses, weekly rhythm, session length, resumes, rewatches, genres and skipped intros.
---

Insights answers **"how do people watch?"**, not "how much". Do they finish what they start? Do they binge? When do
they watch movies, and when music? Every card follows the period picker and has a **CSV** button.

![Insights page](shot:insights "Insights over the last 90 days: completion distribution, binges, weekly rhythm.")

## Completion distribution

*Views by % reached · the 100 % peak = finished.* Every viewing is put in a 10 % bucket by how far it went (one
person × one title × one day, like everywhere in Jellystics). Two peaks are typical:

- a tall bar at **90–100 %**: people who finished;
- a bar at **0–10 %**: people who opened something and left.

A flat middle is good news: few people give up halfway.

## Finished views by type

The share of viewings that reached 90 % or more, for movies, series and music. Series usually score higher than
movies (episodes are short); music is often lower (people skip).

## Binges

The 10 series with the most **binge days**: days where one person watched **3 or more different episodes** of the
same series. The number of people involved is shown too. Click a series to open it.

## Pauses

*Paused time / watched time.* The 10 titles with the highest ratio of time spent paused to time watched, with the
number of pauses. A 2-hour movie paused 40 minutes in total has a ratio of 33 %. Long pauses are typical of kids'
content and of films watched over dinner.

## Weekly rhythm

Views by day of the week and hour of the day, in the server time zone. The darker the cell, the more views started
then. Use it to plan maintenance: restart Jellyfin when the grid is empty.

## Session length

How long views last, false starts excluded, in buckets from **< 1 min** to **> 2 h**, with the **median** (half
the views are shorter). A median around 45 min on a series-heavy server is normal; a median of 5 min on movies is
worth a look.

## Resumed vs from the start

*Views started 30 s or more into the title.* **From the start** against **Resumed**, with the **Resumed share**. A
high share means people often watch in several sittings.

## Rewatches

*Titles watched several times by the same person.* For movies and episodes, a rewatch is a view on two or more
different days; for tracks, two or more views. The top 10, with who rewatched most (**By**) and the number of views.

## Genres over time

*Hours played per month · top 3 + others.* The three most watched genres, and **Others** for the rest. Each play counts
for the first genre of its title only, so nothing is counted twice; plays of titles without a genre are left out.

## Time of day by type

*Views per local hour*, one line per type: movies, series and music rarely peak at the same hours. Use it to see,
for example, whether music is played during the day and movies late in the evening.

## Most skipped intros

With the [plugin](/docs/plugin/overview) only. The series where episodes are most often skipped forward right after
the start, which is probably the intro: a jump forward of 10 s to 15 % of the runtime (3 min at most) in a play
started from the beginning. The subtitle says how many episode plays the plugin measured.

::: note Shown only with plugin data
The card appears once the plugin has recorded episode plays. When plugin data starts inside the selected period, a
note gives the first date: earlier plays are not counted.
:::

## Tips

- Narrow the period to **Last 7 days** around a holiday to see the rhythm change.
- Compare **Completion distribution** before and after you change a client app: a growing 0–10 % bar often means
  playback errors.

## Next steps

::: cards
- [Discover](/docs/dashboard/discover) What is never watched, or abandoned halfway.
- [Glossary](/docs/help/glossary) Binge, rewatch, resume and completion, defined.
:::
