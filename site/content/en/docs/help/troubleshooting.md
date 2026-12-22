---
title: Troubleshooting
description: Symptoms, causes and fixes for the problems people meet with Jellystics, from start-up errors to missing plays and the live page.
---

Each entry gives the **symptom** you see, its **cause**, and the **fix**. Most answers start with the container log:

```bash
docker logs jellystics --tail 100
```

See [logs](/docs/administration/logs) for how to read it.

## Start-up

### The container stops at once with `config: JWT_SECRET is required`

**Cause.** `JWT_SECRET` is not set, or empty.

**Fix.** Add it to the `environment:` of the `jellystics` service, with a long random value (`openssl rand -hex 32`),
then `docker compose up -d`.

### `database: open db: … connection refused` or `no such host`

**Cause.** Jellystics cannot reach PostgreSQL: the database container is not started yet, `POSTGRES_IP` is wrong, or
the two containers are not on the same Docker network.

**Fix.**

1. `docker compose ps`: `jellystics-db` must be **healthy**. Keep `depends_on: … condition: service_healthy` in
   the compose file so Jellystics waits for it.
2. `POSTGRES_IP` must be the service name of the database (`jellystics-db` in the default file), not `localhost`:
   inside a container, `localhost` is the container itself.
3. Restart: `docker compose up -d`.

### `password authentication failed for user "postgres"`

**Cause.** `POSTGRES_PASSWORD` differs between the two containers. PostgreSQL only reads its password the **first
time** it creates its volume: changing it in the compose file later has no effect on the database.

**Fix.** Put back the original password in the `jellystics` service, or change it inside PostgreSQL:

```bash
docker exec -it jellystics-db psql -U postgres -c "ALTER USER postgres PASSWORD 'new-password';"
```

### `Error: Secret file '/run/secrets/…' does not exist`

**Cause.** A `FILE__` variable points to a file that is not mounted in the container.

**Fix.** Check the `secrets:` block of the service and the path. See
[environment variables](/docs/administration/environment-variables).

### `migrate: …` and the container restarts

**Cause.** A database migration failed at start-up, usually on a database restored by hand or modified outside
Jellystics.

**Fix.** Keep the database as it is, note the full error line, and open an issue (**Settings → About → Open an
issue** on a working instance, or on GitHub). Restore your last [dump](/docs/administration/backup-restore) to go
back to a working state.

### The container is **unhealthy**

**Cause.** The health check calls `/auth/isConfigured` every minute. It answers `503` when the database is
unreachable.

**Fix.** Same as the database errors above. Check `docker logs jellystics-db` too.

## Setup and sign-in

### *Failed to connect to Jellyfin* on the setup page

**Cause.** The URL is the one *your browser* uses, but Jellystics connects from inside its container.

**Fix.** Enter an address the container can reach:

| Where Jellyfin runs | URL to enter |
|---|---|
| Same compose file or same Docker network | `http://jellyfin:8096` (the service or container name) |
| Same machine, outside Docker or another network | `http://192.168.1.10:8096` (the LAN IP of the machine) |
| Another machine | Its LAN IP or its HTTPS address |

`http://localhost:8096` never works from inside the container. Check from the container itself:

```bash
docker exec jellystics wget -qO- http://jellyfin:8096/System/Info/Public
```

### *Invalid username or password*

**Cause.** Jellyfin refused the credentials. **Fix.** Sign in to the Jellyfin web app with the same ones to check.

### *Too many failed attempts* (`429`)

**Cause.** Too many wrong passwords in 5 minutes, from your address or for your user name. Behind a reverse proxy that
is not declared, everybody counts as one address.

