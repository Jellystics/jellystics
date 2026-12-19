package handler_test

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// A realistic quarter (2024-01-01 .. 2024-03-31, Europe/Paris, DST on Mar 31):
// 6 Jellyfin users (one renamed since the plays were logged, two sharing the
// same display name, one with unicode, one with SQL-ish characters) plus a
// "ghost" user that no longer exists in Jellyfin. Movies, two series, one
// album, an item deleted from the catalog (orphan) and an archived movie.
// Every expected figure is computed from the generated play list in plain Go
// (never from the code under test).
// ---------------------------------------------------------------------------

type rlPlay struct {
	id, user, uname, item, mt, lib, series string
	method, client, device                 string
	start                                  time.Time
	dur, runtime                           int64
	view                                   bool
	remote                                 *bool
	day                                    string // local YYYY-MM-DD (Go time zone database)
	wd, hour                               int    // Monday = 0, local hour
}

type rlExp struct {
	watch  int64
	views  int
	clicks int
	users  map[string]bool
}

type rlLCG uint64

func (r *rlLCG) n(k int) int {
	*r = *r*6364136223846793005 + 1442695040888963407
	return int((uint64(*r) >> 33) % uint64(k))
}

type rlBig struct {
	db    *gorm.DB
	plays []rlPlay
	loc   *time.Location
}

var rlUserNames = map[string]string{ // display name shown by the API
	"u1": "Alice", "u2": "Bob Renamed", "u3": "Zoë 日本語 🎬", "u4": "O'Brien; DROP TABLE x",
	"u5": "Sam", "u6": "Sam", "g7": "Ghost",
}

func (b *rlBig) sum(pred func(rlPlay) bool) rlExp {
	e := rlExp{users: map[string]bool{}}
	for _, p := range b.plays {
		if !pred(p) {
			continue
		}
		e.watch += p.dur
		e.clicks++
		if p.view {
			e.views++
		}
		e.users[p.user] = true
	}
	return e
}

func rlInDays(from, to string) func(rlPlay) bool {
	return func(p rlPlay) bool { return p.day >= from && p.day < to }
}

func rlAnd(fs ...func(rlPlay) bool) func(rlPlay) bool {
	return func(p rlPlay) bool {
		for _, f := range fs {
			if !f(p) {
				return false
			}
		}
		return true
	}
}

func rlAll(rlPlay) bool { return true }

func rlMediaType(t string) func(rlPlay) bool {
	return func(p rlPlay) bool { return p.mt == t }
}

func rlUser(u string) func(rlPlay) bool { return func(p rlPlay) bool { return p.user == u } }

func (e rlExp) check(t *testing.T, label string, got rlTotals) {
	t.Helper()
	if got.WatchSeconds != e.watch || got.Views != e.views || got.Clicks != e.clicks || got.ActiveUsers != len(e.users) {
		t.Errorf("%s: got %d s / %d views / %d clicks / %d users, want %d / %d / %d / %d",
			label, got.WatchSeconds, got.Views, got.Clicks, got.ActiveUsers, e.watch, e.views, e.clicks, len(e.users))
	}
}

