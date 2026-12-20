package handler_test

// Equivalence of the acts snapshot (TEMP table computed once per request /
// per scrape) with the reference computation (every aggregate rebuilds the
// acts CTE): the two paths must produce the very same output on a dataset full
// of awkward rows.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// stmtRecorder records every SQL statement run through a gorm session.
type stmtRecorder struct {
	mu   sync.Mutex
	sqls []string
}

func (r *stmtRecorder) LogMode(logger.LogLevel) logger.Interface     { return r }
func (r *stmtRecorder) Info(context.Context, string, ...interface{}) {}
func (r *stmtRecorder) Warn(context.Context, string, ...interface{}) {}
func (r *stmtRecorder) Error(context.Context, string, ...interface{}) {
}
func (r *stmtRecorder) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	s, _ := fc()
	r.mu.Lock()
	r.sqls = append(r.sqls, s)
	r.mu.Unlock()
}
func (r *stmtRecorder) reset() { r.mu.Lock(); r.sqls = nil; r.mu.Unlock() }
func (r *stmtRecorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sqls)
}
func (r *stmtRecorder) uses(sub string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, s := range r.sqls {
		if strings.Contains(s, sub) {
			n++
		}
	}
	return n
}

// addAwkwardRows adds, on top of the realistic quarter of seedBig, the rows
// that stress the acts definition: corrupt (negative) counters, open plugin
// plays, users missing from jf_users, unknown / NULL fields, every quality
// column, trusted PlayedToCompletion, a play running across the range start.
func addAwkwardRows(t *testing.T, db *gorm.DB) {
	t.Helper()
	at := func(s string) time.Time { return rlUTC(t, s) }
	neg := func(r models.JFPlaybackActivity) models.JFPlaybackActivity {
		r.PlaybackDuration = i64(-50)
		r.PausedSeconds = i64(-5)
		r.PositionTicksStart = i64(-100)
		r.PositionTicksEnd = i64(-200)
		r.SeekCount, r.SkippedSeconds = ip(-3), ip(-9)
		r.PluginOpen = &[]bool{false}[0]
		r.PauseCount = 2
		return r
	}
	yes, no := true, false
	var rows []models.JFPlaybackActivity
	add := func(r models.JFPlaybackActivity) { rows = append(rows, r) }

	// Corrupt counters on every media type.
	add(neg(rlRow("x-neg-m", "u1", "Alice", "m1", "Movie", at("2024-02-05T20:00:00Z"), 100, 5400, "DirectPlay", "Jellyfin Web", "Chrome")))
	add(neg(rlRow("x-neg-e", "u2", "Bob", "s1e1", "Episode", at("2024-02-05T21:00:00Z"), 100, 1500, "Transcode", "Jellyfin Roku", "Roku")))
	add(neg(rlRow("x-neg-a", "u3", "Cleo", "t1", "Audio", at("2024-02-05T22:00:00Z"), 100, 200, "DirectStream", "Jellyfin Android", "Pixel")))

	// A closed plugin play with real seeks, an open plugin play, a play that
	// reached the end according to Jellyfin (trusted) and one that did not.
	closed := rlRow("x-plug-closed", "u1", "Alice", "m2", "Movie", at("2024-02-06T20:00:00Z"), 3000, 6000, "DirectPlay", "Jellyfin Web", "Chrome")
	closed.PluginOpen, closed.SeekCount, closed.SkippedSeconds, closed.PlayedToCompletion = &no, ip(4), ip(120), &yes
	closed.PausedSeconds = i64(300)
	add(closed)
	open := rlRow("x-plug-open", "u3", "Cleo", "m3", "Movie", at("2024-02-06T21:00:00Z"), 400, 6600, "DirectPlay", "Jellyfin Web", "Chrome")
	open.PluginOpen, open.SeekCount = &yes, ip(2)
	add(open)
	notEnd := rlRow("x-ptc-false", "u4", "Dan", "m4", "Movie", at("2024-02-07T20:00:00Z"), 6900, 7200, "DirectPlay", "Jellyfin Web", "Chrome")
	notEnd.PlayedToCompletion = &no
	add(notEnd)

	// Users that are not (or no longer) in jf_users, and a play without user.
	add(rlRow("x-ghost2", "ghost2", "Ghost Two", "m1", "Movie", at("2024-02-08T18:00:00Z"), 4000, 5400, "DirectPlay", "Kodi", "TV"))
	anon := rlRow("x-anon", "", "anon", "m2", "Movie", at("2024-02-08T19:00:00Z"), 2000, 6000, "DirectPlay", "Kodi", "TV")
	anon.UserId = nil
	add(anon)

	// NULL / empty client, device and method; an item that is not in the catalog.
	bare := rlRow("x-bare", "u2", "Bob", "nope", "Movie", at("2024-02-09T18:00:00Z"), 900, 3000, "", "", "")
	bare.Client, bare.DeviceName, bare.PlayMethod = nil, nil, nil
	add(bare)
	emptyM := rlRow("x-empty-method", "u2", "Bob", "m1", "Movie", at("2024-02-09T19:00:00Z"), 900, 5400, "", "Kodi", "TV")
	add(emptyM)
	// An episode of a series missing from the catalog.
	add(func() models.JFPlaybackActivity {
		r := rlRow("x-ep-orphan", "u1", "Alice", "zzz-e9", "Episode", at("2024-02-10T18:00:00Z"), 1400, 1500, "DirectPlay", "Jellyfin Web", "Chrome")
		r.NowPlayingItemId, r.SeriesName = sp("zzz"), sp("Orphan Show")
		return r
	}())

	// Quality columns of every kind.
	q1 := rlRow("x-q1", "u1", "Alice", "m1", "Movie", at("2024-02-11T20:00:00Z"), 5000, 5400, "Transcode", "Jellyfin Web", "Chrome")
	q1.IsRemote, q1.HwAccel, q1.VideoRange, q1.AudioLanguage, q1.SubtitleLanguage = &yes, sp("VAAPI"), sp("hdr10"), sp("EN"), sp("Fr")
	q1.TranscodeReasons, q1.Bitrate, q1.PauseCount, q1.Source = datatypes.JSON(`["ContainerNotSupported","VideoCodecNotSupported"]`), i64(4_000_000), 3, "plugin"
	add(q1)
	q2 := rlRow("x-q2", "u2", "Bob", "m2", "Movie", at("2024-02-11T21:00:00Z"), 3000, 6000, "Transcode", "Jellyfin Web", "Chrome")
	q2.IsRemote, q2.HwAccel, q2.VideoRange, q2.AudioLanguage, q2.SubtitleLanguage = &no, sp(""), sp(""), sp(""), sp("")
	q2.TranscodingInfo, q2.Bitrate, q2.Source = datatypes.JSON(`{"TranscodeReasons":["AudioCodecNotSupported"]}`), i64(0), "import"
	add(q2)
	q3 := rlRow("x-q3", "u3", "Cleo", "m3", "Movie", at("2024-02-11T22:00:00Z"), 3000, 6600, "DirectPlay", "Jellyfin Web", "Chrome")
	q3.TranscodeReasons, q3.Bitrate, q3.AudioLanguage = datatypes.JSON(`"AudioCodecNotSupported,SubtitleCodecNotSupported"`), i64(1_500_000), sp("fr")
	add(q3)

	// A play that starts before the range and runs into it (concurrency look-back),
	// and two plays overlapping to the second.
	add(rlRow("x-before", "u1", "Alice", "m3", "Movie", at("2023-12-31T20:00:00Z"), 7200, 6600, "DirectPlay", "Jellyfin Web", "Chrome"))
	add(rlRow("x-ov1", "u2", "Bob", "m1", "Movie", at("2024-02-12T20:00:00Z"), 3600, 5400, "DirectPlay", "Jellyfin Web", "Chrome"))
	add(rlRow("x-ov2", "u3", "Cleo", "m2", "Movie", at("2024-02-12T20:00:00Z"), 1800, 6000, "DirectPlay", "Jellyfin Web", "Chrome"))
	// Same instant for an end and a start (back-to-back).
	add(rlRow("x-b2b-1", "u4", "Dan", "m4", "Movie", at("2024-02-13T20:00:00Z"), 1800, 7200, "DirectPlay", "Jellyfin Web", "Chrome"))
	add(rlRow("x-b2b-2", "u4", "Dan", "m4", "Movie", at("2024-02-13T20:30:00Z"), 1800, 7200, "DirectPlay", "Jellyfin Web", "Chrome"))
	// No EndedAt: the end is derived from the duration.
	noEnd := rlRow("x-noend", "u3", "Cleo", "t2", "Audio", at("2024-02-14T10:00:00Z"), 200, 200, "DirectPlay", "Jellyfin Web", "Chrome")
	noEnd.EndedAt = nil
	add(noEnd)

	rlMust(t, db.CreateInBatches(&rows, 50).Error)
}

