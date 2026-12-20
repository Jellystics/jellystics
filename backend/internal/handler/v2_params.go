package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/statsql"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// V2Params is the common query contract of every /api/v2 statistics endpoint.
//
//	from, to   YYYY-MM-DD local dates (display time zone), `to` exclusive.
//	           Default: the last 30 days ending at tomorrow's local midnight.
//	compare    1|true → Prev holds the previous period of the same number of
//	           calendar days, ending at From.
//	userId, libraryId, type (movie|series|music → MediaType)
//	page, pageSize (default 1 / 25, pageSize capped at 200), sort, desc, q
type V2Params struct {
	Range     TimeRange
	Prev      *TimeRange
	UserID    string
	LibraryID string
	Type      string // movie | series | music ("" = all)
	MediaType string // Movie | Episode | Audio ("" = all)
	Page      int
	PageSize  int
	Sort      string
	Desc      bool
	Q         string

	// snap, when set, is the TEMP snapshot of acts of this request (see
	// actsSnap); filter() attaches it to every filter whose range it covers.
	snap *actsSnap
}

const (
	v2DefaultPageSize = 25
	v2MaxPageSize     = 200
	v2DateLayout      = "2006-01-02"
	// v2MaxOffset bounds (page-1)*pageSize: it can never overflow, and larger
	// pages answer 400 "page too large".
	v2MaxOffset = 1_000_000_000
)

var errBadParam = errors.New("invalid parameter")

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return errBadParam }

func badParam(msg string) error { return paramError{msg} }

// parseLocalDate parses a strict YYYY-MM-DD date as local midnight in loc.
func parseLocalDate(s string, loc *time.Location) (time.Time, bool) {
	t, err := time.ParseInLocation(v2DateLayout, s, loc)
	if err != nil || t.Format(v2DateLayout) != s {
		return time.Time{}, false
	}
	return t, true
}

func parseBool(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// v2Type maps the `type` query value to (normalised type, MediaType).
func v2Type(s string) (string, string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return "", "", true
	case "movie", "movies":
		return "movie", "Movie", true
	case "series", "tvshows", "episode":
		return "series", "Episode", true
	case "music", "audio":
		return "music", "Audio", true
	}
	return "", "", false
}

func parseV2(c *gin.Context) (V2Params, error) {
	return parseV2At(c, time.Now())
}

func parseV2At(c *gin.Context, now time.Time) (V2Params, error) {
	return parseV2With(c, now, false)
}

// parseV2With parses the contract; ignoreRange skips from/to/compare (default
// range, never an error) for endpoints that do not use the period.
func parseV2With(c *gin.Context, now time.Time, ignoreRange bool) (V2Params, error) {
	loc := statsql.Location()
	p := V2Params{Page: 1, PageSize: v2DefaultPageSize}

	tomorrow := statsql.StartOfDay(now, loc).AddDate(0, 0, 1)
	fromStr, toStr := strings.TrimSpace(c.Query("from")), strings.TrimSpace(c.Query("to"))
	if ignoreRange {
		fromStr, toStr = "", ""
	}
	var from, to time.Time
	if toStr != "" {
		t, ok := parseLocalDate(toStr, loc)
		if !ok {
			return p, badParam("invalid to")
		}
		to = t
	} else {
		to = tomorrow
	}
	if fromStr != "" {
		t, ok := parseLocalDate(fromStr, loc)
		if !ok {
			return p, badParam("invalid from")
		}
		from = t
	} else {
		from = to.AddDate(0, 0, -30)
	}
	// Clamp to sane bounds: nothing before the epoch, nothing past a year ahead.
	if minFrom := time.Date(1970, 1, 1, 0, 0, 0, 0, loc); from.Before(minFrom) {
		from = minFrom
	}
	if maxTo := tomorrow.AddDate(1, 0, 0); to.After(maxTo) {
		to = maxTo
	}
	if !from.Before(to) {
		return p, badParam("from must be before to")
	}
	p.Range = TimeRange{From: from, To: to}

	if !ignoreRange && parseBool(c.Query("compare")) {
		p.setPrev()
	}

	p.UserID = strings.TrimSpace(c.Query("userId"))
	p.LibraryID = strings.TrimSpace(c.Query("libraryId"))
	typ, mt, ok := v2Type(c.Query("type"))
	if !ok {
		return p, badParam("invalid type")
	}
	p.Type, p.MediaType = typ, mt

	if s := c.Query("page"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return p, badParam("invalid page")
		}
		p.Page = n
	}
	if s := c.Query("pageSize"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return p, badParam("invalid pageSize")
		}
		if n > v2MaxPageSize {
			n = v2MaxPageSize
		}
		p.PageSize = n
	}
	if p.Page-1 > v2MaxOffset/p.PageSize {
		return p, badParam("page too large")
	}
	p.Sort = strings.TrimSpace(c.Query("sort"))
	p.Desc = parseBool(c.Query("desc"))
	p.Q = strings.TrimSpace(c.Query("q"))
	return p, nil
}

