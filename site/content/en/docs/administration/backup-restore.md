---
title: Backup and restore
description: Create, schedule, download and restore Jellystics backups, move to a new server, and make a full database dump.
---

Your viewing history is the one thing Jellystics cannot rebuild: the catalog comes back with a sync, the plays do
not. This page shows the two ways to protect it:

| | Jellystics backup (JSON) | Database dump (`pg_dump`) |
|---|---|---|
| Made from | **Settings → Backup**, or the **Backup** task | A command on the host |
| Contains | Libraries, titles, seasons, episodes, users, **every play**, Playback Reporting rows not imported yet | **Everything**: plays, catalog, settings, API keys, webhooks, schedules, sessions |
| Restores into | Any Jellystics, even one that already has data (merge) | An empty database (replace) |
| Also reads | Old Jellystics backups and **Jellystat** backups | — |
| Best for | Regular automatic backups, merging histories, coming from Jellystat | Moving to a new server, disaster recovery |

::: tip With the plugin, you have a third copy
The [Jellystics plugin](/docs/plugin/sync) keeps its own copy of every play it records inside Jellyfin. Use
**Save the history to the plugin** once to copy the plays Jellystics recorded itself (tracker, imports) there too.
:::

## Jellystics backups

![Settings, backups](shot:settings-backup "The backups list with the actions menu of a backup.")

### Create a backup now

::: steps
### Open the backups
**Settings → Backup**.

### Click Create a backup
The button shows **Creating…**, then *Backup created*. The new file appears in the list with its date and size.

### Check the file
The file is written in the container under `/app/data/backups/`, named after the date, for example
`backup_2026-12-17 03-00-00.json`. List it from the host:

```bash
docker exec jellystics ls -lh /app/data/backups
```
:::

The file is written to a temporary name first and renamed when complete: a backup that fails halfway never
leaves a broken file.

### Schedule a daily backup

::: steps
### Open the tasks
**Settings → Tasks**.

### Switch on the Backup schedule
Switch **Schedule** on for **Backup**. The default `0 3 * * *` runs every day at 3:00 (server time zone).

### Save
Click **Save**. To be told when it is done, add a Discord [webhook](/docs/integrations/webhooks) with
**Backup completed**.
:::

::: warning Only the 5 most recent backups are kept
After each new backup, Jellystics deletes every `.json` file of `/app/data/backups` beyond the 5 most recent (by
file date). Copy the backups you want to keep somewhere else.
:::

### Copy the backups off the server

The backups live in the `jellystics-backup-data` volume, on the same disk as the database. Copy them elsewhere
regularly:

```bash
mkdir -p ~/jellystics-backups
docker cp "jellystics:/app/data/backups/." ~/jellystics-backups/
```

or download one from **Settings → Backup**: open the **⋮** menu of the row → **Download**.

::: danger Keep backups private
A backup holds the complete viewing history of every user of your server. Store it like personal data.
:::

### What a backup does not contain

The settings (Jellyfin URL and API key, untracked users), the task schedules, the API keys, the webhooks, the push
subscriptions, the dashboard sessions and the music tracks and artists. After restoring into a new installation,
set these again and run a **Full Jellyfin Sync**: the catalog, including music, comes back from Jellyfin.

## Restore a backup

A restore **merges** the backup into the current database:

- titles, users and plays of the backup are written over the rows with the same id;
- plays of the backup that are the same play as one already recorded by another source (same person, same title,
  started within 2 minutes, similar duration) are skipped, so a restore never creates duplicates;
- nothing that is not in the backup is deleted.

::: steps
### Open the backups
**Settings → Backup**.

### Choose the backup
Open the **⋮** menu of the backup → **Restore**.

### Confirm
The dialog reads *Restoring "backup_….json" overwrites the current data.* Click **Restore**.

### Wait for the end
*N rows restored* appears when the rows are written. The statistics are then refreshed in the background: give it a
minute on a large history. The restore is listed as **Import JSON Backup** in [the logs](/docs/administration/logs).

### Re-read the plugin
If the plugin is installed, Jellystics re-reads everything it recorded after a restore (automatically). Its version
of a play replaces the restored one.
:::

### Restore a file from another machine

To restore a backup made elsewhere (another Jellystics, or Jellystat), put the file in the backups folder of the
container, then restore it from the list:

::: steps
### Copy the file into the container
```bash
docker cp "backup_2026-12-01 03-00-00.json" "jellystics:/app/data/backups/"
```

### Refresh the page
**Settings → Backup**: the file appears in the list.

### Restore it
**⋮** → **Restore**, as above.
:::

::: note Upload a backup
**Upload a backup** accepts `.json` files and stores them in `/app/data/imports`, not in the backups list. In this
version an uploaded file does not show up in the list: use the `docker cp` method above to restore it.
:::

### Coming from Jellystat

A Jellystat backup is a JSON file too. Restore it the same way: Jellystics recognises the Jellystat format and reads
its libraries, titles, users and plays. Then run a **Full Jellyfin Sync** so the catalog is complete.

## Full database dump

For a complete copy (settings included), dump the PostgreSQL database. With the default compose file (database
container `jellystics-db`, user `postgres`, database `jellystics`):

::: steps
### Dump the database
```bash
docker exec jellystics-db pg_dump -U postgres -Fc jellystics > jellystics-$(date +%F).dump
```

### Check the dump
```bash
ls -lh jellystics-*.dump
```
A few megabytes to a few hundred, depending on your history. An empty or tiny file means the command failed: read
its error.
:::

### Restore a dump on a new server

::: steps
### Start only the database
On the new server, with the same compose file:

```bash
docker compose up -d jellystics-db
```

### Restore the dump
```bash
docker exec -i jellystics-db pg_restore -U postgres -d jellystics --clean --if-exists < jellystics-2026-12-17.dump
```

### Start Jellystics
```bash
docker compose up -d
```
Use the same `JWT_SECRET` as before to keep the dashboard sessions; with a new one, everyone signs in again.

### Check
Open the dashboard: the history, the settings and the API keys are back. If Jellyfin has a new address, update it in
**Settings → Configuration**.
:::

::: warning Stop Jellystics during a restore
Never restore a dump while Jellystics is running on that database. Stop it first: `docker compose stop jellystics`.
:::

## Next steps

::: cards
- [Tasks](/docs/administration/tasks) Schedule the backup task.
- [Webhooks](/docs/integrations/webhooks) Get a Discord message after each backup.
- [Update Jellystics](/docs/getting-started/update) Make a backup before every update.
:::
