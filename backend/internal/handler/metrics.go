package handler

import (
	"context"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/statsql"
	"github.com/prometheus/client_golang/prometheus"
	"gorm.io/gorm"
)

type MetricsCollector struct {
	repos *repository.Container
	db    *gorm.DB

	// Snapshot cache: scrapes reuse a computed result for ttl.
	mu          sync.Mutex
	ttl         time.Duration
	snapshot    []prometheus.Metric
	snapshotAt  time.Time
	queryErrors map[string]int

	// While a snapshot is being computed (gather, under mu): run is the pinned
	// connection that owns the TEMP snapshot of acts and snap describes it.
	// noSnapshot (tests) keeps the direct per-query acts CTE as the reference.
	run        *gorm.DB
	snap       *actsSnap
	dims       *actsSnap // rollup of snap for the breakdown queries
	noSnapshot bool

	cacheAge            *prometheus.Desc
	collectSeconds      *prometheus.Desc
	exporterQueryErrors *prometheus.Desc
	v2                  metricsV2

	// ── Global ────────────────────────────────────────────────────────────────
	totalPlays     *prometheus.Desc
	totalDuration  *prometheus.Desc
	totalUsers     *prometheus.Desc
	totalLibraries *prometheus.Desc

	// ── Per-user ──────────────────────────────────────────────────────────────
	playsByUser *prometheus.Desc
	hoursByUser *prometheus.Desc

	// ── Per-library ───────────────────────────────────────────────────────────
	playsByLibrary *prometheus.Desc

	// ── Media type / client / playback method ─────────────────────────────────
	playsByMediaType      *prometheus.Desc
	playsByClient         *prometheus.Desc
	playsByPlaybackMethod *prometheus.Desc

	// ── Time patterns ─────────────────────────────────────────────────────────
	playsByHour      *prometheus.Desc // label: hour (0-23)
	playsByDayOfWeek *prometheus.Desc // label: day (0=Sun..6=Sat)
	heatmapPlays     *prometheus.Desc // labels: day, hour

	// ── Top content ───────────────────────────────────────────────────────────
	itemPlayCount *prometheus.Desc // labels: name, type

	// ── Completion ────────────────────────────────────────────────────────────
	completedPlays *prometheus.Desc
	abandonedPlays *prometheus.Desc
	completionRate *prometheus.Desc

	// ── Library inventory ─────────────────────────────────────────────────────
	itemsByType     *prometheus.Desc // label: type
	unwatchedByType *prometheus.Desc // label: type

	// ── Binge watching ────────────────────────────────────────────────────────
	bingeSessions *prometheus.Desc

	// ── Live ──────────────────────────────────────────────────────────────────
	activeSessions *prometheus.Desc
}

