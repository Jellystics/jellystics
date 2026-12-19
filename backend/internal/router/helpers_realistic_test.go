package router

// Shared helpers of the "realistic" /metrics and load scenarios. These tests
// are written from what an exporter and a stats application are expected to
// do (valid exposition format, numbers that agree with the API, bounded
// cardinality, stable series, bounded latency), not from the implementation.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func sp(s string) *string       { return &s }
func i64(v int64) *int64        { return &v }
func tp(t time.Time) *time.Time { return &t }

const secTicks = 10_000_000

// ── SQL recorder (counts and times every statement) ──────────────────────────

type sqlStmt struct {
	SQL     string
	Elapsed time.Duration
}

type sqlRecorder struct {
	mu    sync.Mutex
	stmts []sqlStmt
}

func (r *sqlRecorder) LogMode(logger.LogLevel) logger.Interface     { return r }
func (r *sqlRecorder) Info(context.Context, string, ...interface{}) {}
func (r *sqlRecorder) Warn(context.Context, string, ...interface{}) {}
func (r *sqlRecorder) Error(context.Context, string, ...interface{}) {
}
func (r *sqlRecorder) Trace(_ context.Context, begin time.Time, fc func() (string, int64), _ error) {
	sql, _ := fc()
	r.mu.Lock()
	r.stmts = append(r.stmts, sqlStmt{sql, time.Since(begin)})
	r.mu.Unlock()
}
func (r *sqlRecorder) Count() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.stmts) }
func (r *sqlRecorder) Reset()     { r.mu.Lock(); r.stmts = nil; r.mu.Unlock() }
func (r *sqlRecorder) Snapshot() []sqlStmt {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]sqlStmt(nil), r.stmts...)
}

// ── exporter environment ─────────────────────────────────────────────────────

const exporterKey = "realistic-key"

type exporterEnv struct {
	r   *gin.Engine
	db  *gorm.DB // the plain database
	rec *sqlRecorder
	col *handler.MetricsCollector
}

// newExporterEnv wires /metrics exactly like router.New (promhttp over a
// private registry, behind metricsAuth with an API key) plus the /api/v2
// routes (without session auth) over the same database. Every SQL statement
// issued by the collector and by the v2 handlers is recorded in env.rec.
func newExporterEnv(t *testing.T, db *gorm.DB, ttl time.Duration) *exporterEnv {
	t.Helper()
	t.Setenv("TZ", "UTC")
	rec := &sqlRecorder{}
	sdb := db.Session(&gorm.Session{Logger: rec})
	repos := repository.New(db)
	seedKey(t, repos, exporterKey)

	col := handler.NewMetricsCollector(repository.New(sdb), sdb)
	col.SetCacheTTL(ttl)
	reg := prometheus.NewRegistry()
	reg.MustRegister(col)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/metrics", metricsAuth(repos), gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{})))
	handler.NewV2Handler(sdb).Register(&r.RouterGroup)
	return &exporterEnv{r: r, db: db, rec: rec, col: col}
}

func (e *exporterEnv) scrape() (int, string, http.Header) {
	req := httptest.NewRequest("GET", "/metrics", nil)
	req.Header.Set("Authorization", "Bearer "+exporterKey)
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	b, _ := io.ReadAll(w.Body)
	return w.Code, string(b), w.Header()
}

// mustScrape scrapes, requires 200 and returns the parsed exposition.
func (e *exporterEnv) mustScrape(t *testing.T) *exposition {
	t.Helper()
	code, body, _ := e.scrape()
	if code != 200 {
		t.Fatalf("GET /metrics: status %d, body: %.600s", code, body)
	}
	return parseExposition(t, body)
}

func (e *exporterEnv) v2(t *testing.T, target string, out interface{}) {
	t.Helper()
	w := e.v2Raw(target)
	if w.Code != 200 {
		t.Fatalf("GET %s: status %d, body %.400s", target, w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		t.Fatalf("GET %s: decode: %v", target, err)
	}
}

func (e *exporterEnv) v2Raw(target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
	return w
}

// allTime is the /api/v2 query string covering every row of the fixtures.
func allTime() string {
	return "from=2000-01-01&to=" + time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02")
}

// ── exposition parsing ───────────────────────────────────────────────────────

type exposition struct {
	raw      string
	families map[string]*dto.MetricFamily
	series   map[string]float64 // canonical key -> value
}

func seriesKey(name string, labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%s=%q", k, labels[k])
	}
	b.WriteByte('}')
	return b.String()
}

