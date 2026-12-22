---
title: FAQ
description: Short answers to the questions people ask about Jellystics: the plugin, privacy, accuracy, migration, hardware and more.
---

## General

### Do I need the Jellystics plugin?

No. Jellystics works on its own: it reads the Jellyfin sessions every 5 seconds and records the plays. The
[plugin](/docs/plugin/overview) makes the numbers exact (it uses Jellyfin's own playback events), records plays even
while Jellystics is stopped, adds forward skips, logins, real library additions and "marked as played", keeps a copy
of the history inside Jellyfin, and gives every user a [My statistics](/docs/plugin/my-statistics) page.

### Does it work with Emby or Plex?

No. Jellystics is built for Jellyfin only.

### Which Jellyfin version do I need?

Jellystics only needs the Jellyfin HTTP API. The plugin needs Jellyfin **10.11**. See
[requirements](/docs/getting-started/requirements).

### Does it run on a Raspberry Pi or an ARM NAS?

The image is published for `linux/amd64` and `linux/arm64`. A 64-bit Raspberry Pi OS works.

### Can one Jellystics follow several Jellyfin servers?

No: one Jellystics follows one Jellyfin server. Run one Jellystics (with its own database) per server.

### Can my users see the dashboard?

Only Jellyfin administrators can sign in. Every other user can see their own numbers on the
[My statistics](/docs/plugin/my-statistics) page inside Jellyfin, with the plugin.

## Privacy

### Is my data sent anywhere?

Jellystics keeps everything in your PostgreSQL database. It only connects to:

- your Jellyfin server;
- `api.github.com`, when **Settings → About** checks for a new version;
- the MaxMind GeoLite service, only if you set the GeoLite credentials;
- the address of each [webhook](/docs/integrations/webhooks) you create (Discord);
- the push service of your phone's browser, only if you enable
  [push notifications](/docs/integrations/push-notifications).

There is no telemetry.

### Can I stop tracking one person?

Yes: switch them off in **Settings → Configuration → Tracking**. Their plays are no longer recorded, whether they come
from the tracker, the plugin or an import. Their past plays stay in the history.

## Numbers

### Why does Jellystics count fewer views than Jellyfin's Playback Reporting?

Because a play under 30 seconds is a **click**, not a view, and pauses do not count as watch time. Plays shorter than
30 s are still in the history (as clicks). See the [glossary](/docs/help/glossary).

### What does "finished" mean?

A view that reached 90 % of the runtime. With the plugin, for movies and episodes of 5 minutes or more, Jellyfin's
own "played to the end" decides instead.

### How precise is the watch time?

With the plugin: exact, from the playback events. Without it: to within a few seconds, as Jellystics reads the
sessions every 5 seconds. **Settings → Configuration → Data quality** shows which source recorded the plays of a
period.

### Why are my days or hours wrong?

Set the `TZ` variable to your time zone, for example `TZ: Europe/Paris`. Without it, everything is computed in UTC.

### A play I made while Jellystics was down is missing

Without the plugin, Jellystics only sees what plays while it runs. With the plugin, plays are recorded inside
Jellyfin and come back as soon as Jellystics is up again.

## Migration and data

### Can I import my history from Jellystat?

Yes. Make a backup in Jellystat, copy the JSON file into `/app/data/backups/` of the Jellystics container, and
restore it from **Settings → Backup**. See [backup and restore](/docs/administration/backup-restore).

### Can I import the history of the Playback Reporting plugin?

Yes, three ways: through the Jellystics plugin, with the **Jellyfin Playback Reporting Plugin Sync** task, or by uploading a TSV export. See
[import Playback Reporting](/docs/integrations/import-playback-reporting).

### Will an import create duplicates?

No. A play already recorded by another source (same person, same title, started within about 2 minutes, similar
duration) is skipped.

### How do I move Jellystics to a new server?

Dump the database, restore it on the new server, keep the same `JWT_SECRET`. Step by step in
[backup and restore](/docs/administration/backup-restore).

### Can I delete a play?

Not from the dashboard. The [HTTP API](/docs/reference/http-api) has an endpoint to delete plays by id, for
advanced use.

## Running it

### Where do I change the port?

Change the left side of the `ports:` mapping in the compose file (`"8080:3000"`). Leave `PORT` at 3000: the image
health check calls port 3000.

### Can I put it behind HTTPS or a domain name?

Yes, at the root of a host name (`https://stats.example.com/`, not a sub-path). See
[reverse proxy](/docs/administration/reverse-proxy).

### How do I update?

```bash
docker compose pull
docker compose up -d
```

Database migrations run by themselves at start-up. Make a backup first. See
[update Jellystics](/docs/getting-started/update).

### How do I use the beta versions?

Use the `beta` tag instead of `latest`: `ghcr.io/jellystics/jellystics:beta`. Betas may have bugs: back up first.

### Can I script against Jellystics?

Yes. `/metrics` takes an [API key](/docs/administration/api-keys); the statistics API takes a session token
obtained by signing in. See [HTTP API](/docs/reference/http-api).

## Next steps

::: cards
- [Troubleshooting](/docs/help/troubleshooting) When something does not work.
- [Glossary](/docs/help/glossary) Every definition used in the numbers.
:::
