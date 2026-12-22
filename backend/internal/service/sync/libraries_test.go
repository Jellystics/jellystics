package sync

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
)

// A library an administrator hid from their home screen is absent from the user
// views but is still a virtual folder: it must not be archived, and the stored
// row keeps its id and metadata.
func TestSyncLibraries_UsesVirtualFolders(t *testing.T) {
	m := newMockJF(t)
	m.users = []jellyfin.User{{Id: "admin", Policy: jellyfin.UserPolicy{IsAdministrator: true}}}
	m.libraries = []jellyfin.Library{
		{ItemId: "aaaa", Name: "Movies", CollectionType: "movies"},
		{ItemId: "bbbb", Name: "Hidden shows", CollectionType: "tvshows"},
	}
	svc, db := newTestService(t, m)
	yes := "tag"
	for _, l := range []models.JFLibrary{
		{Id: "BBBB", Name: sp("Old name"), CollectionType: sp("tvshows"), ImageTagsPrimary: &yes, ServerId: sp("srv")},
		{Id: "gone", CollectionType: sp("movies")},
		{Id: "tv-view", CollectionType: sp("livetv")},
	} {
		if err := db.Create(&l).Error; err != nil {
			t.Fatal(err)
		}
	}

	if _, err := svc.SyncLibraries(context.Background()); err != nil {
		t.Fatalf("SyncLibraries: %v", err)
	}
	if got := archivedIds(t, db, "jf_libraries"); len(got) != 1 || got[0] != "gone" {
		t.Errorf("archived = %v, want [gone]", got)
	}
	var lib models.JFLibrary
	if err := db.Where(`"Id" = ?`, "BBBB").First(&lib).Error; err != nil {
		t.Fatal(err)
	}
	if deref(lib.Name) != "Hidden shows" || deref(lib.ServerId) != "srv" || deref(lib.ImageTagsPrimary) != "tag" {
		t.Errorf("stored library = %+v", lib)
	}
	var n int64
	db.Model(&models.JFLibrary{}).Count(&n)
	if n != 4 {
		t.Errorf("libraries = %d, want 4 (none re-created)", n)
	}
}

func TestSyncLibraries_EmptyAnswerArchivesNothing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, []jellyfin.VirtualFolder{})
	}))
	t.Cleanup(srv.Close)
	m := newMockJF(t)
	svc, db := newTestService(t, m)
	if err := db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, srv.URL).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.JFLibrary{Id: "kept"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.refreshClient(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SyncLibraries(context.Background()); err != nil {
		t.Fatalf("SyncLibraries: %v", err)
	}
	if got := archivedIds(t, db, "jf_libraries"); len(got) != 0 {
		t.Errorf("archived = %v, want none", got)
	}
}
