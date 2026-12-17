---
title: API keys
description: Create, use, rotate and delete the API keys that let Prometheus and other tools read the Jellystics metrics.
---

An API key lets a tool read Jellystics without signing in. Today API keys open one door: the Prometheus endpoint
`/metrics`. The statistics API used by the dashboard needs a signed-in administrator instead (see
[HTTP API](/docs/reference/http-api)).

![Settings, API keys](shot:settings-apikeys "The API keys with their name and creation date.")

## Create a key

::: steps
### Open the API keys
**Settings → API keys**.

### Click Create an API key
Give it a **Name** that says who uses it, for example `prometheus` or `grafana-cloud`. Click **Create**.

### Copy the key now
The **API key created** dialog shows the full key, a 64-character hexadecimal string. Click **Copy key** and store
it in your password manager or your Prometheus secret. *Copy this key now and store it safely.*

### Check it works
From a machine that can reach Jellystics:

```bash
curl -s -o /dev/null -w "%{http_code}\n" \
  -H "Authorization: Bearer 3f9a…your-key…c21e" \
  http://jellystics:3000/metrics
```

`200` means the key works. `401` means the key is wrong or missing.
:::

Creating a key writes a *Create API Key* entry in [the logs](/docs/administration/logs) and can notify a Discord
[webhook](/docs/integrations/webhooks) (**API key created**).

## Use a key

Send it as a bearer token:

```http
GET /metrics HTTP/1.1
Host: jellystics:3000
Authorization: Bearer <key>
```

For Prometheus:

```yaml title="prometheus.yml"
scrape_configs:
  - job_name: jellystics
    scrape_interval: 60s
    static_configs:
      - targets: ['jellystics:3000']
    authorization:
      credentials: <key>
```

The full setup, with Grafana, is in [Prometheus](/docs/integrations/prometheus).

::: warning No key, no metrics
`/metrics` always requires a key. With no key created yet, every request gets `401`.
:::

## Create a key without the dashboard

With `DISABLE_DASHBOARD=true` there is no settings page. Set `METRICS_API_KEY` instead: at each start, Jellystics adds
that value as a key named `metrics` if it does not exist yet. Generate a strong value:

```bash
openssl rand -hex 32
```

```yaml title="docker-compose.yml"
    environment:
      METRICS_API_KEY: "9c1e…64 hex characters…7b0d"
```

Removing the variable later does not delete the key: delete it from **Settings → API keys** if the dashboard is
enabled.

## Rotate a key

::: steps
### Create the new key
Create a key named, for example, `prometheus-2027`.

### Update the tool
Put the new key in Prometheus and reload it. Check that the target is **UP**.

### Delete the old key
Back in **Settings → API keys**, open the **⋮** menu of the old key → **Delete**. *It will stop working
immediately.*
:::

## Delete a key

**⋮** → **Delete** → confirm. Any tool still using it gets `401` from the next request. A Discord webhook can be
notified (**API key deleted**).

## Good practice

- One key per tool: you can revoke one without breaking the others.
- Keep `/metrics` on your local network, or behind your reverse proxy with TLS. The key travels in a header: never
  send it over plain HTTP across the Internet.
- Keys are stored in the Jellystics database and are included in a database dump, not in a Jellystics JSON backup.

## Next steps

::: cards
- [Prometheus](/docs/integrations/prometheus) Scrape the metrics.
- [Grafana](/docs/integrations/grafana) Import the ready-made dashboard.
:::
