package sync

import (
	"context"
	"reflect"
	"strconv"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
)

func (d *driver) excludeLibraries(ids string) {
	d.t.Helper()
	if err := d.db.Exec(`UPDATE app_config SET settings = CAST(? AS jsonb) WHERE "ID" = 1`, `{"ExcludedLibraries":`+ids+`}`).Error; err != nil {
		d.t.Fatal(err)
	}
}

func (d *driver) seedLibraries() {
	seedRows(d.t, d.db,
		&models.JFLibrary{Id: "main"}, &models.JFLibrary{Id: "kids"},
		&models.JFLibraryItem{Id: "movie-main", ParentId: sp("main"), Type: sp("Movie")},
		&models.JFLibraryItem{Id: "movie-kids", ParentId: sp("kids"), Type: sp("Movie")},
		&models.JFLibraryItem{Id: "series-kids", ParentId: sp("kids"), Type: sp("Series")},
	)
}

func (d *driver) trackedItems() []string {
	var out []string
	d.db.Raw(`SELECT "ItemId" FROM jf_activity_watchdog ORDER BY 1`).Scan(&out)
	return out
}

// The "Untracked libraries" setting: nothing of them is tracked, whether the
// item is in the catalog, only its series is, or it is not synced yet.
func TestTracker_UntrackedLibraries(t *testing.T) {
	d := newDriver(t)
	d.seedLibraries()
	d.mock.libraries = []jellyfin.Library{{ItemId: "kids", CollectionType: "movies"}}
	d.mock.locations = map[string][]string{"kids": {"/media/kids"}}
	d.mock.items[""] = []jellyfin.Item{{Id: "movie-new", Path: sp("/media/kids/new.mkv")}}
	d.excludeLibraries(`["kids"]`)

	episode := movieSession("s3", "episode-new", "Ep", 60, false)
	episode.NowPlayingItem.Type, episode.NowPlayingItem.SeriesId = "Episode", sp("series-kids")
	sessions := []jellyfin.SessionInfo{
		movieSession("s1", "movie-main", "Main", 60, false),
		movieSession("s2", "movie-kids", "Kids", 60, false),
		episode,
		movieSession("s4", "movie-new", "New", 60, false),
	}
	d.tick(0, sessions...)
	if got := d.trackedItems(); !reflect.DeepEqual(got, []string{"movie-main"}) {
		t.Fatalf("tracked = %v, want [movie-main]", got)
	}
	d.tick(60)
	if rows := d.plays(); len(rows) != 1 || deref(rows[0].ItemId) != "movie-main" {
		t.Fatalf("plays = %+v", rows)
	}
}

// Excluding a library during a play drops it unrecorded, also when the session
// moves straight on to another item.
func TestTracker_LibraryExcludedDuringPlay(t *testing.T) {
	d := newDriver(t)
	d.seedLibraries()
	d.tick(0,
		movieSession("s1", "movie-kids", "Kids", 60, false),
		movieSession("s2", "movie-kids", "Kids", 60, false))
	d.excludeLibraries(`["kids"]`)
	d.tick(10, movieSession("s2", "movie-main", "Main", 1, false))
	if rows := d.plays(); len(rows) != 0 {
		t.Fatalf("plays = %+v, want none", rows)
	}
	if got := d.trackedItems(); !reflect.DeepEqual(got, []string{"movie-main"}) {
		t.Fatalf("tracked = %v", got)
	}
}

// Emptying a full path cache must not drop answers needed in the same poll.
func TestLookupLibraries_FullCacheKeepsAnswers(t *testing.T) {
	m := newMockJF(t)
	m.libraries = []jellyfin.Library{{ItemId: "kids", CollectionType: "movies"}}
	m.locations = map[string][]string{"kids": {"/media/kids"}}
	m.items[""] = []jellyfin.Item{{Id: "cached", Path: sp("/media/kids/c.mkv")}, {Id: "other", Path: sp("/elsewhere/o.mkv")}}
	svc, _ := newTestService(t, m)
	svc.pathLibraries = map[string]string{"cached": "kids"}
	for i := range libraryCacheSize {
		svc.pathLibraries[strconv.Itoa(i)] = ""
	}
	got, err := svc.lookupLibraries(context.Background(), []string{"cached", "other"})
	if err != nil {
		t.Fatal(err)
	}
	if got["cached"] != "kids" || got["other"] != "" {
		t.Errorf("answers = %v", got)
	}
}
