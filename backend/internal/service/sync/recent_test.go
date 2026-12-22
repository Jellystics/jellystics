package sync

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
)

// Items/Latest groups new episodes into their series and new tracks into their
// album: the partial sync reads the newest items of each type instead.
func TestSyncRecentlyAdded_StoresEpisodesAndTracks(t *testing.T) {
	m := newMockJF(t)
	m.users = []jellyfin.User{{Id: "admin", Policy: jellyfin.UserPolicy{IsAdministrator: true}}}
	m.libraries = []jellyfin.Library{
		{ItemId: "tv", Name: "Shows", CollectionType: "tvshows"},
		{ItemId: "mu", Name: "Music", CollectionType: "music"},
	}
	m.items["Series"] = []jellyfin.Item{{Id: "series", Name: "Lost", Type: "Series"}}
	m.items["Season"] = []jellyfin.Item{{Id: "season", Type: "Season", SeriesId: sp("series")}}
	m.items["Episode"] = []jellyfin.Item{
		{Id: "e1", Type: "Episode", SeriesId: sp("series")},
		{Id: "e2", Type: "Episode", SeriesId: sp("series")},
	}
	m.items["MusicAlbum"] = []jellyfin.Item{{Id: "album", Type: "MusicAlbum"}}
	m.items["Audio"] = []jellyfin.Item{{Id: "track", Type: "Audio", AlbumId: sp("album")}}
	svc, db := newTestService(t, m)

	if err := svc.SyncRecentlyAdded(context.Background()); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int64{"jf_library_episodes": 2, "jf_library_seasons": 1, "jf_music_tracks": 1, "jf_library_items": 2} {
		var n int64
		db.Table(table).Count(&n)
		if n != want {
			t.Errorf("%s rows = %d, want %d", table, n, want)
		}
	}
}

// Fetching one item must not move it to its physical folder.
func TestFetchItem_KeepsTheLibrary(t *testing.T) {
	lib := "lib-movies"
	items := map[string]jellyfin.Item{
		"known": {Id: "known", Name: "Known", Type: "Movie", ParentId: sp("folder-1"), Path: sp("/media/movies/Known/k.mkv")},
		"new":   {Id: "new", Name: "New", Type: "Movie", ParentId: sp("folder-2"), Path: sp("/media/movies/New/n.mkv")},
		"song":  {Id: "song", Name: "Song", Type: "Audio", ParentId: sp("folder-3"), Path: sp("/media/music/a/s.flac")},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/Library/VirtualFolders" {
			writeJSON(w, []jellyfin.VirtualFolder{
				{ItemId: lib, Locations: []string{"/media/movies"}},
				{ItemId: "lib-music", Locations: []string{"/media/music"}},
			})
			return
		}
		it := items[r.URL.Query().Get("Ids")]
		writeJSON(w, jellyfin.ItemsResponse{Items: []jellyfin.Item{it}, TotalRecordCount: 1})
	}))
	t.Cleanup(srv.Close)
	svc, db := newTestService(t, newMockJF(t))
	if err := db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, srv.URL).Error; err != nil {
		t.Fatal(err)
	}
	seedRows(t, db,
		&models.JFLibrary{Id: lib}, &models.JFLibrary{Id: "lib-music"},
		&models.JFLibraryItem{Id: "known", ParentId: &lib, Type: sp("Movie")},
	)

	for id := range items {
		if _, err := svc.FetchItem(context.Background(), id); err != nil {
			t.Fatalf("FetchItem(%s): %v", id, err)
		}
	}
	for _, id := range []string{"known", "new"} {
		var it models.JFLibraryItem
		if err := db.Where(`"Id" = ?`, id).First(&it).Error; err != nil {
			t.Fatal(err)
		}
		if deref(it.ParentId) != lib {
			t.Errorf("%s ParentId = %q, want %q", id, deref(it.ParentId), lib)
		}
	}
	var track models.JFMusicTrack
	if err := db.Where(`"Id" = ?`, "song").First(&track).Error; err != nil {
		t.Fatalf("track not stored as a track: %v", err)
	}
	if deref(track.LibraryId) != "lib-music" {
		t.Errorf("track LibraryId = %q", deref(track.LibraryId))
	}
}