func seedBig(t *testing.T) *rlBig {
	t.Helper()
	loc := rlParis(t)
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	b := &rlBig{db: db, loc: loc}

	rlMust(t, db.Create(&[]models.JFUser{
		{Id: "u1", Name: sp(rlUserNames["u1"])}, {Id: "u2", Name: sp(rlUserNames["u2"])},
		{Id: "u3", Name: sp(rlUserNames["u3"])}, {Id: "u4", Name: sp(rlUserNames["u4"])},
		{Id: "u5", Name: sp("Sam")}, {Id: "u6", Name: sp("Sam")},
	}).Error)
	rlMust(t, db.Create(&[]models.JFLibrary{
		{Id: "lib-m", Name: sp("Films"), CollectionType: sp("movies")},
		{Id: "lib-s", Name: sp("Séries"), CollectionType: sp("tvshows")},
		{Id: "lib-mu", Name: sp("Musique"), CollectionType: sp("music")},
		{Id: "lib-e", Name: sp("Vide"), CollectionType: sp("movies")},
		{Id: "lib-old", Name: sp("Ancienne"), CollectionType: sp("movies"), Archived: true},
	}).Error)
	movies := map[string]struct {
		name    string
		runtime int64
	}{
		"m1": {"Inception", 5400}, "m2": {"Heat", 6000}, "m3": {"Alien", 6600}, "m4": {"Amélie", 7200},
		"m5": {"Reserved Unwatched", 5700}, "m6": {"100% Wolf", 5000}, "m7": {"Wall_E", 5400}, "m9": {"Gone Movie", 5000},
	}
	var items []models.JFLibraryItem
	for id, m := range movies {
		items = append(items, models.JFLibraryItem{Id: id, Name: sp(m.name), Type: sp("Movie"), ParentId: sp("lib-m"),
			RunTimeTicks: i64(m.runtime * secTicks), Archived: id == "m9", DateCreated: sp("2023-06-01 10:00:00+00")})
	}
	items = append(items,
		models.JFLibraryItem{Id: "s1", Name: sp("Les Rivages"), Type: sp("Series"), ParentId: sp("lib-s"), DateCreated: sp("2023-07-01 10:00:00+00")},
		models.JFLibraryItem{Id: "s2", Name: sp("Nord"), Type: sp("Series"), ParentId: sp("lib-s"), DateCreated: sp("2023-07-02 10:00:00+00")},
		models.JFLibraryItem{Id: "al1", Name: sp("Blue Album"), Type: sp("MusicAlbum"), ParentId: sp("lib-mu"), ArtistId: sp("ar1"), AlbumArtist: sp("The Band")},
	)
	rlMust(t, db.Create(&items).Error)
	rlMust(t, db.Create(&[]models.JFLibrarySeason{
		{Id: "se-s1", Name: sp("Season 1"), IndexNumber: ip(1), SeriesId: sp("s1")},
		{Id: "se-s2", Name: sp("Season 1"), IndexNumber: ip(1), SeriesId: sp("s2")},
	}).Error)
	var eps []models.JFLibraryEpisode
	for _, s := range []string{"s1", "s2"} {
		for n := 1; n <= 4; n++ {
			id := fmt.Sprintf("%se%d", s, n)
			eps = append(eps, models.JFLibraryEpisode{Id: id, EpisodeId: sp(id), Name: sp("Episode " + id), SeriesId: sp(s), SeasonId: sp("se-" + s),
				SeriesName: sp(map[string]string{"s1": "Les Rivages", "s2": "Nord"}[s]), ParentIndexNumber: ip(1), IndexNumber: ip(n), RunTimeTicks: i64(1500 * secTicks)})
		}
	}
	rlMust(t, db.Create(&eps).Error)
	rlMust(t, db.Create(&[]models.JFMusicArtist{{Id: "ar1", Name: sp("The Band"), LibraryId: sp("lib-mu")}}).Error)
	var tracks []models.JFMusicTrack
	for n := 1; n <= 4; n++ {
		id := fmt.Sprintf("t%d", n)
		tracks = append(tracks, models.JFMusicTrack{Id: id, Name: sp("Track " + id), AlbumId: sp("al1"), AlbumName: sp("Blue Album"), ArtistId: sp("ar1"), LibraryId: sp("lib-mu"), IndexNumber: ip(n), RunTimeTicks: i64(200 * secTicks)})
	}
	rlMust(t, db.Create(&tracks).Error)

	yes, no := true, false
	remoteOf := map[string]*bool{"u1": &no, "u2": &no, "u3": &yes, "u4": &yes, "u5": &no, "u6": &yes, "g7": nil}
	users := []string{"u1", "u2", "u3", "u4", "u5", "u6", "g7"}
	playableMovies := []string{"m1", "m2", "m3", "m4", "m6", "m7"}
	methods := []string{"DirectPlay", "DirectPlay", "DirectPlay", "DirectStream", "Transcode"}
	clients := [][2]string{{"Jellyfin Web", "Chrome"}, {"Jellyfin Android", "Pixel 8"}, {"Jellyfin Roku", "Roku Ultra"}}

	seq := 0
	add := func(user, item, mt string, start time.Time, dur int64, method string) {
		seq++
		p := rlPlay{id: fmt.Sprintf("p%04d", seq), user: user, uname: rlUserNames[user], item: item, mt: mt, start: start, dur: dur, method: method, remote: remoteOf[user]}
		if p.uname == "Bob Renamed" {
			p.uname = "Bob" // the name logged at play time, before the rename
		}
		c := clients[int(user[len(user)-1])%3]
		p.client, p.device = c[0], c[1]
		switch mt {
		case "Movie":
			p.lib = "lib-m"
			if item == "gone" {
				p.lib = ""
				p.runtime = 4000
			} else {
				p.runtime = movies[item].runtime
			}
		case "Episode":
			p.lib, p.series, p.runtime = "lib-s", item[:2], 1500
		default:
			p.lib, p.runtime = "lib-mu", 200
		}
		if p.dur > p.runtime {
			p.dur = p.runtime
		}
		p.view = p.dur >= 30
		l := start.In(loc)
		p.day = l.Format("2006-01-02")
		p.wd, p.hour = (int(l.Weekday())+6)%7, l.Hour()
		b.plays = append(b.plays, p)
	}
	local := func(day time.Time, h, m int) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, loc)
	}

	r := rlLCG(20240101)
	first := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	for d := 0; d < 91; d++ {
		day := first.AddDate(0, 0, d)
		for _, u := range users {
			n := r.n(4)
			if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
				n++
			}
			for k := 0; k < n; k++ {
				hour, min := 8+r.n(15), r.n(60)
				start := local(day, hour, min)
				var item, mt string
				switch x := r.n(100); {
				case x < 45:
					item, mt = playableMovies[r.n(len(playableMovies))], "Movie"
				case x < 50:
					item, mt = "gone", "Movie"
				case x < 85:
					item, mt = fmt.Sprintf("s%de%d", 1+r.n(2), 1+r.n(4)), "Episode"
				case x < 88:
					item, mt = "m9", "Movie"
				default:
					item, mt = fmt.Sprintf("t%d", 1+r.n(4)), "Audio"
				}
				runtime := int64(200)
				switch mt {
				case "Episode":
					runtime = 1500
				case "Movie":
					runtime = 4000
					if item != "gone" {
						runtime = movies[item].runtime
					}
				}
				var dur int64
				switch x := r.n(10); {
				case x < 6:
					dur = runtime
				case x < 8:
					dur = runtime/3 + int64(r.n(60)) + 30
				default:
					dur = int64(5 + r.n(25)) // a click: < 30 s
				}
				add(u, item, mt, start, dur, methods[r.n(len(methods))])
			}
		}
	}
	// Deliberate binges (>= 3 distinct episodes of one series the same local day).
	for i, ep := range []string{"s1e1", "s1e2", "s1e3"} {
		add("u1", ep, "Episode", local(first.AddDate(0, 1, 9), 20, 30*i), 1500, "DirectPlay") // 2024-02-10
	}
	for i, ep := range []string{"s1e1", "s1e2", "s1e3", "s1e4"} {
		add("u3", ep, "Episode", local(first.AddDate(0, 1, 9), 14, 30*i), 1500, "DirectStream") // 2024-02-10
	}
	for i, ep := range []string{"s2e1", "s2e2", "s2e3"} {
		add("u3", ep, "Episode", local(first.AddDate(0, 2, 1), 14, 30*i), 1500, "Transcode") // 2024-03-02
	}
	// A rewatch: Bob sees the same movie three times in one evening.
	for i := 0; i < 3; i++ {
		add("u2", "m1", "Movie", local(first.AddDate(0, 0, 14), 19+i, 0), 5400, "DirectPlay")
	}
	// Day boundaries (UTC instants).
	add("u1", "m2", "Movie", rlUTC(t, "2023-12-31T23:30:00Z"), 6000, "DirectPlay") // Jan 1 00:30 Paris
	add("u1", "m3", "Movie", rlUTC(t, "2024-02-29T22:59:59Z"), 6000, "DirectPlay") // Feb 29 23:59:59 Paris
	add("u1", "m4", "Movie", rlUTC(t, "2024-02-29T23:00:00Z"), 6000, "DirectPlay") // Mar 1 00:00:00 Paris
	add("u2", "m2", "Movie", rlUTC(t, "2024-03-30T23:00:00Z"), 6000, "DirectPlay") // Mar 31 00:00 CET
	add("u2", "m3", "Movie", rlUTC(t, "2024-03-31T21:59:59Z"), 6000, "DirectPlay") // Mar 31 23:59:59 CEST
	add("u2", "m4", "Movie", rlUTC(t, "2024-03-31T22:00:00Z"), 6000, "DirectPlay") // Apr 1 00:00 CEST (outside Q1)
	add("u5", "m1", "Movie", rlUTC(t, "2024-03-31T00:30:00Z"), 29, "DirectPlay")   // click at 01:30 CET, day of the DST jump
	add("u5", "m1", "Movie", rlUTC(t, "2024-03-31T00:30:01Z"), 30, "DirectPlay")   // exactly 30 s: a view
	add("g7", "m3", "Movie", rlUTC(t, "2024-01-31T23:59:59Z"), 6000, "Transcode")  // Feb 1 00:59:59 Paris

	rows := make([]models.JFPlaybackActivity, len(b.plays))
	for i, p := range b.plays {
		row := rlRow(p.id, p.user, p.uname, p.item, p.mt, p.start, p.dur, p.runtime, p.method, p.client, p.device)
		row.IsRemote = p.remote
		if p.mt == "Episode" {
			row.NowPlayingItemId, row.SeriesName = sp(p.series), sp(map[string]string{"s1": "Les Rivages", "s2": "Nord"}[p.series])
		}
		if p.mt == "Audio" {
			row.NowPlayingItemId = sp("al1")
		}
		if p.item == "gone" {
			row.NowPlayingItemName = sp("Deleted Title")
		}
		if p.remote != nil && *p.remote {
			row.RemoteEndPoint = sp("203.0.113." + fmt.Sprint(1+i%5))
		}
		rows[i] = row
	}
	rlMust(t, db.CreateInBatches(&rows, 200).Error)
	return b
}