func NewMetricsCollector(repos *repository.Container, db *gorm.DB) *MetricsCollector {
	ns := "jellyfin"
	return &MetricsCollector{
		repos: repos,
		db:    db,
		ttl:   defaultMetricsTTL,

		cacheAge:            prometheus.NewDesc("jellystics_exporter_cache_age_seconds", "Age of the snapshot served by this scrape", nil, nil),
		collectSeconds:      prometheus.NewDesc("jellystics_exporter_collect_seconds", "Duration of the last snapshot computation", nil, nil),
		exporterQueryErrors: prometheus.NewDesc("jellystics_exporter_query_errors", "Failed metric queries in the last snapshot, per section", []string{"section"}, nil),
		v2:                  newMetricsV2(),

		totalPlays:     prometheus.NewDesc(ns+"_total_plays", "Total number of plays all time", nil, nil),
		totalDuration:  prometheus.NewDesc(ns+"_total_duration_seconds", "Total watch time in seconds all time", nil, nil),
		totalUsers:     prometheus.NewDesc(ns+"_total_users", "Total number of users", nil, nil),
		totalLibraries: prometheus.NewDesc(ns+"_total_libraries", "Total number of libraries", nil, nil),

		playsByUser: prometheus.NewDesc(ns+"_plays_by_user_total", "Total plays per user", []string{"user"}, nil),
		hoursByUser: prometheus.NewDesc(ns+"_hours_by_user_total", "Total watch hours per user", []string{"user"}, nil),

		playsByLibrary: prometheus.NewDesc(ns+"_plays_by_library_total", "Total plays per library", []string{"library"}, nil),

		playsByMediaType:      prometheus.NewDesc(ns+"_plays_by_media_type_total", "Total plays per media type", []string{"type"}, nil),
		playsByClient:         prometheus.NewDesc(ns+"_plays_by_client_total", "Total plays per client", []string{"client"}, nil),
		playsByPlaybackMethod: prometheus.NewDesc(ns+"_plays_by_playback_method_total", "Total plays per playback method", []string{"method"}, nil),

		playsByHour:      prometheus.NewDesc(ns+"_plays_by_hour", "Play count per hour of day (all time) — use as pattern gauge", []string{"hour"}, nil),
		playsByDayOfWeek: prometheus.NewDesc(ns+"_plays_by_day_of_week", "Play count per day of week (all time) — use as pattern gauge", []string{"day"}, nil),
		heatmapPlays:     prometheus.NewDesc(ns+"_heatmap_plays", "Play count per hour+day combination — use for Grafana heatmap", []string{"day", "hour"}, nil),

		itemPlayCount: prometheus.NewDesc(ns+"_item_play_count", "Play count per media item (top 50)", []string{"name", "type"}, nil),

		completedPlays: prometheus.NewDesc(ns+"_completed_plays_total", "Completed views: stop position or watched time >= 90% of runtime (one per user/item/local day)", nil, nil),
		abandonedPlays: prometheus.NewDesc(ns+"_abandoned_plays_total", "Abandoned views: < 90% of runtime (one per user/item/local day)", nil, nil),
		completionRate: prometheus.NewDesc(ns+"_completion_rate_percent", "Percentage of plays that are complete", nil, nil),

		itemsByType:     prometheus.NewDesc(ns+"_items_by_type_total", "Total library items per type", []string{"type"}, nil),
		unwatchedByType: prometheus.NewDesc(ns+"_unwatched_items_by_type", "Unwatched items per type", []string{"type"}, nil),

		bingeSessions: prometheus.NewDesc(ns+"_binge_sessions_total", "Binge sessions: >= 3 distinct episodes of one series by one user on one local day", nil, nil),

		activeSessions: prometheus.NewDesc(ns+"_active_sessions", "Number of currently active playback sessions", nil, nil),
	}
}

func (c *MetricsCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.totalPlays
	ch <- c.totalDuration
	ch <- c.totalUsers
	ch <- c.totalLibraries
	ch <- c.playsByUser
	ch <- c.hoursByUser
	ch <- c.playsByLibrary
	ch <- c.playsByMediaType
	ch <- c.playsByClient
	ch <- c.playsByPlaybackMethod
	ch <- c.playsByHour
	ch <- c.playsByDayOfWeek
	ch <- c.heatmapPlays
	ch <- c.itemPlayCount
	ch <- c.completedPlays
	ch <- c.abandonedPlays
	ch <- c.completionRate
	ch <- c.itemsByType
	ch <- c.unwatchedByType
	ch <- c.bingeSessions
	ch <- c.activeSessions
	ch <- c.cacheAge
	ch <- c.collectSeconds
	ch <- c.exporterQueryErrors
	c.v2.describe(ch)
}

// Collect serves the cached snapshot while it is fresh. Scrapes are serialized
// so overlapping requests never run the heavy SQL twice.
func (c *MetricsCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.snapshot == nil || time.Since(c.snapshotAt) >= c.ttl {
		snap := c.gather()
		if c.failedQueries() > 0 {
			// A snapshot with failed sections is served once and never cached:
			// the next scrape recomputes, so a recovered database is visible
			// immediately instead of after the TTL.
			c.snapshot, c.snapshotAt = nil, time.Time{}
			for _, m := range snap {
				ch <- m
			}
			ch <- prometheus.MustNewConstMetric(c.cacheAge, prometheus.GaugeValue, 0)
			return
		}
		c.snapshot, c.snapshotAt = snap, time.Now()
	}
	for _, m := range c.snapshot {
		ch <- m
	}
	ch <- prometheus.MustNewConstMetric(c.cacheAge, prometheus.GaugeValue, time.Since(c.snapshotAt).Seconds())
}

