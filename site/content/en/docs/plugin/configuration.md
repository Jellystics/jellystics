---
title: Configure the plugin
description: The plugin settings page in Jellyfin, the address Jellyfin uses to reach Jellystics, the shared secret, the history import and the purge.
---

The plugin works without any setting: install it, restart Jellyfin, and Jellystics links itself. This page explains
what you can change, and the one setting that often needs attention: **the address at which Jellyfin reaches
Jellystics**.

There are two places to look:

| Where | What you find |
|---|---|
| **Jellyfin → Dashboard → Plugins → Jellystics** (or **Jellystics** in the server section of the dashboard menu) | The plugin's own page: status, link with Jellystics, URL override, history import, purge. |
| **Jellystics → Settings → Configuration → Jellystics plugin** | What Jellystics sees: sync state, version, link state, the address sent to the plugin, history push and resync. |

## The plugin settings page

The page in Jellyfin has four blocks.

### Status

What the plugin holds right now:

```txt
Version 0.2.1.0
1 840 plays, 3 512 library events, 412 marks, 96 logins
First play 2024-03-02
Sync cursor 58 231
```

The **sync cursor** is a version number that grows with every write. Jellystics uses it to ask for “everything since
last time” (see [sync](/docs/plugin/sync)).

### My statistics page

Shows whether Jellystics has linked itself to the plugin, and whether Jellyfin can reach it.

