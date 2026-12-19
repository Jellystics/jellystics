package handler

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/Jellystics/Jellystics/internal/statsql"
)

// ---------------------------------------------------------------------------
// Time ranges (display time zone, end-exclusive)
// ---------------------------------------------------------------------------

// TimeRange holds the [From, To) bounds used to filter playback rows by their
// start time. AllTime disables filtering.
type TimeRange struct {
	From    time.Time
	To      time.Time
	AllTime bool
}

// ---------------------------------------------------------------------------
// The `acts` CTE: one normalised row per counted playback attempt
// ---------------------------------------------------------------------------

// catalogJoins resolves the user and the catalog rows of the item actually
// played (see statsql.CatalogJoins for the aliases).
const catalogJoins = `
	LEFT JOIN jf_users u ON u."Id" = a."UserId"` + statsql.CatalogJoins

// runtimeTicks is the runtime of a playback row (row first, then catalog).
const runtimeTicks = `COALESCE(a."RunTimeTicks", cm."RunTimeTicks", ce."RunTimeTicks", ct."RunTimeTicks")`

// ptcMinRuntimeTicks: PlayedToCompletion is trusted from this runtime on (300 s).
const ptcMinRuntimeTicks int64 = 300 * 10_000_000

// actsColumns documents the columns exposed by the acts CTE:
//
//	id, user_id, user_name, item_id (movie/episode/track), media_type
//	(Movie|Episode|Audio), display_type (Movie|Series|Audio), group_id /
//	group_name (movie, series or album: the level shown in "top" lists),
//	item_name, library_id, genres (NULL when the item is not in the catalog),
//	started_at, ended_at (timestamptz), local_ts (display-zone wall time),
//	duration (s), is_view, play_method, client, device_name, runtime_ticks,
//	pos_end, now_playing_item_id, now_playing_item_name, series_name,
//	paused_seconds, app_version, pos_start,
//	plugin_open (Jellystics-plugin play still in progress: provisional, kept in
//	watch time but never in completion / skip stats), plugin_closed (closed
//	Jellystics-plugin play: the only rows with reliable seek_count /
//	skipped_seconds), seek_count, skipped_seconds, played_to_completion,
//	trusted_ptc (PlayedToCompletion of movies / episodes of 300 s or more,
//	else NULL: Jellyfin's flag is unreliable on short media and music)
func actsSelect() string {
	started := statsql.StartedAt("a")
	return `
	SELECT
	  a."Id" AS id,
	  a."UserId" AS user_id,
	  COALESCE(u."Name", a."UserName", a."UserId") AS user_name,
	  a."ItemId" AS item_id,
	  a."MediaType" AS media_type,
	  CASE a."MediaType" WHEN 'Episode' THEN 'Series' WHEN 'Audio' THEN 'Audio' ELSE 'Movie' END AS display_type,
	  CASE a."MediaType"
	    WHEN 'Movie'   THEN a."ItemId"
	    WHEN 'Episode' THEN COALESCE(cs."Id", ce."SeriesId", a."NowPlayingItemId", a."ItemId")
	    ELSE COALESCE(cal."Id", ct."AlbumId", a."NowPlayingItemId", a."ItemId")
	  END AS group_id,
	  CASE a."MediaType"
	    WHEN 'Movie'   THEN COALESCE(cm."Name", a."NowPlayingItemName")
	    WHEN 'Episode' THEN COALESCE(cs."Name", NULLIF(a."SeriesName", ''), ce."SeriesName", a."NowPlayingItemName")
	    ELSE COALESCE(cal."Name", ct."AlbumName", a."NowPlayingItemName")
	  END AS group_name,
	  COALESCE(cm."Name", ce."Name", ct."Name", a."NowPlayingItemName") AS item_name,
	  ` + statsql.LibraryID + ` AS library_id,
	  CASE a."MediaType"
	    WHEN 'Movie'   THEN cm."Genres"
	    WHEN 'Episode' THEN cs."Genres"
	    ELSE CASE WHEN jsonb_array_length(COALESCE(ct."Genres", '[]'::jsonb)) > 0 THEN ct."Genres"
	              ELSE COALESCE(cal."Genres", ct."Genres") END
	  END AS genres,
	  ` + started + ` AS started_at,
	  COALESCE(a."EndedAt", ` + started + ` + make_interval(secs => GREATEST(COALESCE(a."PlaybackDuration", 0), 0)::float8)) AS ended_at,
	  ` + statsql.LocalTS("a") + ` AS local_ts,
	  GREATEST(COALESCE(a."PlaybackDuration", 0), 0)::bigint AS duration, -- negative (corrupt) counters read as 0
	  a."IsView" AS is_view,
	  COALESCE(NULLIF(a."PlayMethod", ''), 'Unknown') AS play_method,
	  a."Client" AS client,
	  a."DeviceName" AS device_name,
	  ` + runtimeTicks + ` AS runtime_ticks,
	  CASE WHEN a."PositionTicksEnd" < 0 THEN 0 ELSE a."PositionTicksEnd" END AS pos_end, -- negative -> 0
	  a."NowPlayingItemId" AS now_playing_item_id,
	  a."NowPlayingItemName" AS now_playing_item_name,
	  a."SeriesName" AS series_name,
	  GREATEST(COALESCE(a."PausedSeconds", 0), 0)::bigint AS paused_seconds, -- negative -> 0
	  a."ApplicationVersion" AS app_version,
	  CASE WHEN a."PositionTicksStart" < 0 THEN 0 ELSE a."PositionTicksStart" END AS pos_start, -- negative -> 0
	  COALESCE(a."PluginOpen", false) AS plugin_open,
	  COALESCE(a."PluginOpen" = false, false) AS plugin_closed,
	  CASE WHEN a."SeekCount" < 0 THEN 0 ELSE a."SeekCount" END AS seek_count, -- negative -> 0
	  CASE WHEN a."SkippedSeconds" < 0 THEN 0 ELSE a."SkippedSeconds" END AS skipped_seconds, -- negative -> 0
	  a."PlayedToCompletion" AS played_to_completion,
	  CASE WHEN a."MediaType" IN ('Movie', 'Episode') AND ` + runtimeTicks + ` >= ` + fmt.Sprint(ptcMinRuntimeTicks) + `
	       THEN a."PlayedToCompletion" END AS trusted_ptc
	FROM jf_playback_activity a` + catalogJoins + `
	WHERE ` + statsql.MediaFilter("a")
}

