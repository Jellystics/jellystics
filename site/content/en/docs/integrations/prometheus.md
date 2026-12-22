---
title: Prometheus
description: Expose the Jellystics statistics to Prometheus at /metrics with an API key, step by step, including a headless exporter mode.
---

Jellystics exposes a Prometheus endpoint at `/metrics`. Values are computed from the database at each scrape, with
the same definitions as the dashboard, so Grafana and Jellystics always agree. The list of metrics is in the
[metrics reference](/docs/integrations/metrics).

::: steps
### Create an API key

In Jellystics, open **Settings → API keys** and click **Create an API key**. Name it `prometheus` and click
**Create**.

![API keys settings](shot:settings-apikeys "Settings → API keys: the key is shown in full only once, right after its creation.")

Copy the key with **Copy key**: it is shown only once. If you lose it, delete it and create another one.

### Test the endpoint

From the machine that runs Prometheus:

```bash
curl -s -H "Authorization: Bearer <key>" http://192.168.1.20:3000/metrics | head
```

You should see lines such as:

```txt
# HELP jellystics_views Counted views (>= 30 s watched), all time
# TYPE jellystics_views gauge
jellystics_views 4507
```

| Answer | Meaning |
|---|---|
| Metrics | Everything works. |
| `401` | No `Authorization: Bearer` header, or an unknown key. |
| `503` | Jellystics cannot read its database. |

::: warning An API key is always required
`/metrics` answers `401` without a valid key, even when no key exists yet. There is no anonymous mode.
:::

### Add a scrape job

Add a job to `prometheus.yml`:

```yaml title="prometheus.yml"
scrape_configs:
  - job_name: jellystics
    scrape_interval: 60s
    static_configs:
      - targets: ["192.168.1.20:3000"]
    authorization:
      type: Bearer
      credentials: "<key>"
```

To keep the key out of the file, put it in a file readable by Prometheus and use `credentials_file`:

```yaml title="prometheus.yml"
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/jellystics.key
```

If Prometheus runs in Docker on the same network as Jellystics, the target is `jellystics:3000`.

### Reload Prometheus and check the target

Reload or restart Prometheus, then open **Status → Targets** in its interface. The `jellystics` target should be
**UP**. Run the query `jellystics_views`: it returns the number of views.
:::

::: tip Scrape every 60 seconds
Most metrics are all-time totals that change slowly, and computing them runs SQL queries on the database (with a
30-second limit). The result is reused for 30 seconds: 60 seconds is plenty, and there is nothing to gain below 30.
:::

## Headless mode

To run Jellystics only as a Prometheus exporter, without the dashboard, set `DISABLE_DASHBOARD=true`. There is then no
interface to create a key, so give it one with `METRICS_API_KEY`: at every start, Jellystics adds this value as an API
key named `metrics`.

```yaml title="docker-compose.yml (jellystics service)"
    environment:
      # …
      DISABLE_DASHBOARD: "true"
      METRICS_API_KEY: "a-long-random-key"
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: "your-jellyfin-api-key"
```

`JF_HOST` and `JF_API_KEY` replace the setup screen. In this mode Jellystics still records plays and syncs the plugin,
but serves only the API and `/metrics`: no dashboard and no **My statistics** page.

::: tip Fill the catalog without waiting
The **Full Jellyfin Sync** fills the catalog and the users; it runs every night at midnight. To have them right away,
start once with the dashboard enabled, run it in **Settings → Tasks** ([first steps](/docs/getting-started/first-steps)),
then set `DISABLE_DASHBOARD=true`. Settings are kept in the database.
:::

## Alerting examples

```yaml title="jellystics-rules.yml"
groups:
  - name: jellystics
    rules:
      - alert: JellysticsDown
        expr: up{job="jellystics"} == 0
        for: 5m
        annotations:
          summary: "Jellystics does not answer to Prometheus"
      - alert: ManyStreams
        expr: sum(jellystics_live_sessions{state="playing"}) > 5
        for: 10m
        annotations:
          summary: "More than 5 streams for 10 minutes"
```

## Next steps

::: cards
- [Grafana](/docs/integrations/grafana) Import the ready-made dashboard.
- [Metrics reference](/docs/integrations/metrics) Every metric, its labels and PromQL examples.
:::
