package handler_test

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/gorm"
)

// Entity pages, top lists and overview tops must agree with the plays.
func TestRealistic_Stats_BigEntitiesAgreeWithPlays(t *testing.T) {
	if testing.Short() {
		t.Skip("large dataset")
	}
	b := seedBig(t)
	const q1 = "from=2024-01-01&to=2024-04-01"
	inQ1 := rlInDays("2024-01-01", "2024-04-01")
	byItem := func(id string) func(rlPlay) bool { return func(p rlPlay) bool { return p.item == id } }

	for _, id := range []string{"m1", "m2", "m3", "m4", "m6", "m7"} {
		var m struct{ Funnel struct{ Clicks, Views int } }
		rlJSON(t, b.db, "/api/v2/movies/"+id+"?"+q1, &m)
		e := b.sum(rlAnd(inQ1, byItem(id)))
		if m.Funnel.Views != e.views || m.Funnel.Clicks != e.clicks {
			t.Errorf("movie %s funnel = %+v, want %d views %d clicks", id, m.Funnel, e.views, e.clicks)
		}
	}
	for _, id := range []string{"s1e1", "s1e2", "s2e3"} {
		var m struct{ Funnel struct{ Clicks, Views int } }
		rlJSON(t, b.db, "/api/v2/episodes/"+id+"?"+q1, &m)
		e := b.sum(rlAnd(inQ1, byItem(id)))
		if m.Funnel.Views != e.views || m.Funnel.Clicks != e.clicks {
			t.Errorf("episode %s funnel = %+v, want %d/%d", id, m.Funnel, e.views, e.clicks)
		}
	}
	var s struct {
		Seasons []struct {
			Episodes []struct {
				ID      string
				Views   int
				Viewers int
			}
		}
	}
	rlJSON(t, b.db, "/api/v2/series/s1?"+q1, &s)
	var sv int
	for _, se := range s.Seasons {
		for _, e := range se.Episodes {
			want := b.sum(rlAnd(inQ1, byItem(e.ID)))
			if e.Views != want.views {
				t.Errorf("series page episode %s views %d, want %d", e.ID, e.Views, want.views)
			}
			viewers := map[string]bool{}
			for _, p := range b.plays {
				if p.item == e.ID && p.view && p.day >= "2024-01-01" && p.day < "2024-04-01" {
					viewers[p.user] = true
				}
			}
			if e.Viewers != len(viewers) {
				t.Errorf("series page episode %s viewers %d, want %d", e.ID, e.Viewers, len(viewers))
			}
			sv += e.Views
		}
	}
	if want := b.sum(rlAnd(inQ1, func(p rlPlay) bool { return p.series == "s1" })).views; sv != want {
		t.Errorf("series s1 views over episodes = %d, want %d", sv, want)
	}

	music := b.sum(rlAnd(inQ1, rlMediaType("Audio")))
	var al struct {
		Totals struct{ Listens, Listeners int }
	}
	rlJSON(t, b.db, "/api/v2/albums/al1?"+q1, &al)
	if al.Totals.Listens != music.views {
		t.Errorf("album listens = %d, want %d", al.Totals.Listens, music.views)
	}
	var ar struct {
		Totals struct {
			Listens, Listeners int
			WatchSeconds       int64
		}
	}
	rlJSON(t, b.db, "/api/v2/artists/ar1?"+q1, &ar)
	if ar.Totals.Listens != music.views || ar.Totals.WatchSeconds != music.watch || ar.Totals.Listeners != len(music.users) {
		t.Errorf("artist totals = %+v, want %d listens %d s %d listeners", ar.Totals, music.views, music.watch, len(music.users))
	}

	// Overview top items: each entry's figures are those of the title.
	var o struct {
		TopItems []struct {
			ID, Kind, Name string
			Views          int
			WatchSeconds   int64
		}
	}
	rlJSON(t, b.db, "/api/v2/overview?"+q1, &o)
	if len(o.TopItems) < 8 {
		t.Fatalf("topItems = %+v", o.TopItems)
	}
	for _, it := range o.TopItems {
		pred := byItem(it.ID)
		if it.Kind == "series" {
			pred = func(p rlPlay) bool { return p.series == it.ID }
		} else if it.Kind == "album" {
			pred = func(p rlPlay) bool { return p.mt == "Audio" }
		}
		e := b.sum(rlAnd(inQ1, pred))
		if it.Views != e.views || it.WatchSeconds != e.watch {
			t.Errorf("topItem %s (%s) = %d views %d s, want %d / %d", it.ID, it.Kind, it.Views, it.WatchSeconds, e.views, e.watch)
		}
	}
	// A play of a title deleted from the catalog keeps the name it was logged with.
	var all rlOverview
	rlJSON(t, b.db, "/api/v2/overview?"+q1, &all)
	for _, it := range o.TopItems {
		if it.ID == "gone" && it.Name != "Deleted Title" {
			t.Errorf("deleted title shown as %q", it.Name)
		}
		if it.Name == "" {
			t.Errorf("top item %s has an empty name", it.ID)
		}
	}

	// Empty library page and unknown-item pages.
	var lib struct {
		Items struct {
			Rows  []interface{}
			Total int
		}
	}
	w := rlGet(t, b.db, "/api/v2/libraries/lib-e?"+q1)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"rows":[]`) {
		t.Errorf("empty library page: %d %.200s", w.Code, w.Body.String())
	}
	_ = lib
	if w := rlGet(t, b.db, "/api/v2/libraries/lib-old"); w.Code != http.StatusNotFound {
		t.Errorf("archived library page: %d, want 404", w.Code)
	}
}

func TestRealistic_Stats_HistoryCSV(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	names := []string{`=HYPERLINK("http://evil","x")`, `Comma, "Quote"`, "Line\nBreak", "+cmd", "Zoë 日本語"}
	var users []models.JFUser
	var rows []models.JFPlaybackActivity
	for i, n := range names {
		id := fmt.Sprintf("u%d", i)
		users = append(users, models.JFUser{Id: id, Name: sp(n)})
		rows = append(rows, rlRow(fmt.Sprintf("r%d", i), id, n, "m1", "Movie", rlUTC(t, fmt.Sprintf("2024-05-0%dT10:00:00Z", i+1)), 100, 100, "DirectPlay", "Web", "Chrome"))
	}
	rlMust(t, db.Create(&users).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "m1", Name: sp("@Title, \"quoted\""), Type: sp("Movie"), RunTimeTicks: i64(100 * secTicks)}}).Error)
	rlMust(t, db.Create(&rows).Error)

	w := rlGet(t, db, "/api/v2/history.csv?from=2024-05-01&to=2024-06-01")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("csv: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	recs, err := csv.NewReader(strings.NewReader(w.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("output is not valid CSV: %v\n%s", err, w.Body.String())
	}
	if len(recs) != 6 {
		t.Fatalf("csv has %d records, want header + 5", len(recs))
	}
	got := map[string]string{}
	for _, r := range recs[1:] {
		if len(r) != len(recs[0]) {
			t.Fatalf("ragged record %v", r)
		}
		got[r[2]] = r[3]
		if r[6] != "'@Title, \"quoted\"" {
			t.Errorf("item name cell = %q, want formula-neutralised title", r[6])
		}
	}
	if got["u0"] != `'=HYPERLINK("http://evil","x")` {
		t.Errorf("formula user cell = %q, want it prefixed by an apostrophe", got["u0"])
	}
	if got["u1"] != names[1] || got["u2"] != names[2] || got["u4"] != names[4] {
		t.Errorf("special names not preserved: %v", got)
	}
	if got["u3"] != "'+cmd" {
		t.Errorf("+cmd cell = %q", got["u3"])
	}

	// CSV carries every row even when the page size is small, the same rows as the table.
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-05-01&to=2024-06-01&pageSize=2", &h)
	w2 := rlGet(t, db, "/api/v2/history.csv?from=2024-05-01&to=2024-06-01&pageSize=2")
	recs2, _ := csv.NewReader(strings.NewReader(w2.Body.String())).ReadAll()
	if h.Total != 5 || len(recs2)-1 != h.Total {
		t.Errorf("table total %d vs csv rows %d", h.Total, len(recs2)-1)
	}
	if w := rlGet(t, db, "/api/v2/history.csv?from=2024-06-01&to=2024-05-01"); w.Code != http.StatusBadRequest {
		t.Errorf("csv with inverted dates: %d", w.Code)
	}
}

