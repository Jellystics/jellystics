---
title: Requirements
description: What you need before installing Jellystics and its plugin, and which network paths must be open.
---

Check this list before you start: most installation problems come from a network path that is missing, not from
Jellystics itself.

## Software

| You need | Why | Notes |
|---|---|---|
| **Docker** with **Docker Compose** v2 | Jellystics is shipped as a Docker image. | Images for `linux/amd64` and `linux/arm64` (Raspberry Pi 4/5, Apple Silicon hosts, ARM NAS). |
| A **Jellyfin** server | The source of everything. | The plugin needs **Jellyfin 10.11**. Jellystics alone only uses the Jellyfin HTTP API. |
| **PostgreSQL** | Stores the history and the statistics. | Included in the compose file (`postgres:18.7`); you do not have to install it. You can also use your own server with `DATABASE_URL`. |

The Jellystics container runs as an unprivileged user, uid `10001`, which owns `/app/data`.

## Accounts and keys

| You need | Where you get it | Used for |
|---|---|---|
| A Jellyfin **API key** | Jellyfin: **Dashboard → API Keys → +** | Jellystics reads libraries, users and sessions with it, and talks to the plugin. |
| A Jellyfin **administrator** account | Your own Jellyfin account | Signing in to the Jellystics dashboard. Only administrators can. |

Regular Jellyfin users never need a Jellystics account: they see their own numbers in Jellyfin with the plugin's
[My statistics](/docs/plugin/my-statistics) page.

## Network paths

Three connections matter. Write down the addresses before you install.

| From | To | Needed for | Typical address |
|---|---|---|---|
| Your browser | Jellystics, port `3000` | The dashboard | `http://192.168.1.20:3000` |
| Jellystics | Jellyfin, port `8096` | Everything | `http://192.168.1.10:8096` or `http://jellyfin:8096` |
| Jellyfin | Jellystics, port `3000` | Only the **My statistics** page of the plugin | `http://192.168.1.20:3000` or `http://jellystics:3000` |

::: warning “localhost” inside a container is the container itself
If Jellyfin and Jellystics run in Docker, `http://localhost:8096` typed in Jellystics points to the Jellystics
container, not to Jellyfin. Use the LAN IP of the host, or put both containers on the same Docker network and use the
container name. The [installation guide](/docs/getting-started/install#connect-jellystics-and-jellyfin) shows both.
:::

Jellystics does not have to be reachable from the Internet. Jellyfin users reach **My statistics** through Jellyfin,
so only the Jellyfin server must reach Jellystics.

### Optional outbound access

Jellystics works fully offline. These features need outbound Internet access from the Jellystics container:

| Feature | Contacts |
|---|---|
| Update check in **Settings → About** | `api.github.com` |
| [Discord webhooks](/docs/integrations/webhooks) | `discord.com` |
| [Push notifications](/docs/integrations/push-notifications) | The push service of the phone's browser (Apple, Google, Mozilla) |
| IP geolocation of remote plays | MaxMind GeoLite, with your own account ([environment variables](/docs/administration/environment-variables)) |

## Clock and time zone

- Set `TZ` to your time zone (for example `Europe/Paris`). Every day, hour and weekday in the statistics, and every
  scheduled task, follows it.
- Keep the clocks of the Jellyfin and Jellystics hosts synchronised (NTP). Plays recorded by the plugin are matched with
  the ones recorded by Jellystics by their start time.

## HTTPS (optional)

Plain HTTP on your LAN is fine. You need HTTPS, usually through a [reverse proxy](/docs/administration/reverse-proxy),
only to install Jellystics as an app on a phone and receive [push notifications](/docs/integrations/push-notifications),
or to expose the dashboard outside your network.

## Next steps

::: cards
- [Install Jellystics](/docs/getting-started/install) Docker Compose, step by step.
- [Environment variables](/docs/administration/environment-variables) Every setting you can pass to the container.
:::
