---
title: Settings
description: Every section of the Jellystics settings, field by field: Jellyfin server, plugin, data quality, tracking, tasks, backups, logs, webhooks, API keys, notifications and about.
---

Open the settings from the user menu (top right) → **Settings**. The settings have eight sections, listed on the left:
**Configuration**, **Tasks**, **Backup**, **Logs**, **Webhooks**, **API keys**, **Notifications** and **About**.
Each section has its own address (`/settings/config`, `/settings/tasks`…).

Some things are **not** set here: the database, the secret and the port are environment variables, read at start-up
(see [environment variables](/docs/administration/environment-variables)).

## Configuration

![Settings, configuration](shot:settings-config "The Configuration section: Jellyfin server, plugin, data quality, tracking and time zone.")

### Jellyfin server

*Connection used to read libraries, users and sessions.*

| Field | What to enter |
|---|---|
| **Jellyfin URL** | The address Jellystics uses to reach Jellyfin, with `http://` or `https://`, for example `http://192.168.1.10:8096` or `http://jellyfin:8096` when both run in the same Docker network. No trailing path. |
| **API key** | A Jellyfin API key. **Leave empty to keep the current key.** Create one in Jellyfin: **Dashboard → API Keys → +**. |
| **Public Jellystics URL** | Optional. The address of Jellystics as you open it, e.g. `https://stats.example.com`. Only used as the default bot avatar of Discord notifications (`<url>/logo.png`). |

**Test connection** checks the URL with the key you typed (so it needs the key) and answers *Connected to
<server name>* or *Connection failed: …*. **Save** stores the values.

::: warning Changing server
Pointing Jellystics to another Jellyfin server keeps the history of the first one in the database. User and item ids
of the new server will not match. Use a separate Jellystics instance (and database) per Jellyfin server.
:::

### Jellystics plugin

The state of the [Jellystics plugin](/docs/plugin/overview) on your Jellyfin server.

![Plugin card](shot:settings-plugin "The plugin card and the data quality card.")

| State | Meaning |
|---|---|
| **Active** | The plugin answered less than 2 minutes ago. It records the plays; the built-in tracker stays quiet. |
| **Not syncing** | No successful sync for more than 2 minutes. The built-in tracker records plays meanwhile, so nothing is lost. |
| **Not detected** | The plugin is not installed. The card shows the repository URL to add in Jellyfin. |

The card also shows the plugin **Version**, the **API schema**, the **Last sync**, the **Plays synced**, the last
error, the state of the **"My statistics" page**, and two buttons: **Save the history to the plugin** and
**Resync from the plugin**. All of it is explained in [sync with Jellystics](/docs/plugin/sync).

### Data quality

*Where the plays of the period come from, and how precise each source is.* For the selected period: the share of
watch time recorded by the **Jellystics plugin**, the **Jellystics tracker**, **Playback Reporting imports**,
**Other imports** and **Restored backup**, then which details were captured (stop position, audio and subtitle
track, playback details, transcode details). See [collected data](/docs/plugin/collected-data).

### Tracking

*Untracked libraries and users are ignored by the activity tracker.* One switch per library and per user.

- Switching a **user** or a **library** off stops their plays from being recorded from then on, whatever records them:
  the built-in tracker, the Jellystics plugin, the Playback Reporting sync or a TSV import. A play in progress is
  dropped.
- Past plays stay in the history, and restoring a backup brings back everything it holds.

### Timezone

The server time zone (the `TZ` variable), used for every "day", "hour" and "weekday" of the statistics and for the
schedules. It is read-only here: change `TZ` and restart the container.

## Tasks

Run the synchronisations and backups now or on a schedule, import a Playback Reporting file, and watch the output.
See [tasks](/docs/administration/tasks).

## Backup

Create, download, restore and delete backups. See [backup and restore](/docs/administration/backup-restore).

The section also has a **Log retention** card: task log entries older than that number of days (30 by default) are
deleted, once a day and at start-up.

## Logs

The last task runs with their result. See [logs](/docs/administration/logs).

## Webhooks

Discord notifications for tasks, backups and API keys. See [webhooks](/docs/integrations/webhooks).

## API keys

Keys for Prometheus. See [API keys](/docs/administration/api-keys).

## Notifications

Playback notifications on your phone, through the installed app. See
[push notifications](/docs/integrations/push-notifications).

## About

![Settings, about](shot:settings-about "Installed and latest version, and links.")

**Installed version**, **Latest version** (read from the GitHub tags of the project when the page opens), and a badge
**Up to date** or **Update available** with **Download the update** (the release notes), or **Could not check for
updates** when GitHub cannot be reached. **Check for updates** asks again. **GitHub repository** and **Open an issue** open the project. To update, see
[update Jellystics](/docs/getting-started/update).

## Next steps

::: cards
- [Tasks](/docs/administration/tasks) Schedule the syncs and the backups.
- [Backup and restore](/docs/administration/backup-restore) Protect your history.
:::