// actFilter accumulates WHERE conditions (on jf_playback_activity alias `a`)
// for the acts CTE.
//
// A condition can also carry a "snapshot form": the same predicate written on
// the columns of acts. When the filter is attached to an actsSnap (a TEMP table
// holding the acts rows of one request / one scrape) and every condition has
// such a form, the acts CTE reads the snapshot instead of rebuilding the wide
// jf_playback_activity x catalog join. A filter holding a condition without
// snapshot form silently keeps the original path.
type actFilter struct {
	conds     []string
	snapConds []string // parallel to conds; "" = no snapshot form
	args      []interface{}
	snap      *actsSnap
}

func acts() *actFilter { return &actFilter{} }

func (f *actFilter) where(cond string, args ...interface{}) *actFilter {
	return f.whereS(cond, "", args...)
}

// whereS adds cond (on alias a) and its equivalent snap on the acts columns;
// both take the same args in the same order.
func (f *actFilter) whereS(cond, snap string, args ...interface{}) *actFilter {
	f.conds = append(f.conds, cond)
	f.snapConds = append(f.snapConds, snap)
	f.args = append(f.args, args...)
	return f
}

func (f *actFilter) inRange(tr TimeRange) *actFilter {
	if tr.AllTime {
		return f
	}
	s := statsql.StartedAt("a")
	return f.whereS(s+` >= ? AND `+s+` < ?`, `started_at >= ? AND started_at < ?`, tr.From, tr.To)
}

func (f *actFilter) forUser(userId string) *actFilter {
	if userId == "" {
		return f
	}
	return f.whereS(`a."UserId" = ?`, `user_id = ?`, userId)
}

