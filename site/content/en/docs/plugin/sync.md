---
title: Sync with Jellystics
description: How Jellystics detects the plugin, reads its data every 30 seconds, avoids duplicates with its own tracker, and pushes its history back.
---

Jellystics **pulls** data from the plugin; the plugin never sends data to Jellystics by itself. The only calls the
plugin makes to Jellystics are the health check of the **My statistics** link and the relay of that page.

## Detection

Every **30 seconds**, Jellystics calls `GET /Jellystics/Info` on the Jellyfin server, with the Jellyfin API key it
already uses.

| Answer | What Jellystics does |
|---|---|
| `404` | The plugin is not installed. The card says **Not detected**; the tracker records plays. |
| A `schemaVersion` Jellystics does not support | The plugin is ignored; the card shows the schema as unsupported. |
| A supported `schemaVersion` | The plugin is detected and the sync runs. |

## Reading changes

The plugin exposes four streams: plays, library events, user data events and logins. For each one, Jellystics keeps a
**cursor**, the last version it read, and asks for what changed since:

```http
GET /Jellystics/Plays?since=58231&limit=500
```

```json
{ "items": [ … ], "next": 58731, "hasMore": true }
```

Jellystics stores `next` after each page and continues while `hasMore` is true, up to 1 000 pages per run; the rest
follows on the next run. Plays in progress get a new version at each plugin checkpoint, so they are read again as they
grow: a long movie is stored while it plays, updated every 30 seconds, and completed at the stop.

## Who records the plays

The plugin is **healthy** when its last successful sync is less than **2 minutes** old.

| Plugin state | Who writes plays |
|---|---|
| **Healthy** | The plugin. The tracker still watches sessions for the live page and notifications, but writes no plays. |
| **Not syncing** | The tracker. Its plays are kept, unless a finished plugin play already covers them. |
| **Back to healthy** | The plugin. Its finished plays replace the tracker plays they cover. |

How duplicates are removed:

- after each page, a tracker play covered by a plugin play (same user, item and device, inside the plugin play with
  10 seconds of slack) is deleted;
- after each run, the same check runs again on the last 24 hours;
- when the plugin has been unhealthy for more than an hour, its plays still open for more than an hour are closed.

::: warning Keep the clocks in sync
Matching compares start times recorded by Jellyfin with start times recorded by Jellystics. If the two hosts' clocks
drift, duplicates can survive. Use NTP on both.
:::

## Reset and resync

Jellystics reads everything again from the beginning when:

- the plugin's **database id** changed, or its cursor went backwards: the plugin database was deleted, replaced or
  restored;
- you click **Resync from the plugin**;
- you restore a Jellystics backup.

Writes are idempotent: reading a play twice updates it, it never duplicates it.

### Resync from the plugin

**Settings → Configuration → Jellystics plugin → Resync from the plugin** re-reads every play and event the plugin
recorded. Use it after restoring a backup, or if you suspect missing plays. Nothing is lost: plays already synced are
updated, and a play recorded twice (by the tracker or an import, and by the plugin) is replaced by the plugin's version.

## Save the history to the plugin

If you used Jellystics before installing the plugin, its older plays only exist in Jellystics.
**Save the history to the plugin** copies them into the plugin database, so the plugin holds your whole history.

::: steps
### Start the save

In Jellystics, open **Settings → Configuration → Jellystics plugin** and click **Save the history to the plugin**.

### Follow the progress

The card shows `sent / total plays sent`. Jellystics sends movies, episodes and tracks that have a user, an item and a
start date, in order, in batches of 500.

### Read the result

When it is done, the card shows how many plays were **added**, **already present** and **rejected**.
:::

- The plugin stores them with the source `import-jellystics` and skips ids it already has: running it again is safe.
- Progress is saved after each batch. After an error or a restart of Jellystics, **Resume the save** continues where it
  stopped.
- The plays come back to Jellystics through the normal sync and are matched to the existing rows: no duplicates.

## The My statistics link

After each successful sync, Jellystics checks that the plugin knows its address and secret, and sends them
(`POST /Jellystics/Link`) when:

- the plugin is not linked;
- the plugin holds another address, or a secret with another fingerprint;
- the plugin reports that its secret was rejected (at most every 5 minutes).

The address is `JELLYSTICS_PUBLIC_URL`, or the auto-detected `http://<IP>:<PORT>`. A failed link retries after
30 seconds, then waits longer after each failure, up to 30 minutes; a failed link never stops the data sync.

See [configure the plugin](/docs/plugin/configuration#the-address-of-jellystics) to choose the address, and
[My statistics](/docs/plugin/my-statistics) for the relay.

## Data quality

**Settings → Configuration → Data quality** shows where the plays of a period come from, and what each source captured.

| Source | Precision |
|---|---|
| Jellystics plugin | Exact: Jellyfin playback events (start, pauses, seeks, stop). |
| Jellystics tracker | Sessions polled every 5 s: watch time accurate to a few seconds. |
| Playback Reporting imports | Approximate start time, no pauses; impossible durations repaired. |
| Other imports | For example Jellystics history coming back from the plugin: tracker precision at best. |
| Restored backup | Rows restored without their origin: precision unknown. |

The card also says since when plugin data exists, how many imported durations were repaired, and how many plays have
no usable date (they are excluded from every statistic).

## Next steps

::: cards
- [My statistics](/docs/plugin/my-statistics) The page every user gets.
- [Plugin API](/docs/plugin/api) The routes used by the sync.
:::
