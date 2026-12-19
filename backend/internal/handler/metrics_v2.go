package handler

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// defaultMetricsTTL is how long a computed /metrics snapshot is reused.
const defaultMetricsTTL = 30 * time.Second

// metricsSections lists every query section so jellystics_exporter_query_errors
// always exports a (possibly zero) sample for each of them.
var metricsSections = []string{
	"global", "users", "library", "media_type", "client", "play_method", "time_patterns",
	"top_items", "completion", "inventory", "binge", "live",
	"overall", "dimensions", "user_play_method", "quality", "reasons", "bitrate", "database",
}

func (c *MetricsCollector) querySections() []string { return metricsSections }

// metricsV2 holds the jellystics_* series. Every value is DERIVED from the
// database (the `acts` CTE, the same source as the dashboard), so a purge,
// restore or re-import can make a value go down: they are exported as gauges
// and Grafana must use delta() (not increase()/rate()) to chart them over time.
type metricsV2 struct {
	d map[string]*prometheus.Desc
}

func newMetricsV2() metricsV2 {
	d := map[string]*prometheus.Desc{}
	g := func(name, help string, labels ...string) {
		d[name] = prometheus.NewDesc("jellystics_"+name, help, labels, nil)
	}
	// Totals.
	g("views", "Counted views (>= 30 s watched), all time")
	g("clicks", "Playback attempts, all time")
	g("watch_seconds", "Watch time in seconds, all time")
	g("paused_seconds", "Time spent paused in seconds, all time")
	g("pauses", "Number of pauses, all time")
	g("seeks", "Number of seeks (plugin-recorded plays only), all time")
	g("last_play_timestamp_seconds", "End of the most recent play (unix time)")
	g("playback_rows", "Rows in the playback history table")
	g("database_size_bytes", "Size of the Jellystics PostgreSQL database")
	// Breakdowns: views + watch seconds.
	for _, dim := range metricDims {
		g(dim.name+"_views", "Views per "+dim.label, dim.label)
		g(dim.name+"_watch_seconds", "Watch seconds per "+dim.label, dim.label)
	}
	g("user_play_method_views", "Views per user and playback method", "user", "method")
	// Playback quality (views).
	g("origin_views", "Views by origin (local, remote, unknown)", "origin")
	g("hw_accel_views", "Views by hardware acceleration (none when not transcoded)", "hw_accel")
	g("video_range_views", "Views by video range (SDR, HDR10, ...)", "video_range")
	g("audio_language_views", "Views by audio language", "language")
	g("subtitle_language_views", "Views by subtitle language (none when off)", "language")
	g("transcode_reason_views", "Views by transcode reason (a view can have several)", "reason")
	g("source_views", "Views by data source (watchdog, plugin, import)", "source")
	g("bitrate_avg_bps", "Average stream bitrate in bit/s per playback method", "play_method")
	// Live.
	g("live_sessions", "Active playback sessions", "user", "client", "play_method", "state")
	return metricsV2{d: d}
}

func (m metricsV2) describe(ch chan<- *prometheus.Desc) {
	for _, d := range m.d {
		ch <- d
	}
}

// metricDim is one breakdown exported as <name>_views and <name>_watch_seconds.
type metricDim struct {
	name, label string
	join, where string
	key, value  string // GROUP BY expression and label expression
	id          string // entity id expression when several entities can share a label ("" = the label is the key)
	limit       int
}

// userLimit caps every per-user family (user_views, user_play_method_views ...).
const userLimit = 500

var metricDims = []metricDim{
	{name: "user", label: "user", key: "user_id", id: "COALESCE(user_id, '')", value: "COALESCE(MAX(user_name), 'Unknown')", limit: userLimit},
	{name: "library", label: "library",
		join: `JOIN jf_libraries l ON l."Id" = acts.library_id AND l.archived = false`,
		key:  `l."Id"`, id: `l."Id"`, value: `COALESCE(MAX(l."Name"), 'Unknown')`, limit: 100},
	{name: "media_type", label: "type", key: "display_type", value: "display_type", limit: 10},
	{name: "client", label: "client", where: `client IS NOT NULL AND client <> ''`,
		key: "client", value: "client", limit: 50},
	{name: "play_method", label: "method", key: "play_method", value: "play_method", limit: 20},
}

type dimRow struct {
	Id    string
	Label string
	Views int64
	Watch int64
}

func (c *MetricsCollector) gauge(ch chan<- prometheus.Metric, name string, v float64, labels ...string) {
	ch <- prometheus.MustNewConstMetric(c.v2.d[name], prometheus.GaugeValue, v, labels...)
}

type metricLabelCount struct {
	Label string
	N     int64
}

