package handler_test

import (
	"fmt"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

func TestRealistic_Stats_BingeDefinitionEdges(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}, {Id: "b", Name: sp("Bob")}, {Id: "c", Name: sp("Cleo")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "s1", Name: sp("Show"), Type: sp("Series")}}).Error)
	var eps []models.JFLibraryEpisode
	for n := 1; n <= 4; n++ {
		id := fmt.Sprintf("e%d", n)
		eps = append(eps, models.JFLibraryEpisode{Id: id, EpisodeId: sp(id), Name: sp(id), SeriesId: sp("s1"), SeriesName: sp("Show"), ParentIndexNumber: ip(1), IndexNumber: ip(n), RunTimeTicks: i64(1500 * secTicks)})
	}
	rlMust(t, db.Create(&eps).Error)
	ep := func(id, user, name, item, at string, dur int64) models.JFPlaybackActivity {
		r := rlRow(id, user, name, item, "Episode", rlUTC(t, at), dur, 1500, "DirectPlay", "Web", "Chrome")
		r.NowPlayingItemId, r.SeriesName = sp("s1"), sp("Show")
		return r
	}
	rows := []models.JFPlaybackActivity{
		// Alice: the same episode three times + one click: only 1 distinct viewed episode.
		ep("a1", "a", "Alice", "e1", "2024-05-01T10:00:00Z", 1500),
		ep("a2", "a", "Alice", "e1", "2024-05-01T11:00:00Z", 1500),
		ep("a3", "a", "Alice", "e1", "2024-05-01T12:00:00Z", 1500),
		ep("a4", "a", "Alice", "e2", "2024-05-01T13:00:00Z", 10),
		ep("a5", "a", "Alice", "e3", "2024-05-01T14:00:00Z", 10),
		// Bob: e1 e2 at 23:30 / 23:50 Paris, e3 at 00:10 Paris the next day: no binge on either day.
		ep("b1", "b", "Bob", "e1", "2024-05-01T21:30:00Z", 1500),
		ep("b2", "b", "Bob", "e2", "2024-05-01T21:50:00Z", 1500),
		ep("b3", "b", "Bob", "e3", "2024-05-01T22:10:00Z", 1500),
		// Cleo: three distinct episodes within one local evening: one binge.
		ep("c1", "c", "Cleo", "e1", "2024-05-01T18:00:00Z", 1500),
		ep("c2", "c", "Cleo", "e2", "2024-05-01T18:30:00Z", 1500),
		ep("c3", "c", "Cleo", "e4", "2024-05-01T19:00:00Z", 1500),
	}
	rlMust(t, db.Create(&rows).Error)
	var got []struct {
		ID            string
		Binges, Users int
	}
	rlJSON(t, db, "/api/v2/insights/binges?from=2024-05-01&to=2024-05-04", &got)
	if len(got) != 1 || got[0].ID != "s1" || got[0].Binges != 1 || got[0].Users != 1 {
		t.Errorf("binges = %+v, want a single binge (Cleo): replays, clicks and midnight-spanning sittings do not count", got)
	}
	var rb, rc recapJSON
	rlJSON(t, db, "/api/v2/recap/b/2024-05", &rb)
	rlJSON(t, db, "/api/v2/recap/c/2024-05", &rc)
	if rb.Records.Binge != nil {
		t.Errorf("Bob recap binge = %+v, want none", rb.Records.Binge)
	}
	if rc.Records.Binge == nil || rc.Records.Binge.Episodes != 3 || rc.Records.Binge.Date != "2024-05-01" {
		t.Errorf("Cleo recap binge = %+v", rc.Records.Binge)
	}
	if rb.Records.LongestStreak != 2 { // May 1 (23:30 Paris) and May 2 (00:10 Paris)
		t.Errorf("Bob streak = %d, want 2", rb.Records.LongestStreak)
	}
}

func TestRealistic_Stats_ConcurrencyPeak(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	rlParis(t)
	rlMust(t, db.Create(&[]models.JFUser{{Id: "a", Name: sp("Alice")}, {Id: "b", Name: sp("Bob")}, {Id: "c", Name: sp("Cleo")}}).Error)
	rlMust(t, db.Create(&[]models.JFLibraryItem{{Id: "m1", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(7200 * secTicks)}}).Error)
	row := func(id, user, at string, dur int64) models.JFPlaybackActivity {
		return rlRow(id, user, user, "m1", "Movie", rlUTC(t, at), dur, 7200, "DirectPlay", "Web", "Chrome")
	}
	rlMust(t, db.Create(&[]models.JFPlaybackActivity{
		// May 1: three overlapping streams 20:00-21:00, 20:30-21:30, 20:45-21:15 (UTC) -> peak 3
		row("r1", "a", "2024-05-01T20:00:00Z", 3600),
		row("r2", "b", "2024-05-01T20:30:00Z", 3600),
		row("r3", "c", "2024-05-01T20:45:00Z", 1800),
		// May 2: back-to-back, never simultaneous -> peak 1
		row("r4", "a", "2024-05-02T10:00:00Z", 3600),
		row("r5", "b", "2024-05-02T11:00:00Z", 3600),
	}).Error)
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-05-01&to=2024-05-04", &o)
	var raw struct {
		ConcurrencyPeak []struct {
			Date string
			Peak int
		}
	}
	rlJSON(t, db, "/api/v2/overview?from=2024-05-01&to=2024-05-04", &raw)
	if len(raw.ConcurrencyPeak) != 3 || raw.ConcurrencyPeak[0].Peak != 3 || raw.ConcurrencyPeak[1].Peak != 1 || raw.ConcurrencyPeak[2].Peak != 0 {
		t.Errorf("concurrencyPeak = %+v, want 3 / 1 / 0", raw.ConcurrencyPeak)
	}
}

func TestRealistic_Stats_DiscoverAbandonedOnHandData(t *testing.T) {
	db := seedHand(t)
	// All 2024 plays are more than 60 days old. Bob stopped m1 at 50 % and m2 at
	// 50 %; he finished m4; Alice finished m1 and the whole series.
	var ab struct {
		Count int
		Items []struct {
			ID, Kind string
			User     struct{ ID string }
			Progress float64
		}
	}
	rlJSON(t, db, "/api/v2/discover/abandoned", &ab)
	got := map[string]float64{}
	for _, it := range ab.Items {
		got[it.User.ID+"/"+it.ID] = it.Progress
	}
	if len(ab.Items) != 2 || got["b/m1"] < 0.49 || got["b/m1"] > 0.51 || got["b/m2"] < 0.49 || got["b/m2"] > 0.51 {
		t.Errorf("abandoned = %v, want exactly Bob's m1 and m2 around 50 %%", got)
	}
	var onlyA struct{ Items []struct{ ID string } }
	rlJSON(t, db, "/api/v2/discover/abandoned?userId=a", &onlyA)
	if len(onlyA.Items) != 0 {
		t.Errorf("Alice has nothing abandoned, got %+v", onlyA.Items)
	}
}
