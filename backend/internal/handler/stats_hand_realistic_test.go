package handler_test

import (
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/gorm"
)

// seedHand builds a tiny dataset whose every figure is computed by hand
// (TZ=Europe/Paris, CET = UTC+1 in January 2024).
//
//	users: a=Alice b=Bob       libraries: Films(m1 m2 m3, m4 archived) Séries(s1: e1 e2 e3) Vide(empty)
//	r1 a m1 2024-01-10 19:00Z 6000 s DirectPlay   view (20:00 Paris, Wed)
//	r2 a m1 2024-01-10 21:00Z   20 s DirectPlay   click
//	r3 b m1 2024-01-11 20:00Z 3000 s Transcode    view (21:00 Paris, Thu)
//	r4 a e1 2024-01-12 20:00Z 1800 s DirectStream view (21:00 Paris, Fri)
//	r5 a e2 2024-01-12 20:40Z 1800 s DirectStream view (21:40)
//	r6 a e3 2024-01-12 21:10Z 1800 s DirectStream view (22:10)
//	r7 b m2 2024-01-31 23:30Z 3600 s DirectPlay   view = 2024-02-01 00:30 Paris
//	r8 b m4 2024-01-20 10:00Z  600 s DirectPlay   view (m4 archived; Sat 11:00)
func seedHand(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}, {Id: "b", Name: sp("Bob")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibrary{
		{Id: "lib-f", Name: sp("Films"), CollectionType: sp("movies")},
		{Id: "lib-t", Name: sp("Séries"), CollectionType: sp("tvshows")},
		{Id: "lib-e", Name: sp("Vide"), CollectionType: sp("movies")},
	}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{
		{Id: "m1", Name: sp("Inception"), Type: sp("Movie"), ParentId: sp("lib-f"), RunTimeTicks: i64(6000 * secTicks), DateCreated: sp("2023-01-01 00:00:00+00")},
		{Id: "m2", Name: sp("Heat"), Type: sp("Movie"), ParentId: sp("lib-f"), RunTimeTicks: i64(7200 * secTicks), DateCreated: sp("2023-02-01 00:00:00+00")},
		{Id: "m3", Name: sp("Never Seen"), Type: sp("Movie"), ParentId: sp("lib-f"), RunTimeTicks: i64(7200 * secTicks), DateCreated: sp("2023-03-01 00:00:00+00")},
		{Id: "m4", Name: sp("Deleted Movie"), Type: sp("Movie"), ParentId: sp("lib-f"), RunTimeTicks: i64(600 * secTicks), Archived: true},
		{Id: "s1", Name: sp("Les Rivages"), Type: sp("Series"), ParentId: sp("lib-t")},
	}).Error)
	rlMust(t, db.Create(&[]models.JFLibrarySeason{{Id: "se1", Name: sp("Season 1"), IndexNumber: ip(1), SeriesId: sp("s1")}}).Error)
	ep := func(id, name string, n int) models.JFLibraryEpisode {
		return models.JFLibraryEpisode{Id: id, EpisodeId: sp(id), Name: sp(name), SeriesId: sp("s1"), SeasonId: sp("se1"), SeriesName: sp("Les Rivages"), ParentIndexNumber: ip(1), IndexNumber: ip(n), RunTimeTicks: i64(1800 * secTicks)}
	}
	rlMust(t, db.Create(&[]models.JFLibraryEpisode{ep("e1", "Pilot", 1), ep("e2", "Second", 2), ep("e3", "Third", 3)}).Error)

	row := func(id, user, name, item, mt, at string, dur, runtime int64, method, client, device string) models.JFPlaybackActivity {
		r := rlRow(id, user, name, item, mt, rlUTC(t, at), dur, runtime, method, client, device)
		if mt == "Episode" {
			r.NowPlayingItemId, r.SeriesName = sp("s1"), sp("Les Rivages")
		}
		return r
	}
	rows := []models.JFPlaybackActivity{
		row("r1", "a", "Alice", "m1", "Movie", "2024-01-10T19:00:00Z", 6000, 6000, "DirectPlay", "Web", "Chrome"),
		row("r2", "a", "Alice", "m1", "Movie", "2024-01-10T21:00:00Z", 20, 6000, "DirectPlay", "Web", "Chrome"),
		row("r3", "b", "Bob", "m1", "Movie", "2024-01-11T20:00:00Z", 3000, 6000, "Transcode", "Android", "Pixel"),
		row("r4", "a", "Alice", "e1", "Episode", "2024-01-12T20:00:00Z", 1800, 1800, "DirectStream", "Web", "Chrome"),
		row("r5", "a", "Alice", "e2", "Episode", "2024-01-12T20:40:00Z", 1800, 1800, "DirectStream", "Web", "Chrome"),
		row("r6", "a", "Alice", "e3", "Episode", "2024-01-12T21:10:00Z", 1800, 1800, "DirectStream", "Web", "Chrome"),
		row("r7", "b", "Bob", "m2", "Movie", "2024-01-31T23:30:00Z", 3600, 7200, "DirectPlay", "Android", "Pixel"),
		row("r8", "b", "Bob", "m4", "Movie", "2024-01-20T10:00:00Z", 600, 600, "DirectPlay", "Android", "Pixel"),
	}
	rlMust(t, db.Create(&rows).Error)
	return db
}

