---
title: Scheduled tasks
description: The four Jellystics tasks, what each one does, how to run them now, how to schedule them with cron, and the jobs that always run in the background.
---

Tasks keep the Jellystics catalog in step with Jellyfin and make backups. Open **Settings → Tasks**.

![Settings, tasks](shot:settings-tasks "The four tasks with their last run, the schedule switch and the cron expression.")

## The four tasks

| Task | What it does | Default schedule |
|---|---|---|
| **Full Jellyfin Sync** | Reads every user, library, movie, series, season, episode, album and track from Jellyfin. Marks what was removed from Jellyfin as archived. The scheduled run then refreshes the IP geolocation cache. | Every day at midnight (`0 0 * * *`). Always on. |
| **Recently Added Sync** | Reads users, libraries and the **200 newest items of each type** in each library. Fast: use it to see new titles quickly. | Every hour (`0 * * * *`), **off** until you switch it on. |
| **Backup** | Writes a backup file. See [backup and restore](/docs/administration/backup-restore). | Every day at 3:00 (`0 3 * * *`), **off** until you switch it on. |
| **Jellyfin Playback Reporting Plugin Sync** | Imports the history of the official Playback Reporting plugin through the Jellyfin API. Skipped when the Jellystics plugin is detected (the plugin imports that history itself). | Every day at 4:00 (`0 4 * * *`), **off** until you switch it on. |

Only libraries of type movies, shows and music are synced. Other libraries are skipped (the task output says
*Skipping library … not tracked*).

::: tip The sync does not record plays
Plays are recorded continuously by the [plugin](/docs/plugin/tracking) or by the built-in tracker, whatever the
tasks. The sync brings the catalog (titles, durations, genres, sizes) and the users. Switch on **Recently Added
Sync** if you add titles often and want their library pages up to date within the hour.
:::

## Run a task now

::: steps
### Open the tasks
**Settings → Tasks**.

### Click Run
Click **Run** next to the task. A *Task started* message appears, the button becomes a **Running** badge.

### Follow the output
The **Task output** card at the bottom streams what the task does, for example:

```txt
[Full Jellyfin Sync] Task started
[0%] Starting full Jellyfin sync...
[5%] Syncing users...
[15%] Found 4 libraries.
[15%] Syncing library: Movies (movies)...
[92%] Refreshing statistics views...
[100%] Full sync complete in 48213ms.
[Full Jellyfin Sync] Task completed in 48220ms
```

### Check the result
When it ends, the line shows **Last run** with the date. A failed run appears in red in
[the logs](/docs/administration/logs).
:::

You can also start a **Full Jellyfin Sync** from anywhere with <kbd>Ctrl</kbd> <kbd>K</kbd> → **Sync**.

::: note One task at a time
Jellystics runs one task at a time. **Run** is refused while another task runs (*Another task is already running*): try
again when the **Running** badge is gone. A scheduled task that falls due meanwhile waits for its turn. The badge shows
on every task while one of them runs.
:::

## Schedule a task

::: steps
### Switch the schedule on
For **Recently Added Sync**, **Backup** and **Jellyfin Playback Reporting Plugin Sync**, switch **Schedule** on. The
**Full Jellyfin Sync** has no switch: it is always scheduled.

### Write the cron expression
**Cron expression** takes five fields: `minute hour day month weekday`. Times are in the server time zone (`TZ`).

| Expression | Runs |
|---|---|
| `0 * * * *` | Every hour, on the hour. |
| `*/30 * * * *` | Every 30 minutes. |
| `0 3 * * *` | Every day at 3:00. |
| `30 2 * * 1` | Every Monday at 2:30. |
| `0 4 1 * *` | The 1st of every month at 4:00. |

### Save
Click **Save**. *Schedule saved* confirms it, and the scheduler reloads at once.
:::

An invalid expression is refused: by the form when it does not have five fields (`Expected 5 fields, e.g. 0 * * * *`),
and by the server when a value is out of range.

## Import a Playback Reporting file

**Import Playback Reporting data** takes a `.tsv` or `.txt` file exported from the official Jellyfin Playback
Reporting plugin. Each line becomes a play; plays already recorded by another source are skipped. See
[import Playback Reporting](/docs/integrations/import-playback-reporting).

## Background jobs

These jobs are not in the list. They always run:

| Job | When | What it does |
|---|---|---|
| Built-in tracker | Every 5 seconds | Reads the Jellyfin sessions, records finished plays (when the plugin is not active) and pushes the live sessions to the dashboard. |
| Plugin sync | Every 30 seconds | Pulls new plays and events from the [Jellystics plugin](/docs/plugin/sync). Does nothing without the plugin. |
| IP geolocation | 2 minutes after start, then daily, and after each scheduled full sync | Locates new remote IPs when GeoLite credentials are set. |
| Session clean-up | Daily | Revokes the dashboard sessions unused for 400 days. |

## Next steps

::: cards
- [Logs](/docs/administration/logs) Find out why a task failed.
- [Backup and restore](/docs/administration/backup-restore) Schedule your backups.
:::
