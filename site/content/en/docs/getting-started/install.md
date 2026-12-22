---
title: Install Jellystics
description: Run Jellystics and its PostgreSQL database with Docker Compose, connect it to Jellyfin, and check that it works.
---

This guide installs Jellystics with Docker Compose: one container for Jellystics, one for its PostgreSQL database.
It takes about ten minutes. You need [Docker with Compose](/docs/getting-started/requirements) and a shell on the
machine that will run Jellystics.

::: steps
### Create a folder

Everything for Jellystics lives in one folder: the compose file now, and later the commands you run.

```bash
mkdir -p ~/jellystics && cd ~/jellystics
```

### Generate the secrets

Jellystics needs two secrets: the database password and `JWT_SECRET`, which signs the dashboard sessions. Generate
two long random strings:

```bash
openssl rand -hex 32   # use this one for POSTGRES_PASSWORD
openssl rand -hex 32   # use this one for JWT_SECRET
```

::: danger Keep JWT_SECRET private and stable
Anyone who knows `JWT_SECRET` could forge a dashboard session. Changing it later signs everyone out. Jellystics refuses
to start without it.
:::

### Write the compose file

Create `docker-compose.yml` and paste the secrets from the previous step. The password must be the same in both
services.

```yaml title="docker-compose.yml"
services:
  jellystics-db:
    image: postgres:18.7
    container_name: jellystics-db
    restart: unless-stopped
    shm_size: "1gb"
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: "paste-the-first-secret-here"
      POSTGRES_DB: jellystics
    volumes:
      - postgres-data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready --dbname=postgres --username=postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    container_name: jellystics
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: "paste-the-first-secret-here"
      POSTGRES_IP: jellystics-db
      POSTGRES_PORT: 5432
      JWT_SECRET: "paste-the-second-secret-here"
      TZ: Europe/Paris
    volumes:
      - jellystics-backup-data:/app/data
    ports:
      - "3000:3000"
    depends_on:
      jellystics-db:
        condition: service_healthy

volumes:
  postgres-data:
  jellystics-backup-data:
```

What each part does:

| Setting | Why |
|---|---|
| `TZ` | The time zone of every statistic and scheduled task. Use [your own](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones), for example `America/New_York`. |
| `postgres-data` | The database: your whole history. Never delete this volume. |
| `jellystics-backup-data` → `/app/data` | Backups (`/app/data/backups`) and uploaded files to restore. |
| `ports: "3000:3000"` | The dashboard on port 3000 of the host. Change the left number to use another port, for example `"8080:3000"`. |
| `healthcheck` + `depends_on` | Jellystics waits until PostgreSQL accepts connections. |

::: note Unprivileged container
Jellystics runs as uid `10001`. At start-up it takes ownership of `/app/data`, a volume or a bind mount. Other files it
reads, such as database TLS certificates, must be readable by that user. With `user:` or `--user`, nothing is changed:
the user you choose must be able to write `/app/data`.
:::

::: tip Docker secrets
Every variable can be read from a file instead: `FILE__JWT_SECRET: /run/secrets/jwt_secret`. See
[environment variables](/docs/administration/environment-variables).
:::

### Connect Jellystics and Jellyfin

Jellystics must reach Jellyfin, and, for the plugin's **My statistics** page, Jellyfin must reach Jellystics. Pick the
case that matches your setup.

::: tabs
@tab Jellyfin on another machine or outside Docker
Nothing to change in the compose file. You will enter Jellyfin's LAN address in the setup screen, for example
`http://192.168.1.10:8096`.

If you plan to install the plugin, add the address at which **Jellyfin** reaches Jellystics: the LAN IP of the machine
that runs Jellystics, with the host port of the `ports:` line (`3000` here):

```yaml title="docker-compose.yml (jellystics service)"
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://192.168.1.20:3000
```

@tab Jellyfin in Docker on the same host
Put both containers on a shared Docker network, so they reach each other by container name. Create the network once:

```bash
docker network create media
```

Add it to the `jellystics` service and declare it at the end of the file:

```yaml title="docker-compose.yml"
services:
  jellystics:
    # …
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://jellystics:3000
    networks:
      - default
      - media

networks:
  media:
    external: true
```

Add the same `media` network to your Jellyfin container (in its own compose file), then recreate it. In the setup
screen you will enter `http://jellyfin:8096`, where `jellyfin` is the **container name** of Jellyfin.
:::

::: note Why JELLYSTICS_PUBLIC_URL?
Without it, Jellystics guesses its own address from the connection it opens to Jellyfin: `http://<its IP>:3000`.
Inside Docker that is the container's internal IP, which another machine cannot reach. Setting the variable removes the
guess. It is only used by the plugin, never by your browser.
:::

### Start the containers

```bash
docker compose up -d
```

Docker downloads the images, starts PostgreSQL, waits for it to be healthy, then starts Jellystics. The database
schema is created automatically on the first start.

### Check that it runs

```bash
docker compose ps
docker compose logs jellystics
```

Both containers should be `Up`, and the logs should end with:

```txt
Jellystics listening on :3000
```

| You see | Meaning |
|---|---|
| `JWT_SECRET is required` | The variable is empty or missing. |
| `database: …` then the container restarts | Jellystics cannot reach PostgreSQL: check `POSTGRES_PASSWORD` (same value in both services) and `POSTGRES_IP`. |
| `TZ is not set: days, hours … are computed in UTC` | Add `TZ` and run `docker compose up -d` again. |

### Open the dashboard

Open `http://<host>:3000` in your browser, for example `http://192.168.1.20:3000`. You should see the **Connect
Jellyfin** screen.

![Setup screen](shot:setup "First start: Jellystics asks for the Jellyfin URL and an API key.")
:::

You are ready for the [first login](/docs/getting-started/first-login).

## Other ways to run it

- **Your own PostgreSQL**: drop the `jellystics-db` service and set `DATABASE_URL` (or the `POSTGRES_*` variables) to
  your server.
- **Metrics only**: `DISABLE_DASHBOARD=true` serves only the API and `/metrics`, for a headless Prometheus exporter. See
  [Prometheus](/docs/integrations/prometheus#headless-mode).
- **A fixed version**: replace `latest` by a release tag, for example `ghcr.io/jellystics/jellystics:v1.7.0`. See
  [Update](/docs/getting-started/update).
- **Behind a domain name**: see [reverse proxy](/docs/administration/reverse-proxy). The live page uses a WebSocket.

## Next steps

::: cards
- [First login](/docs/getting-started/first-login) Connect Jellyfin and sign in.
- [Environment variables](/docs/administration/environment-variables) Every option of the container.
:::