func TestRealistic_Stats_HandOverviewTotals(t *testing.T) {
	db := seedHand(t)

	var jan rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01", &jan)
	// 6000+20+3000+1800*3+600 = 15020 s ; views r1 r3 r4 r5 r6 r8 = 6 ; clicks 7.
	if jan.Totals.WatchSeconds != 15020 || jan.Totals.Views != 6 || jan.Totals.Clicks != 7 || jan.Totals.ActiveUsers != 2 {
		t.Errorf("january totals = %+v, want 15020s / 6 views / 7 clicks / 2 users (r7 is Feb 1 in Paris)", jan.Totals)
	}
	// completion units (user,item,day): m1/a=1, m1/b=.5, e1 e2 e3=1, m4/b=1 -> 5.5/6
	if jan.Totals.Completion == nil || math.Abs(*jan.Totals.Completion-5.5/6) > 1e-3 {
		t.Errorf("completion = %v, want 0.9167", jan.Totals.Completion)
	}
	if len(jan.Daily) != 31 || jan.Daily[0].Date != "2024-01-01" || jan.Daily[30].Date != "2024-01-31" {
		t.Fatalf("daily = %d points", len(jan.Daily))
	}
	byDate := map[string][2]int64{}
	for _, d := range jan.Daily {
		byDate[d.Date] = [2]int64{d.WatchSeconds, int64(d.Views)}
	}
	for date, want := range map[string][2]int64{
		"2024-01-10": {6020, 1}, "2024-01-11": {3000, 1}, "2024-01-12": {5400, 3}, "2024-01-20": {600, 1},
		"2024-01-31": {0, 0}, "2024-01-01": {0, 0},
	} {
		if byDate[date] != want {
			t.Errorf("daily %s = %v, want %v", date, byDate[date], want)
		}
	}
	if jan.ByMethod.Direct != 2 || jan.ByMethod.Stream != 3 || jan.ByMethod.Transcode != 1 {
		t.Errorf("byMethod = %+v, want direct 2 stream 3 transcode 1", jan.ByMethod)
	}

	// `to` is exclusive: widening by one day brings in r7 (Feb 1 00:30 Paris).
	var feb1 rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-02", &feb1)
	if feb1.Totals.WatchSeconds != 18620 || feb1.Totals.Views != 7 || feb1.Totals.Clicks != 8 {
		t.Errorf("totals through Feb 1 = %+v, want 18620 / 7 / 8", feb1.Totals)
	}
	var onlyFeb1 rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-02-01&to=2024-02-02", &onlyFeb1)
	if onlyFeb1.Totals.WatchSeconds != 3600 || onlyFeb1.Totals.Views != 1 || len(onlyFeb1.Daily) != 1 {
		t.Errorf("Feb 1 only = %+v", onlyFeb1.Totals)
	}
	var onlyJan31 rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-31&to=2024-02-01", &onlyJan31)
	if onlyJan31.Totals.Clicks != 0 || onlyJan31.Totals.WatchSeconds != 0 {
		t.Errorf("Jan 31 only = %+v, want empty: r7 happened on Feb 1 local time", onlyJan31.Totals)
	}
}