// parseExposition parses the Prometheus text format with the reference parser
// and fails on anything a Prometheus server would reject or that would
// poison a dashboard: duplicate series, NaN/Inf, invalid names.
func parseExposition(t *testing.T, body string) *exposition {
	t.Helper()
	p := expfmt.NewTextParser(model.LegacyValidation)
	fams, err := p.TextToMetricFamilies(strings.NewReader(body))
	if err != nil {
		t.Fatalf("exposition does not parse: %v\n%.800s", err, body)
	}
	ex := &exposition{raw: body, families: fams, series: map[string]float64{}}
	for name, mf := range fams {
		if !model.IsValidLegacyMetricName(name) {
			t.Errorf("invalid metric name %q", name)
		}
		for _, m := range mf.GetMetric() {
			labels := map[string]string{}
			for _, l := range m.GetLabel() {
				if !model.LabelName(l.GetName()).IsValidLegacy() {
					t.Errorf("%s: invalid label name %q", name, l.GetName())
				}
				labels[l.GetName()] = l.GetValue()
			}
			var v float64
			switch mf.GetType() {
			case dto.MetricType_COUNTER:
				v = m.GetCounter().GetValue()
			case dto.MetricType_GAUGE:
				v = m.GetGauge().GetValue()
			case dto.MetricType_UNTYPED:
				v = m.GetUntyped().GetValue()
			default:
				t.Errorf("%s: unexpected type %v", name, mf.GetType())
			}
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Errorf("%s%v: non-finite value %v", name, labels, v)
			}
			k := seriesKey(name, labels)
			if _, dup := ex.series[k]; dup {
				t.Errorf("duplicate series %s", k)
			}
			ex.series[k] = v
		}
	}
	// Raw duplicate check (the parser may merge silently).
	seen := map[string]bool{}
	for _, line := range strings.Split(body, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, " ")
		if i < 0 {
			t.Errorf("malformed sample line %q", line)
			continue
		}
		id := line[:i]
		if seen[id] {
			t.Errorf("duplicate sample line for %s", id)
		}
		seen[id] = true
	}
	return ex
}

// val returns the value of name{kv...} (kv alternate label name, value).
func (e *exposition) val(name string, kv ...string) (float64, bool) {
	labels := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		labels[kv[i]] = kv[i+1]
	}
	v, ok := e.series[seriesKey(name, labels)]
	return v, ok
}

func (e *exposition) mustVal(t *testing.T, name string, kv ...string) float64 {
	t.Helper()
	v, ok := e.val(name, kv...)
	if !ok {
		t.Fatalf("series %s %v missing", name, kv)
	}
	return v
}

// byLabel returns label value -> sample value for a single-label family.
func (e *exposition) byLabel(name, label string) map[string]float64 {
	out := map[string]float64{}
	mf := e.families[name]
	if mf == nil {
		return out
	}
	for _, m := range mf.GetMetric() {
		for _, l := range m.GetLabel() {
			if l.GetName() == label {
				switch mf.GetType() {
				case dto.MetricType_COUNTER:
					out[l.GetValue()] = m.GetCounter().GetValue()
				default:
					out[l.GetValue()] = m.GetGauge().GetValue()
				}
			}
		}
	}
	return out
}

func (e *exposition) count(name string) int {
	if mf := e.families[name]; mf != nil {
		return len(mf.GetMetric())
	}
	return 0
}

func (e *exposition) sum(name string) float64 {
	s := 0.0
	for k, v := range e.series {
		if strings.HasPrefix(k, name+"{") {
			s += v
		}
	}
	return s
}

// volatile series change at every computation and are ignored when comparing
// two scrapes.
func isVolatile(key string) bool {
	return strings.HasPrefix(key, "jellystics_exporter_cache_age_seconds") ||
		strings.HasPrefix(key, "jellystics_exporter_collect_seconds") ||
		strings.HasPrefix(key, "jellystics_database_size_bytes")
}

func (e *exposition) stable() map[string]float64 {
	out := map[string]float64{}
	for k, v := range e.series {
		if !isVolatile(k) {
			out[k] = v
		}
	}
	return out
}

