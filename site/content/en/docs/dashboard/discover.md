---
title: Discover
description: What sleeps in your libraries: titles never watched, titles abandoned halfway, new additions and the disk space they take.
---

Discover answers **"what in my libraries is never watched, or was given up halfway?"** Use it to recommend
something to your household, or to free disk space.

![Discover page](shot:discover "Never watched, abandoned and added titles, and storage against viewing.")

The page covers movies and series (albums in a music library). Archived titles (removed from Jellyfin) are left out.

## Never watched

*Oldest additions first.* Titles nobody has ever watched, all time, with the date they were added. The tile under the
title gives their number, their share of the catalog and their size on disk, for example
*38 % of the catalog · 1.9 TB*.

The list ignores the period picker: "never" means never.

## Abandoned

*Last played more than 60 days ago.* Titles someone started and left, with who and how far:

- a **movie** is abandoned when that person's best completion is between **10 % and 80 %** and their last play was
  more than 60 days ago (*stopped at 42 %*);
- a **series** is abandoned when that person watched between **10 % and 80 %** of its episodes and their last
  episode was more than 60 days ago (*7 of 18 ep.*).

The 20 most recent are listed. Below 10 % it was a quick look; above 80 % the person almost finished. Like **Never
watched**, the list is all time.

::: tip Use it as a to-watch list
**Abandoned** is often a list of things people meant to finish. Sending *"you stopped Shōgun at episode 7"* works
better than any recommendation algorithm.
:::

## Added in the period

Titles added to the catalog during the selected period, with how many have been watched since (*12 already
watched*). A low number after a big import means the additions do not match what people want.

## Storage vs viewing

*Large files never watched.* One dot per title among the 300 largest on disk: horizontally its size, vertically its
views in the period. Titles with no view in the period are drawn in red, the others in the accent colour; the bottom
right corner (*large and never watched ↘*) is where your disk space goes for nothing. Hover a dot for its title.

The **CSV** button exports the titles with their size in GB and their views.

## How the sizes are known

Sizes come from the file information Jellyfin reports during the sync: a movie is its file, a series is the sum of
its episodes, an album the sum of its tracks. Titles without a known size are left out of the storage chart.

## Next steps

::: cards
- [Libraries](/docs/dashboard/libraries) The never-watched list of each library, and its growth.
- [Playback](/docs/dashboard/playback) How the watched titles are streamed.
:::
