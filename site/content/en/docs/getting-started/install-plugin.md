---
title: Install the plugin
description: Add the Jellystics plugin to Jellyfin in five minutes for exact statistics and a My statistics page for every user.
---

The plugin is optional, but recommended. It records playbacks from inside Jellyfin, so the numbers are exact and
nothing is lost while Jellystics restarts. It also gives every Jellyfin user a **My statistics** page. Read
[why the plugin exists](/docs/plugin/overview) for the full comparison.

This page is the short path. The [complete installation guide](/docs/plugin/install) covers manual installation,
updates and removal.

::: note Requirements
Jellyfin **10.11** and a Jellyfin administrator account. Jellystics must already be connected to Jellyfin.
:::

::: steps
### Copy the repository URL

Jellyfin installs plugins from repositories. Add the Jellystics one:

```txt
https://raw.githubusercontent.com/Jellystics/jellystics-plugin-playbackreporting/master/manifest.json
```

The same URL is shown, with a copy button, in Jellystics: **Settings → Configuration → Jellystics plugin**, as long as
the plugin is not detected.

### Add the repository in Jellyfin

In Jellyfin, open **Dashboard → Plugins → Repositories**, click **+**, give it a name (`Jellystics`) and paste the URL.
Save.

### Install the plugin

Open the **Catalog** tab, find **Jellystics** and click **Install**.

### Restart Jellyfin

Jellyfin loads new plugins only at start-up. Restart it from **Dashboard → Restart**, or restart its container:

```bash
docker restart jellyfin
```

After the restart, **Jellystics** is listed in **Dashboard → Plugins**.

### Check it in Jellystics

Wait up to 30 seconds, then open **Settings → Configuration** in Jellystics. The **Jellystics plugin** card turns
**Active** and shows the plugin version and the last sync.

![Plugin card](shot:settings-plugin "The plugin card when everything works: Active, last sync a few seconds ago, and the My statistics page Active.")

### Check My statistics

In the same card, the **“My statistics” page** line should read **Active**. In Jellyfin, open your avatar menu: **My
statistics** is the second entry.

If it reads **Jellystics unreachable from Jellyfin**, Jellyfin cannot reach the address shown under **Address sent to
the plugin**. Set `JELLYSTICS_PUBLIC_URL` to an address that Jellyfin can reach and recreate the container, as explained
in [plugin configuration](/docs/plugin/configuration#the-address-of-jellystics).
:::

From now on, the plugin records the plays. If it stops answering, Jellystics records them itself until it comes back.

## Optional: bring your history to the plugin

- If you used the official **Playback Reporting** plugin, the Jellystics plugin can import its history:
  [import history](/docs/plugin/configuration#import-history).
- Jellystics can copy the plays it recorded before the plugin into the plugin database, so the plugin holds the
  complete history: [save the history to the plugin](/docs/plugin/sync#save-the-history-to-the-plugin).

## Next steps

::: cards
- [First steps](/docs/getting-started/first-steps) Sync, schedule the tasks and check the data.
- [How the plugin measures plays](/docs/plugin/tracking) The exact rules.
- [My statistics](/docs/plugin/my-statistics) What your users see.
:::