// SetCacheTTL changes how long a computed snapshot is reused (0 disables the
// cache). Call it before the collector is registered.
func (c *MetricsCollector) SetCacheTTL(d time.Duration) { c.ttl = d }

// query runs one metrics query. A failure is logged and counted per section
// (jellystics_exporter_query_errors) instead of silently dropping the series.
// It reports whether the query succeeded: callers must not export derived
// values (zeros included) for a failed query.
func (c *MetricsCollector) query(ctx context.Context, section string, dest any, q string, args ...any) bool {
	if err := c.conn(ctx).Raw(q, args...).Scan(dest).Error; err != nil {
		log.Printf("metrics: %s: %v", section, err)
		c.queryErrors[section]++
		return false
	}
	return true
}

// rosterQuery loads a label roster. A failure is only logged: the families
// built on the same tables fail (and are counted) on their own queries, and
// the labels then fall back to the rows actually exported.
func (c *MetricsCollector) rosterQuery(ctx context.Context, dest any, q string, args ...any) bool {
	if err := c.conn(ctx).Raw(q, args...).Scan(dest).Error; err != nil {
		log.Printf("metrics: label roster: %v", err)
		return false
	}
	return true
}

// failedQueries is the number of failed queries in the last gather.
func (c *MetricsCollector) failedQueries() int {
	n := 0
	for _, v := range c.queryErrors {
		n += v
	}
	return n
}