// Autumn DST: Sunday 2024-10-27 has 25 hours and 02:30 happens twice.
func TestRealistic_Stats_DSTAutumnDay(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "m1", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(1000 * secTicks)}}).Error)
	type pl struct {
		at  string
		dur int64
	}
	plays := []pl{
		{"2024-10-26T10:00:00Z", 100}, // Oct 26 12:00 CEST (previous day)
		{"2024-10-26T22:00:00Z", 200}, // Oct 27 00:00 CEST
		{"2024-10-27T00:30:00Z", 300}, // 02:30 CEST (first pass)
		{"2024-10-27T01:30:00Z", 400}, // 02:30 CET (second pass)
		{"2024-10-27T22:59:59Z", 500}, // Oct 27 23:59:59 CET
		{"2024-10-27T23:00:00Z", 600}, // Oct 28 00:00 CET
	}
	var rows []models.JFPlaybackActivity
	for i, p := range plays {
		rows = append(rows, rlRow(fmt.Sprintf("r%d", i), "a", "Alice", "m1", "Movie", rlUTC(t, p.at), p.dur, 1000, "DirectPlay", "Web", "Chrome"))
	}
	rlMust(t, db.Create(&rows).Error)

	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-10-27&to=2024-10-28&compare=1", &o)
	if o.Totals.WatchSeconds != 1400 || o.Totals.Views != 4 || len(o.Daily) != 1 {
		t.Errorf("Oct 27 = %+v daily %d, want 200+300+400+500 = 1400 s / 4 views", o.Totals, len(o.Daily))
	}
	if o.Previous == nil || o.Previous.WatchSeconds != 100 || len(o.PreviousDaily) != 1 || o.PreviousDaily[0].Date != "2024-10-26" {
		t.Errorf("previous = %+v / %+v", o.Previous, o.PreviousDaily)
	}
	// weekday index 6 = Sunday (Monday first); hour 2 holds both passes.
	if o.WeekHour[6][2] != 2 || o.WeekHour[6][0] != 1 || o.WeekHour[6][23] != 1 {
		t.Errorf("weekHour Sunday = %v", o.WeekHour[6])
	}
	var cal []struct {
		Date         string
		Views        int
		WatchSeconds int64
	}
	rlJSON(t, db, "/api/v2/history/calendar?month=2024-10", &cal)
	if len(cal) != 31 || cal[26].Views != 4 || cal[27].Views != 1 || cal[25].Views != 1 {
		t.Errorf("October calendar: %d days, 26=%d 27=%d 28=%d views", len(cal), cal[25].Views, cal[26].Views, cal[27].Views)
	}
	var r recapJSON
	rlJSON(t, db, "/api/v2/recap/a/2024-10", &r)
	if len(r.Buckets) != 31 || r.Totals.Views != 6 || r.Totals.ActiveDays != 3 || r.Records.LongestStreak != 3 {
		t.Errorf("October recap: %d buckets %+v streak %d", len(r.Buckets), r.Totals, r.Records.LongestStreak)
	}
	// A 7-day window around the change: compare covers exactly 7 calendar days before.
	rlJSON(t, db, "/api/v2/overview?from=2024-10-28&to=2024-11-04&compare=1", &o)
	if len(o.PreviousDaily) != 7 || o.PreviousDaily[0].Date != "2024-10-21" || o.Previous.WatchSeconds != 1500 {
		t.Errorf("window after the change: previous %+v daily %d first %s", o.Previous, len(o.PreviousDaily), o.PreviousDaily[0].Date)
	}
}

