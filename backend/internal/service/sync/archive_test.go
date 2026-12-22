package sync

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"gorm.io/gorm"
)

func seedRows(t *testing.T, db *gorm.DB, rows ...any) {
	t.Helper()
	for _, r := range rows {
		if err := db.Create(r).Error; err != nil {
			t.Fatal(err)
		}
	}
}

// The seasons and episodes of a removed series are archived with it.
func TestSyncTVLibrary_RemovedSeriesTakesItsContent(t *testing.T) {
	svc, db := newTestService(t, tvMock(t))
	seedTV(t, db)
	lib := "lib-tv"
	seedRows(t, db,
		&models.JFLibraryItem{Id: "series-gone", ParentId: &lib, Type: sp("Series")},
		&models.JFLibrarySeason{Id: "season-of-gone", SeriesId: sp("series-gone")},
		&models.JFLibraryEpisode{Id: "ep-of-gone", SeriesId: sp("series-gone")},
	)
	if err := svc.SyncTVLibrary(context.Background(), lib); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string][]string{
		"jf_library_items":    {"series-gone"},
		"jf_library_seasons":  {"season-gone", "season-of-gone"},
		"jf_library_episodes": {"ep-gone", "ep-of-gone"},
	} {
		if got := archivedIds(t, db, table); !reflect.DeepEqual(got, want) {
			t.Errorf("%s archived = %v, want %v", table, got, want)
		}
	}
}

// emptyLibraries seeds one row per content table in a movie, a TV and a music
// library.
func emptyLibraries(t *testing.T, db *gorm.DB) {
	movies, tv, music := "movies", "tv", "music"
	seedRows(t, db,
		&models.JFLibraryItem{Id: "movie", ParentId: &movies, Type: sp("Movie")},
		&models.JFLibraryItem{Id: "series", ParentId: &tv, Type: sp("Series")},
		&models.JFLibrarySeason{Id: "season", SeriesId: sp("series")},
		&models.JFLibraryEpisode{Id: "episode", SeriesId: sp("series")},
		&models.JFLibraryItem{Id: "album", ParentId: &music, Type: sp("MusicAlbum")},
		&models.JFMusicArtist{Id: "artist", LibraryId: &music},
		&models.JFMusicTrack{Id: "track", LibraryId: &music},
	)
}

var contentTables = []string{"jf_library_items", "jf_library_seasons", "jf_library_episodes", "jf_music_artists", "jf_music_tracks"}

func syncAll(svc *Service) []error {
	ctx := context.Background()
	return []error{svc.SyncMovieLibrary(ctx, "movies"), svc.SyncTVLibrary(ctx, "tv"), svc.SyncMusicLibrary(ctx, "music")}
}

// An emptied library archives its content after a successful, complete fetch;
// an error or a partial answer archives nothing.
func TestSync_EmptiedLibraries(t *testing.T) {
	answers := map[string]struct {
		status   int
		body     string
		archived int
	}{
		"complete and empty": {200, `{"Items":[],"TotalRecordCount":0}`, 7},
		"server error":       {500, ``, 0},
		"empty page":         {200, `{"Items":[],"TotalRecordCount":12}`, 0},
		"no item list":       {200, `{}`, 0},
	}
	for name, a := range answers {
		t.Run(name, func(t *testing.T) {
			svc, db := newTestService(t, newMockJF(t))
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(a.status)
				_, _ = w.Write([]byte(a.body))
			}))
			t.Cleanup(srv.Close)
			svc.jf = jellyfin.NewClient(srv.URL, "")
			emptyLibraries(t, db)

			errs := syncAll(svc)
			for i, err := range errs {
				if (err != nil) != (a.status != 200) {
					t.Errorf("sync %d: err = %v", i, err)
				}
			}
			total := 0
			for _, table := range contentTables {
				total += len(archivedIds(t, db, table))
			}
			if total != a.archived {
				t.Errorf("archived rows = %s, want %d", strconv.Itoa(total), a.archived)
			}
		})
	}
}