// gather computes a full snapshot of every metric.
func (c *MetricsCollector) gather() []prometheus.Metric {
	start := time.Now()
	c.queryErrors = map[string]int{}
	ch := make(chan prometheus.Metric, 4096)
	done := make(chan []prometheus.Metric)
	go func() {
		var out []prometheus.Metric
		for m := range ch {
			out = append(out, m)
		}
		done <- out
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	c.collectOnSnapshot(ctx, ch)
	cancel()

	for _, section := range c.querySections() {
		ch <- prometheus.MustNewConstMetric(c.exporterQueryErrors, prometheus.GaugeValue, float64(c.queryErrors[section]), section)
	}
	ch <- prometheus.MustNewConstMetric(c.collectSeconds, prometheus.GaugeValue, time.Since(start).Seconds())
	close(ch)
	return <-done
}

// metricsSnapCols are the acts columns the exporter queries read.
const metricsSnapCols = `id, user_id, user_name, item_id, media_type, display_type, group_id, group_name,
	library_id, client, play_method, is_view, started_at, ended_at, local_ts, duration, pos_end, runtime_ticks,
	paused_seconds, seek_count, plugin_open, plugin_closed, trusted_ptc`

// conn is the database handle of the metrics queries: the pinned connection
// holding the acts snapshot while one exists, the pool otherwise.
func (c *MetricsCollector) conn(ctx context.Context) *gorm.DB {
	if c.run != nil {
		return c.run.WithContext(ctx)
	}
	return c.db.WithContext(ctx)
}

// acts starts an acts filter that reads the current snapshot when there is one.
func (c *MetricsCollector) acts() *actFilter {
	f := acts()
	f.snap = c.snap
	return f
}

// dimsTable is the TEMP rollup of the snapshot used by the breakdown queries.
const dimsTable = "jf_acts_dims"

// dimsSnapSQL rolls the snapshot up by every dimension the breakdown queries
// group or filter on. Each row carries the count / sums of the acts rows it
// stands for, so views, clicks, watch time, pauses, seeks and the last play of
// any breakdown are exact SUMs / MAXs of it (see aViews and friends): the
// breakdowns then scan ~10^4 rows instead of every playback.
const dimsSnapSQL = `CREATE TEMP TABLE ` + dimsTable + ` AS
	SELECT user_id, user_name, library_id, display_type, media_type, client, play_method, is_view, plugin_closed,
	       COUNT(*) AS n, SUM(duration) AS watch_s, SUM(paused_seconds) AS paused_s, SUM(seek_count) AS seeks_s,
	       MAX(ended_at) AS last_play_at
	FROM ` + actsSnapTable + `
	GROUP BY user_id, user_name, library_id, display_type, media_type, client, play_method, is_view, plugin_closed`

// dimActs starts an acts filter for a breakdown: it reads the rollup when
// there is one (the aggregates must then be written with aViews & co), else
// the snapshot or the acts CTE.
func (c *MetricsCollector) dimActs() *actFilter {
	f := c.acts()
	if c.dims != nil {
		f.snap = c.dims
	}
	return f
}

// Aggregates of a breakdown, over acts rows or over the rollup (same value).
func (c *MetricsCollector) aViews() string {
	if c.dims != nil {
		return `COALESCE(SUM(n) FILTER (WHERE is_view), 0)`
	}
	return `COUNT(*) FILTER (WHERE is_view)`
}

func (c *MetricsCollector) aClicks() string {
	if c.dims != nil {
		return `COALESCE(SUM(n), 0)`
	}
	return `COUNT(*)`
}

func (c *MetricsCollector) aWatch() string {
	if c.dims != nil {
		return `COALESCE(SUM(watch_s), 0)`
	}
	return `COALESCE(SUM(duration), 0)`
}

func (c *MetricsCollector) aPaused() string {
	if c.dims != nil {
		return `COALESCE(SUM(paused_s), 0)`
	}
	return `COALESCE(SUM(paused_seconds), 0)`
}

func (c *MetricsCollector) aSeeks() string {
	if c.dims != nil {
		return `COALESCE(SUM(seeks_s) FILTER (WHERE plugin_closed), 0)`
	}
	return `COALESCE(SUM(seek_count) FILTER (WHERE plugin_closed), 0)`
}

func (c *MetricsCollector) aLastPlay() string {
	if c.dims != nil {
		return `MAX(last_play_at)`
	}
	return `MAX(ended_at)`
}

// collectOnSnapshot runs collect with the acts rows materialised ONCE in a TEMP
// table on a pinned connection: the ~30 aggregates then read that thin table
// instead of each rebuilding the wide acts CTE (a scan of every playback row
// with five catalog joins, spilled to disk when referenced twice). If the
// snapshot cannot be built the queries keep reading the CTE, so a scrape never
// fails because of it.
func (c *MetricsCollector) collectOnSnapshot(ctx context.Context, ch chan<- prometheus.Metric) {
	c.run, c.snap, c.dims = nil, nil, nil
	if c.noSnapshot {
		c.collect(ctx, ch)
		return
	}
	ran := false
	err := c.db.WithContext(ctx).Connection(func(tx *gorm.DB) error {
		ran = true
		c.run = tx
		defer func() {
			// A fresh context: ctx may be about to expire. A failed drop only
			// leaves the table on an idle connection; the next snapshot
			// replaces it (DROP TABLE IF EXISTS). The connection goes back to
			// the pool with its default work_mem.
			dctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if c.snap != nil {
				tx.WithContext(dctx).Exec(`DROP TABLE IF EXISTS ` + dimsTable)
				tx.WithContext(dctx).Exec(`DROP TABLE IF EXISTS ` + actsSnapTable)
			}
			resetSnapSettings(tx.WithContext(dctx))
			cancel()
			c.run, c.snap, c.dims = nil, nil, nil
		}()
		err := setSnapSettings(tx.WithContext(ctx), false)
		var snap *actsSnap
		if err == nil {
			snap, err = createActsSnap(tx.WithContext(ctx), acts(), metricsSnapCols+`, `+qualitySnapCols(),
				` JOIN jf_playback_activity q ON q."Id" = acts.id`, TimeRange{AllTime: true}, false)
		}
		if err != nil {
			log.Printf("metrics: snapshot: %v (falling back to per-query computation)", err)
		} else {
			c.snap = snap
			// The rollup is an optimisation of an optimisation: without it the
			// breakdowns read the snapshot rows.
			rc := tx.WithContext(ctx)
			if err := rc.Exec(`DROP TABLE IF EXISTS ` + dimsTable).Error; err == nil {
				if err = rc.Exec(dimsSnapSQL).Error; err == nil {
					err = rc.Exec(`ANALYZE ` + dimsTable).Error
				}
				if err != nil {
					log.Printf("metrics: breakdown rollup: %v (reading the snapshot rows)", err)
				} else {
					c.dims = &actsSnap{table: dimsTable, cover: TimeRange{AllTime: true}}
				}
			}
		}
		c.collect(ctx, ch)
		return nil
	})
	if err != nil && !ran {
		log.Printf("metrics: no dedicated connection: %v", err)
		c.collect(ctx, ch)
	}
}

func (c *MetricsCollector) collect(ctx context.Context, ch chan<- prometheus.Metric) {

	// ── Global stats ──────────────────────────────────────────────────────────
	if gs, err := c.repos.Stats.GetGlobalStats(ctx); err == nil {
		ch <- prometheus.MustNewConstMetric(c.totalPlays, prometheus.CounterValue, float64(gs.TotalPlays))
		ch <- prometheus.MustNewConstMetric(c.totalDuration, prometheus.CounterValue, float64(gs.TotalDuration))
		ch <- prometheus.MustNewConstMetric(c.totalUsers, prometheus.GaugeValue, float64(gs.TotalUsers))
		ch <- prometheus.MustNewConstMetric(c.totalLibraries, prometheus.GaugeValue, float64(gs.TotalLibraries))
	} else {
		log.Printf("metrics: GetGlobalStats: %v", err)
		c.queryErrors["global"]++
	}

	// ── Per-user stats ────────────────────────────────────────────────────────
	// One series per user id. Labels come from one roster shared by every
	// user-labelled family (see labeler), so a label always means one user.
	userLabels := c.userLabeler(ctx)
	if users, err := c.repos.Stats.GetTopUsers(ctx, 500); err == nil {
		if userLabels == nil {
			entries := make([]labelEntry, 0, len(users))
			for _, u := range users {
				entries = append(entries, labelEntry{u.UserId, u.UserName})
			}
			userLabels = newLabeler(entries)
		}
		for _, u := range users {
			name := userLabels.label(u.UserId, u.UserName)
			ch <- prometheus.MustNewConstMetric(c.playsByUser, prometheus.CounterValue, float64(u.TotalPlays), name)
			ch <- prometheus.MustNewConstMetric(c.hoursByUser, prometheus.CounterValue, u.TotalHours, name)
		}
	} else {
		log.Printf("metrics: GetTopUsers: %v", err)
		c.queryErrors["users"]++
	}

	// ── Per-library stats (views) ─────────────────────────────────────────────
	type libRow struct {
		Id         string
		Name       string
		TotalPlays int
	}
	var libRows []libRow
	q, args := c.dimActs().sql(`
		SELECT l."Id" AS id, COALESCE(l."Name", 'Unknown') AS name, ` + c.aViews() + `::int AS total_plays
		FROM acts JOIN jf_libraries l ON l."Id" = acts.library_id AND l.archived = false
		GROUP BY l."Id", l."Name"
		ORDER BY total_plays DESC, l."Id"
		LIMIT 100`)
	libLabels := c.libraryLabeler(ctx)
	if c.query(ctx, "library", &libRows, q, args...) {
		if libLabels == nil {
			entries := make([]labelEntry, 0, len(libRows))
			for _, l := range libRows {
				entries = append(entries, labelEntry{l.Id, l.Name})
			}
			libLabels = newLabeler(entries)
		}
		for _, l := range libRows {
			ch <- prometheus.MustNewConstMetric(c.playsByLibrary, prometheus.CounterValue, float64(l.TotalPlays), libLabels.label(l.Id, l.Name))
		}
	}

	// ── Media type (views): Movie, Series (episodes), Audio (music tracks) ────
	type typeRow struct {
		MediaType string
		Count     int
	}
	var typeRows []typeRow
	q, args = c.dimActs().sql(`SELECT media_type, ` + c.aViews() + `::int AS count FROM acts GROUP BY media_type`)
	typeOK := c.query(ctx, "media_type", &typeRows, q, args...)
	totals := map[string]int{"Audio": 0, "Movie": 0, "Series": 0}
	for _, r := range typeRows {
		switch r.MediaType {
		case "Movie":
			totals["Movie"] += r.Count
		case "Episode":
			totals["Series"] += r.Count
		case "Audio":
			totals["Audio"] += r.Count
		}
	}
	for t, count := range totals {
		if !typeOK {
			break // failed query: no series rather than fake zeros
		}
		ch <- prometheus.MustNewConstMetric(c.playsByMediaType, prometheus.CounterValue, float64(count), t)
	}

	// ── Per-client (views) ────────────────────────────────────────────────────
	type clientRow struct {
		Client string
		Count  int
	}
	var clientRows []clientRow
	q, args = c.dimActs().whereS(`a."Client" IS NOT NULL AND a."Client" <> ''`, `client IS NOT NULL AND client <> ''`).sql(`
		SELECT client, ` + c.aViews() + `::int AS count FROM acts
		GROUP BY client ORDER BY count DESC, client LIMIT 50`)
	c.query(ctx, "client", &clientRows, q, args...)
	for _, r := range clientRows {
		ch <- prometheus.MustNewConstMetric(c.playsByClient, prometheus.CounterValue, float64(r.Count), r.Client)
	}

	// ── Playback method (views) ───────────────────────────────────────────────
	type methodRow struct {
		Method string
		Count  int
	}
	var methodRows []methodRow
	q, args = c.dimActs().sql(`SELECT play_method AS method, ` + c.aViews() + `::int AS count FROM acts GROUP BY play_method`)
	c.query(ctx, "play_method", &methodRows, q, args...)
	for _, r := range methodRows {
		ch <- prometheus.MustNewConstMetric(c.playsByPlaybackMethod, prometheus.CounterValue, float64(r.Count), r.Method)
	}

	// ── Time patterns (views, display time zone) ──────────────────────────────
	type heatRow struct {
		Day   int
		Hour  int
		Plays int
	}
	var heatRows []heatRow
	q, args = c.acts().sql(`
		SELECT EXTRACT(DOW FROM local_ts)::int AS day, EXTRACT(HOUR FROM local_ts)::int AS hour,
		       ` + aggPlays + ` AS plays
		FROM acts GROUP BY 1, 2`)
	c.query(ctx, "time_patterns", &heatRows, q, args...)
	byHour := map[int]int{}
	byDay := map[int]int{}
	for _, r := range heatRows {
		byHour[r.Hour] += r.Plays
		byDay[r.Day] += r.Plays
		ch <- prometheus.MustNewConstMetric(c.heatmapPlays, prometheus.GaugeValue, float64(r.Plays), fmt.Sprint(r.Day), fmt.Sprint(r.Hour))
	}
	for hr, plays := range byHour {
		ch <- prometheus.MustNewConstMetric(c.playsByHour, prometheus.GaugeValue, float64(plays), fmt.Sprint(hr))
	}
	for d, plays := range byDay {
		ch <- prometheus.MustNewConstMetric(c.playsByDayOfWeek, prometheus.GaugeValue, float64(plays), fmt.Sprint(d))
	}

	// ── Top 50 items (movie / series / album level, views) ────────────────────
	// One series per title id: titles sharing a name get an id suffix (a
	// duplicate label set would fail the whole scrape).
	type itemRow struct {
		Id       string
		Name     string
		Type     string
		Plays    int
		Homonyms int
	}
	var itemRows []itemRow
	q, args = c.acts().whereS(`a."IsView"`, `is_view`).sql(`
		SELECT id, name, type, plays, COUNT(*) OVER (PARTITION BY name, type)::int AS homonyms
		FROM (
		  SELECT COALESCE(group_id, '') AS id, COALESCE(MAX(group_name), 'Unknown') AS name,
		         display_type AS type, COUNT(*)::int AS plays
		  FROM acts
		  GROUP BY 1, 3
		) titles
		ORDER BY plays DESC, name, id LIMIT 50`)
	c.query(ctx, "top_items", &itemRows, q, args...)
	itemLabels := map[string]*labeler{}
	for _, r := range itemRows {
		l := itemLabels[r.Type]
		if l == nil {
			l = newLabeler(nil)
			itemLabels[r.Type] = l
		}
		var name string
		if r.Homonyms > 1 {
			name = l.generate(r.Name, r.Id)
		} else {
			name = l.label(r.Id, r.Name)
		}
		ch <- prometheus.MustNewConstMetric(c.itemPlayCount, prometheus.GaugeValue, float64(r.Plays), name, r.Type)
	}

	// ── Completion (same definition as /stats/getCompletionRate) ──────────────
	var comp struct {
		Completed int
		Abandoned int
	}
	q, args = c.acts().sql(completionCTE + `
		SELECT COUNT(*) FILTER (WHERE ` + completedCond + `)::int AS completed,
		       COUNT(*) FILTER (WHERE NOT (` + completedCond + `))::int AS abandoned
		FROM completion`)
	if c.query(ctx, "completion", &comp, q, args...) {
		total := comp.Completed + comp.Abandoned
		rate := 0.0
		if total > 0 {
			rate = float64(comp.Completed) / float64(total) * 100
		}
		ch <- prometheus.MustNewConstMetric(c.completedPlays, prometheus.CounterValue, float64(comp.Completed))
		ch <- prometheus.MustNewConstMetric(c.abandonedPlays, prometheus.CounterValue, float64(comp.Abandoned))
		ch <- prometheus.MustNewConstMetric(c.completionRate, prometheus.GaugeValue, rate)
	}

	// ── Inventory and unwatched items by type ─────────────────────────────────
	type invRow struct {
		Type      string
		Total     int
		Unwatched int
	}
	var invRows []invRow
	q, args = c.acts().whereS(`a."IsView"`, `is_view`).sql(`,
		watched_items  AS (SELECT DISTINCT item_id  FROM acts WHERE item_id  IS NOT NULL),
		watched_groups AS (SELECT DISTINCT group_id FROM acts WHERE group_id IS NOT NULL)
		SELECT 'Movie' AS type, COUNT(*)::int AS total,
		       COUNT(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM watched_items w WHERE w.item_id = i."Id"))::int AS unwatched
		FROM jf_library_items i WHERE i.archived = false AND i."Type" = 'Movie'
		UNION ALL
		SELECT 'Series', COUNT(*)::int,
		       COUNT(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM watched_groups w WHERE w.group_id = i."Id"))::int
		FROM jf_library_items i WHERE i.archived = false AND i."Type" = 'Series'
		UNION ALL
		SELECT 'Episode', COUNT(*)::int,
		       COUNT(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM watched_items w WHERE w.item_id = e."Id"))::int
		FROM jf_library_episodes e WHERE e.archived = false
		UNION ALL
		SELECT 'Audio', COUNT(*)::int,
		       COUNT(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM watched_items w WHERE w.item_id = t."Id"))::int
		FROM jf_music_tracks t WHERE t.archived = false`)
	c.query(ctx, "inventory", &invRows, q, args...)
	for _, r := range invRows {
		ch <- prometheus.MustNewConstMetric(c.itemsByType, prometheus.GaugeValue, float64(r.Total), r.Type)
		ch <- prometheus.MustNewConstMetric(c.unwatchedByType, prometheus.GaugeValue, float64(r.Unwatched), r.Type)
	}

	// ── Binge sessions (same definition as /stats/getBingeStats) ──────────────
	var bingeCount int
	q, args = c.acts().whereS(`a."MediaType" = 'Episode'`, `media_type = 'Episode'`).sql(bingeCTE + `SELECT COUNT(*)::int FROM binge_sessions`)
	if c.query(ctx, "binge", &bingeCount, q, args...) {
		ch <- prometheus.MustNewConstMetric(c.bingeSessions, prometheus.CounterValue, float64(bingeCount))
	}

	// ── Active sessions ───────────────────────────────────────────────────────
	if sessions, err := c.repos.Watchdog.List(ctx); err == nil {
		ch <- prometheus.MustNewConstMetric(c.activeSessions, prometheus.GaugeValue, float64(len(sessions)))
	} else {
		log.Printf("metrics: Watchdog.List: %v", err)
		c.queryErrors["live"]++
	}

	c.collectV2(ctx, ch, userLabels, libLabels)
}

// labelEntry is one entity (user, library) that owns a label value.
type labelEntry struct{ id, name string }

// labeler gives every entity of one kind a label value that is unique, stable
// and independent of the data (ranking, insertion order). Duplicate label sets
// would make the whole /metrics scrape fail.
//   - an entity whose name is unique keeps its name as label;
//   - entities sharing a name ALL get "<name> (<id prefix>)", derived from the
//     id, so a label follows one entity over time and never moves to another;
//   - a generated label that equals an existing label (a real entity named
//     "Twin (2)" or "Twin (ab12cd34)") is extended until it is unique.
//
// The same labeler is shared by every family labelled by that entity, so the
// same label designates the same entity everywhere.
type labeler struct {
	byID map[string]string
	used map[string]bool
}

const labelIDPrefix = 8

func newLabeler(entries []labelEntry) *labeler {
	l := &labeler{byID: map[string]string{}, used: map[string]bool{}}
	byName := map[string][]string{}
	for _, e := range entries {
		if _, dup := l.byID[e.id]; dup {
			continue
		}
		l.byID[e.id] = "" // mark as seen
		byName[e.name] = append(byName[e.name], e.id)
	}
	// Unique names first: they always keep their plain name.
	var shared []labelEntry
	for name, ids := range byName {
		if len(ids) == 1 {
			l.byID[ids[0]] = name
			l.used[name] = true
			continue
		}
		for _, id := range ids {
			shared = append(shared, labelEntry{id, name})
		}
	}
	sort.Slice(shared, func(i, j int) bool { return shared[i].id < shared[j].id })
	for _, e := range shared {
		l.byID[e.id] = l.generate(e.name, e.id)
	}
	return l
}

func (l *labeler) generate(name, id string) string {
	short := id
	if len(short) > labelIDPrefix {
		short = short[:labelIDPrefix]
	}
	if short == "" {
		short = "none"
	}
	cand := name + " (" + short + ")"
	if l.used[cand] {
		cand = name + " (" + id + ")"
	}
	for n := 2; l.used[cand]; n++ {
		cand = fmt.Sprintf("%s (%s #%d)", name, id, n)
	}
	l.used[cand] = true
	return cand
}

// label returns the label of entity id. An id missing from the roster (it
// appeared between two queries) is registered on the fly with a unique label.
func (l *labeler) label(id, name string) string {
	if v, ok := l.byID[id]; ok {
		return v
	}
	v := name
	if l.used[v] {
		v = l.generate(name, id)
	} else {
		l.used[v] = true
	}
	l.byID[id] = v
	return v
}

// userLabeler builds the label roster of every user with counted playbacks
// (same name resolution as GetTopUsers). nil when the query failed.
func (c *MetricsCollector) userLabeler(ctx context.Context) *labeler {
	var rows []struct{ Id, Name string }
	ok := c.rosterQuery(ctx, &rows, `
		SELECT COALESCE(a."UserId", '') AS id,
		       COALESCE(MAX(u."Name"), MAX(a."UserName"), a."UserId", 'Unknown') AS name
		FROM jf_playback_activity a
		LEFT JOIN jf_users u ON u."Id" = a."UserId"
		WHERE `+statsql.MediaFilter("a")+`
		GROUP BY a."UserId"`)
	if !ok {
		return nil
	}
	entries := make([]labelEntry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, labelEntry{r.Id, r.Name})
	}
	return newLabeler(entries)
}

// libraryLabeler builds the label roster of the non-archived libraries.
func (c *MetricsCollector) libraryLabeler(ctx context.Context) *labeler {
	var rows []struct{ Id, Name string }
	if !c.rosterQuery(ctx, &rows, `SELECT "Id" AS id, COALESCE("Name", 'Unknown') AS name FROM jf_libraries WHERE archived = false`) {
		return nil
	}
	entries := make([]labelEntry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, labelEntry{r.Id, r.Name})
	}
	return newLabeler(entries)
}