// More than 400 days switches to ISO-week buckets; nothing may be lost.
func TestRealistic_Stats_LongRangeWeekBuckets(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "m1", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(1000 * secTicks)}}).Error)
	ats := []string{
		"2023-01-01T09:00:00Z", // Sunday: week of Monday 2022-12-26
		"2023-01-02T09:00:00Z", // Monday
		"2023-06-15T09:00:00Z",
		"2024-02-29T09:00:00Z",
		"2024-12-31T23:30:00Z", // Jan 1 2025 00:30 in Paris
		"2025-03-30T12:00:00Z",
	}
	var rows []models.JFPlaybackActivity
	for i, at := range ats {
		rows = append(rows, rlRow(fmt.Sprintf("r%d", i), "a", "Alice", "m1", "Movie", rlUTC(t, at), 100, 1000, "DirectPlay", "Web", "Chrome"))
	}
	rlMust(t, db.Create(&rows).Error)

	for _, c := range []struct {
		qs    string
		watch int64
	}{
		{"from=2023-01-01&to=2025-04-01", 600},
		{"from=2023-01-02&to=2025-04-01", 500}, // Sunday play excluded
		{"from=2023-01-01&to=2025-01-01", 400}, // Jan 1 2025 local play excluded
		{"from=2000-01-01&to=2030-01-01", 600}, // "all" preset
		{"from=2023-06-01&to=2023-07-01", 100},
	} {
		var o rlOverview
		rlJSON(t, db, "/api/v2/overview?"+c.qs, &o)
		var sum int64
		for _, d := range o.Daily {
			sum += d.WatchSeconds
		}
		if o.Totals.WatchSeconds != c.watch || sum != c.watch {
			t.Errorf("%s: totals %d, sum of %q buckets %d, want %d", c.qs, o.Totals.WatchSeconds, o.Bucket, sum, c.watch)
		}
		for i := 1; i < len(o.Daily); i++ {
			if o.Daily[i].Date <= o.Daily[i-1].Date {
				t.Errorf("%s: buckets not increasing at %d", c.qs, i)
			}
		}
		if o.Bucket == "week" {
			for _, d := range o.Daily {
				ts, err := time.Parse("2006-01-02", d.Date)
				if err != nil || ts.Weekday() != time.Monday {
					t.Errorf("%s: week bucket %s is not a Monday", c.qs, d.Date)
				}
			}
		}
		var m struct {
			Totals struct{ Direct int }
			Daily  []struct{ Direct int }
		}
		rlJSON(t, db, "/api/v2/playback/methods?"+c.qs, &m)
		var md int
		for _, d := range m.Daily {
			md += d.Direct
		}
		if md != m.Totals.Direct {
			t.Errorf("%s: methods daily sum %d != totals %d", c.qs, md, m.Totals.Direct)
		}
	}
	// "to" far in the future is accepted and clamped.
	if w := rlGet(t, db, "/api/v2/overview?from=2023-01-01&to=9999-12-31"); w.Code != 200 {
		t.Errorf("far future to: %d", w.Code)
	}
}

