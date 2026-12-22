---
title: Sign-in and sessions
description: Who can sign in to the dashboard, how long a session lasts, when it ends, and how Jellystics keeps it safe.
---

Jellystics has no accounts of its own. You sign in with your **Jellyfin** user name and password, and Jellystics
keeps a session tied to a Jellyfin token, like the Jellyfin web app does.

![Sign-in page](shot:login "The sign-in page, connected to a Jellyfin server.")

## Who can sign in

Only **Jellyfin administrators**. Any other account gets *Administrator access required*, and Jellystics revokes
the Jellyfin token it just received.

Your other users are not left out: with the plugin, every Jellyfin user gets their own
[My statistics](/docs/plugin/my-statistics) page inside Jellyfin, without signing in to Jellystics.

## Sign in

::: steps
### Open Jellystics
Open its address, for example `http://192.168.1.20:3000` or `https://stats.example.com`. The page says
*Connected to <your server>*.

### Enter your Jellyfin credentials
**Username** and **Password** of a Jellyfin administrator, then **Sign in**.

### You are in
The overview opens. In Jellyfin, **Dashboard → Devices** now lists a device named after your browser, for example
*Jellystics (Firefox)*: this is your Jellystics session.
:::

The first time, before any server is configured, the page asks for the Jellyfin URL and an API key first. See
[first sign-in](/docs/getting-started/first-login).

### Sign-in errors

| Message | Cause | Fix |
|---|---|---|
| **Invalid username or password** | Jellyfin refused the credentials. | Check them in the Jellyfin web app. |
| **Too many failed attempts** | Too many wrong passwords in 5 minutes; the password is not even checked. | Wait 5 minutes. Behind a reverse proxy, [declare it](/docs/administration/reverse-proxy#tell-jellystics-about-your-proxy). |
| **Administrator access required** | The account is not a Jellyfin administrator. | Use an admin account, or make this one an administrator in **Jellyfin → Dashboard → Users**. |
| **Jellyfin server unreachable** | Jellystics cannot reach the Jellyfin URL it has. | Check **Settings → Configuration**, the Docker network, or Jellyfin itself. See [troubleshooting](/docs/help/troubleshooting). |

## How long a session lasts

**Until you log out**, like in Jellyfin. There is no expiry date.

- The session token is kept in the browser. A copy is kept in an **HttpOnly cookie**, so a browser that clears its
  storage (Safari does after 7 days without a visit) gets the session back on the next visit.
- The cookie only works on the sign-in endpoints of Jellystics; every other request needs the token in its
  `Authorization` header. The cookie therefore cannot be abused by another site.
- The cookie is marked `Secure` when Jellystics is reached over HTTPS (directly, or through a proxy that sends
  `X-Forwarded-Proto: https`).

## When a session ends

| Event | What happens |
|---|---|
| You click **Log out** | The session is deleted and its Jellyfin token is revoked. |
| The Jellyfin token is revoked (you remove the *Jellystics (…)* device in **Jellyfin → Dashboard → Devices**, or the user is deleted) | The session ends within 5 minutes. |
| The user is no longer an administrator, or is disabled | The session ends within 5 minutes. |
| The session is not used for **400 days** | It is deleted and its token revoked (daily clean-up). |

Jellystics checks each session against Jellyfin **every 5 minutes**. Between two checks, requests are answered
straight away.

## What does *not* sign you out

Jellystics is careful not to log everybody out because of an outage:

- **Jellyfin is down or restarting**: the session is kept, and checked again at the next request.
- **Jellyfin answers 403** (a reverse proxy or a firewall in front of Jellyfin can do that): Jellystics asks Jellyfin
  again with the server API key whether the user is still an active administrator, and keeps the session if so.
- **The database is down**: the requests fail with `503` (*session check unavailable, retry later*) but the session
  is kept. The dashboard shows errors with a **Retry** button, not the sign-in page.
- **A reverse proxy or an SSO portal answers 401**: the dashboard only signs you out on a 401 that comes from
  Jellystics itself (it carries an `X-Jellystics-Auth` header).

## One session per browser

Each browser gets its own device id, and therefore its own Jellyfin token. Signing in on your laptop does not sign
out your phone. Signing in again from the same browser gives it a new Jellyfin token; Jellyfin revokes the previous one.

## The JWT secret

The session token is signed with `JWT_SECRET`. Keep it stable:

- changing it signs everybody out (old tokens no longer verify);
- it must be long and random: `openssl rand -hex 32`;
- it can come from a Docker secret with `FILE__JWT_SECRET`. See
  [environment variables](/docs/administration/environment-variables).

::: danger Protect the setup
Before a Jellyfin server is configured, the setup form is open to anyone who reaches Jellystics. Configure it right
after the first start, or seed `JF_HOST` and `JF_API_KEY` in the environment. Once a server is configured, only a
signed-in administrator can change it.
:::

## Next steps

::: cards
- [Reverse proxy](/docs/administration/reverse-proxy) Put Jellystics behind HTTPS.
- [Troubleshooting](/docs/help/troubleshooting) Sign-in problems and their fixes.
:::
