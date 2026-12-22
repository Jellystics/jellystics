package pluginsync

import (
	"reflect"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
)

// Untracked users and libraries are left out of everything the plugin sends.
func TestRun_UntrackedUsersAndLibraries(t *testing.T) {
	f := newFakePlugin(t)
	play := func(id, user, item string) {
		p := moviePlay(id, t0, 60_000)
		p.UserId, p.ItemId = user, item
		f.putPlay(p)
	}
	play("tracked", "user-1", "movie-main")
	play("excluded-user", "user-2", "movie-main")
	play("excluded-library", "user-1", "movie-kids")
	f.set(func(f *fakePlugin) {
		at := jellyfin.FlexTime{Time: t0}
		f.userData = []jellyfin.JellysticsUserDataEvent{
			{Id: "d-ok", Kind: "played", At: at, UserId: sptr("user-1"), ItemId: sptr("movie-main"), Version: f.seq + 1},
			{Id: "d-lib", Kind: "played", At: at, UserId: sptr("user-1"), ItemId: sptr("movie-kids"), Version: f.seq + 2},
		}
		f.logins = []jellyfin.JellysticsLogin{
			{Id: "l-ok", At: at, UserId: sptr("user-1"), Success: true, Version: f.seq + 3},
			{Id: "l-user", At: at, UserId: sptr("user-2"), Success: true, Version: f.seq + 4},
		}
		f.seq += 4
	})
	s, db := newTestService(t, f)
	for _, row := range []any{
		&models.JFLibrary{Id: "main"}, &models.JFLibrary{Id: "kids"},
		&models.JFLibraryItem{Id: "movie-main", ParentId: sptr("main")},
		&models.JFLibraryItem{Id: "movie-kids", ParentId: sptr("kids")},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec(`UPDATE app_config SET settings = '{"ExcludedUsers":["user-2"],"ExcludedLibraries":["kids"]}' WHERE "ID" = 1`).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	ids := func(table string) []string {
		var out []string
		db.Table(table).Order(`"Id"`).Pluck(`"Id"`, &out)
		return out
	}
	for table, want := range map[string][]string{
		"jf_playback_activity": {"tracked"},
		"jf_user_data_events":  {"d-ok"},
		"jf_user_logins":       {"l-ok"},
	} {
		if got := ids(table); !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v, want %v", table, got, want)
		}
	}
}

// A play stored before the exclusion is still completed, never deleted.
func TestRun_StoredPlayIsStillCompleted(t *testing.T) {
	f := newFakePlugin(t)
	p := moviePlay("p1", t0, 60_000)
	p.State = "open"
	f.putPlay(p)
	s, db := newTestService(t, f)
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`UPDATE app_config SET settings = '{"ExcludedUsers":["user-1"]}' WHERE "ID" = 1`).Error; err != nil {
		t.Fatal(err)
	}
	f.putPlay(moviePlay("p1", t0, 90_000))
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	rows := plays(t, db)
	if len(rows) != 1 || *rows[0].PlaybackDuration != 90 || *rows[0].PluginOpen {
		t.Fatalf("plays = %+v", rows)
	}
}