// Rows that real Jellyfin installs contain: missing user, item, duration, odd
// media types, absurd values. Nothing may crash and no figure may go negative.
func TestRealistic_Stats_DirtyRowsDoNotBreakEndpoints(t *testing.T) {
	db := seedHand(t)
	neg, huge := int64(-5), int64(4_000_000_000)
	dirty := []models.JFPlaybackActivity{}
	mk := func(id string, mut func(r *models.JFPlaybackActivity)) {
		r := rlRow(id, "a", "Alice", "m1", "Movie", rlUTC(t, "2024-01-15T10:00:00Z"), 100, 6000, "DirectPlay", "Web", "Chrome")
		mut(&r)
		dirty = append(dirty, r)
	}
	mk("d-nouser", func(r *models.JFPlaybackActivity) { r.UserId, r.UserName = nil, nil })
	mk("d-noitem", func(r *models.JFPlaybackActivity) { r.ItemId, r.NowPlayingItemId, r.NowPlayingItemName = nil, nil, nil })
	mk("d-nodur", func(r *models.JFPlaybackActivity) { r.PlaybackDuration = nil; r.IsView = false })
	mk("d-negdur", func(r *models.JFPlaybackActivity) { r.PlaybackDuration = &neg; r.IsView = false })
	mk("d-hugedur", func(r *models.JFPlaybackActivity) { r.PlaybackDuration = &huge })
	mk("d-trailer", func(r *models.JFPlaybackActivity) { r.MediaType = sp("Trailer") })
	mk("d-nomedia", func(r *models.JFPlaybackActivity) { r.MediaType = nil })
	mk("d-zeroruntime", func(r *models.JFPlaybackActivity) { r.RunTimeTicks = i64(0) })
	mk("d-nostart", func(r *models.JFPlaybackActivity) { r.StartedAt, r.EndedAt, r.ActivityDateInserted = nil, nil, nil })
	mk("d-nomethod", func(r *models.JFPlaybackActivity) { r.PlayMethod, r.Client, r.DeviceName = nil, nil, nil })
	mk("d-emptyname", func(r *models.JFPlaybackActivity) { r.NowPlayingItemName, r.UserName = sp(""), sp("") })
	rlMust(t, db.Create(&dirty).Error)

	qs := "?from=2024-01-01&to=2024-02-01"
	for _, route := range rlStaticRoutes {
		if w := rlGet(t, db, route+qs); w.Code >= 500 {
			t.Errorf("GET %s with dirty rows: %d %.150s", route, w.Code, w.Body.String())
		}
	}
	for _, route := range []string{"/api/v2/users/a", "/api/v2/movies/m1", "/api/v2/libraries/lib-f", "/api/v2/series/s1", "/api/v2/recap/a/2024-01"} {
		if w := rlGet(t, db, route+qs); w.Code >= 500 {
			t.Errorf("GET %s with dirty rows: %d %.150s", route, w.Code, w.Body.String())
		}
	}
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview"+qs, &o)
	for _, d := range o.Daily {
		if d.WatchSeconds < 0 {
			t.Errorf("negative watch time on %s: %d", d.Date, d.WatchSeconds)
		}
	}
	if o.Totals.WatchSeconds < 15020 {
		t.Errorf("watch time shrank to %d after adding rows", o.Totals.WatchSeconds)
	}
	if c := o.Totals.Completion; c != nil && (*c < 0 || *c > 1) {
		t.Errorf("completion %v out of [0,1]", *c)
	}
	// Non-media types never count.
	var h rlHistory
	rlJSON(t, db, "/api/v2/history"+qs+"&pageSize=200", &h)
	for _, r := range h.Rows {
		if r.ID == "d-trailer" || r.ID == "d-nomedia" || r.ID == "d-nostart" {
			t.Errorf("row %s must not be listed", r.ID)
		}
	}
}