func TestRealistic_Stats_HandCompare(t *testing.T) {
	db := seedHand(t)
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-11&to=2024-01-13&compare=1", &o)
	// current Jan 11-12: r3 r4 r5 r6 = 8400 s, 4 views, 2 users
	if o.Totals.WatchSeconds != 8400 || o.Totals.Views != 4 || o.Totals.Clicks != 4 || o.Totals.ActiveUsers != 2 {
		t.Errorf("current = %+v", o.Totals)
	}
	// previous Jan 9-10: r1 r2 = 6020 s, 1 view, 2 clicks, 1 user
	if o.Previous == nil || o.Previous.WatchSeconds != 6020 || o.Previous.Views != 1 || o.Previous.Clicks != 2 || o.Previous.ActiveUsers != 1 {
		t.Errorf("previous = %+v", o.Previous)
	}
	if len(o.PreviousDaily) != 2 || o.PreviousDaily[0].Date != "2024-01-09" || o.PreviousDaily[1].Date != "2024-01-10" {
		t.Errorf("previousDaily = %+v", o.PreviousDaily)
	}
	// Without compare there must be no previous block.
	var n rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-11&to=2024-01-13", &n)
	if n.Previous != nil || len(n.PreviousDaily) != 0 {
		t.Errorf("unexpected previous without compare: %+v", n.Previous)
	}
	// compare on users: Alice Jan 11-12 = 5400 s now, 6020 s before.
	var u struct {
		Totals   rlTotals
		Previous rlTotals
	}
	rlJSON(t, db, "/api/v2/users/a?from=2024-01-11&to=2024-01-13&compare=1", &u)
	if u.Totals.WatchSeconds != 5400 || u.Previous.WatchSeconds != 6020 || u.Previous.Clicks != 2 {
		t.Errorf("user compare = %+v / %+v", u.Totals, u.Previous)
	}
}

func TestRealistic_Stats_HandUsersAndLibraries(t *testing.T) {
	db := seedHand(t)
	var users []rlUserRow
	rlJSON(t, db, "/api/v2/users?from=2024-01-01&to=2024-02-01", &users)
	if len(users) != 2 || users[0].ID != "a" || users[0].WatchSeconds != 11420 || users[0].Views != 4 ||
		users[1].ID != "b" || users[1].WatchSeconds != 3600 || users[1].Views != 2 {
		t.Errorf("users = %+v, want a 11420s/4 then b 3600s/2", users)
	}

	var libs []rlLibRow
	rlJSON(t, db, "/api/v2/libraries?from=2024-01-01&to=2024-02-01", &libs)
	got := map[string]rlLibRow{}
	for _, l := range libs {
		got[l.ID] = l
	}
	if len(libs) != 3 {
		t.Fatalf("libraries = %+v", libs)
	}
	f, s, e := got["lib-f"], got["lib-t"], got["lib-e"]
	if f.Items != 3 || f.Totals.WatchSeconds != 9620 || f.Totals.Views != 3 || f.Totals.Clicks != 4 || f.Totals.ActiveUsers != 2 {
		t.Errorf("Films = %+v (archived m4 is not an item but its play still counts)", f)
	}
	if s.Items != 1 || s.Totals.WatchSeconds != 5400 || s.Totals.Views != 3 || s.Totals.ActiveUsers != 1 {
		t.Errorf("Séries = %+v", s)
	}
	if e.Items != 0 || e.Totals.WatchSeconds != 0 || e.Totals.Views != 0 || e.Totals.Clicks != 0 {
		t.Errorf("empty library = %+v", e)
	}
	// Overview == users == libraries.
	if f.Totals.WatchSeconds+s.Totals.WatchSeconds+e.Totals.WatchSeconds != users[0].WatchSeconds+users[1].WatchSeconds {
		t.Errorf("library sum != user sum")
	}
	// One library detail, filtered by user.
	var one struct {
		Library struct{ Totals rlTotals }
		Items   struct {
			Rows []struct {
				ID    string
				Views int
			}
			Total int
		}
		Unwatched struct {
			Count int
			List  []struct{ ID string }
		}
	}
	rlJSON(t, db, "/api/v2/libraries/lib-f?from=2024-01-01&to=2024-02-01&userId=b", &one)
	if one.Items.Total != 3 {
		t.Errorf("Films item total = %d, want 3 (archived m4 excluded)", one.Items.Total)
	}
	if one.Unwatched.Count != 1 || len(one.Unwatched.List) != 1 || one.Unwatched.List[0].ID != "m3" {
		t.Errorf("Films unwatched = %+v, want m3 only", one.Unwatched)
	}
	if one.Library.Totals.WatchSeconds != 3600 || one.Library.Totals.Views != 2 || one.Library.Totals.ActiveUsers != 1 {
		t.Errorf("Films for Bob = %+v", one.Library.Totals)
	}
	if w := rlGet(t, db, "/api/v2/libraries/lib-e"); w.Code != http.StatusOK {
		t.Errorf("empty library detail: %d %s", w.Code, w.Body.String())
	}
	if w := rlGet(t, db, "/api/v2/libraries/nope"); w.Code != http.StatusNotFound {
		t.Errorf("unknown library: %d", w.Code)
	}
}