// setPrev sets Prev to the period of the same number of calendar days ending
// at Range.From.
func (p *V2Params) setPrev() {
	days := calendarDays(p.Range.From, p.Range.To)
	prev := TimeRange{From: p.Range.From.AddDate(0, 0, -days), To: p.Range.From}
	p.Prev = &prev
}

// clampMinDays: ranges longer than this start no earlier than the local day
// of the first recorded play (the "all" preset asks for 2000-01-01). Shorter
// ranges keep their leading empty days.
const clampMinDays = 366

// clampToFirstPlay moves Range.From up to the local midnight of the first
// recorded play when a long range starts before it (MIN on the indexed
// "StartedAt" column), and recomputes Prev from the clamped range.
func (h *V2Handler) clampToFirstPlay(c *gin.Context, p *V2Params) error {
	if calendarDays(p.Range.From, p.Range.To) <= clampMinDays {
		return nil
	}
	var row struct{ First *time.Time }
	if err := h.raw(c, &row, `SELECT MIN("StartedAt") AS first FROM jf_playback_activity`); err != nil {
		return err
	}
	if row.First == nil || row.First.IsZero() {
		return nil
	}
	first := statsql.StartOfDay(*row.First, statsql.Location())
	if first.After(p.Range.From) && first.Before(p.Range.To) {
		p.Range.From = first
		if p.Prev != nil {
			p.setPrev()
		}
	}
	return nil
}