// collectV2 exports the jellystics_* series.
//
// A section whose query failed exports NO series (never a fake zero) and is
// counted in jellystics_exporter_query_errors. userLabels / libLabels are the
// rosters shared with the jellyfin_* families (nil when unavailable).
func (c *MetricsCollector) collectV2(ctx context.Context, ch chan<- prometheus.Metric, userLabels, libLabels *labeler) {
	// ── Totals ────────────────────────────────────────────────────────────────
	var overall struct {
		Views, Clicks, Watch, Paused, Seeks int64
		LastPlay                            *time.Time
	}
	q, args := acts().sql(`
		SELECT COUNT(*) FILTER (WHERE is_view)::bigint AS views,
		       COUNT(*)::bigint AS clicks,
		       COALESCE(SUM(duration), 0)::bigint AS watch,
		       COALESCE(SUM(paused_seconds), 0)::bigint AS paused,
		       COALESCE(SUM(seek_count) FILTER (WHERE plugin_closed), 0)::bigint AS seeks,
		       MAX(ended_at) AS last_play
		FROM acts`)
	if c.query(ctx, "overall", &overall, q, args...) {
		c.gauge(ch, "views", float64(overall.Views))
		c.gauge(ch, "clicks", float64(overall.Clicks))
		c.gauge(ch, "watch_seconds", float64(overall.Watch))
		c.gauge(ch, "paused_seconds", float64(overall.Paused))
		c.gauge(ch, "seeks", float64(overall.Seeks))
		if overall.LastPlay != nil {
			c.gauge(ch, "last_play_timestamp_seconds", float64(overall.LastPlay.Unix()))
		}
	}

	var pauses int64
	q, args = acts().sql(`SELECT COALESCE(SUM(q."PauseCount"), 0)::bigint FROM acts JOIN jf_playback_activity q ON q."Id" = acts.id`)
	if c.query(ctx, "quality", &pauses, q, args...) {
		c.gauge(ch, "pauses", float64(pauses))
	}

	var rows, size int64
	if c.query(ctx, "database", &rows, `SELECT COUNT(*)::bigint FROM jf_playback_activity`) {
		c.gauge(ch, "playback_rows", float64(rows))
	}
	if c.query(ctx, "database", &size, `SELECT pg_database_size(current_database())::bigint`) {
		c.gauge(ch, "database_size_bytes", float64(size))
	}

	// ── Breakdowns ────────────────────────────────────────────────────────────
	topUsers := map[string]string{} // user id -> label, for the users exported below
	userDimOK := false
	for _, dim := range metricDims {
		where := ""
		if dim.where != "" {
			where = "WHERE " + dim.where
		}
		idExpr := "''"
		if dim.id != "" {
			idExpr = dim.id
		}
		var out []dimRow
		q, args = acts().sql(`
			SELECT ` + idExpr + ` AS id, ` + dim.value + ` AS label,
			       COUNT(*) FILTER (WHERE is_view)::bigint AS views,
			       COALESCE(SUM(duration), 0)::bigint AS watch
			FROM acts ` + dim.join + ` ` + where + `
			GROUP BY ` + dim.key + `
			ORDER BY views DESC, watch DESC, ` + dim.key + ` NULLS LAST
			LIMIT ` + strconv.Itoa(dim.limit))
		if !c.query(ctx, "dimensions", &out, q, args...) {
			continue
		}
		// Entities keyed by an id (users, libraries) share one label roster
		// with the jellyfin_* families; the others are keyed by their (unique)
		// label value.
		var lab *labeler
		switch dim.name {
		case "user":
			lab = userLabels
		case "library":
			lab = libLabels
		}
		if dim.id != "" && lab == nil {
			entries := make([]labelEntry, 0, len(out))
			for _, r := range out {
				entries = append(entries, labelEntry{r.Id, r.Label})
			}
			lab = newLabeler(entries)
		}
		for _, r := range out {
			name := r.Label
			if dim.id != "" {
				name = lab.label(r.Id, r.Label)
			}
			if dim.name == "user" {
				topUsers[r.Id] = name
			}
			c.gauge(ch, dim.name+"_views", float64(r.Views), name)
			c.gauge(ch, dim.name+"_watch_seconds", float64(r.Watch), name)
		}
		if dim.name == "user" {
			userDimOK = true
			if userLabels == nil {
				userLabels = lab
			}
		}
	}

	// ── User × playback method ────────────────────────────────────────────────
	// Same users, same labels and same cap as jellystics_user_views: only the
	// users exported there get a series here.
	var um []struct {
		UserId, Method string
		Views          int64
	}
	q, args = acts().sql(`
		SELECT user_id AS user_id, play_method AS method, COUNT(*) FILTER (WHERE is_view)::bigint AS views
		FROM acts
		WHERE user_id IN (
			SELECT user_id FROM acts GROUP BY user_id
			ORDER BY COUNT(*) FILTER (WHERE is_view) DESC, COALESCE(SUM(duration), 0) DESC, user_id NULLS LAST
			LIMIT ` + strconv.Itoa(userLimit) + `)
		GROUP BY user_id, play_method
		HAVING COUNT(*) FILTER (WHERE is_view) > 0
		ORDER BY user_id NULLS LAST, play_method`)
	if userDimOK && c.query(ctx, "user_play_method", &um, q, args...) {
		for _, r := range um {
			name, ok := topUsers[r.UserId]
			if !ok {
				continue // not exported in jellystics_user_views
			}
			c.gauge(ch, "user_play_method_views", float64(r.Views), name, r.Method)
		}
	}

	// ── Playback quality (views) ──────────────────────────────────────────────
	c.labelCounts(ctx, ch, "origin_views", `
		CASE WHEN q."IsRemote" IS TRUE THEN 'remote' WHEN q."IsRemote" IS FALSE THEN 'local' ELSE 'unknown' END`, "")
	c.labelCounts(ctx, ch, "hw_accel_views", `COALESCE(NULLIF(lower(q."HwAccel"), ''), 'none')`, "")
	c.labelCounts(ctx, ch, "video_range_views", `COALESCE(NULLIF(upper(q."VideoRange"), ''), 'UNKNOWN')`, "")
	c.labelCounts(ctx, ch, "audio_language_views", `lower(q."AudioLanguage")`, `q."AudioLanguage" IS NOT NULL AND q."AudioLanguage" <> ''`)
	c.labelCounts(ctx, ch, "subtitle_language_views", `COALESCE(NULLIF(lower(q."SubtitleLanguage"), ''), 'none')`, capturedCond("q"))
	c.labelCounts(ctx, ch, "source_views", `COALESCE(NULLIF(q.source, ''), 'unknown')`, "")

	// Transcode reasons: stored as a JSON array or a comma-separated string.
	var reasonRows []struct {
		Reasons *string
		N       int64
	}
	q, args = acts().where(`a."IsView"`).sql(`
		SELECT COALESCE(q."TranscodeReasons",
		       CASE WHEN jsonb_typeof(q."TranscodingInfo") = 'object' THEN q."TranscodingInfo"->'TranscodeReasons' END)::text AS reasons,
		       COUNT(*)::bigint AS n
		FROM acts JOIN jf_playback_activity q ON q."Id" = acts.id
		GROUP BY 1`)
	c.query(ctx, "reasons", &reasonRows, q, args...)
	reasons := map[string]int64{}
	for _, r := range reasonRows {
		for _, name := range parseReasons(r.Reasons) {
			reasons[name] += r.N
		}
	}
	for name, n := range reasons {
		c.gauge(ch, "transcode_reason_views", float64(n), name)
	}

	// Average bitrate per playback method.
	var br []struct {
		Method string
		Avg    float64
	}
	q, args = acts().sql(`
		SELECT play_method AS method, AVG(q."Bitrate")::float8 AS avg
		FROM acts JOIN jf_playback_activity q ON q."Id" = acts.id
		WHERE q."Bitrate" IS NOT NULL AND q."Bitrate" > 0
		GROUP BY play_method`)
	c.query(ctx, "bitrate", &br, q, args...)
	for _, r := range br {
		c.gauge(ch, "bitrate_avg_bps", r.Avg, r.Method)
	}

	// ── Live sessions ─────────────────────────────────────────────────────────
	c.collectLive(ctx, ch)
}

