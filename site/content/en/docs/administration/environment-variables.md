---
title: Environment variables
description: Every environment variable Jellystics reads, its default and its effect, with Docker secrets and the metrics-only mode.
---

Environment variables are read once, at start-up. Change them in your compose file, then recreate the container:

```bash
docker compose up -d
```

Everything else (Jellyfin server, tasks, webhooks, API keys) is set in the dashboard: see
[settings](/docs/administration/settings).

## Reference

### Required

| Variable | Description |
|---|---|
| `JWT_SECRET` | Secret that signs the dashboard sessions. Jellystics refuses to start without it (`config: JWT_SECRET is required`). Use a long random string: `openssl rand -hex 32`. Changing it signs everybody out. |

### Database

| Variable | Default | Description |
|---|---|---|
| `POSTGRES_IP` | `localhost` | Host name or IP of PostgreSQL. With the default compose file: `jellystics-db`. |
| `POSTGRES_PORT` | `5432` | Port of PostgreSQL. |
| `POSTGRES_USER` | `postgres` | User. |
| `POSTGRES_PASSWORD` | *(empty)* | Password. Must match the one of the database container. |
| `POSTGRES_DB` | `jellystics` | Database name. |
| `DATABASE_URL` | — | Full connection string. When set, every `POSTGRES_*` variable is ignored. Example: `postgres://jellystics:s3cret@db.lan:5432/jellystics?sslmode=disable`. |

Without `DATABASE_URL`, Jellystics connects with `sslmode=disable`. Use `DATABASE_URL` to connect to a database that
requires TLS (`sslmode=require`). Certificate files it points to must be readable by the user of the container,
uid `10001`.

::: warning Upgrading with an empty POSTGRES_PASSWORD
Up to version 1.8.0, an empty `POSTGRES_PASSWORD` made Jellystics ignore `POSTGRES_DB` and use the database named after
`POSTGRES_USER` (usually `postgres`). If your database has no password, set `POSTGRES_DB: postgres` when you upgrade, or
Jellystics starts on an empty database.
:::

### Server

| Variable | Default | Description |
|---|---|---|
| `PORT` | `3000` | HTTP port inside the container. If you change it, change the `ports:` mapping too (the image health check calls port 3000). |
| `TZ` | UTC | Time zone of the statistics and of the schedules, for example `Europe/Paris` or `America/New_York`. See below. |
| `DISABLE_DASHBOARD` | `false` | `true` serves only the API and `/metrics`: no dashboard and no "My statistics" page. |
| `METRICS_API_KEY` | — | At each start, adds this value as an API key named `metrics` if it is not there yet. Needed with `DISABLE_DASHBOARD=true`, where there is no page to create keys. |
| `JELLYSTICS_TRUSTED_PROXIES` | — | IP addresses or CIDR ranges of your reverse proxies, comma separated. See [reverse proxy](/docs/administration/reverse-proxy#tell-jellystics-about-your-proxy). |

### Jellyfin

| Variable | Default | Description |
|---|---|---|
| `JF_HOST` | — | Jellyfin URL, e.g. `http://jellyfin:8096`. Used at start-up **only when no server is configured yet**. A server saved in the setup page or in the settings always wins. |
| `JF_API_KEY` | — | Jellyfin API key. Used with `JF_HOST`, only when no key is stored yet and the stored server is `JF_HOST`. |
| `JELLYSTICS_PUBLIC_URL` | auto-detected | The address of Jellystics **as seen from the Jellyfin server**, sent to the plugin for the [My statistics](/docs/plugin/my-statistics) page. Auto-detected as `http://<local IP Jellystics uses to reach Jellyfin>:<PORT>`. Set it when that guess is wrong (Docker networks, reverse proxy). |

When `JF_HOST` or `JF_API_KEY` is applied, the log says `Jellyfin config initialised from the environment
(JF_HOST: true, JF_API_KEY: true)`.

### IP geolocation

| Variable | Default | Description |
|---|---|---|
| `JS_GEOLITE_ACCOUNT_ID` | — | MaxMind GeoLite account id. |
| `JS_GEOLITE_LICENSE_KEY` | — | MaxMind GeoLite license key. |

With both set, Jellystics locates the remote IPs of the last 90 days of plays (country and city) through the
MaxMind GeoLite web service and shows them on the [Playback page](/docs/dashboard/playback). Without them, plays are
still classified local or remote. Create a free account and a license key on the MaxMind website.

## TZ: the time zone

Every "day", "hour" and "weekday" in the statistics is computed in this time zone, and the cron schedules follow
it. Set it to where you live:

```yaml
    environment:
      TZ: Europe/Paris
```

Without `TZ`, or with a name Jellystics does not know, statistics are computed in UTC and the log says:

```txt
TZ is not set: days, hours and plugin import dates are computed in UTC (set TZ, e.g. TZ=Europe/Paris)
```

The time zone in use is shown in **Settings → Configuration → Timezone**. Changing it later moves the day
boundaries of the whole history: a play at 23:30 UTC moves to the next day in Paris.

## Docker secrets: `FILE__`

In the Docker image, any variable can be read from a file: prefix its name with `FILE__` and give the path.

```yaml title="docker-compose.yml"
services:
  jellystics:
    environment:
      FILE__JWT_SECRET: /run/secrets/jwt_secret
      FILE__POSTGRES_PASSWORD: /run/secrets/db_password
    secrets:
      - jwt_secret
      - db_password

secrets:
  jwt_secret:
    file: ./secrets/jwt_secret.txt
  db_password:
    file: ./secrets/db_password.txt
```

- A missing file stops the container: `Error: Secret file '/run/secrets/jwt_secret' does not exist`.
- If both `X` and `FILE__X` are set, the file wins and a warning is printed:
  `Warning: JWT_SECRET was already set but is being overwritten by FILE__JWT_SECRET`.
- Create a secret file with, for example, `openssl rand -hex 32 > secrets/jwt_secret.txt`. A final newline is
  removed when the file is read.

## Metrics-only mode

To run Jellystics only as a Prometheus exporter, without a dashboard:

```yaml title="docker-compose.yml"
    environment:
      JWT_SECRET: "a-long-random-secret"
      DISABLE_DASHBOARD: "true"
      METRICS_API_KEY: "a-long-random-key"
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: your-jellyfin-api-key
      TZ: Europe/Paris
```

The log says `Dashboard disabled (DISABLE_DASHBOARD=true) — running as metrics exporter only`. Scrape `/metrics`
with the `METRICS_API_KEY` value: see [Prometheus](/docs/integrations/prometheus).

## Outside Docker

When you run the binary yourself, Jellystics also reads a `.env` file from the current directory (`KEY=value` lines).
Real environment variables win over the file. The `FILE__` prefix is a feature of the Docker image only.

## Next steps

::: cards
- [Install Jellystics](/docs/getting-started/install) The full compose file.
- [Reverse proxy](/docs/administration/reverse-proxy) HTTPS and `JELLYSTICS_PUBLIC_URL`.
:::