// calendarDays is the number of local calendar days in [from, to) (both local
// midnights), independent of DST transitions.
func calendarDays(from, to time.Time) int {
	a := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

// Offset of the current page.
func (p V2Params) Offset() int { return (p.Page - 1) * p.PageSize }

// filter returns an acts filter for range tr plus the user / type / library
// filters of the request.
func (p V2Params) filter(tr TimeRange) *actFilter {
	f := acts().inRange(tr).forUser(p.UserID)
	if p.MediaType != "" {
		f.whereS(`a."MediaType" = ?`, `media_type = ?`, p.MediaType)
	}
	if p.LibraryID != "" {
		f.whereS(statsql.LibraryID+` = ?`, `library_id = ?`, p.LibraryID)
	}
	if p.snap != nil && p.snap.covers(tr) {
		f.snap = p.snap
	}
	return f
}

// ---------------------------------------------------------------------------
// Response helpers
// ---------------------------------------------------------------------------

// V2Handler serves every /api/v2 statistics endpoint.
type V2Handler struct {
	db *gorm.DB

	// noSnapshot disables the per-request acts snapshot (tests use it as the
	// reference computation).
	noSnapshot bool
}

// v2TxKey is the gin context key of the transaction (and pinned connection)
// that owns the request's acts snapshot: raw() runs every query on it.
const v2TxKey = "v2.snapshotTx"

// NewV2Handler builds the /api/v2 statistics handler.
func NewV2Handler(db *gorm.DB) *V2Handler { return &V2Handler{db: db} }

// raw runs a parameterised query with the request context and scans into dest.
func (h *V2Handler) raw(c *gin.Context, dest interface{}, q string, args ...interface{}) error {
	db := h.db
	if v, ok := c.Get(v2TxKey); ok && v != nil {
		db = v.(*gorm.DB)
	}
	return db.WithContext(c.Request.Context()).Raw(q, args...).Scan(dest).Error
}

// withSnapshot materialises the acts rows of every range in ranges (with the
// request's user / type / library filters) ONCE in a TEMP table, so the many
// aggregates of one endpoint read that thin table instead of each rebuilding
// the wide acts CTE. cols are the acts columns the endpoint's queries use.
// Until the returned release is called, p.filter() reads the snapshot for the
// ranges it covers and raw() runs on the transaction that owns it. When the
// snapshot cannot be built the request silently keeps the direct queries.
func (h *V2Handler) withSnapshot(c *gin.Context, p *V2Params, cols string, ranges ...TimeRange) (release func()) {
	if h.noSnapshot || len(ranges) == 0 {
		return func() {}
	}
	cover := ranges[0]
	for _, r := range ranges[1:] {
		switch {
		case cover.AllTime || r.AllTime:
			cover = TimeRange{AllTime: true}
		default:
			if r.From.Before(cover.From) {
				cover.From = r.From
			}
			if r.To.After(cover.To) {
				cover.To = r.To
			}
		}
	}
	tx := h.db.WithContext(c.Request.Context()).Begin()
	if tx.Error != nil {
		log.Printf("api v2 %s: snapshot: %v (falling back to the direct query)", c.FullPath(), tx.Error)
		return func() {}
	}
	err := setSnapSettings(tx, true)
	var snap *actsSnap
	if err == nil {
		snap, err = createActsSnap(tx, p.filter(cover), cols, "", cover, true)
	}
	if err != nil {
		tx.Rollback()
		log.Printf("api v2 %s: snapshot: %v (falling back to the direct query)", c.FullPath(), err)
		return func() {}
	}
	p.snap = snap
	c.Set(v2TxKey, tx)
	return func() {
		tx.Rollback() // read-only work: nothing to commit; drops the temp table
		c.Set(v2TxKey, nil)
		p.snap = nil
	}
}

// params parses the common contract (long ranges clamped to the first
// recorded play); on error it writes a 400/500 and returns false.
func (h *V2Handler) params(c *gin.Context) (V2Params, bool) {
	p, ok := v2ParamsWith(c, false)
	if ok && v2Fail(c, h.clampToFirstPlay(c, &p)) {
		return p, false
	}
	return p, ok
}

// paramsNoRange is params for endpoints that ignore from/to/compare.
func (h *V2Handler) paramsNoRange(c *gin.Context) (V2Params, bool) { return v2ParamsWith(c, true) }

func v2ParamsWith(c *gin.Context, ignoreRange bool) (V2Params, bool) {
	p, err := parseV2With(c, time.Now(), ignoreRange)
	if err != nil {
		var pe paramError
		msg := "invalid parameters"
		if errors.As(err, &pe) {
			msg = pe.msg
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return p, false
	}
	return p, true
}

// v2Fail logs err and writes a generic 500. Returns true when err != nil.
func v2Fail(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	log.Printf("api v2 %s: %v", c.FullPath(), err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	return true
}

func v2NotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
}

// localDate formats a local midnight as YYYY-MM-DD.
func localDate(t time.Time) string { return t.In(statsql.Location()).Format(v2DateLayout) }

// eachDay calls fn for every local date in tr.
func eachDay(tr TimeRange, fn func(date string)) {
	loc := statsql.Location()
	for d := tr.From.In(loc); d.Before(tr.To); d = d.AddDate(0, 0, 1) {
		fn(d.Format(v2DateLayout))
	}
}

func logV2(c *gin.Context, err error) { log.Printf("api v2 %s: %v", c.FullPath(), err) }

// Register mounts every /api/v2 statistics route on g (the authed group).
func (h *V2Handler) Register(g *gin.RouterGroup) {
	v2 := g.Group("/api/v2")
	v2.GET("/overview", h.Overview)
	v2.GET("/overview/plays", h.OverviewPlays)
	v2.GET("/overview/libraries-daily", h.OverviewLibrariesDaily)
	v2.GET("/history", h.History)
	v2.GET("/history.csv", h.HistoryCSV)
	v2.GET("/history/calendar", h.HistoryCalendar)
	v2.GET("/movies/:id", h.Movie)
	v2.GET("/series/:id", h.Series)
	v2.GET("/episodes/:id", h.Episode)
	v2.GET("/artists/:id", h.Artist)
	v2.GET("/albums/:id", h.Album)
	v2.GET("/tracks/:id", h.Track)
	v2.GET("/search", h.Search)
	v2.GET("/users", h.Users)
	v2.GET("/users/:id", h.User)
	v2.GET("/libraries", h.Libraries)
	v2.GET("/libraries/:id", h.Library)
	v2.GET("/items/:id/route", h.ItemRoute)

	// Entity-page widgets.
	v2.GET("/movies/:id/sittings", h.MovieSittings)
	v2.GET("/libraries/:id/decades", h.LibraryDecades)
	v2.GET("/libraries/:id/growth", h.LibraryGrowth)
	v2.GET("/libraries/:id/first-view-delay", h.LibraryFirstViewDelay)
	v2.GET("/items/:id/marks", h.ItemMarks)
	v2.GET("/albums/:id/full-listens", h.AlbumFullListens)

	// Users.
	v2.GET("/users/retention", h.UsersRetention)
	v2.GET("/users/share", h.UsersShare)
	v2.GET("/users/:id/languages", h.UserLanguages)
	v2.GET("/users/:id/logins", h.UserLogins)
	v2.GET("/concurrency", h.Concurrency)

	// Analyses.
	v2.GET("/insights/completion", h.InsightsCompletion)
	v2.GET("/insights/sessions", h.InsightsSessions)
	v2.GET("/insights/resumes", h.InsightsResumes)
	v2.GET("/insights/rewatches", h.InsightsRewatches)
	v2.GET("/insights/genres", h.InsightsGenres)
	v2.GET("/insights/moments", h.InsightsMoments)
	v2.GET("/insights/pauses", h.InsightsPauses)
	v2.GET("/insights/binges", h.InsightsBinges)
	v2.GET("/insights/rhythm", h.InsightsRhythm)
	v2.GET("/insights/skips", h.InsightsSkips)

	v2.GET("/discover/unwatched", h.DiscoverUnwatched)
	v2.GET("/discover/abandoned", h.DiscoverAbandoned)
	v2.GET("/discover/added", h.DiscoverAdded)
	v2.GET("/discover/storage", h.DiscoverStorage)

	v2.GET("/playback/methods", h.PlaybackMethods)
	v2.GET("/playback/clients", h.PlaybackClients)
	v2.GET("/playback/quality", h.PlaybackQuality)
	v2.GET("/playback/network", h.PlaybackNetwork)

	v2.GET("/data-quality", h.DataQuality)

	v2.GET("/recap/:userId/:period", h.Recap)
}