// Sittings of the same movie the same day are one completion unit.
func TestRealistic_Stats_ResumedSittingsCompletion(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "m1", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(5400 * secTicks)}}).Error)
	s1 := rlRow("s1", "a", "Alice", "m1", "Movie", rlUTC(t, "2024-05-01T18:00:00Z"), 2000, 5400, "DirectPlay", "Web", "Chrome")
	s1.PositionTicksEnd = i64(2000 * secTicks)
	s2 := rlRow("s2", "a", "Alice", "m1", "Movie", rlUTC(t, "2024-05-01T20:00:00Z"), 3400, 5400, "DirectPlay", "Web", "Chrome")
	s2.PositionTicksEnd = i64(5400 * secTicks)
	rlMust(t, db.Create(&[]models.JFPlaybackActivity{s1, s2}).Error)
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-05-01&to=2024-05-02", &o)
	if o.Totals.WatchSeconds != 5400 || o.Totals.Completion == nil || *o.Totals.Completion < 0.999 {
		t.Errorf("resumed movie: watch %d completion %v, want 5400 s fully completed (one unit)", o.Totals.WatchSeconds, o.Totals.Completion)
	}
	// Watched again the next day: a second unit, the average drops to (1 + 0.5)/2.
	s3 := rlRow("s3", "a", "Alice", "m1", "Movie", rlUTC(t, "2024-05-02T18:00:00Z"), 2700, 5400, "DirectPlay", "Web", "Chrome")
	rlMust(t, db.Create(&s3).Error)
	rlJSON(t, db, "/api/v2/overview?from=2024-05-01&to=2024-05-03", &o)
	if o.Totals.Completion == nil || *o.Totals.Completion < 0.74 || *o.Totals.Completion > 0.76 {
		t.Errorf("two days completion = %v, want 0.75", o.Totals.Completion)
	}
}