func TestRealistic_Stats_HandHistoryAndCalendar(t *testing.T) {
	db := seedHand(t)
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01", &h)
	if h.Total != 7 || len(h.Rows) != 7 {
		t.Fatalf("history total %d rows %d, want 7 (r1..r6, r8)", h.Total, len(h.Rows))
	}
	wantOrder := []string{"r8", "r6", "r5", "r4", "r3", "r2", "r1"}
	for i, id := range wantOrder {
		if h.Rows[i].ID != id {
			t.Errorf("row %d = %s, want %s (default order: newest first)", i, h.Rows[i].ID, id)
		}
	}
	// Timestamps are rendered in the display zone.
	if _, off := h.Rows[6].StartedAt.Zone(); off != 3600 {
		t.Errorf("r1 offset = %d, want +01:00", off)
	}
	var v h2
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&views=1", &v)
	if v.Total != 6 {
		t.Errorf("views only total = %d, want 6", v.Total)
	}

	var cal []struct {
		Date         string
		Views        int
		WatchSeconds int64
		Items        []struct{ ID, Name, Kind, User string }
	}
	rlJSON(t, db, "/api/v2/history/calendar?month=2024-01", &cal)
	if len(cal) != 31 {
		t.Fatalf("calendar days = %d", len(cal))
	}
	for date, want := range map[int][2]int64{9: {1, 6020}, 10: {1, 3000}, 11: {3, 5400}, 19: {1, 600}, 30: {0, 0}} {
		d := cal[date]
		if int64(d.Views) != want[0] || d.WatchSeconds != want[1] {
			t.Errorf("calendar %s = %d views %d s, want %v", d.Date, d.Views, d.WatchSeconds, want)
		}
	}
	if len(cal[11].Items) != 1 || cal[11].Items[0].ID != "s1" || cal[11].Items[0].Kind != "series" {
		t.Errorf("Jan 12 items = %+v, want the series once (3 episodes collapse)", cal[11].Items)
	}
	var calFeb []struct {
		Date         string
		Views        int
		WatchSeconds int64
	}
	rlJSON(t, db, "/api/v2/history/calendar?month=2024-02", &calFeb)
	if len(calFeb) != 29 || calFeb[0].Views != 1 || calFeb[0].WatchSeconds != 3600 {
		t.Errorf("February calendar: %d days, first = %+v", len(calFeb), calFeb[0])
	}
}

type h2 = rlHistory

func TestRealistic_Stats_HandRecap(t *testing.T) {
	db := seedHand(t)
	var a recapJSON
	rlJSON(t, db, "/api/v2/recap/a/2024-01", &a)
	if a.Totals.Views != 4 || a.Totals.WatchSeconds != 11420 || a.Totals.ActiveDays != 2 {
		t.Errorf("Alice Jan = %+v", a.Totals)
	}
	if a.Records.Binge == nil || a.Records.Binge.SeriesID != "s1" || a.Records.Binge.Episodes != 3 || a.Records.Binge.Date != "2024-01-12" {
		t.Errorf("binge = %+v", a.Records.Binge)
	}
	if a.Records.LongestStreak != 1 {
		t.Errorf("streak = %d, want 1 (Jan 10 and Jan 12 are not consecutive)", a.Records.LongestStreak)
	}
	if len(a.TopSeries) != 1 || a.TopSeries[0].ID != "s1" || a.TopSeries[0].WatchSeconds != 5400 || a.TopSeries[0].Views != 3 {
		t.Errorf("topSeries = %+v", a.TopSeries)
	}
	if len(a.TopMovies) != 1 || a.TopMovies[0].ID != "m1" || a.TopMovies[0].Views != 1 {
		t.Errorf("topMovies = %+v", a.TopMovies)
	}

	var bJan, bFeb recapJSON
	rlJSON(t, db, "/api/v2/recap/b/2024-01", &bJan)
	rlJSON(t, db, "/api/v2/recap/b/2024-02", &bFeb)
	if bJan.Totals.Views != 2 || bJan.Totals.WatchSeconds != 3600 || bJan.Totals.ActiveDays != 2 {
		t.Errorf("Bob Jan = %+v (r7 belongs to February in Paris)", bJan.Totals)
	}
	if bFeb.Totals.Views != 1 || bFeb.Totals.WatchSeconds != 3600 || bFeb.Previous.Views != 2 {
		t.Errorf("Bob Feb = %+v previous %+v", bFeb.Totals, bFeb.Previous)
	}
	if len(bFeb.Buckets) != 29 || bFeb.Buckets[0].Key != "2024-02-01" || bFeb.Buckets[0].Views != 1 {
		t.Errorf("Feb buckets = %d first %+v", len(bFeb.Buckets), bFeb.Buckets[0])
	}
	// Year recap = sum of the months.
	var year recapJSON
	rlJSON(t, db, "/api/v2/recap/b/2024", &year)
	if year.Totals.Views != 3 || year.Totals.WatchSeconds != 7200 || len(year.Buckets) != 12 {
		t.Errorf("Bob 2024 = %+v buckets %d", year.Totals, len(year.Buckets))
	}
}