**Fix.** Wait 5 minutes. Behind a proxy, set
[`JELLYSTICS_TRUSTED_PROXIES`](/docs/administration/reverse-proxy#tell-jellystics-about-your-proxy).

### *Administrator access required*

**Cause.** Only Jellyfin administrators can use the dashboard. **Fix.** Use an administrator account. Other users
get the [My statistics](/docs/plugin/my-statistics) page inside Jellyfin.

### *Jellyfin server unreachable* when signing in

**Cause.** Jellystics cannot reach the Jellyfin URL stored in its settings (Jellyfin stopped, address changed).

**Fix.** Start Jellyfin, or correct the address in **Settings → Configuration** from a session that still works.
If you cannot sign in at all, see the next entry.

### I changed my Jellyfin address and can no longer sign in

**Cause.** The sign-in goes through the stored Jellyfin URL, which is now wrong.

**Fix.** Update it in the database, then restart:

```bash
docker exec -it jellystics-db psql -U postgres -d jellystics \
  -c "UPDATE app_config SET \"JF_HOST\" = 'http://192.168.1.10:8096';"
docker compose restart jellystics
```

### I am signed out every time the container restarts

**Cause.** `JWT_SECRET` changes at each start (for example a value generated by a script).

**Fix.** Use a fixed value in the compose file or a Docker secret.

### I am signed out after a few minutes

**Cause.** Jellyfin revoked the token of the session: the *Jellystics (…)* device was removed in **Jellyfin →
Dashboard → Devices**, or the user lost the administrator role or was disabled. Jellystics checks every 5 minutes.

**Fix.** Sign in again. See [sign-in and sessions](/docs/administration/sign-in-and-sessions).

### Errors with **Retry** everywhere, *session check unavailable, retry later*

**Cause.** The database is unreachable. The session is kept on purpose: you are not signed out.

**Fix.** Check the database container. The dashboard comes back by itself once it is up.

## Plays and statistics

### No play is recorded

Go through these checks in order:

1. **Does Jellystics see the playback?** Start a video and open **Live**. Nothing there: Jellystics cannot read the
   Jellyfin sessions. Check the Jellyfin URL and the **API key** in **Settings → Configuration** with **Test
   connection**.
2. **Is the user untracked?** **Settings → Configuration → Tracking**: the switch of the user must be on.
3. **Is it a movie, an episode or a track?** Trailers, extras, theme songs, live TV and home videos are not
   recorded.
4. **Is the plugin "Not syncing"?** The built-in tracker records meanwhile, so plays should still appear. Check the
   `[plugin-sync]` lines of the log.
5. **Did it last 30 seconds?** A shorter play is recorded as a **click**, not a view: it does not show with **Views
   only** on, and does not count in the views.

### The numbers are different from Jellyfin's Playback Reporting

**Cause.** The definitions differ. Jellystics counts real watched time (pauses excluded), separates clicks from views
(30 s), and counts completion once per person, title and day. See the [glossary](/docs/help/glossary).

### Days and hours are shifted by one or two hours

**Cause.** `TZ` is not set, so Jellystics computes in UTC. The log says `TZ is not set: …`.

**Fix.** Set `TZ`, for example `TZ: Europe/Paris`, and recreate the container. The whole history is shown in the
new time zone at once.

### Libraries are empty, or a new library is missing

**Cause.** The catalog comes from the **Full Jellyfin Sync**, which runs at midnight. Only libraries of type movies,
shows and music are synced.

**Fix.** Run it now: **Settings → Tasks → Full Jellyfin Sync → Run**, or <kbd>Ctrl</kbd> <kbd>K</kbd> → **Sync**. The
task output says *Skipping library … (type "…" not tracked)* for the other types.

### *Another task is already running*

**Cause.** Jellystics runs one task at a time and refuses a manual run while another one is in progress.

**Fix.** Wait for the **Running** badge to disappear, then run it again.

### Posters are missing

**Cause.** Posters are fetched from Jellyfin through Jellystics with the server API key. A wrong or deleted key, or
an unreachable Jellyfin, leaves blank posters.

**Fix.** **Settings → Configuration → Test connection** with the key, then **Save**.

### Every play shows as local (or as remote)

**Cause.** The address comes from Jellyfin. If Jellyfin is behind a reverse proxy it does not trust, it sees every
client as the proxy.

**Fix.** In Jellyfin, **Dashboard → Networking**, add the proxy to the known proxies. Note that Tailscale and other
CGNAT addresses (100.64.0.0/10) count as remote.

### *Data collected since…* on a card

**Not a bug.** The card uses details recorded only for recent plays (bitrate, network, transcode reasons). Plays
from before that date, and most imports, do not have them.

### Completion shows **—**

**Cause.** The length of the title is unknown (not synced yet), or the play is still in progress (plugin).

**Fix.** Run a **Full Jellyfin Sync**; wait for the play to end.

## Plugin and My statistics

### The plugin card says **Not detected**

**Cause.** The plugin is not installed, Jellyfin was not restarted after installing it, or Jellystics cannot reach
Jellyfin with its API key.

**Fix.** Follow [install the plugin](/docs/plugin/install), restart Jellyfin, wait 30 seconds. The log says
`[plugin-sync] Jellystics plugin … detected`.

### The plugin card says **Not syncing**

**Cause.** No successful sync for more than 2 minutes. The tracker records plays meanwhile.

**Fix.** Read the `[plugin-sync]` lines of the log and the **Last error** of the card. *incompatible plugin schema
version* means Jellystics and the plugin are too far apart: update both. See [sync](/docs/plugin/sync).

### *Jellystics unreachable from Jellyfin* (My statistics)

**Cause.** The plugin cannot reach the address Jellystics sent it (**Address sent to the plugin** on the card),
usually an auto-detected IP of a Docker network.

**Fix.** Set `JELLYSTICS_PUBLIC_URL` to an address the Jellyfin server can reach, for example
`http://192.168.1.20:3000`, and recreate the container. See [My statistics](/docs/plugin/my-statistics).

### A user sees *Your stats are on the way*

**Cause.** Jellystics does not know this Jellyfin account yet (a new user).

**Fix.** Wait for the next **Full Jellyfin Sync**, or run it now.

## Live page

### Live stays empty or frozen, the rest works

**Cause.** The WebSocket (`/socket.io/`) does not go through the reverse proxy.

**Fix.** Forward the `Upgrade` and `Connection` headers. See [reverse proxy](/docs/administration/reverse-proxy).

## Backups and imports

### *Upload failed* or `413 Request Entity Too Large`

**Cause.** The reverse proxy limits the request size (1 MB by default in nginx).

**Fix.** Raise `client_max_body_size`. See [reverse proxy](/docs/administration/reverse-proxy).

### Old backups disappeared

**Cause.** Only the 5 most recent files of `/app/data/backups` are kept after each new backup.

**Fix.** Copy the backups off the server regularly.

## Prometheus

### `/metrics` answers 401

**Cause.** No `Authorization: Bearer <key>` header, a wrong key, or no API key created yet.

**Fix.** Create a key in **Settings → API keys** (or set `METRICS_API_KEY`). See
[API keys](/docs/administration/api-keys).

### `/metrics` answers 503

**Cause.** The database is unreachable. **Fix.** Check the database container.

## Still stuck?

Open an issue on GitHub with the version, the steps, and the relevant log lines. See what to include in
[logs](/docs/administration/logs).