// getBody serves target through h and returns the status and body.
func getBody(h *handler.V2Handler, target string) (int, string) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	h.Register(&r.RouterGroup)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
	return w.Code, w.Body.String()
}

// sameJSON compares two JSON documents exactly, except that floats are
// compared on their first 12 significant digits: AVG(float8) sums in the order
// the rows reach it, which depends on the plan (hash vs sort aggregate), so the
// last ulp of an average is not part of the contract.
func sameJSON(t *testing.T, a, b string) bool {
	t.Helper()
	var x, y interface{}
	if err := json.Unmarshal([]byte(a), &x); err != nil {
		return a == b
	}
	if err := json.Unmarshal([]byte(b), &y); err != nil {
		return false
	}
	return reflect.DeepEqual(roundFloats(x), roundFloats(y))
}

func roundFloats(v interface{}) interface{} {
	switch x := v.(type) {
	case float64:
		s := strconv.FormatFloat(x, 'g', 12, 64)
		f, _ := strconv.ParseFloat(s, 64)
		return f
	case []interface{}:
		out := make([]interface{}, len(x))
		for i := range x {
			out[i] = roundFloats(x[i])
		}
		return out
	case map[string]interface{}:
		out := make(map[string]interface{}, len(x))
		for k, e := range x {
			out[k] = roundFloats(e)
		}
		return out
	}
	return v
}

