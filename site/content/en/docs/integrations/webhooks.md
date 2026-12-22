---
title: Webhooks
description: Send Discord notifications when a task starts, completes or fails, when a backup is done, or when an API key is created or deleted.
---

Webhooks post a message to a **Discord** channel when something happens in Jellystics: a nightly sync failed, a backup
is done, someone created an API key. They are the simplest way to know that your scheduled tasks keep working.

![Webhooks settings](shot:settings-webhooks "Settings → Webhooks: each webhook with its events, a test button, and the last time it was triggered.")

::: note Playback notifications
Webhooks are about tasks, backups and API keys. To be told when someone starts a movie, use
[push notifications](/docs/integrations/push-notifications).
:::

## Events

| Event | Sent when | Message fields |
|---|---|---|
| **Task started** | A task starts: Full Jellyfin Sync, Recently Added Sync, Backup, Playback Reporting import. | Task |
| **Task completed** | The task finished without error. | Task, duration |
| **Task failed** | The task stopped on an error. | Task, duration |
| **Backup completed** | A backup was written, by the scheduled task or with **Create a backup**. | File, when available |
| **API key created** | A key was created in **Settings → API keys**. | Key name |
| **API key deleted** | A key was deleted. | Key name |

Tasks run by hand and scheduled tasks both send events. The background jobs (tracker, plugin sync) do not.

## Add a Discord webhook

::: steps
### Create the webhook in Discord

In Discord, open the settings of the channel that will receive the messages: **Edit Channel → Integrations →
Webhooks → New Webhook**. Give it a name, then click **Copy Webhook URL**. It looks like:

```txt
https://discord.com/api/webhooks/123456789012345678/AbCdEf…
```

::: danger The URL is a password
Anyone with this URL can post in your channel. Do not share it or commit it to a repository.
:::

### Add it in Jellystics

Open **Settings → Webhooks** and click **Add a webhook**.

| Field | What to enter |
|---|---|
| **Name** | Free text, for you: `Ops channel`. |
| **Discord webhook URL** | The URL copied from Discord. Only `discord.com/api/webhooks/…` URLs are accepted. |
| **Bot username** | The name shown in Discord. Default: `jellystics_bot`. |
| **Bot avatar URL** | Optional: an image URL for the bot. |
| **Notifications** | Tick at least one event. |

Click **Create**. The webhook appears in the list, **Enabled**.

### Send a test

Click the paper plane button (**Send a test to …**) on the webhook. Jellystics posts a sample *Task Completed* message.
You should see *Test notification sent*, and the message in Discord a second later. *Test failed* means Jellystics
could not reach Discord, or Discord answered with an error: a webhook deleted in Discord answers `404 Unknown Webhook`.

### Watch it work

The next time a selected event happens, the webhook posts to Discord and shows **Last triggered** with the date.
:::

## The bot avatar

If **Bot avatar URL** is empty, Jellystics uses `<Public Jellystics URL>/logo.png`, from **Settings → Configuration →
Jellyfin server → Public Jellystics URL**. Discord downloads the image from its own servers, so it only shows if that
address is reachable from the Internet. Otherwise, leave both empty (Discord shows its default avatar) or point the
avatar to any public image.

## Manage webhooks

- **Enabled** turns a webhook off without deleting it.
- The pencil button edits it, and leaves it on or off; the bin deletes it.
- Several webhooks can listen to the same event, for example failures in an alerts channel and everything in a logs
  channel.

## Other targets than Discord

The dashboard only creates Discord webhooks. For another target, such as Home Assistant or ntfy, create the webhook
through the [API](/docs/reference/http-api) with `POST /webhooks/`:

```json title="POST /webhooks/"
{
  "name": "ntfy",
  "url": "http://192.168.1.30/jellystics",
  "method": "POST",
  "trigger_type": "discord",
  "discord_events": ["task_failed"],
  "headers": { "Title": "Jellystics" },
  "payload": { "message": "A Jellystics task failed" },
  "enabled": true
}
```

`method` and `headers` are used as they are. `payload`, when set, is sent instead of the Discord message: it is a fixed
JSON object, without the details of the event. Addresses on your own network are allowed; link-local and cloud metadata
addresses are refused.

## When nothing arrives

| Check | How |
|---|---|
| Jellystics reaches Discord | `docker exec jellystics wget -qO- https://discord.com/api/v10/gateway` should print a small JSON. |
| The webhook still exists in Discord | Send a test: a webhook deleted in Discord shows *Test failed*. |
| The event is selected and the webhook is **Enabled** | Look at the badges under the webhook name. |

Each message is sent once, with a 10-second time-out and no retry: if Discord or your connection is down at that
moment, the message is lost. The container log then says `[webhook] … not delivered`, and the task result is still in
**Settings → Logs**.

## Next steps

::: cards
- [Push notifications](/docs/integrations/push-notifications) Playback alerts on your phone.
- [Tasks](/docs/administration/tasks) What each task does and when it runs.
:::
