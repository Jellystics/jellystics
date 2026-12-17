---
title: My statistics
description: The personal statistics page every Jellyfin user gets in the Jellyfin menu, how it is relayed securely, and how to fix it when it does not load.
---

With the plugin, every Jellyfin user gets a **My statistics** entry in their avatar menu, second after **Profile**. It
opens a page on the Jellyfin server that shows only their own numbers. Users do not need a Jellystics account, and
Jellystics does not need to be exposed to the Internet.

![My statistics](shot:me "My statistics, opened from the Jellyfin avatar menu: the user's own key figures, charts and history.")

## What users see

| Section | Content |
|---|---|
| Header | *Watching since* the first recorded play, a period picker and **Back to Jellyfin**. |
| **Key figures** | Watch time, views, clicks, finished views, average completion and the current streak of days (with the record), compared with the previous period. |
| Per day | Watch time, views or clicks per day (per week on long periods). |
| **Top content** | The most viewed titles, filtered by movies, series or music. |
| **By media type** | Watch time, views and finished views per type, and the playback method. |
| **When you watch** | Views by weekday and hour, with the busiest slot. |
| **All your plays** | One dot per play: when it started and how long it was watched. |
| **Devices** and **Apps** | Where they watch; clicks, views, transcoding and false starts per app. |
| **History** | Every play of the period. |

Periods: **7 days**, **30 days**, **90 days**, **1 year**, **All time**. The page follows the user's Jellyfin language
(English, French or Spanish) and theme, and works on phones.

![My statistics on a phone](shot:me-mobile "The same page on a phone.")

## Turn it on

There is nothing to enable: it works as soon as these three conditions are met.

::: steps
### The plugin is installed and active

**Settings → Configuration → Jellystics plugin** in Jellystics reads **Active**. See [install the plugin](/docs/plugin/install).

### Jellyfin reaches Jellystics

The **“My statistics” page** line of the same card reads **Active**, and the plugin page in Jellyfin reads *Linked to
… · reachable*. If not, set the [address of Jellystics](/docs/plugin/configuration#the-address-of-jellystics).

### Jellystics knows the user

Users are copied by the **Full Jellyfin Sync**. A new Jellyfin user sees *Your stats are on the way* until the next
full sync. Run it by hand in **Settings → Tasks** if you do not want to wait for the night.
:::

The dashboard must also be enabled: with `DISABLE_DASHBOARD=true`, Jellystics does not serve the page.

## How it works

```txt title="The relay"
Browser ──► Jellyfin /Jellystics/Me/…      ──► Jellystics /me/…        page and assets
Browser ──► Jellyfin /Jellystics/Me/api/…  ──► Jellystics /api/me/…    statistics, with the secret
```

1. The plugin adds a small script (`/Jellystics/Me/client.js`) to Jellyfin's web interface. It adds the menu entry,
   labelled in the page language.
2. The browser **only talks to Jellyfin**. Statistics requests need the user to be signed in to Jellyfin.
3. The plugin forwards them to Jellystics with two headers: `X-Jellystics-Secret`, the
   [shared secret](/docs/plugin/configuration#the-shared-secret), and `X-Jellystics-User`, the user id taken from the
   Jellyfin sign-in, never from the browser.
4. Jellystics answers only with the right secret and for a user it knows. A user can therefore only read their own
   data.

This is why only Jellyfin has to reach Jellystics: your users' browsers never do.

## Troubleshooting

| The page says | Cause | Fix |
|---|---|---|
| Statistics unavailable: *not linked to this Jellyfin server yet* | Jellystics has not linked itself. | Check the plugin card in Jellystics is **Active**; wait 30 seconds. |
| Statistics unavailable: *Jellyfin cannot reach Jellystics* | The address sent to the plugin is not reachable from Jellyfin. | Set `JELLYSTICS_PUBLIC_URL` or the URL override: [the address of Jellystics](/docs/plugin/configuration#the-address-of-jellystics). |
| Statistics unavailable: *Jellystics is reconnecting* | The secret was rejected; Jellystics links again. | Wait a minute. If it keeps happening, check that only one Jellystics instance targets this Jellyfin. |
| Your stats are on the way | Jellystics does not know this user yet. | Run **Full Jellyfin Sync** in **Settings → Tasks**. |
| Sign in to Jellyfin | No Jellyfin session in this browser, or it expired. | Sign in to Jellyfin, then open the page again. |
| The menu entry is missing | The browser cached Jellyfin's page from before the plugin. | Reload without cache (<kbd>Ctrl</kbd> <kbd>Shift</kbd> <kbd>R</kbd>); check that the plugin is enabled. |
| Nothing watched in this period | The user has no play in the period. | Pick **All time**. |

::: note Jellyfin apps
The entry is added to Jellyfin's web interface. Apps that use it (in a browser, or apps built on the web interface)
show it; native apps with their own interface may not.
:::

## Security

The page and its scripts come from Jellystics but run on the Jellyfin origin, where they could use the signed-in user's
Jellyfin session. Jellyfin therefore trusts the Jellystics instance it is linked to as much as its own web client. Run
Jellystics on a trusted network (LAN or Docker network), or give it an `https://` address.

What the plugin does to limit the risk:

- it relays only the page, its assets, its translation files and root images, each with an allowed content type;
- it sets a strict Content-Security-Policy on the page (`script-src 'self'`, `connect-src 'self'`,
  `frame-ancestors 'self'`), `X-Content-Type-Options: nosniff` and `Referrer-Policy: same-origin`;
- it follows no redirects, and applies a 15-second time-out and a 10 MB size limit;
- statistics are never cached (`Cache-Control: private, no-store`);
- query parameters such as `userId` or `api_key` are dropped before forwarding;
- the secret lives only in the plugin configuration and is never returned by its API.

## Next steps

::: cards
- [Configure the plugin](/docs/plugin/configuration) Address, secret, URL override.
- [Plugin API](/docs/plugin/api) The relay routes and their errors.
:::
