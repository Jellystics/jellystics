---
title: Reverse proxy and HTTPS
description: Serve Jellystics on its own domain with HTTPS behind nginx, Caddy or Traefik, with the WebSocket of the live page, and check that it works.
---

Jellystics listens on plain HTTP, port `3000`. To open it from outside your network, or simply to get HTTPS, put it
behind a reverse proxy. Three things matter:

1. **Forward the WebSocket.** The live page, the live counter in the sidebar and the task output use Socket.IO on
   `/socket.io/`. The proxy must pass the `Upgrade` and `Connection` headers.
2. **Send `X-Forwarded-Proto`.** Jellystics marks its session cookie `Secure` when the request came over HTTPS.
3. **Use the root of a host name.** Serve Jellystics at `https://stats.example.com/`, not under a path like
   `https://example.com/jellystics/`: the dashboard uses absolute paths and does not support a sub-path.

The examples use `stats.example.com`: replace it with your domain, and point its DNS record to the proxy.

::: tabs
@tab nginx
```nginx title="/etc/nginx/conf.d/jellystics.conf"
# Upgrade the connection only when the client asks for it (WebSocket).
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 80;
    server_name stats.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name stats.example.com;

    ssl_certificate     /etc/letsencrypt/live/stats.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/stats.example.com/privkey.pem;

    # Backup uploads and Playback Reporting imports (nginx refuses bodies over 1 MB by default).
    client_max_body_size 200m;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /socket.io/ {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade           $http_upgrade;
        proxy_set_header Connection        $connection_upgrade;
        proxy_set_header Host              $host;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }
}
```

Check and reload:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

If nginx runs in Docker on the same network as Jellystics, replace `127.0.0.1:3000` with `jellystics:3000`.

@tab Caddy
```txt title="Caddyfile"
stats.example.com {
    reverse_proxy jellystics:3000
}
```

That is all: Caddy gets the certificate, redirects HTTP to HTTPS, forwards WebSockets and sends
`X-Forwarded-Proto` on its own. Use `localhost:3000` instead of `jellystics:3000` when Caddy runs on the host.

```bash
caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
```

@tab Traefik
Add labels to the `jellystics` service of your compose file, and put it on the network Traefik watches:

```yaml title="docker-compose.yml"
services:
  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    # … environment, volumes, depends_on as before …
    labels:
      - traefik.enable=true
      - traefik.http.routers.jellystics.rule=Host(`stats.example.com`)
      - traefik.http.routers.jellystics.entrypoints=websecure
      - traefik.http.routers.jellystics.tls.certresolver=letsencrypt
      - traefik.http.services.jellystics.loadbalancer.server.port=3000
    networks:
      - default
      - proxy

networks:
  proxy:
    external: true
```

Traefik forwards WebSockets and sets `X-Forwarded-Proto` without extra configuration. `websecure` and
`letsencrypt` are the usual names of the HTTPS entry point and of the certificate resolver: use the names of your
Traefik configuration. Then:

```bash
docker compose up -d
```
:::

## Tell Jellystics about your proxy

Jellystics slows down password guessing: after 10 failed sign-ins for one user from one IP address, 50 from one IP
address or 50 for one user, within 5 minutes, it answers `429` (*Too many failed attempts*) until the window passes.
Behind a proxy every visitor seems to come from the proxy, so they all share these limits. Declare the proxy:

```yaml title="docker-compose.yml (jellystics service)"
    environment:
      # …
      JELLYSTICS_TRUSTED_PROXIES: "172.18.0.0/16"
```

Give the IP addresses or CIDR ranges the proxy connects **from**, comma separated. For a proxy in Docker, that is the
subnet of the network it shares with Jellystics (`docker network inspect <network>`). Jellystics then reads the
visitor's address from `X-Forwarded-For`, only on requests coming from those addresses. List your own proxies only; an
invalid value trusts nobody and is logged.

## Do not expose port 3000 any more

Once the proxy works, stop publishing the port to the whole network. In the compose file, either remove the
`ports:` block (when the proxy reaches the container over a Docker network) or bind it to the host only:

```yaml title="docker-compose.yml"
    ports:
      - "127.0.0.1:3000:3000"
```

## Check that it works

::: steps
### The dashboard answers
```bash
curl -s https://stats.example.com/auth/isConfigured
```
Expected: `{"jellyfinUrl":"http://jellyfin:8096","state":1,"timezone":"Europe/Paris"}`. `state` is `0` before the
first setup.

### Socket.IO answers
```bash
curl -s "https://stats.example.com/socket.io/?EIO=4&transport=polling"
```
Expected: a line starting with `0{"sid":` and containing `"upgrades":["websocket"]`.

### The WebSocket upgrades
Sign in, open **Live**, then the browser developer tools → **Network** → filter **WS**. A request to
`/socket.io/?EIO=4&transport=websocket` must have status **101 Switching Protocols**. Start a video in Jellyfin:
the card appears within 5 seconds.
:::

## Pitfalls

::: warning The live page never updates
The rest of the dashboard works, but **Live** stays empty or frozen, and the task output never moves: the WebSocket
does not go through. Check the `Upgrade` / `Connection` headers (nginx) and that nothing in front (a CDN, a WAF) blocks
WebSockets.
:::

::: warning 413 Request Entity Too Large
Uploading a backup or importing a Playback Reporting file fails: the proxy limits the request size. Raise
`client_max_body_size` (nginx) or the equivalent of your proxy.
:::

::: warning An SSO portal in front of Jellystics
Authelia, Authentik or another forward-auth portal can protect the dashboard, but some paths are called by machines,
not browsers:

- `/metrics` is called by Prometheus with an [API key](/docs/administration/api-keys): exclude it from the portal,
  or let Prometheus scrape Jellystics directly on the internal network;
- `/api/me/` and `/me/` are called by **Jellyfin** for the [My statistics](/docs/plugin/my-statistics) page. Let
  Jellyfin reach Jellystics directly, and set `JELLYSTICS_PUBLIC_URL` to that internal address if needed.

A 401 from the portal does not sign you out of Jellystics: only a 401 from Jellystics itself does.
:::

::: tip The "My statistics" address is not the public address
`JELLYSTICS_PUBLIC_URL` is the address of Jellystics **as seen from the Jellyfin server**, usually
`http://jellystics:3000` or `http://192.168.1.20:3000`, not your public `https://stats.example.com`. See
[environment variables](/docs/administration/environment-variables).
:::

## Next steps

::: cards
- [Sign-in and sessions](/docs/administration/sign-in-and-sessions) How the session cookie works behind HTTPS.
- [Environment variables](/docs/administration/environment-variables) `PORT`, `JELLYSTICS_PUBLIC_URL` and the rest.
:::
