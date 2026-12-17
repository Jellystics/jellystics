---
title: Import Playback Reporting
description: Bring the history of the official Jellyfin Playback Reporting plugin into Jellystics, with the method that fits your setup.
---

If you used the official **Playback Reporting** plugin before Jellystics, your past plays are in its database. You can
import them, so your statistics start years ago instead of today. Imports never create duplicates: a play already
recorded by another source is skipped.

## Choose a method

| Method | Use it when | Where |
|---|---|---|
| **1. Through the Jellystics plugin** (recommended) | The Jellystics plugin is installed. | Jellyfin: plugin settings → **Import history** |
| **2. Scheduled task** | Playback Reporting is still installed and you do **not** use the Jellystics plugin. | Jellystics: **Settings → Tasks** |
| **3. File upload** | You only have an export file (TSV or TXT), for example from an old server. | Jellystics: **Settings → Tasks → Import Playback Reporting data** |

Use **one** method. Once the Jellystics plugin is detected, the scheduled task (method 2) does nothing, to avoid
importing the same history twice.

## 1. Through the Jellystics plugin

The plugin reads Playback Reporting's database file directly, repairs what needs repairing, and keeps the result in its
own database. Jellystics then receives it with the normal sync.

::: steps
### Open the plugin settings

In Jellyfin, open **Dashboard → Plugins → Jellystics** (or **Jellystics** in the dashboard menu).

### Check the path

In **Import history**, leave **Path of playback_reporting.db** empty to use the file of the current server
(`<jellyfin data>/playback_reporting.db`), or enter the path of a copy, for example from an old server.

### Start the import

Click **Import history**. The import runs in the background; the status line shows
`read / imported / skipped / repaired`.

### Check the result in Jellystics

Within a minute the plays reach Jellystics. **Settings → Configuration → Data quality** counts them under
**Playback Reporting imports**, with the number of repaired durations.
:::

What it does:

- opens the file **read-only**: Playback Reporting is not modified, and can stay installed;
- gives each row a stable id: running the import again never duplicates anything;
- sets the start to the logged time minus 20 seconds (Playback Reporting logs a play after its first 20 seconds);
- repairs impossible durations: negative → 0, longer than 1.5 × the runtime → the runtime, longer than 12 h when the
  runtime is unknown → 12 h;
- skips rows that overlap a play the plugin recorded itself;
- fills series, season, album, runtime and library from the current library when the item still exists.

## 2. Scheduled task

Jellystics asks the Playback Reporting plugin for its rows through the Jellyfin API, with the key it already uses.

::: steps
### Check that Playback Reporting is installed

It must be installed and active on the Jellyfin server Jellystics is connected to.

### Run the task

In Jellystics, open **Settings → Tasks** and click **Run** on **Jellyfin Playback Reporting Plugin Sync**. Follow
**Task output**: it reports *PlaybackReporting plugin detected*, the number of rows returned, then *PlaybackReporting
plugin sync complete*.

### Schedule it (optional)

To keep importing while you still use Playback Reporting, turn on **Schedule** (default `0 4 * * *`, every night at
4 am) and click **Save**.
:::

Good to know:

- Each run reads only new rows, plus the last 2 days (Playback Reporting keeps updating the duration of recent rows).
- Plays younger than one day are imported by a later run, once their duration is final.
- Rows already recorded by the Jellystics tracker, or being played right now, are skipped. A shift of a whole time
  zone (missing or wrong `TZ`) is recognised too.
- Only movies, episodes and music tracks are imported.

| Task output says | Meaning |
|---|---|
| *Jellystics plugin detected: skipping…* | Use method 1 instead. |
| *PlaybackReporting plugin not detected. Skipping.* | Playback Reporting is not installed on this server. |

## 3. File upload

Use it for a Playback Reporting export file: tab-separated text, one play per line.

::: steps
### Get the file

Export the data from Playback Reporting, or take a file you saved earlier. Jellystics expects at least 9
tab-separated columns per line, in Playback Reporting's order: date, user id, item id, item type, item name, playback
method, client, device, duration in seconds. A first line containing `DateCreated` is treated as a header and skipped.

### Upload it

In Jellystics, open **Settings → Tasks**. In **Import Playback Reporting data**, click **Choose a file**, pick the
`.tsv` or `.txt` file, then click **Import**.

### Read the result

A message says *N entries imported*. Plays already recorded by another source (tracker, plugin, other imports) are
not counted.
:::

- Negative durations become 0, and overlong ones are capped against the runtime of the media.
- Lines with fewer than 9 columns are ignored.
- Uploading the same file again does not duplicate anything.

## After the import

- **Data quality** in **Settings → Configuration** shows the share of the history that comes from Playback Reporting.
  These plays have no pauses, seeks or stop position: completion and “finished” are estimated for them.
- Imported plays count in every statistic, like the others.
- With the Jellystics plugin installed, you can copy everything Jellystics holds, imports included, into the plugin:
  [save the history to the plugin](/docs/plugin/sync#save-the-history-to-the-plugin).

## Next steps

::: cards
- [Install the plugin](/docs/plugin/install) The recommended way to import and record.
- [Tasks](/docs/administration/tasks) Schedules and task output.
:::