| Message | Meaning | What to do |
|---|---|---|
| Not linked | Jellystics has not sent its address yet. | Wait 30 s. Check that the plugin card in Jellystics is **Active**. |
| Linked to `<url>` · reachable | Everything works. | – |
| UNREACHABLE from Jellyfin | Jellyfin cannot open that address. | Fix the address: see [below](#the-address-of-jellystics). |
| Jellystics rejected the shared secret | The secret stored in the plugin is not the one Jellystics expects. | Jellystics links again within a few minutes. If it persists, check that only one Jellystics targets this Jellyfin. |

The **Jellystics URL override** field sits in this block; see [below](#option-2-the-url-override-in-the-plugin).

### Import history

Imports the history of the official **Playback Reporting** plugin into the Jellystics plugin.

| Field | Value |
|---|---|
| Path of playback_reporting.db | Leave empty to use `<jellyfin data>/playback_reporting.db`, or point to a copy. |

**Import history** saves the path and imports in the background. The status line shows
`read / imported / skipped / repaired`.

What the import does:

- opens the file **read-only**, 500 rows at a time: Playback Reporting is never modified;
- gives each row a stable id (`pbr-<rowid>`): running the import again never duplicates anything;
- sets the start to the logged time minus 20 seconds (Playback Reporting logs a play after its first 20 seconds), in
  the server time zone;
- repairs impossible durations: negative → 0, longer than 1.5 × the runtime → the runtime, longer than 12 h when the
  runtime is unknown → 12 h. Repaired rows are flagged and counted in **Data quality**;
- skips rows that overlap a play the plugin recorded itself;
- fills series, season, album, runtime and library from the current Jellyfin library when the item still exists.

The imported plays reach Jellystics through the normal sync. Compare with the other import methods in
[Import Playback Reporting](/docs/integrations/import-playback-reporting).

### Purge plays before

Permanently deletes the **closed** plays that started before the chosen date (midnight in your browser's time zone).

::: danger The purge only applies to the plugin
Plays already synced to Jellystics are **not** deleted there. Running the Playback Reporting import again restores the
purged rows that came from it. Use it to shrink the plugin database, not to clean your statistics.
:::

## The address of Jellystics

Jellystics sends the plugin its address and a secret, so the plugin can relay the **My statistics** page. The plugin
calls that address **from the Jellyfin server**. It must therefore be reachable from Jellyfin, which is not always the
address you type in your browser.

By default, Jellystics guesses it: `http://<IP of Jellystics on the connection to Jellyfin>:<PORT>`. You can see the
result in Jellystics, **Settings → Configuration → Jellystics plugin → Address sent to the plugin**, followed by
*auto-detected* or *JELLYSTICS_PUBLIC_URL*.

| Your setup | Does the guess work? | Address to use |
|---|---|---|
| Both containers on the same Docker network | Usually, but the container IP changes when it is recreated | `http://jellystics:3000` (container name) |
| Jellyfin installed directly on the Docker host | Often | `http://<host LAN IP>:3000` |
| Jellyfin on another machine | **No**: the guess is a Docker-internal IP | `http://<LAN IP of the Jellystics host>:<published port>` |
| Jellystics behind a reverse proxy only | Depends | Its `https://` URL, if Jellyfin can resolve and reach it |

### Option 1: JELLYSTICS_PUBLIC_URL (recommended)

Set the address in the Jellystics compose file, so it is the same for every plugin and survives a reinstall:

```yaml title="docker-compose.yml (jellystics service)"
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://jellystics:3000
```

```bash
docker compose up -d
```

Within a minute, **Address sent to the plugin** shows the new value with *JELLYSTICS_PUBLIC_URL*, and the plugin page in
Jellyfin reads *Linked to … · reachable*.

### Option 2: the URL override in the plugin

In the plugin page in Jellyfin, fill **Jellystics URL override** and save. It wins over the address pushed by
Jellystics. Leave it empty to use the pushed address again.

The value must be an absolute `http://` or `https://` URL, without query, fragment or credentials, for example
`http://192.168.1.20:3000`.

### Check that Jellyfin reaches Jellystics

From the Jellyfin container (if `curl` is available in its image):

```bash
docker exec jellyfin curl -s http://jellystics:3000/api/me/health
```

| Answer | Meaning |
|---|---|
| `{"error":"invalid secret"}` | **Good**: Jellystics answered; it only refuses because the test sends no secret. |
| `Could not resolve host` | The name is unknown: the containers do not share a Docker network. |
| `Connection refused` or a time-out | Wrong IP or port, or a firewall between the two. |

::: warning Two Jellystics, one Jellyfin
Each Jellystics instance generates its own secret. If two instances (for example a test one) are connected to the same
Jellyfin, they keep replacing each other's secret, and **My statistics** keeps reconnecting. Connect only one instance
to a given Jellyfin server.
:::

## The shared secret

- Jellystics generates it once (32 random bytes) and keeps it in its database.
- It sends it to the plugin with its address (`POST /Jellystics/Link`), and again whenever the plugin reports another
  secret, another address, or no link.
- The plugin stores it only in its XML configuration and never returns it: its API only shows a fingerprint (the first
  16 hex characters of its SHA-256), which Jellystics compares with its own.
- The plugin adds it to every **My statistics** request it relays; Jellystics refuses any request without it.

You never type it anywhere.

## The plugin card in Jellystics

**Settings → Configuration → Jellystics plugin**:

| Item | Meaning |
|---|---|
| **Active** / **Not syncing** / **Not detected** | Healthy (answered less than 2 minutes ago) / no successful sync for 2 minutes, the tracker records plays / the plugin is not installed. |
| Version, API schema | The plugin version and the API it speaks, with the one Jellystics supports. |
| Last sync, Plays synced | When Jellystics last read the plugin, and how many plugin plays it holds. |
| Last error | The last sync error, if any. |
| “My statistics” page | **Active**, **Jellystics unreachable from Jellyfin**, **Reconnecting** or **Not linked yet**, with the **Address sent to the plugin**. |
| **Save the history to the plugin** | Copies the plays Jellystics recorded itself into the plugin: [details](/docs/plugin/sync#save-the-history-to-the-plugin). |
| **Resync from the plugin** | Re-reads everything the plugin recorded: [details](/docs/plugin/sync#resync-from-the-plugin). |

![Plugin card](shot:settings-plugin "The plugin card in Jellystics, with the My statistics link and the history actions.")

## Next steps

::: cards
- [How plays are measured](/docs/plugin/tracking) The rules of the plugin.
- [My statistics](/docs/plugin/my-statistics) What users see and how the relay works.
:::
