---
title: Grafana
description: Import the ready-made Jellystics dashboard into Grafana and adapt it, step by step.
---

The [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) repository has a ready-made dashboard of
51 panels built on the [Prometheus metrics](/docs/integrations/metrics). It is useful if you already run Grafana, want
Jellystics next to your other servers, or need long-term trends and alerts.

::: note Before you start
You need Grafana 11.5 or newer and Prometheus 2.33 or newer, and Prometheus must already scrape Jellystics: follow
[Prometheus](/docs/integrations/prometheus) first, and check that the query `jellystics_views` returns a value.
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

The dashboard opens on the last 30 days and refreshes every minute. The **Overview** row (views, watch time, users,
libraries, live sessions, completion rate) should show values right away.
:::

The dashboard uid is `jellystics-main-v2`: importing it again replaces the previous version. The old dashboard
(`jellystics-main-v1`) is left alone; delete it once you have switched.

## What is in the dashboard

| Row | Panels |
|---|---|
| Overview | Views, watch time, users, libraries, live sessions, completion rate, binge sessions; views, watch time and live sessions over time; the sessions playing now. |
| Users | Top users by views and by watch time, views per user over time, a users table. |
| Content & libraries | Top libraries, media types, clients, the 20 most played items, completed and abandoned views. |
| Playback quality & transcoding | Play method, local or remote origin, video range, hardware acceleration, transcode reasons, audio and subtitle languages, bitrate, transcodes over time. |
| Activity (all time) | Weekday × hour heatmap, views by hour of day and by day of week. |
| Library inventory | Items and unwatched items by type. |
| Exporter health | Last play, snapshot age and duration, query errors, database size, data sources. |

The variables at the top of the dashboard choose the data source, filter by **user** or **library**, and set
`jellystics_url`, the address opened by the **Open Jellystics** link.

## How the charts over time work

The `jellystics_*` metrics are gauges computed from the whole history, so they can go **down** after a purge, a restore
or a re-import. The time panels chart the difference between two points (`value - value one interval before`), not
`increase()` or `rate()`, which would read a decrease as a counter reset and draw a false spike.

- They start when Prometheus started scraping Jellystics and fill up as time passes. Your older history is in the
  totals, not in these curves.
- The top items, the heatmap and the hour and weekday charts cover the whole history and ignore the dashboard time
  range.

::: tip The history is in Jellystics
For past periods, use the Jellystics dashboard: it computes any period from the full history. Grafana is best for what
happens from now on, next to your other metrics.
:::

## Adapt it

- **Several Jellystics instances**: add a label per instance in the scrape configuration and filter the queries on it.
- **Your own panels**: every query is plain PromQL. See the
  [PromQL examples](/docs/integrations/metrics#promql-examples).
- **Alerts**: Grafana alerting works on the same queries, for example
  `sum(jellystics_live_sessions{state="playing"}) > 5`.

## Next steps

::: cards
- [Metrics reference](/docs/integrations/metrics) Every metric and its labels.
- [Prometheus](/docs/integrations/prometheus) Scrape configuration and headless mode.
:::