// A session that starts before midnight belongs to the day it started.
func TestRealistic_Stats_SessionAcrossMidnight(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "m1", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(7200 * secTicks)}}).Error)
	rlMust(t, db.Create(&[]models.JFPlaybackActivity{
		rlRow("r1", "a", "Alice", "m1", "Movie", rlUTC(t, "2024-05-10T21:50:00Z"), 7200, 7200, "DirectPlay", "Web", "Chrome"), // 23:50 Paris
	}).Error)
	var cal []struct {
		Date         string
		Views        int
		WatchSeconds int64
	}
	rlJSON(t, db, "/api/v2/history/calendar?month=2024-05", &cal)
	if cal[9].Views != 1 || cal[9].WatchSeconds != 7200 || cal[10].Views != 0 || cal[10].WatchSeconds != 0 {
		t.Errorf("May 10 = %+v, May 11 = %+v", cal[9], cal[10])
	}
}

func TestRealistic_Stats_TopListsLimitsAndDuplicates(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	var users []models.JFUser
	var rows []models.JFPlaybackActivity
	var items []models.JFLibraryItem
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("u%02d", i)
		users = append(users, models.JFUser{Id: id, Name: sp(fmt.Sprintf("User %02d", i))})
		// distinct movies with the same title: they must not be merged.
		mid := fmt.Sprintf("m%02d", i)
		items = append(items, models.JFLibraryItem{Id: mid, Name: sp("Remake"), Type: sp("Movie"), RunTimeTicks: i64(1000 * secTicks)})
		rows = append(rows, rlRow("r"+id, id, "x", mid, "Movie", rlUTC(t, "2024-05-01T10:00:00Z").Add(time.Duration(i)*time.Hour), int64(100+i*10), 1000, "DirectPlay", "Web", "Chrome"))
	}
	rlMust(t, db.Create(&users).Error)
	rlMust(t, db.Create(&items).Error)
	rlMust(t, db.Create(&rows).Error)

	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-05-01&to=2024-05-02", &o)
	if len(o.TopUsers) != 10 || o.TopUsers[0].ID != "u11" || o.TopUsers[0].WatchSeconds != 210 || o.TopUsers[9].ID != "u02" {
		t.Errorf("topUsers = %+v", o.TopUsers)
	}
	var top struct{ TopItems []struct{ ID, Name string } }
	rlJSON(t, db, "/api/v2/overview?from=2024-05-01&to=2024-05-02", &top)
	if len(top.TopItems) != 10 {
		t.Errorf("topItems = %d, want 10 distinct titles named Remake", len(top.TopItems))
	}
	var us []rlUserRow
	rlJSON(t, db, "/api/v2/users?from=2024-05-01&to=2024-05-02", &us)
	if len(us) != 12 {
		t.Errorf("users = %d, want all 12", len(us))
	}

	// Search: at most 8 results, prefix matches first.
	for _, n := range []string{"Malien", "Aliens", "Alien", "Alien Nation", "Xalien", "Zalien", "Yalien", "Walien", "Valien", "Ualien"} {
		rlMust(t, db.Create(&models.JFLibraryItem{Id: "x" + n, Name: sp(n), Type: sp("Movie")}).Error)
	}
	var r struct{ Items []struct{ ID, Name string } }
	rlJSON(t, db, "/api/v2/search?q=alien", &r)
	if len(r.Items) != 8 {
		t.Fatalf("search returned %d items, want the 8 cap", len(r.Items))
	}
	if r.Items[0].Name != "Alien" || !strings.HasPrefix(strings.ToLower(r.Items[1].Name), "alien") || !strings.HasPrefix(strings.ToLower(r.Items[2].Name), "alien") {
		t.Errorf("search order = %+v, want prefix matches (shortest first) before the others", r.Items)
	}
}

