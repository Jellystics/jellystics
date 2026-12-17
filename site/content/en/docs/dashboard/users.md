---
title: Users
description: The list of Jellyfin users with their activity, retention and share over time, then the page of each person.
---

The users pages answer **"who uses the server, how much, and what do they like?"** The list compares everyone; the
page of a user tells their story: habits, devices, languages, streaks and series in progress.

::: note Only administrators sign in
Jellystics shows the statistics of every Jellyfin user, but only Jellyfin administrators can open the dashboard.
Other users get their own numbers inside Jellyfin with the plugin's
[My statistics](/docs/plugin/my-statistics) page.
:::

## The list of users

![Users list](shot:users "Every user with their watch time, views, split by type and last activity.")

The subtitle reads *9 tracked accounts · 6 active in this period*.

| Column | Meaning |
|---|---|
| **User** | Name and avatar. Click the row to open the user. |
| **Time** | Watch time in the period. |
| **Views** | Views in the period. |
| **Split** | Watch time split between series, movies and music. |
| **Last activity** | Last play ever, whatever the period (*never* if none). |
| **Last 14 days** | Watch time per day over the last 14 days of the period. |

Click a column header to sort. The default is the most watch time first.

### User retention

*Do people come back?* One row per week (the last 8 weeks of the period). **Active** is the number of people who
played something that week (**W0**); **W+1**, **W+2**… say how many of them played something again 1, 2… weeks later.
A row like *8 · 7 · 7 · 6* means a loyal audience; *8 · 3 · 1* means people tried and left.

### Everyone's share over time

Each person's share of the total watch time, week by week (month by month for periods over 120 days), as stacked
areas. **Share in period** gives the total. Use it to see a new user taking over, or the household's habits
changing in the holidays.

## The page of a user

![User page](shot:user "The Overview tab of a user page.")

The header shows the first play date, the favourite device, a red **Watching…** badge when they are playing
something right now, and a **2026 recap** button (see [recaps](/docs/dashboard/recaps)).

### Overview tab

**Tiles**

| Tile | Meaning |
|---|---|
| **Watch time**, **Views** | For the period, with a delta when the comparison is on. |
| **Active days** | Days with at least one play, out of the days of the period, e.g. *18 / 30*. |
| **Current streak** | Consecutive days with at least one play, ending today or yesterday, with the record. |
| **Average completion** | How far this person goes in what they start. |

**Activity over 12 months**: a calendar of the last 12 months, one square per day, darker with more watch time.

**In progress**: the series this person started and has not finished, the most recent first, with the next episode
(*S2 · E5 up next*) and a progress bar (episodes seen ÷ episodes of the series). Click it to open that episode.

**Clock**: views per hour of the day, with the peak hour.

**Profile**: four scores for the period, from 0 to 100 %:

| Score | Meaning |
|---|---|
| **Regularity** | Active days ÷ days of the period. 100 % = every day. |
| **Discovery** | Share of views on titles this person had never watched before the period. High = always something new; low = rewatches. |
| **Concentration** | Share of views on their top 3 titles. High = a few favourites. |
| **Finished views** | Share of views watched to 90 % or more. |

**Streak & records**: the current streak, the best streak, the busiest day, and active days in the last 14.

**Devices & versions**: each device, app and app version with its views. A version older than the newest one seen
for the same app is flagged **outdated**: a good reason to update that TV app.

**Original or dubbed**: views in the original language (with or without subtitles) or dubbed, the audio languages
and the subtitles used. "Original" means the first audio track of the file was played, as files usually list the
original language first. Views of files with a single audio language are not counted.

**Logins**: with the [plugin](/docs/plugin/overview), sign-ins to Jellyfin per device, the last one, and failed
attempts.

**Comparison**: pick another user in **Compare with…** to put both side by side: time, views, regularity and series
share. The choice is kept in the address (`?vs=…`).

![User compared with another user](shot:user-compare "The comparison card with another user.")

### History tab

The [history](/docs/dashboard/history) of this user only, with the same filters.

### Taste tab

The top genres of the period by watch time, in three columns: **Series**, **Movies** and **Music**. A title counts
for each of its genres.

![Taste tab](shot:user-taste "The top genres per type of a user.")

## Tips

- A user with a high **Discovery** score and a low **Finished views** score samples a lot and finishes little: the
  [Discover page](/docs/dashboard/discover) **Abandoned** list will be full of their titles.
- Sort the users list by **Last activity** to find accounts nobody uses any more.
- To stop recording a user (a shared demo account, a test account), switch them off in **Settings → Configuration
  → Tracking**. See [settings](/docs/administration/settings).

## Next steps

::: cards
- [Recaps](/docs/dashboard/recaps) A year or a month of one person, "Wrapped" style.
- [My statistics](/docs/plugin/my-statistics) Let every Jellyfin user see their own numbers.
:::
