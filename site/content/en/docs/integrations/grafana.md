---
title: Grafana
description: Import the ready-made Jellystics dashboard into Grafana and adapt it, step by step.
---

The [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) repository has a ready-made dashboard built
on the [Prometheus metrics](/docs/integrations/metrics). It is useful if you already run Grafana, want Jellystics next
to your other servers, or need long-term trends and alerts.

::: note Before you start
Prometheus must already scrape Jellystics: follow [Prometheus](/docs/integrations/prometheus) first, and check that
the query `jellyfin_total_plays` returns a value.
:::

::: steps
### Add Prometheus as a data source

Skip this step if Grafana already has your Prometheus. Otherwise: **Connections → Data sources → Add data source →
Prometheus**, enter its URL (for example `http://prometheus:9090`) and click **Save & test**.

### Download the dashboard

Download `dashboards/jellystics.json` from the
[Jellystics-Grafana repository](https://github.com/Jellystics/Jellystics-Grafana):

```bash
curl -LO https://raw.githubusercontent.com/Jellystics/Jellystics-Grafana/main/dashboards/jellystics.json
```

### Import it

In Grafana: **Dashboards → New → Import**, click **Upload dashboard JSON file** and choose `jellystics.json`. Select
your Prometheus data source and click **Import**.

### Check the panels

The dashboard opens on the last 30 days and refreshes every 5 minutes. The top row (active sessions, plays, watch hours,
users, libraries, completion rate) should show values right away.
:::

## What is in the dashboard

| Section | Panels |
|---|---|
| Top of the dashboard | Active sessions, plays, watch hours, users, libraries, completion rate, plays over time, media type breakdown. |
| Users | Top users by plays and by watch hours. |
| Libraries & Content | Top libraries, top 20 most played items. |
| Clients & Playback | Clients, playback method. |
| Time Patterns (All Time) | Plays by hour of day and by day of week. |
| Library Inventory | Items by type, unwatched items by type, binge sessions, completed vs abandoned, completion %. |
| Trends over Time | Plays by library, by media type and by playback method, watch hours by user. |

## Why some panels start empty

Most metrics are **all-time totals**. Panels that show a total (top users, time patterns, inventory) are complete from
the first scrape. Panels that show **change over time** (*Plays over Time*, *Trends over Time*) use `increase()`
between scrapes: they start at the moment Prometheus started scraping Jellystics, and fill up as time passes. Your
older history is in the totals, not in these curves.

::: tip The history is in Jellystics
For past periods, use the Jellystics dashboard: it computes any period from the full history. Grafana is best for what
happens from now on, next to your other metrics.
:::

## Adapt it

- **Several Jellystics instances**: add a label per instance in the scrape configuration and filter the queries on it.
- **Your own panels**: every query is plain PromQL on the `jellyfin_*` metrics. See the
  [PromQL examples](/docs/integrations/metrics#promql-examples).
- **Alerts**: Grafana alerting works on the same queries, for example `jellyfin_active_sessions > 5`.

## Next steps

::: cards
- [Metrics reference](/docs/integrations/metrics) Every metric and its labels.
- [Prometheus](/docs/integrations/prometheus) Scrape configuration and headless mode.
:::