func TestSnapshotEquivalence_Overview(t *testing.T) {
	b := seedBig(t)
	addAwkwardRows(t, b.db)

	rec := &stmtRecorder{}
	snapH := handler.NewV2Handler(b.db.Session(&gorm.Session{Logger: rec}))
	refH := handler.NewV2Handler(b.db).WithoutSnapshot()

	q := "/api/v2/overview?"
	paths := []string{
		q + "from=2024-01-01&to=2024-04-01",
		q + "from=2024-01-01&to=2024-04-01&compare=1",
		q + "from=2024-02-01&to=2024-03-01&compare=1",
		q + "from=2024-03-30&to=2024-04-02&compare=1", // across the DST jump
		q + "from=2000-01-01&to=2031-01-01",           // "all": clamped to the first play
		q + "from=2000-01-01&to=2031-01-01&compare=1",
		q + "from=2022-01-01&to=2025-06-01", // > 400 days: ISO-week buckets
		q + "from=2022-01-01&to=2025-06-01&compare=1",
		q + "from=2024-01-01&to=2024-04-01&userId=u1",
		q + "from=2024-01-01&to=2024-04-01&userId=u3&compare=1",
		q + "from=2024-01-01&to=2024-04-01&userId=u5", // a user named like another
		q + "from=2024-01-01&to=2024-04-01&userId=ghost2",
		q + "from=2024-01-01&to=2024-04-01&userId=g7&compare=1",
		q + "from=2024-01-01&to=2024-04-01&userId=nobody",
		q + "from=2024-01-01&to=2024-04-01&libraryId=lib-m",
		q + "from=2024-01-01&to=2024-04-01&libraryId=lib-s&compare=1",
		q + "from=2024-01-01&to=2024-04-01&libraryId=lib-mu",
		q + "from=2024-01-01&to=2024-04-01&libraryId=lib-e", // empty library
		q + "from=2024-01-01&to=2024-04-01&type=movie",
		q + "from=2024-01-01&to=2024-04-01&type=series&compare=1",
		q + "from=2024-01-01&to=2024-04-01&type=music",
		q + "from=2024-01-01&to=2024-04-01&userId=u1&libraryId=lib-m&type=movie&compare=1",
		q + "from=2024-02-05&to=2024-02-06",           // one day
		q + "from=2030-01-01&to=2030-02-01&compare=1", // nothing there
		q, // default window (empty)
		q + "from=2024-01-01&to=2024-04-01&type=bogus",
	}
	sawSnapshot := 0
	for _, p := range paths {
		rec.reset()
		codeS, bodyS := getBody(snapH, p)
		if rec.uses("jf_acts_snap") > 0 {
			sawSnapshot++
		}
		codeR, bodyR := getBody(refH, p)
		if codeS != codeR || !sameJSON(t, bodyS, bodyR) {
			t.Errorf("GET %s\n snapshot  (%d): %.1500s\n reference (%d): %.1500s", p, codeS, bodyS, codeR, bodyR)
			continue
		}
		if p == paths[0] && strings.Contains(bodyS, `"views":0,"clicks":0,"activeUsers":0`) {
			t.Errorf("the reference dataset is empty: %.300s", bodyS)
		}
	}
	if sawSnapshot < len(paths)-3 {
		t.Errorf("the snapshot was used by only %d of %d requests: the equivalence test does not exercise it", sawSnapshot, len(paths))
	}
}

