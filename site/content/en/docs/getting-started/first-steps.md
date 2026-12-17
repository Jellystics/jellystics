---
title: First steps
description: Run the first full sync, schedule the tasks, choose what to track and check that plays are recorded.
---

Jellystics is installed and you are signed in. A few minutes of setup now give you a complete catalog, nightly syncs
and backups, and statistics you can trust.

::: steps
### Run the first full sync

Jellystics does not copy your libraries and users on its own right after the setup. Start it by hand:

1. Open **Settings → Tasks**.
2. On **Full Jellyfin Sync**, click **Run**.
3. Follow the progress in **Task output** at the bottom of the page.

![Tasks settings](shot:settings-tasks "Settings → Tasks: run a task by hand, schedule it with a cron expression, follow its output.")

A large library takes a few minutes. When it is done, **Libraries** and **Users** in the menu list your content and
your Jellyfin users.

::: tip Faster: the command palette
Press <kbd>Ctrl</kbd> <kbd>K</kbd> (<kbd>⌘</kbd> <kbd>K</kbd> on a Mac) and choose **Sync** to start the same full sync
from anywhere.
:::

### Save the schedules

Tasks are scheduled with 5-field cron expressions (`minute hour day month weekday`) in your `TZ` time zone.

| Task | Suggested schedule | Why |
|---|---|---|
| **Full Jellyfin Sync** | `0 0 * * *` (every night at midnight) | Keeps the catalog and the users up to date. |
| **Recently Added Sync** | `0 * * * *` (every hour) | New items appear within the hour. |
| **Backup** | `0 3 * * *` (every night at 3 am) | A backup in `/app/data/backups` every night. |

For each task, turn on **Schedule** if needed, check the **Cron expression** and click **Save**. You should see
*Schedule saved*.

::: warning Save the full sync schedule once
On a new installation, the nightly **Full Jellyfin Sync** is only scheduled once a task setting has been saved. Click
**Save** on its cron expression once, even if you keep `0 0 * * *`.
:::

Leave **Jellyfin Playback Reporting Plugin Sync** off unless you want to import the history of the official Playback
Reporting plugin: see [Import Playback Reporting](/docs/integrations/import-playback-reporting).

### Choose what to track

**Settings → Configuration → Tracking** lists your libraries and users. Turn off the ones Jellystics should ignore,
for example a test account or a library of home videos.

::: note
Untracked libraries and users are ignored by the Jellystics tracker. The plugin records everything on the Jellyfin side,
so plays it records are still synced.
:::

### Check the time zone

The **Timezone** card at the bottom of **Settings → Configuration** shows the time zone Jellystics uses. If it says
`UTC` and you are not in UTC, add `TZ` to the compose file and run `docker compose up -d`.

### Play something

Start any movie or episode in Jellyfin. Within 5 seconds it appears on the **Live** page, with the user, the device,
and whether it plays directly or is transcoded.

![Live page](shot:live "The Live page: every active stream, its play method and bitrate, and today's concurrent streams.")

Stop it after a minute: the play shows up in **History**. Plays shorter than 30 seconds are *clicks*, not *views*, so
they do not count in most charts.

### Install the plugin (recommended)

For exact watch time, skipped intros, library events and a **My statistics** page for every user:
[install the plugin](/docs/getting-started/install-plugin).
:::

## Optional next steps

| To | Go to |
|---|---|
| Get your history from the official Playback Reporting plugin | [Import Playback Reporting](/docs/integrations/import-playback-reporting) |
| Be told on Discord when a task fails or a backup is done | [Webhooks](/docs/integrations/webhooks) |
| Get a phone notification when someone starts a movie | [Push notifications](/docs/integrations/push-notifications) |
| Plug Prometheus and Grafana | [Prometheus](/docs/integrations/prometheus) |
| Open the dashboard from outside your home | [Reverse proxy](/docs/administration/reverse-proxy) |

## Next steps

::: cards
- [Find your way around](/docs/dashboard/navigation) Menu, period picker, search and shortcuts.
- [The overview](/docs/dashboard/overview) Read the main page.
- [Backups](/docs/administration/backup-restore) What is saved and how to restore.
:::