func (e *exposition) keys() []string {
	ks := make([]string, 0, len(e.series))
	for k := range e.series {
		if !isVolatile(k) {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	return ks
}

// ── realistic fixture ────────────────────────────────────────────────────────

type fxUser struct{ id, jfName, rowName string }

// expected ground truth, accumulated while the rows are created.
type groundTruth struct {
	views, clicks, watch int64
	userViews            map[string]int64 // by user id
	userWatch            map[string]int64
	libViews, libWatch   map[string]int64 // by library id ("" = no library)
	clientViews          map[string]int64
	methodViews          map[string]int64
	typeViews            map[string]int64 // Movie | Series | Audio
	heat                 map[[2]int]int64 // [dow(0=Sun), hour] -> views
}

func newGT() *groundTruth {
	return &groundTruth{
		userViews: map[string]int64{}, userWatch: map[string]int64{},
		libViews: map[string]int64{}, libWatch: map[string]int64{},
		clientViews: map[string]int64{}, methodViews: map[string]int64{},
		typeViews: map[string]int64{}, heat: map[[2]int]int64{},
	}
}

type playSpec struct {
	id, userID, rowName, item, mediaType, library string
	start                                         time.Time
	dur                                           int64
	method, client                                string
	runtimeSec                                    int64
}

type fixture struct {
	t     *testing.T
	db    *gorm.DB
	gt    *groundTruth
	names map[string]string // user id -> label name expected in metrics
	rows  int
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatalf("seed: %v", err)
	}
}

// addPlay inserts one playback row and updates the ground truth.
func (f *fixture) addPlay(p playSpec) {
	f.t.Helper()
	r := models.JFPlaybackActivity{
		Id: p.id, UserId: sp(p.userID), UserName: sp(p.rowName),
		ItemId: sp(p.item), MediaType: sp(p.mediaType),
		NowPlayingItemId: sp(p.item), NowPlayingItemName: sp(p.item),
		Client: sp(p.client), DeviceName: sp("dev"), PlayMethod: sp(p.method),
		PlaybackDuration: i64(p.dur), RunTimeTicks: i64(p.runtimeSec * secTicks),
		PositionTicksEnd: i64(p.dur * secTicks),
		StartedAt:        tp(p.start), EndedAt: tp(p.start.Add(time.Duration(p.dur) * time.Second)),
		ActivityDateInserted: sp(testutil.TS(p.start)),
		IsView:               p.dur >= 30, Source: "watchdog",
	}
	switch p.mediaType {
	case "Episode":
		r.NowPlayingItemId = sp(map[string]string{"e1": "s1", "e2": "s1", "e3": "s1", "e4": "s1", "e5": "s2", "e6": "s2"}[p.item])
		r.EpisodeId = sp(p.item)
	case "Audio":
		r.NowPlayingItemId = sp("al1")
		r.EpisodeId = sp(p.item)
	}
	f.must(f.db.Create(&r).Error)
	f.rows++
	g := f.gt
	g.clicks++
	g.watch += p.dur
	g.userWatch[p.userID] += p.dur
	g.libWatch[p.library] += p.dur
	if p.dur >= 30 {
		g.views++
		g.userViews[p.userID]++
		g.libViews[p.library]++
		g.clientViews[p.client]++
		g.methodViews[p.method]++
		dt := map[string]string{"Movie": "Movie", "Episode": "Series", "Audio": "Audio"}[p.mediaType]
		g.typeViews[dt]++
		utc := p.start.UTC()
		g.heat[[2]int{int(utc.Weekday()), utc.Hour()}]++
	}
}

const (
	libMovies = "lib-m"
	libShows  = "lib-s"
	libMusic  = "lib-mu"
	libEmpty  = "lib-empty"
)

const (
	nameBob     = "Bob \"The Builder\"\nJr \\ C:\\temp"
	nameZoe     = "Zoë 日本語 🎬"
	nameShows   = "Séries \"HD\"\n4K\\"
	clientNasty = "Swiftfin \"tv\"\nbeta\\x"
)

// seedRealistic builds a small but nasty catalog and ~90 playback rows.
func seedRealistic(t *testing.T, db *gorm.DB) *fixture {
	t.Helper()
	f := &fixture{t: t, db: db, gt: newGT(), names: map[string]string{}}
	users := []fxUser{
		{"u-alice", "Alice", "Alice"},
		{"u-bob", nameBob, nameBob},
		{"u-zoe", nameZoe, nameZoe},
		{"u-twin1", "Twin", "Twin"},
		{"u-twin2", "Twin", "Twin"},
		{"u-ren", "Renamed", "Old Name"},
		{"u-ghost", "", "Ghost"}, // plays but absent from jf_users
	}
	for _, u := range users {
		if u.jfName != "" {
			f.must(db.Create(&models.JFUser{Id: u.id, Name: sp(u.jfName)}).Error)
			f.names[u.id] = u.jfName
		} else {
			f.names[u.id] = u.rowName
		}
	}
	f.must(db.Create(&models.JFUser{Id: "u-idle", Name: sp("Idle")}).Error)
	f.must(db.Create(&[]models.JFLibrary{
		{Id: libMovies, Name: sp("Movies"), CollectionType: sp("movies")},
		{Id: libShows, Name: sp(nameShows), CollectionType: sp("tvshows")},
		{Id: libMusic, Name: sp("Music"), CollectionType: sp("music")},
		{Id: libEmpty, Name: sp("Vide"), CollectionType: sp("movies")},
	}).Error)
	rt := i64(7200 * secTicks)
	f.must(db.Create(&[]models.JFLibraryItem{
		{Id: "m1", Name: sp("Inception"), Type: sp("Movie"), ParentId: sp(libMovies), RunTimeTicks: rt},
		{Id: "m2", Name: sp("Amélie \"Poulain\""), Type: sp("Movie"), ParentId: sp(libMovies), RunTimeTicks: rt},
		{Id: "m3", Name: sp("Alien"), Type: sp("Movie"), ParentId: sp(libMovies), RunTimeTicks: rt},
		{Id: "m-orphan", Name: sp("Orphan"), Type: sp("Movie"), RunTimeTicks: rt},
		{Id: "s1", Name: sp("Lost"), Type: sp("Series"), ParentId: sp(libShows)},
		{Id: "s2", Name: sp("Chernobyl"), Type: sp("Series"), ParentId: sp(libShows)},
		{Id: "al1", Name: sp("Greatest Hits"), Type: sp("MusicAlbum"), ParentId: sp(libMusic)},
	}).Error)
	ert := i64(2700 * secTicks)
	var eps []models.JFLibraryEpisode
	for i, sid := range []string{"s1", "s1", "s1", "s1", "s2", "s2"} {
		id := fmt.Sprintf("e%d", i+1)
		eps = append(eps, models.JFLibraryEpisode{Id: id, EpisodeId: sp(id), Name: sp("Ep " + id), SeriesId: sp(sid), RunTimeTicks: ert})
	}
	f.must(db.Create(&eps).Error)
	var trs []models.JFMusicTrack
	for i := 1; i <= 3; i++ {
		trs = append(trs, models.JFMusicTrack{Id: fmt.Sprintf("t%d", i), Name: sp("Song"), AlbumId: sp("al1"), AlbumName: sp("Greatest Hits"), LibraryId: sp(libMusic), RunTimeTicks: i64(240 * secTicks)})
	}
	f.must(db.Create(&trs).Error)

	methods := []string{"DirectPlay", "DirectStream", "Transcode"}
	clients := []string{"Web", "Android", "Jellyfin Media Player", clientNasty}
	movies := []string{"m1", "m2", "m3", "m-orphan"}
	for i := 0; i < 90; i++ {
		u := users[i%len(users)]
		p := playSpec{
			id: fmt.Sprintf("p%03d", i), userID: u.id, rowName: u.rowName,
			start:  testutil.RecentDay(1 + i%25).Add(time.Duration((i*7)%24)*time.Hour + time.Duration(i%60)*time.Minute),
			method: methods[i%3], client: clients[i%4],
		}
		switch i % 5 {
		case 0, 4:
			p.item, p.mediaType, p.runtimeSec = movies[(i/5)%4], "Movie", 7200
			p.library = libMovies
			if p.item == "m-orphan" {
				p.library = ""
			}
		case 1, 2:
			p.item, p.mediaType, p.runtimeSec = fmt.Sprintf("e%d", 1+i%6), "Episode", 2700
			p.library = libShows
		default:
			p.item, p.mediaType, p.runtimeSec = fmt.Sprintf("t%d", 1+i%3), "Audio", 240
			p.library = libMusic
		}
		p.dur = 300 + int64(i*37%2500)
		if i%11 == 0 {
			p.dur = 12 // click, never a view
		}
		if p.mediaType == "Audio" {
			p.dur = 200
		}
		f.addPlay(p)
	}
	// A binge by Alice (3 distinct episodes of one series the same day, all
	// watched to the end) and some live sessions are added by the tests that
	// need them.
	for i, e := range []string{"e1", "e2", "e3"} {
		f.addPlay(playSpec{id: fmt.Sprintf("binge%d", i), userID: "u-alice", rowName: "Alice", item: e, mediaType: "Episode",
			library: libShows, start: testutil.RecentDay(2).Add(time.Duration(20+i) * time.Hour), dur: 2600,
			method: "DirectPlay", client: "Web", runtimeSec: 2700})
	}
	return f
}
