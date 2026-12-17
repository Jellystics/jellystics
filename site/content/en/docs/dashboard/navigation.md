---
title: Find your way around
description: The sidebar, the search palette, the period picker and comparison, CSV exports, themes, languages and the user menu.
---

Every page of the dashboard shares the same frame: a sidebar on the left, a top bar with the breadcrumbs, the
search button, the period picker and your user menu. Learn these once and every page reads the same way.

![The overview page in its frame](shot:overview "The sidebar on the left, the top bar with the breadcrumbs, the period picker and the user menu.")

## The sidebar

The pages are grouped by the question they answer:

| Group | Pages | Use it to… |
|---|---|---|
| **Observe** | [Overview](/docs/dashboard/overview), [Live](/docs/dashboard/live), [History](/docs/dashboard/history) | see what happens now and what happened in a period. |
| **Explore** | [Libraries](/docs/dashboard/libraries), [Users](/docs/dashboard/users) | drill into one library, one title or one person. |
| **Understand** | [Insights](/docs/dashboard/insights), [Discover](/docs/dashboard/discover), [Playback](/docs/dashboard/playback) | find habits, forgotten content and streaming problems. |

**Live** shows a red dot with the number of active playbacks as soon as someone presses play. On a phone the sidebar
becomes a menu button (☰) at the top left.

![Overview on a phone](shot:overview-mobile "On a phone, the sidebar opens from the menu button.")

## Search and commands: <kbd>Ctrl</kbd> <kbd>K</kbd>

Press <kbd>Ctrl</kbd> <kbd>K</kbd> (<kbd>⌘</kbd> <kbd>K</kbd> on a Mac), or click **Search** in the sidebar or the
magnifier in the top bar. The command palette opens.

![Command palette](shot:search "Type a few letters: titles, episodes, tracks and users appear, then the pages and actions.")

- **Type a title or a name.** It searches movies, series, episodes, albums, artists, tracks and users (8 of each at
  most, names starting with what you typed first). Each result shows its kind and its parent, for example
  *Episode · Severance · 2025*.
- **Jump to a page.** Type `hist` and press <kbd>Enter</kbd> to open **History**.
- **Run an action.** **Sync** starts a **Full Jellyfin Sync** right away; **Toggle theme** switches light and dark.
- Use <kbd>↑</kbd> <kbd>↓</kbd> to move, <kbd>Enter</kbd> to open, <kbd>Esc</kbd> to close.

::: tip The period follows you
Opening a page or a title from the palette keeps the period you selected. Looking at the last 7 days on the overview
and searching *Dune: Part Two* opens the movie on the same 7 days.
:::

## The period picker

Almost every number in Jellystics is computed over a period. The picker in the top bar sets it for the whole
dashboard.

![Period picker](shot:period-picker "Presets, a custom range and the comparison switch.")

| Choice | Period |
|---|---|
| **Today** | Since midnight. |
| **Last 7 days**, **Last 30 days**, **Last 90 days** | The last 7, 30 or 90 days, today included. **Last 30 days** is the default. |
| **Month to date** | From the 1st of the current month. |
| **Year to date** | From January 1st. |
| **All time** | From the first play ever recorded. |
| **Custom range…** | Pick **From** and **To**, then **Apply**. Both days are included. |

Days start at midnight in the time zone of the server (the `TZ` variable, see
[environment variables](/docs/administration/environment-variables)), not in the time zone of your browser.

The Live page, the recaps and the settings have their own dates: the picker is hidden there.

### Compare to previous period

Switch on **Compare to previous period** to put every number next to the same number for the period just before
(same number of days). On the overview, the chart draws the previous period as a grey line and each tile gets a
delta:

- counts (watch time, views, clicks, users) show a relative change, for example **+12 %**;
- ratios (completion) show a change in **points**, for example **+3 pts** when 61 % becomes 64 %.

The comparison is used by the overview, the user pages and the playback page. It is not available with **All time**.

![Overview with the comparison](shot:overview-compare "The previous period appears as a grey line, and every tile shows its change.")

## Everything is in the address

The period, the filters, the open tab, the sort order and the history view are all stored in the URL. Bookmark a
view, share it with another administrator, or use the browser's back button: you get exactly the same page back.

For example `/history?range=7d&view=calendar` opens the history calendar on the last 7 days, and
`/users/<id>?tab=taste` opens the **Taste** tab of a user.

## Download any chart as CSV

Every chart card has a **CSV** button in its top right corner. It downloads the numbers behind the chart, as they are
drawn (dates, values, labels), ready for a spreadsheet. The file is UTF-8 with a header row.

The history table has a larger **Export** button: it asks the server for the whole filtered history, every row, not
just the page you see. See [History](/docs/dashboard/history).

## Clickable things

A rule that holds everywhere: if it is a title, a user or a bar with a name, it is a link.

- Bars in **Top content** open the title; bars in **Users** open the user.
- Dots of **All plays** open the title of that play.
- Episode bars of **Retention per episode** open the episode.
- Client and device cells in the history add a filter.
- Breadcrumbs at the top take you back up: *Libraries › Movies › Dune: Part Two*.

## The user menu

Click your name at the top right.

| Entry | What it does |
|---|---|
| **Light theme** / **Dark theme** | Switches the theme. Without a choice, the dashboard follows your system setting. The choice is saved in this browser. |
| **Language** | **English**, **Français**, **Español**. Saved in this browser. |
| **Settings** | Opens [the settings](/docs/administration/settings). |
| **Log out** | Ends this session and revokes its Jellyfin token. See [sign-in and sessions](/docs/administration/sign-in-and-sessions). |

![Overview in the light theme](shot:overview-light "The light theme.")

## Empty states and errors

- **No data for this period**: nothing was recorded in the period. Widen it, or wait for new plays.
- **Data collected since…**: the card uses details Jellystics only records since a given version (bitrate, network,
  transcode reasons). Older plays are not counted in that card.
- **Could not load…** with **Retry**: the request failed. Check that Jellystics and its database run; see
  [troubleshooting](/docs/help/troubleshooting).

## Next steps

::: cards
- [Overview](/docs/dashboard/overview) What each tile and chart of the home page means.
- [Glossary](/docs/help/glossary) Clicks, views, completion and the other definitions.
:::