func TestRealistic_Stats_BigConsistency(t *testing.T) {
	if testing.Short() {
		t.Skip("large dataset")
	}
	b := seedBig(t)
	db := b.db
	const q1 = "from=2024-01-01&to=2024-04-01"
	all := b.sum(rlInDays("2024-01-01", "2024-04-01"))
	if all.views < 500 || all.clicks-all.views < 50 {
		t.Fatalf("generator produced a degenerate dataset: %+v", all)
	}

	t.Run("overview", func(t *testing.T) {
		var o rlOverview
		rlJSON(t, db, "/api/v2/overview?"+q1, &o)
		all.check(t, "overview Q1", o.Totals)
		if o.Bucket != "day" || len(o.Daily) != 91 {
			t.Fatalf("bucket %q, %d daily points, want day/91", o.Bucket, len(o.Daily))
		}
		var sw int64
		var sv, sc int
		for _, d := range o.Daily {
			e := b.sum(func(p rlPlay) bool { return p.day == d.Date })
			if d.WatchSeconds != e.watch || d.Views != e.views || d.Clicks != e.clicks {
				t.Errorf("daily %s = %d/%d/%d, want %d/%d/%d", d.Date, d.WatchSeconds, d.Views, d.Clicks, e.watch, e.views, e.clicks)
			}
			sw, sv, sc = sw+d.WatchSeconds, sv+d.Views, sc+d.Clicks
		}
		if sw != o.Totals.WatchSeconds || sv != o.Totals.Views || sc != o.Totals.Clicks {
			t.Errorf("sum of daily (%d/%d/%d) != totals %+v", sw, sv, sc, o.Totals)
		}
		for i, want := range []string{"2024-01-01", "2024-03-31"} {
			if got := o.Daily[[]int{0, 90}[i]].Date; got != want {
				t.Errorf("daily bounds: %s, want %s", got, want)
			}
		}
		// method split counts views only.
		var d, s, tr int
		for _, p := range b.plays {
			if p.view && p.day >= "2024-01-01" && p.day < "2024-04-01" {
				switch p.method {
				case "DirectPlay":
					d++
				case "DirectStream":
					s++
				default:
					tr++
				}
			}
		}
		if o.ByMethod.Direct != d || o.ByMethod.Stream != s || o.ByMethod.Transcode != tr {
			t.Errorf("byMethod = %+v, want %d/%d/%d", o.ByMethod, d, s, tr)
		}
		// Heatmap: Monday first, Paris wall clock.
		var grid [7][24]int
		for _, p := range b.plays {
			if p.view && p.day >= "2024-01-01" && p.day < "2024-04-01" {
				grid[p.wd][p.hour]++
			}
		}
		if len(o.WeekHour) != 7 {
			t.Fatalf("weekHour rows = %d", len(o.WeekHour))
		}
		for wd := 0; wd < 7; wd++ {
			for h := 0; h < 24; h++ {
				if o.WeekHour[wd][h] != grid[wd][h] {
					t.Errorf("weekHour[%d][%d] = %d, want %d", wd, h, o.WeekHour[wd][h], grid[wd][h])
				}
			}
		}
		// Top users: every user appears once with its own figures, even
		// duplicated display names.
		if len(o.TopUsers) != 7 {
			t.Fatalf("topUsers = %d, want 7 (two users are both called Sam)", len(o.TopUsers))
		}
		for _, u := range o.TopUsers {
			e := b.sum(rlAnd(rlInDays("2024-01-01", "2024-04-01"), rlUser(u.ID)))
			if u.WatchSeconds != e.watch || u.Views != e.views || u.Name != rlUserNames[u.ID] {
				t.Errorf("topUser %s = %+v, want %q %d s %d views", u.ID, u, rlUserNames[u.ID], e.watch, e.views)
			}
		}
	})

	t.Run("users", func(t *testing.T) {
		var users []rlUserRow
		rlJSON(t, db, "/api/v2/users?"+q1, &users)
		if len(users) != 7 {
			t.Fatalf("users = %d, want 6 + ghost", len(users))
		}
		var sw int64
		var sv int
		for _, u := range users {
			e := b.sum(rlAnd(rlInDays("2024-01-01", "2024-04-01"), rlUser(u.ID)))
			if u.WatchSeconds != e.watch || u.Views != e.views {
				t.Errorf("user %s = %d s / %d views, want %d / %d", u.ID, u.WatchSeconds, u.Views, e.watch, e.views)
			}
			if u.Name != rlUserNames[u.ID] {
				t.Errorf("user %s name %q, want %q", u.ID, u.Name, rlUserNames[u.ID])
			}
			sw, sv = sw+u.WatchSeconds, sv+u.Views
		}
		if sw != all.watch || sv != all.views {
			t.Errorf("sum over users %d/%d != overview %d/%d", sw, sv, all.watch, all.views)
		}
		for i := 1; i < len(users); i++ {
			if users[i].WatchSeconds > users[i-1].WatchSeconds {
				t.Errorf("users not sorted by watch time desc at %d", i)
			}
		}
		var one struct {
			Name   string
			Totals rlTotals
		}
		rlJSON(t, db, "/api/v2/users/u2?"+q1, &one)
		b.sum(rlAnd(rlInDays("2024-01-01", "2024-04-01"), rlUser("u2"))).check(t, "user detail u2", one.Totals)
		if one.Name != "Bob Renamed" {
			t.Errorf("renamed user shown as %q", one.Name)
		}
		var ghost struct{ Name string }
		rlJSON(t, db, "/api/v2/users/g7?"+q1, &ghost)
		if ghost.Name != "Ghost" {
			t.Errorf("deleted user name = %q, want the name logged at play time", ghost.Name)
		}
	})

	t.Run("libraries", func(t *testing.T) {
		var libs []rlLibRow
		rlJSON(t, db, "/api/v2/libraries?"+q1, &libs)
		if len(libs) != 4 {
			t.Fatalf("libraries = %+v, want Films Séries Musique Vide (archived one hidden)", libs)
		}
		var sw int64
		var sv int
		for _, l := range libs {
			e := b.sum(rlAnd(rlInDays("2024-01-01", "2024-04-01"), func(p rlPlay) bool { return p.lib == l.ID }))
			e.check(t, "library "+l.ID, l.Totals)
			sw, sv = sw+l.Totals.WatchSeconds, sv+l.Totals.Views
		}
		orphans := b.sum(rlAnd(rlInDays("2024-01-01", "2024-04-01"), func(p rlPlay) bool { return p.lib == "" }))
		if sw+orphans.watch != all.watch || sv+orphans.views != all.views {
			t.Errorf("libraries (%d s/%d) + uncatalogued plays (%d s/%d) != overview (%d s/%d)", sw, sv, orphans.watch, orphans.views, all.watch, all.views)
		}
		for _, l := range libs {
			if l.ID == "lib-m" && l.Items != 7 { // 8 movies minus archived m9
				t.Errorf("Films items = %d, want 7", l.Items)
			}
			if l.ID == "lib-s" && l.Items != 2 || l.ID == "lib-mu" && l.Items != 1 || l.ID == "lib-e" && l.Items != 0 {
				t.Errorf("%s items = %d", l.ID, l.Items)
			}
		}
	})

	t.Run("filters", func(t *testing.T) {
		for _, c := range []struct {
			qs   string
			pred func(rlPlay) bool
		}{
			{"type=movie", rlMediaType("Movie")},
			{"type=series", rlMediaType("Episode")},
			{"type=music", rlMediaType("Audio")},
			{"userId=u4", rlUser("u4")},
			{"userId=u5&type=movie", rlAnd(rlUser("u5"), rlMediaType("Movie"))},
			{"libraryId=lib-s", func(p rlPlay) bool { return p.lib == "lib-s" }},
			{"libraryId=lib-e", func(p rlPlay) bool { return p.lib == "lib-e" }},
			{"userId=g7", rlUser("g7")},
		} {
			var o rlOverview
			rlJSON(t, db, "/api/v2/overview?"+q1+"&"+c.qs, &o)
			b.sum(rlAnd(rlInDays("2024-01-01", "2024-04-01"), c.pred)).check(t, "overview "+c.qs, o.Totals)
		}
		// movie + series + music partition the whole.
		var parts rlTotals
		for _, ty := range []string{"movie", "series", "music"} {
			var o rlOverview
			rlJSON(t, db, "/api/v2/overview?"+q1+"&type="+ty, &o)
			parts.WatchSeconds += o.Totals.WatchSeconds
			parts.Views += o.Totals.Views
			parts.Clicks += o.Totals.Clicks
		}
		if parts.WatchSeconds != all.watch || parts.Views != all.views || parts.Clicks != all.clicks {
			t.Errorf("movie+series+music = %+v, overview = %d/%d/%d", parts, all.watch, all.views, all.clicks)
		}
	})

	t.Run("history_pagination", func(t *testing.T) {
		var first rlHistory
		rlJSON(t, db, "/api/v2/history?"+q1+"&pageSize=25", &first)
		if first.Total != all.clicks {
			t.Fatalf("history total = %d, want clicks %d", first.Total, all.clicks)
		}
		seen := map[string]bool{}
		var walked []string
		var watch int64
		views := 0
		pages := (all.clicks + 24) / 25
		for pg := 1; pg <= pages; pg++ {
			var h rlHistory
			rlJSON(t, db, fmt.Sprintf("/api/v2/history?%s&pageSize=25&page=%d", q1, pg), &h)
			if h.Total != all.clicks || h.Page != pg {
				t.Fatalf("page %d: total %d page %d", pg, h.Total, h.Page)
			}
			if pg < pages && len(h.Rows) != 25 {
				t.Fatalf("page %d has %d rows", pg, len(h.Rows))
			}
			for _, r := range h.Rows {
				if seen[r.ID] {
					t.Fatalf("row %s appears on two pages", r.ID)
				}
				seen[r.ID] = true
				walked = append(walked, r.ID)
				watch += r.WatchSeconds
				if r.IsView {
					views++
				}
			}
		}
		if len(seen) != all.clicks || watch != all.watch || views != all.views {
			t.Errorf("walk found %d rows %d s %d views, want %d/%d/%d", len(seen), watch, views, all.clicks, all.watch, all.views)
		}
		// Default order is newest first (ties broken deterministically).
		exp := append([]rlPlay(nil), b.plays...)
		exp = exp[:0]
		for _, p := range b.plays {
			if p.day >= "2024-01-01" && p.day < "2024-04-01" {
				exp = append(exp, p)
			}
		}
		sort.SliceStable(exp, func(i, j int) bool {
			if !exp[i].start.Equal(exp[j].start) {
				return exp[i].start.After(exp[j].start)
			}
			return exp[i].id > exp[j].id
		})
		for i := range exp {
			if walked[i] != exp[i].id {
				t.Fatalf("row %d = %s, want %s (newest first)", i, walked[i], exp[i].id)
			}
		}
		// Past the end: an empty page, same total, still a JSON array.
		var past rlHistory
		rlJSON(t, db, fmt.Sprintf("/api/v2/history?%s&pageSize=25&page=%d", q1, pages+5), &past)
		if past.Total != all.clicks || past.Rows == nil || len(past.Rows) != 0 {
			t.Errorf("page past the end: total %d rows %v", past.Total, past.Rows)
		}
		// Ascending by start.
		var asc rlHistory
		rlJSON(t, db, "/api/v2/history?"+q1+"&pageSize=10&desc=0", &asc)
		if len(asc.Rows) != 10 || asc.Rows[0].ID != exp[len(exp)-1].id {
			t.Errorf("desc=0 first row = %v, want %s", asc.Rows[0].ID, exp[len(exp)-1].id)
		}
		for i := 1; i < len(asc.Rows); i++ {
			if asc.Rows[i].StartedAt.Before(asc.Rows[i-1].StartedAt) {
				t.Errorf("desc=0 not ascending at %d", i)
			}
		}
		// Sorted by watch time, spread over several pages without loss.
		ids := map[string]bool{}
		var prev int64 = 1 << 62
		for pg := 1; pg <= 3; pg++ {
			var h rlHistory
			rlJSON(t, db, fmt.Sprintf("/api/v2/history?%s&pageSize=200&page=%d&sort=watchSeconds&desc=1", q1, pg), &h)
			for _, r := range h.Rows {
				if r.WatchSeconds > prev {
					t.Fatalf("sort=watchSeconds desc broken: %d after %d", r.WatchSeconds, prev)
				}
				prev = r.WatchSeconds
				if ids[r.ID] {
					t.Fatalf("duplicate %s across sorted pages", r.ID)
				}
				ids[r.ID] = true
			}
		}
		if len(ids) != min(600, all.clicks) {
			t.Errorf("sorted pages gave %d rows", len(ids))
		}
	})

	t.Run("history_filters", func(t *testing.T) {
		count := func(qs string) int {
			var h rlHistory
			rlJSON(t, db, "/api/v2/history?"+q1+"&pageSize=1&"+qs, &h)
			return h.Total
		}
		inQ1 := rlInDays("2024-01-01", "2024-04-01")
		want := func(pred func(rlPlay) bool) int { return b.sum(rlAnd(inQ1, pred)).clicks }
		lower := func(s string) func(rlPlay) bool { // item-name / user-name substring
			return func(p rlPlay) bool {
				return strings.Contains(strings.ToLower(p.uname), s) || strings.Contains(strings.ToLower(rlUserNames[p.user]), s)
			}
		}
		itemIs := func(ids ...string) func(rlPlay) bool {
			return func(p rlPlay) bool {
				for _, id := range ids {
					if p.item == id {
						return true
					}
				}
				return false
			}
		}
		for name, c := range map[string]struct {
			qs   string
			pred func(rlPlay) bool
		}{
			"views only":     {"views=1", func(p rlPlay) bool { return p.view }},
			"user":           {"userId=u3", rlUser("u3")},
			"method":         {"method=transcode", func(p rlPlay) bool { return p.method == "Transcode" }},
			"method direct":  {"method=direct", func(p rlPlay) bool { return p.method == "DirectPlay" }},
			"client":         {"client=" + url.QueryEscape("Jellyfin Android"), func(p rlPlay) bool { return p.client == "Jellyfin Android" }},
			"device":         {"device=Roku+Ultra", func(p rlPlay) bool { return p.device == "Roku Ultra" }},
			"series":         {"seriesId=s2", func(p rlPlay) bool { return p.series == "s2" }},
			"type":           {"type=music", rlMediaType("Audio")},
			"library":        {"libraryId=lib-mu", func(p rlPlay) bool { return p.lib == "lib-mu" }},
			"user and views": {"userId=u1&views=1", func(p rlPlay) bool { return p.user == "u1" && p.view }},
			"q renamed user": {"q=renamed", lower("renamed")},
			"q old name":     {"q=bob", lower("bob")},
			"q duplicate":    {"q=sam", lower("sam")},
			"q unicode":      {"q=" + url.QueryEscape("日本語"), lower("日本語")},
			"q unicode case": {"q=" + url.QueryEscape("ZOË"), lower("zoë")},
			"q apostrophe":   {"q=" + url.QueryEscape("O'Brien"), lower("o'brien")},
			"q percent":      {"q=" + url.QueryEscape("100%"), itemIs("m6")},
			"q lone percent": {"q=%25", itemIs("m6")},
			"q underscore":   {"q=_", itemIs("m7")},
			"q item":         {"q=wall_e", itemIs("m7")},
			"q accent":       {"q=" + url.QueryEscape("amélie"), itemIs("m4")},
		} {
			if got, w := count(c.qs), want(c.pred); got != w {
				t.Errorf("history %s (%s): total %d, want %d", name, c.qs, got, w)
			}
		}
		// The renamed user is displayed under the current name on every row.
		var h rlHistory
		rlJSON(t, db, "/api/v2/history?"+q1+"&userId=u2&pageSize=200", &h)
		for _, r := range h.Rows {
			if r.User.Name != "Bob Renamed" {
				t.Fatalf("history row shows %q for u2, want the current Jellyfin name", r.User.Name)
			}
		}
		// Identical display names do not merge users.
		rlJSON(t, db, "/api/v2/history?"+q1+"&userId=u5&pageSize=200", &h)
		if h.Total != b.sum(rlAnd(inQ1, rlUser("u5"))).clicks {
			t.Errorf("u5 history total = %d", h.Total)
		}
	})

	t.Run("calendar_and_boundaries", func(t *testing.T) {
		for _, month := range []string{"2024-01", "2024-02", "2024-03"} {
			var cal []struct {
				Date         string
				Views        int
				WatchSeconds int64
			}
			rlJSON(t, db, "/api/v2/history/calendar?month="+month, &cal)
			want := map[string]int{"2024-01": 31, "2024-02": 29, "2024-03": 31}[month]
			if len(cal) != want {
				t.Fatalf("%s: %d days, want %d", month, len(cal), want)
			}
			for _, d := range cal {
				e := b.sum(func(p rlPlay) bool { return p.day == d.Date })
				if d.Views != e.views || d.WatchSeconds != e.watch {
					t.Errorf("calendar %s = %d views %d s, want %d / %d", d.Date, d.Views, d.WatchSeconds, e.views, e.watch)
				}
			}
		}
		// The leap day, the DST day and the first day of the year, alone.
		for _, c := range [][2]string{
			{"2024-02-29", "2024-03-01"}, {"2024-03-31", "2024-04-01"}, {"2024-01-01", "2024-01-02"},
			{"2024-03-30", "2024-04-01"}, {"2024-02-28", "2024-03-02"},
		} {
			var o rlOverview
			rlJSON(t, db, "/api/v2/overview?from="+c[0]+"&to="+c[1], &o)
			b.sum(rlInDays(c[0], c[1])).check(t, "overview "+c[0]+".."+c[1], o.Totals)
		}
		// Exclusive `to`: the 00:00:00 Paris play of Mar 1 is not in "..Mar 1".
		var h rlHistory
		rlJSON(t, db, "/api/v2/history?from=2024-02-29&to=2024-03-01&pageSize=200", &h)
		for _, r := range h.Rows {
			if r.ID != "" && r.StartedAt.In(b.loc).Format("2006-01-02") != "2024-02-29" {
				t.Errorf("row %s started %v is outside Feb 29 Paris", r.ID, r.StartedAt)
			}
		}
	})

	t.Run("compare", func(t *testing.T) {
		for _, c := range []struct{ from, to, pFrom string }{
			{"2024-03-25", "2024-04-01", "2024-03-18"}, // across the DST jump
			{"2024-03-01", "2024-03-08", "2024-02-23"}, // previous holds the leap day
			{"2024-01-01", "2024-01-08", "2023-12-25"}, // previous is before the data
			{"2024-02-01", "2024-03-01", "2024-01-03"}, // 29 days
			{"2024-03-31", "2024-04-01", "2024-03-30"}, // one day
		} {
			var o rlOverview
			rlJSON(t, db, fmt.Sprintf("/api/v2/overview?from=%s&to=%s&compare=1", c.from, c.to), &o)
			b.sum(rlInDays(c.from, c.to)).check(t, "current "+c.from, o.Totals)
			if o.Previous == nil {
				t.Fatalf("%s: no previous", c.from)
			}
			b.sum(rlInDays(c.pFrom, c.from)).check(t, "previous of "+c.from, *o.Previous)
			if len(o.PreviousDaily) != len(o.Daily) {
				t.Errorf("%s: previousDaily has %d points, daily %d", c.from, len(o.PreviousDaily), len(o.Daily))
			}
			if len(o.PreviousDaily) > 0 && o.PreviousDaily[0].Date != c.pFrom {
				t.Errorf("%s: previousDaily starts %s, want %s", c.from, o.PreviousDaily[0].Date, c.pFrom)
			}
			// the same through the users and library endpoints.
			var users []rlUserRow
			rlJSON(t, db, fmt.Sprintf("/api/v2/users?from=%s&to=%s&compare=1", c.from, c.to), &users)
			var sv int
			for _, u := range users {
				sv += u.Views
			}
			if sv != o.Totals.Views {
				t.Errorf("%s: users views %d != overview %d", c.from, sv, o.Totals.Views)
			}
		}
	})

	t.Run("recap", func(t *testing.T) {
		months := []struct{ key, from, to string }{{"2024-01", "2024-01-01", "2024-02-01"}, {"2024-02", "2024-02-01", "2024-03-01"}, {"2024-03", "2024-03-01", "2024-04-01"}, {"2024-04", "2024-04-01", "2024-05-01"}}
		for _, u := range []string{"u1", "u2", "u3", "u4", "u5", "u6", "g7"} {
			var sumViews int
			var sumWatch int64
			for _, m := range months {
				var r recapJSON
				rlJSON(t, db, "/api/v2/recap/"+u+"/"+m.key, &r)
				e := b.sum(rlAnd(rlInDays(m.from, m.to), rlUser(u)))
				days := map[string]bool{}
				for _, p := range b.plays {
					if p.user == u && p.view && p.day >= m.from && p.day < m.to {
						days[p.day] = true
					}
				}
				if r.Totals.Views != e.views || r.Totals.WatchSeconds != e.watch || r.Totals.ActiveDays != len(days) {
					t.Errorf("recap %s %s = %+v, want %d s / %d views / %d days", u, m.key, r.Totals, e.watch, e.views, len(days))
				}
				sumViews += r.Totals.Views
				sumWatch += r.Totals.WatchSeconds
			}
			var y recapJSON
			rlJSON(t, db, "/api/v2/recap/"+u+"/2024", &y)
			if y.Totals.Views != sumViews || y.Totals.WatchSeconds != sumWatch {
				t.Errorf("recap %s year %+v != months %d/%d", u, y.Totals, sumViews, sumWatch)
			}
		}
	})

	t.Run("binges", func(t *testing.T) {
		type k struct{ user, series, day string }
		eps := map[k]map[string]bool{}
		for _, p := range b.plays {
			if p.mt == "Episode" && p.view && p.day >= "2024-01-01" && p.day < "2024-04-01" {
				key := k{p.user, p.series, p.day}
				if eps[key] == nil {
					eps[key] = map[string]bool{}
				}
				eps[key][p.item] = true
			}
		}
		binges, who := map[string]int{}, map[string]map[string]bool{}
		for key, set := range eps {
			if len(set) >= 3 {
				binges[key.series]++
				if who[key.series] == nil {
					who[key.series] = map[string]bool{}
				}
				who[key.series][key.user] = true
			}
		}
		if binges["s1"] < 2 || binges["s2"] < 1 {
			t.Fatalf("expected binges missing from the generator: %v", binges)
		}
		var got []struct {
			ID            string
			Binges, Users int
		}
		rlJSON(t, db, "/api/v2/insights/binges?"+q1, &got)
		if len(got) != len(binges) {
			t.Fatalf("binges = %+v, want %v", got, binges)
		}
		for _, g := range got {
			if g.Binges != binges[g.ID] || g.Users != len(who[g.ID]) {
				t.Errorf("binges %s = %d/%d, want %d/%d", g.ID, g.Binges, g.Users, binges[g.ID], len(who[g.ID]))
			}
		}
	})

	t.Run("network_and_methods", func(t *testing.T) {
		var n struct{ Captured, Local, Remote, Unknown int }
		rlJSON(t, db, "/api/v2/playback/network?"+q1, &n)
		var l, r, u int
		for _, p := range b.plays {
			if p.view && p.day >= "2024-01-01" && p.day < "2024-04-01" {
				switch {
				case p.remote == nil:
					u++
				case *p.remote:
					r++
				default:
					l++
				}
			}
		}
		if n.Local != l || n.Remote != r || n.Unknown != u || n.Local+n.Remote+n.Unknown != all.views {
			t.Errorf("network = %+v, want local %d remote %d unknown %d (views %d)", n, l, r, u, all.views)
		}
		var m struct {
			Totals struct{ Direct, Stream, Transcode int }
			Daily  []struct {
				Date                      string
				Direct, Stream, Transcode int
			}
		}
		rlJSON(t, db, "/api/v2/playback/methods?"+q1, &m)
		if m.Totals.Direct+m.Totals.Stream+m.Totals.Transcode != all.views || len(m.Daily) != 91 {
			t.Errorf("methods totals %+v daily %d vs %d views", m.Totals, len(m.Daily), all.views)
		}
	})

	t.Run("discover", func(t *testing.T) {
		var un struct {
			Count, Catalog int
			Items          []struct{ ID string }
		}
		rlJSON(t, db, "/api/v2/discover/unwatched", &un)
		// Never-viewed titles among movies + series: only the reserved m5.
		if un.Count != 1 || un.Catalog != 9 || len(un.Items) != 1 || un.Items[0].ID != "m5" {
			t.Errorf("unwatched = %+v, want only m5 of 9 titles (7 movies + 2 series)", un)
		}
		rlJSON(t, db, "/api/v2/discover/unwatched?libraryId=lib-e", &un)
		if un.Count != 0 || un.Catalog != 0 {
			t.Errorf("unwatched in the empty library = %+v", un)
		}
	})

	t.Run("search", func(t *testing.T) {
		var r struct {
			Items []struct{ ID, Kind string }
			Users []struct{ ID, Name string }
		}
		rlJSON(t, db, "/api/v2/search?q=sam", &r)
		if len(r.Users) != 2 {
			t.Errorf("search sam users = %+v, want both users called Sam", r.Users)
		}
		rlJSON(t, db, "/api/v2/search?q="+url.QueryEscape("日本"), &r)
		if len(r.Users) != 1 || r.Users[0].ID != "u3" {
			t.Errorf("unicode user search = %+v", r.Users)
		}
		rlJSON(t, db, "/api/v2/search?q=%25", &r)
		if len(r.Items) != 1 || r.Items[0].ID != "m6" || len(r.Users) != 0 {
			t.Errorf("search %% = %+v / %+v, want only the title containing a literal %%", r.Items, r.Users)
		}
		rlJSON(t, db, "/api/v2/search?q=Gone", &r)
		if len(r.Items) != 0 {
			t.Errorf("archived movie returned by search: %+v", r.Items)
		}
	})
}
