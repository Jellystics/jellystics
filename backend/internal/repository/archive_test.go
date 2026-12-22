package repository_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

// Over 65535 ids used to fail ("extended protocol limited to 65535 parameters").
func TestArchiveNotIn_HugeLibrary(t *testing.T) {
	db := testutil.NewDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	lib := "music"
	if err := repos.MusicTrack.Upsert(ctx, []models.JFMusicTrack{
		{Id: "7", LibraryId: &lib}, {Id: "gone", LibraryId: &lib},
	}); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 70_000)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	for name, err := range map[string]error{
		"tracks":    repos.MusicTrack.ArchiveNotIn(ctx, lib, ids),
		"artists":   repos.MusicArtist.ArchiveNotIn(ctx, lib, ids),
		"items":     repos.Item.ArchiveNotIn(ctx, lib, ids),
		"libraries": repos.Library.ArchiveNotIn(ctx, ids),
	} {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	var archived []string
	db.Table("jf_music_tracks").Where("archived").Pluck(`"Id"`, &archived)
	if len(archived) != 1 || archived[0] != "gone" {
		t.Errorf("archived = %v, want [gone]", archived)
	}
}