// sql returns `WITH acts AS (...) <outer>` and the combined positional args
// (CTE args first, then outerArgs).
func (f *actFilter) sql(outer string, outerArgs ...interface{}) (string, []interface{}) {
	args := append(append([]interface{}{}, f.args...), outerArgs...)
	if f.snap != nil && f.snapshotable() {
		// NOT MATERIALIZED: acts may be referenced several times by the outer
		// query; each reference is a cheap scan of the (thin) snapshot.
		q := "WITH acts AS NOT MATERIALIZED (SELECT * FROM " + f.snap.table
		if len(f.snapConds) > 0 {
			q += " WHERE (" + strings.Join(f.snapConds, ") AND (") + ")"
		}
		return q + ")\n" + outer, args
	}
	q := actsSelect()
	for _, c := range f.conds {
		q += "\n\t  AND " + c
	}
	return "WITH acts AS (" + q + "\n)\n" + outer, args
}

// snapshotable reports whether every condition has a snapshot form.
func (f *actFilter) snapshotable() bool {
	for _, c := range f.snapConds {
		if c == "" {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Snapshot of acts (TEMP table)
// ---------------------------------------------------------------------------

// actsSnapTable is the name of the per-connection TEMP table. Temp tables are
// private to their session, so concurrent requests / scrapes never collide.
const actsSnapTable = "jf_acts_snap"

// actsSnap is a TEMP table holding the acts rows (restricted to the columns
// the consumers need) matching one filter, computed ONCE so that the several
// aggregates of a request or of a metrics scrape read a thin table instead of
// each rebuilding the wide acts CTE (a seq scan of jf_playback_activity with
// five catalog joins, spilled to disk when the CTE is referenced twice).
// Every query on it must run on the connection that created it.
type actsSnap struct {
	table string
	cover TimeRange // the started_at range the snapshot holds
}

// covers reports whether every row of range tr is in the snapshot.
func (s *actsSnap) covers(tr TimeRange) bool {
	if s.cover.AllTime {
		return true
	}
	return !tr.AllTime && !tr.From.Before(s.cover.From) && !tr.To.After(s.cover.To)
}

// snapWorkMem is the work_mem of the statements that read a snapshot. The
// aggregates over 10^5..10^6 rows (COUNT DISTINCT, the per-user/item/day
// completion units, the concurrency sweep) otherwise spill their sorts and
// hash tables to disk with the 4 MB default. It is applied per request (SET
// LOCAL) or per scrape (session SET, reset afterwards): a bounded, temporary
// increase.
const snapWorkMem = "32MB"

// snapStatsTarget is the default_statistics_target used to ANALYZE a snapshot:
// 10 samples 3 000 rows (~35 ms) instead of 30 000 (~400 ms) and is enough to
// get hash aggregates instead of sorts (without any statistics the planner
// sorts, twice as slow).
const snapStatsTarget = "10"

// snapSettings are the planner settings of the statements that build and read
// a snapshot. Besides work_mem and the ANALYZE target, the parallel costs are
// zeroed so that the build (a scan of every playback row joined to the
// catalog) runs on the parallel workers the server is configured with: it
// takes ~0.25 s instead of ~0.8 s (a temp table itself can only be read by one
// process). Without free workers PostgreSQL simply runs it serially.
var snapSettings = [][2]string{
	{"work_mem", snapWorkMem},
	{"default_statistics_target", snapStatsTarget},
	{"parallel_setup_cost", "0"},
	{"parallel_tuple_cost", "0"},
}

// setSnapSettings applies snapSettings to tx: for the current transaction when
// local, for the session otherwise (the caller then calls resetSnapSettings
// before giving the connection back to the pool).
func setSnapSettings(tx *gorm.DB, local bool) error {
	var q []string
	var args []interface{}
	for _, s := range snapSettings {
		q = append(q, `set_config(?, ?, ?)`)
		args = append(args, s[0], s[1], local)
	}
	return tx.Exec(`SELECT `+strings.Join(q, ", "), args...).Error
}

func resetSnapSettings(tx *gorm.DB) {
	for _, s := range snapSettings {
		tx.Exec(`RESET ` + s[0])
	}
}

// createActsSnap materialises the acts rows selected by f (built WITHOUT a
// snapshot) with the given select list; join is appended to `FROM acts` (the
// metrics join the playback row to precompute its quality columns). cover
// must be the started_at range f selects. The acts definition stays in
// actsSelect: the snapshot is a projection of it, so no rule (negative
// durations, library resolution ...) is duplicated.
func createActsSnap(tx *gorm.DB, f *actFilter, cols, join string, cover TimeRange, onCommitDrop bool) (*actsSnap, error) {
	q, args := f.sql(`SELECT ` + cols + ` FROM acts` + join)
	drop := ""
	if onCommitDrop {
		drop = " ON COMMIT DROP"
	} else if err := tx.Exec(`DROP TABLE IF EXISTS ` + actsSnapTable).Error; err != nil {
		return nil, err // a leftover of a previous scrape on this pooled connection
	}
	if err := tx.Exec(`CREATE TEMP TABLE `+actsSnapTable+drop+` AS `+q, args...).Error; err != nil {
		return nil, err
	}
	// Temp tables are never auto-analysed, and without statistics the planner
	// sorts instead of hashing (see snapStatsTarget).
	if err := tx.Exec(`ANALYZE ` + actsSnapTable).Error; err != nil {
		return nil, err
	}
	return &actsSnap{table: actsSnapTable, cover: cover}, nil
}

// Aggregate snippets over acts.
const (
	aggPlays   = `COUNT(*) FILTER (WHERE is_view)::int`
	aggClicks  = `COUNT(*)::int`
	aggMinutes = `FLOOR(COALESCE(SUM(duration), 0) / 60.0)::int`
	aggSeconds = `COALESCE(SUM(duration), 0)::bigint`
)

// bingeCTE (append after the acts CTE) defines binge_sessions: one row per
// (user, series, local calendar day) on which the user viewed >= 3 distinct
// episodes of that series.
const bingeCTE = `,
ep_days AS (
  SELECT user_id, MAX(user_name) AS user_name,
         group_id AS series_id, MAX(group_name) AS series_name,
         local_ts::date AS day,
         COUNT(DISTINCT item_id) AS episode_count
  FROM acts
  WHERE media_type = 'Episode' AND is_view
  GROUP BY user_id, group_id, local_ts::date
),
binge_sessions AS (
  SELECT * FROM ep_days WHERE episode_count >= 3
)
`

// completionCTE (append after the acts CTE) defines `completion`: one row per
// (user, item, local calendar day) with at least one view and a known runtime.
// The ratio uses the furthest stop position / longest sitting of the day, so
// an episode resumed in two sittings whose last sitting reaches the end counts
// as one completed view, not one completed + one abandoned.
// Open Jellystics-plugin plays are provisional and left out.
//
// finished is THE "finished view" of every page: when a row of the unit has
// a trusted PlayedToCompletion (Jellyfin's end-of-playback report), the unit
// is measured and finished if any row was played to completion; otherwise
// it is estimated from the ratio (>= CompletionThreshold).
var completionCTE = `,
completion AS (
  SELECT
    item_id,
    MAX(media_type) AS item_type,
    ` + unitRatio + ` AS completion_ratio,
    BOOL_OR(trusted_ptc IS NOT NULL) AS measured,
    CASE WHEN BOOL_OR(trusted_ptc IS NOT NULL) THEN COALESCE(BOOL_OR(trusted_ptc), false)
         ELSE ` + unitRatio + ` >= ` + fmt.Sprint(statsql.CompletionThreshold) + ` END AS finished
  FROM acts
  WHERE is_view AND runtime_ticks > 0 AND NOT plugin_open
  GROUP BY user_id, item_id, local_ts::date
)
`

// libraryIdExpr resolves the library of a playback row inside the acts CTE
// WHERE clause (catalog join aliases are in scope there).
const libraryIdExpr = statsql.LibraryID

// genreLateral expands acts.genres into one `genre` row per genre; catalog
// items without genres yield "No Genre". Rows whose item is not in the
// catalog (genres IS NULL) must be filtered out by the caller.
const genreLateral = `
	CROSS JOIN LATERAL jsonb_array_elements_text(
	  CASE WHEN jsonb_typeof(acts.genres) <> 'array' OR jsonb_array_length(acts.genres) = 0
	       THEN '["No Genre"]'::jsonb ELSE acts.genres END
	) AS genre`

func strOrEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// unitRatio is the completion ratio of a (user, item, day) unit.
var unitRatio = statsql.CompletionRatio("MAX(pos_end)", "MAX(duration)", "MAX(runtime_ticks)")

// completedCond is the shared "finished" predicate on a completionCTE row.
const completedCond = `finished`

// inPlaceholders returns "?,?,?" for n values.
func inPlaceholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}