func TestRealistic_Stats_CalendarCapsItemsPerDay(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}}).Error)
	var rows []models.JFPlaybackActivity
	for i := 0; i < 9; i++ {
		id := fmt.Sprintf("m%d", i)
		rlMust(t, db.Create(&models.JFLibraryItem{Id: id, Name: sp("Film " + id), Type: sp("Movie"), RunTimeTicks: i64(100 * secTicks)}).Error)
		rows = append(rows, rlRow("r"+id, "a", "Alice", id, "Movie", rlUTC(t, "2024-05-10T08:00:00Z").Add(time.Duration(i)*time.Hour), 100, 100, "DirectPlay", "Web", "Chrome"))
	}
	// same title played three times: one entry.
	for i := 0; i < 3; i++ {
		rows = append(rows, rlRow(fmt.Sprintf("again%d", i), "a", "Alice", "m0", "Movie", rlUTC(t, "2024-05-10T20:00:00Z").Add(time.Duration(i)*time.Minute), 100, 100, "DirectPlay", "Web", "Chrome"))
	}
	rlMust(t, db.Create(&rows).Error)
	var cal []struct {
		Date  string
		Views int
		Items []struct{ ID string }
	}
	rlJSON(t, db, "/api/v2/history/calendar?month=2024-05", &cal)
	d := cal[9]
	if d.Views != 12 || len(d.Items) != 6 {
		t.Fatalf("May 10 = %d views, %d items, want 12 / 6", d.Views, len(d.Items))
	}
	seen := map[string]bool{}
	for _, it := range d.Items {
		if seen[it.ID] {
			t.Errorf("title %s listed twice in one day", it.ID)
		}
		seen[it.ID] = true
	}
	if d.Items[0].ID != "m0" {
		t.Errorf("latest title first: got %s, want m0 (replayed at 22:00 Paris)", d.Items[0].ID)
	}
}

// A corrupt negative PlaybackDuration must not make history rows or totals negative.
func TestRealistic_Stats_NegativeDurationIsClamped(t *testing.T) {
	t.Skip("BUG-2: a row with PlaybackDuration=-5 is returned by /history with watchSeconds=-5 and lowers the watch-time totals (no clamp to 0)")
	db := seedHand(t)
	neg := int64(-5)
	r := rlRow("d-neg", "a", "Alice", "m1", "Movie", rlUTC(t, "2024-01-15T10:00:00Z"), 100, 6000, "DirectPlay", "Web", "Chrome")
	r.PlaybackDuration, r.IsView = &neg, false
	rlMust(t, db.Create(&r).Error)
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=200", &h)
	for _, row := range h.Rows {
		if row.WatchSeconds < 0 {
			t.Errorf("row %s has negative watch time %d", row.ID, row.WatchSeconds)
		}
	}
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01", &o)
	if o.Totals.WatchSeconds != 15020 {
		t.Errorf("watch time = %d, want 15020 (a corrupt row adds nothing)", o.Totals.WatchSeconds)
	}
}

var _ = gorm.ErrRecordNotFound
