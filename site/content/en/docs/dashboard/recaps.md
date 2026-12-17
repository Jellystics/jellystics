---
title: Recaps
description: A yearly or monthly summary of one person, in the spirit of "Wrapped": hours, favourites, records and a ranking.
---

A recap answers **"what was my year (or my month) on the server?"** It sums up one person over a calendar year or a
calendar month: total hours, favourite series, movies and artists, records, and how their ranking changed. Show it
to your family at the end of December.

![Yearly recap](shot:recap "The 2026 recap of a user.")

## Open a recap

- From a user page, click **2026 recap** (the current year) at the top right.
- From the address: `/users/<id>/recap/2026` for a year, `/users/<id>/recap/2026-11` for a month.

The switch under the title moves between the year and its last three months (never in the future). A recap has its
own dates: the period picker is hidden. Months and years start at midnight in the server time zone.

## What it shows

**The headline**: the hours played, then *"played, i.e. 9 full days · 412 views · 187 active days"*. "Full days"
is the watch time divided by 24 hours.

**Top series**, **Top movies**, **Top artists**: the 5 favourites of the period. Series and artists are ranked by
time, movies by views. Click one to open its page.

**By month** (yearly recap) or **By day** (monthly recap): hours played per month or per day. The busiest bar is
highlighted.

**Records**

| Record | Meaning |
|---|---|
| **Best month** / **Best day** | The month or day with the most hours. |
| **Biggest binge** | The most episodes of one series watched in one day, with the series and the date. |
| **Longest streak** | The longest run of consecutive days with at least one view. |

**Artist discovery**: per month or per day, the artists this person listened to **for the first time ever**.

**Ranking with change**: the 10 most viewed titles of the period with their rank in the previous period (the year
or month before): **up**, **down**, **same**, or **new** when the title was not played before.

## Errors

- **Invalid period** with *Use a year (2026) or a month (2026-11)*: the address does not contain a valid period.
- **User not found**: the user id is unknown. Open the recap from the user page instead.
- **Nothing in this period**: no play recorded in that year or month.

::: tip Every Jellyfin user, not only admins
The recap is a dashboard page, so only administrators see it. Your users can follow their own numbers with the
plugin's [My statistics](/docs/plugin/my-statistics) page inside Jellyfin.
:::

## Next steps

::: cards
- [Users](/docs/dashboard/users) The full page of a person.
- [Insights](/docs/dashboard/insights) How the whole household watches.
:::