// metricLines renders a gathered registry as sorted "name{labels} value" lines,
// minus the per-run timing series.
func metricLines(t *testing.T, reg *prometheus.Registry) []string {
	t.Helper()
	fams, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	var out []string
	for _, mf := range fams {
		name := mf.GetName()
		// Timings, and the database size (the snapshot itself takes some room
		// while it exists), are not part of the comparison.
		if name == "jellystics_exporter_collect_seconds" || name == "jellystics_exporter_cache_age_seconds" ||
			name == "jellystics_database_size_bytes" {
			continue
		}
		for _, m := range mf.GetMetric() {
			var lbl []string
			for _, l := range m.GetLabel() {
				lbl = append(lbl, l.GetName()+"="+fmt.Sprintf("%q", l.GetValue()))
			}
			sort.Strings(lbl)
			v := 0.0
			switch {
			case m.Gauge != nil:
				v = m.GetGauge().GetValue()
			case m.Counter != nil:
				v = m.GetCounter().GetValue()
			case m.Untyped != nil:
				v = m.GetUntyped().GetValue()
			}
			out = append(out, fmt.Sprintf("%s{%s} %v", name, strings.Join(lbl, ","), v))
		}
	}
	sort.Strings(out)
	return out
}

func TestSnapshotEquivalence_Metrics(t *testing.T) {
	b := seedBig(t)
	addAwkwardRows(t, b.db)

	rec := &stmtRecorder{}
	sdb := b.db.Session(&gorm.Session{Logger: rec})
	gather := func(withSnapshot bool) []string {
		col := handler.NewMetricsCollector(repository.New(b.db), b.db)
		if withSnapshot {
			col = handler.NewMetricsCollector(repository.New(sdb), sdb)
		} else {
			col.WithoutSnapshot()
		}
		col.SetCacheTTL(0)
		reg := prometheus.NewRegistry()
		reg.MustRegister(col)
		return metricLines(t, reg)
	}
	got := gather(true)
	if rec.uses("FROM jf_acts_snap") == 0 || rec.uses("FROM jf_acts_dims") == 0 {
		t.Fatal("the scrape did not use the acts snapshot and its breakdown rollup")
	}
	want := gather(false)
	if len(want) < 100 {
		t.Fatalf("the reference scrape is suspiciously small: %d series", len(want))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		gs, ws := map[string]bool{}, map[string]bool{}
		for _, l := range got {
			gs[l] = true
		}
		for _, l := range want {
			ws[l] = true
		}
		var diff []string
		for _, l := range want {
			if !gs[l] {
				diff = append(diff, "- "+l)
			}
		}
		for _, l := range got {
			if !ws[l] {
				diff = append(diff, "+ "+l)
			}
		}
		if len(diff) > 40 {
			diff = diff[:40]
		}
		t.Errorf("snapshot scrape differs from the reference (%d vs %d series):\n%s", len(got), len(want), strings.Join(diff, "\n"))
	}
}
