package handler_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func purgeEnv(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testutil.NewDB(t)
	h := handler.NewAdminApiHandler(repository.New(db), db)
	r := gin.New()
	r.POST("/item", h.PurgeItem)
	r.POST("/library", h.PurgeLibrary)
	r.POST("/libraryItems", h.PurgeLibraryItems)
	for _, q := range []string{
		`INSERT INTO jf_libraries ("Id","Name") VALUES ('lib','Mixed'), ('other','Other')`,
		`INSERT INTO jf_library_items ("Id","Name","ParentId","Type",archived) VALUES
		  ('movie','m','lib','Movie',false), ('oldmovie','o','lib','Movie',true), ('series','s','lib','Series',false),
		  ('oldseries','os','lib','Series',true), ('album','a','lib','MusicAlbum',false), ('keep','k','other','Movie',false)`,
		`INSERT INTO jf_library_seasons ("Id","SeriesId",archived) VALUES ('season','series',false), ('oldseason','oldseries',true)`,
		`INSERT INTO jf_library_episodes ("Id","SeriesId","SeasonId",archived) VALUES
		  ('ep','series','season',false), ('oldep','series','season',true), ('ep2','oldseries','oldseason',true)`,
		`INSERT INTO jf_music_tracks ("Id","LibraryId","AlbumId","Name") VALUES ('track','lib','album','t')`,
		`INSERT INTO jf_playback_activity ("Id","NowPlayingItemId","EpisodeId","SeasonId","ItemId") VALUES
		  ('movie',   'movie',     NULL,    NULL,        'movie'),
		  ('oldmovie','oldmovie',  NULL,    NULL,        'oldmovie'),
		  ('ep',      'series',    'ep',    'season',    'ep'),
		  ('oldep',   'series',    'oldep', 'season',    'oldep'),
		  ('ep2',     'oldseries', 'ep2',   'oldseason', 'ep2'),
		  ('track',   'album',     NULL,    NULL,        'track'),
		  ('loose',   NULL,        NULL,    NULL,        'track'),
		  ('keep',    'keep',      NULL,    NULL,        'keep')`,
	} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	return r, db
}

func ids(db *gorm.DB, table string) []string {
	var out []string
	db.Raw(`SELECT "Id" FROM ` + table + ` ORDER BY "Id"`).Scan(&out)
	return out
}

func expectIDs(t *testing.T, db *gorm.DB, table string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := ids(db, table); !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", table, got, want)
	}
}

func TestPurgeLibraryWithActivityDeletesEveryPlayOfTheLibrary(t *testing.T) {
	r, db := purgeEnv(t)
	if w := postJSON(t, r, "/library", `{"id":"lib","withActivity":true}`); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body)
	}
	expectIDs(t, db, "jf_playback_activity", "keep")
	expectIDs(t, db, "jf_library_items", "keep")
	expectIDs(t, db, "jf_libraries", "other")
}

func TestPurgeArchivedLibraryItemsWithActivity(t *testing.T) {
	r, db := purgeEnv(t)
	if w := postJSON(t, r, "/libraryItems", `{"id":"lib","withActivity":true}`); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body)
	}
	expectIDs(t, db, "jf_library_items", "movie", "series", "album", "keep")
	expectIDs(t, db, "jf_playback_activity", "movie", "ep", "track", "loose", "keep")
}

func TestPurgeItem_ArchivedSeriesAndEpisode(t *testing.T) {
	r, db := purgeEnv(t)
	if w := postJSON(t, r, "/item", `{"id":"oldseries","withActivity":true}`); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body)
	}
	expectIDs(t, db, "jf_library_items", "movie", "oldmovie", "series", "album", "keep")
	if w := postJSON(t, r, "/item", `{"id":"oldep","withActivity":true}`); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body)
	}
	expectIDs(t, db, "jf_library_episodes", "ep")
	expectIDs(t, db, "jf_playback_activity", "movie", "oldmovie", "ep", "track", "loose", "keep")
}

func TestPurge_FailureIsReportedAndRolledBack(t *testing.T) {
	r, db := purgeEnv(t)
	for _, q := range []string{
		`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'no'; END $$`,
		`CREATE TRIGGER refuse BEFORE DELETE ON jf_library_items FOR EACH ROW EXECUTE FUNCTION refuse()`,
	} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"/library", "/libraryItems", "/item"} {
		body := `{"id":"lib","withActivity":true}`
		if p == "/item" {
			body = `{"id":"oldseries","withActivity":true}`
		}
		if w := postJSON(t, r, p, body); w.Code != http.StatusInternalServerError {
			t.Errorf("%s: %d %s, want 500", p, w.Code, w.Body)
		}
	}
	expectIDs(t, db, "jf_library_episodes", "ep", "oldep", "ep2")
	expectIDs(t, db, "jf_playback_activity", "movie", "oldmovie", "ep", "oldep", "ep2", "track", "loose", "keep")
}