func TestRealistic_Stats_HandInsightsDiscoverPlayback(t *testing.T) {
	db := seedHand(t)

	var binges []struct {
		ID, Name      string
		Binges, Users int
	}
	rlJSON(t, db, "/api/v2/insights/binges?from=2024-01-01&to=2024-02-01", &binges)
	if len(binges) != 1 || binges[0].ID != "s1" || binges[0].Binges != 1 || binges[0].Users != 1 {
		t.Errorf("binges = %+v", binges)
	}

	var rhythm struct{ WeekHour [][]int }
	rlJSON(t, db, "/api/v2/insights/rhythm?from=2024-01-01&to=2024-02-01", &rhythm)
	if len(rhythm.WeekHour) != 7 || len(rhythm.WeekHour[0]) != 24 {
		t.Fatalf("weekHour shape = %d x ?", len(rhythm.WeekHour))
	}
	want := map[[2]int]int{{2, 20}: 1, {3, 21}: 1, {4, 21}: 2, {4, 22}: 1, {5, 11}: 1}
	for d := 0; d < 7; d++ {
		for hr := 0; hr < 24; hr++ {
			if rhythm.WeekHour[d][hr] != want[[2]int{d, hr}] {
				t.Errorf("weekHour[%d][%d] = %d, want %d (Monday first, Paris hours)", d, hr, rhythm.WeekHour[d][hr], want[[2]int{d, hr}])
			}
		}
	}

	var un struct {
		Count, Catalog int
		Items          []struct{ ID, Kind, Name string }
	}
	rlJSON(t, db, "/api/v2/discover/unwatched", &un)
	if un.Count != 1 || un.Catalog != 4 || len(un.Items) != 1 || un.Items[0].ID != "m3" {
		t.Errorf("unwatched (everyone) = %+v, want only m3 of 4 (archived m4 excluded)", un)
	}
	rlJSON(t, db, "/api/v2/discover/unwatched?userId=a", &un)
	if un.Count != 2 || un.Catalog != 4 {
		t.Errorf("unwatched for Alice = %+v, want m2+m3", un)
	}
	var unE struct {
		Count, Catalog int
		Items          []struct{ ID string }
	}
	rlJSON(t, db, "/api/v2/discover/unwatched?libraryId=lib-e", &unE)
	if unE.Count != 0 || unE.Catalog != 0 || unE.Items == nil {
		t.Errorf("unwatched in empty library = %+v (items must be [] not null)", unE)
	}

	var pm struct {
		Totals struct{ Direct, Stream, Transcode int }
	}
	rlJSON(t, db, "/api/v2/playback/methods?from=2024-01-01&to=2024-02-01", &pm)
	if pm.Totals.Direct != 2 || pm.Totals.Stream != 3 || pm.Totals.Transcode != 1 {
		t.Errorf("methods = %+v (clicks must not count)", pm.Totals)
	}
}

func TestRealistic_Stats_HandSearch(t *testing.T) {
	db := seedHand(t)
	type res struct {
		Items []struct{ ID, Kind, Name string }
		Users []struct{ ID, Name string }
	}
	var r res
	rlJSON(t, db, "/api/v2/search?q=INCEP", &r)
	if len(r.Items) != 1 || r.Items[0].ID != "m1" {
		t.Errorf("search INCEP = %+v", r.Items)
	}
	rlJSON(t, db, "/api/v2/search?q=ali", &r)
	if len(r.Users) != 1 || r.Users[0].ID != "a" {
		t.Errorf("search ali users = %+v", r.Users)
	}
	for _, q := range []string{"%25", "_", "%5C"} {
		var wild res
		rlJSON(t, db, "/api/v2/search?q="+q, &wild)
		if len(wild.Items) != 0 || len(wild.Users) != 0 {
			t.Errorf("search q=%s matched %d items %d users, wildcard characters must be literal", q, len(wild.Items), len(wild.Users))
		}
	}
	rlJSON(t, db, "/api/v2/search?q=Deleted", &r)
	if len(r.Items) != 0 {
		t.Errorf("archived item found by search: %+v", r.Items)
	}
	if w := rlGet(t, db, "/api/v2/search?q="+strings.Repeat("a", 101)); w.Code != http.StatusBadRequest {
		t.Errorf("101-char query: %d", w.Code)
	}
}
