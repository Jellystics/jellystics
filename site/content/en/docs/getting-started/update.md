---
title: Update
description: Update Jellystics and its plugin, pin a version, and know what happens to your data during an update.
---

Updating Jellystics means pulling a newer image and recreating the container. Your history is in the PostgreSQL volume
and is kept; database changes are applied automatically when the new version starts.

## Know when an update is out

**Settings → About** shows the **Installed version** and the **Latest version**, with **Check for updates**. When a
newer version exists, it reads **Update available**, and **Download the update** opens the latest release on GitHub,
with its notes.

![About settings](shot:settings-about "Settings → About: the installed version, the latest release and links.")

## Update Jellystics

::: steps
### Create a backup

Open **Settings → Backup** and click **Create a backup**. If anything goes wrong, you can restore it. See
[backup and restore](/docs/administration/backup-restore) for what a backup contains.

### Pull the new image

In the folder of your `docker-compose.yml`:

```bash
docker compose pull
```

### Recreate the containers

```bash
docker compose up -d
```

Compose recreates only the containers whose image changed. Jellystics stops for a few seconds; plays in progress are
picked up again by the next poll, or kept by the plugin if it is installed.

### Check the logs and the version

```bash
docker compose logs --tail 50 jellystics
```

The logs end with `Jellystics listening on :3000`. **Settings → About** shows the new **Installed version** and
*Up to date*.

### Clean up old images (optional)

```bash
docker image prune
```
:::

## Image tags

| Tag | Content | Use it when |
|---|---|---|
| `latest` | The latest stable release. | You want updates with `docker compose pull`. |
| `v1.7.0` (any release tag) | Exactly that version. | You want to choose when to update. Change the tag in the compose file, then pull. |
| `beta` | The latest beta or release candidate. | You want to test what comes next. Not for your main server. |

```yaml title="docker-compose.yml (pinned version)"
  jellystics:
    image: ghcr.io/jellystics/jellystics:v1.7.0
```

Releases and their notes are on [GitHub](https://github.com/Jellystics/Jellystics/releases).

::: warning Do not update PostgreSQL by changing its tag
The `postgres:18.1` image is the database server. A new **major** version of PostgreSQL (19, 20…) cannot read the files
of the previous one: changing the tag would leave the database unreadable. Keep the tag of the compose file unless a
release note tells you otherwise.
:::

## Update the plugin

Jellyfin shows plugin updates in **Dashboard → Plugins**. Install the update, then restart Jellyfin. While Jellyfin
restarts, Jellystics marks the plugin as not syncing after 2 minutes and records plays itself; it switches back as soon
as the plugin answers. Details: [install the plugin](/docs/plugin/install#update-the-plugin).

::: tip Update both
New Jellystics versions may use data that only recent plugin versions report. When you update one, check whether the
other has an update too. The plugin card in **Settings → Configuration** shows the plugin version and its **API
schema**; if the schema is not supported, the card says so.
:::

## Next steps

::: cards
- [Backup and restore](/docs/administration/backup-restore) Keep a copy of your history.
- [Troubleshooting](/docs/help/troubleshooting) If something looks wrong after an update.
:::