// labelCounts exports views grouped by a SQL expression over the playback row
// (alias q) for the counted views of acts. where is an optional extra filter.
func (c *MetricsCollector) labelCounts(ctx context.Context, ch chan<- prometheus.Metric, metric, expr, where string) {
	if where != "" {
		where = "AND " + where
	}
	var out []metricLabelCount
	q, args := acts().where(`a."IsView"`).sql(`
		SELECT ` + expr + ` AS label, COUNT(*)::bigint AS n
		FROM acts JOIN jf_playback_activity q ON q."Id" = acts.id
		WHERE true ` + where + `
		GROUP BY 1 ORDER BY n DESC LIMIT 50`)
	c.query(ctx, "quality", &out, q, args...)
	for _, r := range out {
		c.gauge(ch, metric, float64(r.N), r.Label)
	}
}

func (c *MetricsCollector) collectLive(ctx context.Context, ch chan<- prometheus.Metric) {
	sessions, err := c.repos.Watchdog.List(ctx)
	if err != nil {
		return // already reported by the activeSessions block
	}
	type key struct{ user, client, method, state string }
	counts := map[key]int{}
	str := func(s *string, fallback string) string {
		if s == nil || strings.TrimSpace(*s) == "" {
			return fallback
		}
		return *s
	}
	for _, s := range sessions {
		state := "playing"
		if s.IsPaused != nil && *s.IsPaused {
			state = "paused"
		}
		counts[key{str(s.UserName, "Unknown"), str(s.Client, "Unknown"), str(s.PlayMethod, "Unknown"), state}]++
	}
	for k, n := range counts {
		c.gauge(ch, "live_sessions", float64(n), k.user, k.client, k.method, k.state)
	}
}
