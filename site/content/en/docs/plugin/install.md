---
title: Install the plugin
description: Install the Jellystics plugin from its Jellyfin repository, check that Jellystics detects it, and update or remove it later.
---

The plugin is installed in **Jellyfin**, not in Jellystics. Nothing has to be configured on the Jellystics side:
it detects the plugin on its own within 30 seconds and links the **My statistics** page.

::: note Before you start
- Jellyfin **10.11**. The plugin does not appear in the catalog of older versions.
- A Jellyfin administrator account.
- Jellystics already [installed and connected](/docs/getting-started/first-login) to this Jellyfin server.
:::

## Install from the repository

::: steps
### Add the Jellystics repository

A repository is a list of plugins Jellyfin can install and update. In Jellyfin, open **Dashboard → Plugins →
Repositories** and click **+**.

| Field | Value |
|---|---|
| Repository name | `Jellystics` |
| Repository URL | `https://raw.githubusercontent.com/Jellystics/jellystics-plugin-playbackreporting/master/manifest.json` |

Save. The repository appears in the list.

::: tip Copy it from Jellystics
While the plugin is not installed, **Settings → Configuration → Jellystics plugin** in Jellystics shows this URL
under **Plugin repository URL**, with a **Copy the URL** button.
:::

### Install Jellystics from the catalog

Open the **Catalog** tab. Find **Jellystics** (use the search field if the list is long), open it and click
**Install**. Jellyfin downloads the plugin and checks its checksum.

### Restart Jellyfin

The plugin is loaded at start-up only. Restart Jellyfin: **Dashboard → Restart**, or the container:

```bash
docker restart jellyfin
```

### Check the plugin in Jellyfin

After the restart:

- **Dashboard → Plugins** lists **Jellystics** as active;
- the dashboard menu has a **Jellystics** entry in its server section: the [plugin settings](/docs/plugin/configuration).

The plugin starts recording right away. On its first start it also takes a snapshot of your catalog, so later
additions and removals can be compared with it.

### Check the plugin in Jellystics

Within 30 seconds, **Settings → Configuration → Jellystics plugin** in Jellystics turns **Active**:

![Plugin card](shot:settings-plugin "The Jellystics plugin card: state, version, API schema, last sync, plays synced, and the My statistics link.")

| Line | Expected value |
|---|---|
| State | **Active** |
| Version | The plugin version, for example `0.2.1.0` |
| API schema | `1 (supported: 1)` |
| Last sync | A few seconds ago |
| “My statistics” page | **Active** |

If the **“My statistics” page** line is not **Active**, see [the address of Jellystics](/docs/plugin/configuration#the-address-of-jellystics).

### Check My statistics

Open Jellyfin in a browser, click your avatar: **My statistics** is the second entry, after **Profile**. Open it. Your
own numbers appear once you have watched something.
:::

## Check from the command line

The plugin answers on the Jellyfin server under `/Jellystics`, with a Jellyfin API key. This is the call Jellystics
makes every 30 seconds:

```bash
curl -H 'Authorization: MediaBrowser Token="<your Jellyfin API key>"' \
  http://192.168.1.10:8096/Jellystics/Info
```

```json title="Answer (shortened)"
{
  "pluginVersion": "0.2.1.0",
  "schemaVersion": 1,
  "cursor": 58231,
  "counts": { "plays": 1840, "libraryEvents": 3512, "userDataEvents": 412, "logins": 96 },
  "meLinked": true,
  "meReachable": true
}
```

| Answer | Meaning |
|---|---|
| JSON as above | The plugin is installed and running. |
| `404` | The plugin is not loaded: not installed, or Jellyfin was not restarted. |
| `401` | The API key is wrong. |

The whole API is described in [plugin API](/docs/plugin/api).

## Manual installation

Use it when the Jellyfin server cannot reach GitHub's raw files, or to install a specific version.

::: steps
### Download the release

On the [plugin releases](https://github.com/Jellystics/jellystics-plugin-playbackreporting/releases), download
`Jellyfin.Plugin.Jellystics-v<version>.zip`.

### Copy the DLL

Unzip it and copy `Jellyfin.Plugin.Jellystics.dll` into the plugins folder of Jellyfin's configuration:

```txt
<jellyfin config>/plugins/Jellystics/Jellyfin.Plugin.Jellystics.dll
```

With the official Docker image, `<jellyfin config>` is the folder mounted on `/config`.

### Restart Jellyfin

Then follow the checks above.
:::

A manually installed plugin is not updated by Jellyfin. Add the repository later if you want updates.

## Update the plugin

When a new version is published, it appears in the repository and Jellyfin offers it in **Dashboard → Plugins**.
Install it, then restart Jellyfin.

- During the restart Jellystics records plays itself; it switches back to the plugin as soon as the plugin answers.
- The plugin database is kept and migrated automatically.
- Check afterwards that the card in Jellystics is **Active** again.

## Uninstall the plugin

Remove **Jellystics** from **Dashboard → Plugins**, then restart Jellyfin.

- Jellystics notices that the plugin is gone and records plays with its own tracker. The plays already synced stay in
  Jellystics.
- **My statistics** disappears from the Jellyfin menu.
- The plugin database is left on disk:
  `<jellyfin config>/plugins/Jellyfin.Plugin.Jellystics/jellystics.db`. Delete it by hand if you do not plan to
  reinstall.

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| **Jellystics** is not in the catalog | Repository URL mistyped, or Jellyfin older than 10.11. | Check the URL character by character, and the Jellyfin version in **Dashboard**. |
| Installation fails with a checksum error | The download was altered or cut. | Try again; check any proxy between Jellyfin and GitHub. |
| Card says **Not detected** | Jellyfin answers `404` on `/Jellystics/Info`. | Restart Jellyfin after installing. Check that Jellystics uses the same Jellyfin server as the one you installed the plugin on. |
| Card says **Not syncing** | No successful sync for more than 2 minutes. | Read **Last error** in the card. Common causes: Jellyfin restarting, API key revoked. The tracker records plays meanwhile. |
| **API schema** marked unsupported | The plugin and Jellystics speak different versions of the API. | Update the older of the two. |
| **My statistics** missing from the menu | The browser cached the old Jellyfin page. | Reload without cache (<kbd>Ctrl</kbd> <kbd>Shift</kbd> <kbd>R</kbd>). |

More cases on the [My statistics page](/docs/plugin/my-statistics#troubleshooting).

## Next steps

::: cards
- [Configure the plugin](/docs/plugin/configuration) The link with Jellystics, history import, purge.
- [Sync with Jellystics](/docs/plugin/sync) What happens every 30 seconds.
:::
