package handler_test

import (
	"reflect"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func excludeKidsAndBob(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.NewDB(t)
	for _, row := range []any{
		&models.JFLibrary{Id: "main"}, &models.JFLibrary{Id: "kids"},
		&models.JFLibraryItem{Id: "movie-main", ParentId: sp("main"), Type: sp("Movie")},
		&models.JFLibraryItem{Id: "movie-kids", ParentId: sp("kids"), Type: sp("Movie")},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec(`UPDATE app_config SET settings = '{"ExcludedUsers":["bob"],"ExcludedLibraries":["kids"]}' WHERE "ID" = 1`).Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func playedBy(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var out []string
	if err := db.Raw(`SELECT "UserId" || '/' || "ItemId" FROM jf_playback_activity ORDER BY 1`).Scan(&out).Error; err != nil {
		t.Fatal(err)
	}
	return out
}

func TestImportBackup_UntrackedUsersAndLibraries(t *testing.T) {
	db := excludeKidsAndBob(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/import", handler.NewTasksApiHandler(nil, repository.New(db), nil).ImportBackup)
	res := postTSV(t, r, "2026-01-01 10:00:00\talice\tmovie-main\tMovie\tA\tDirectPlay\tWeb\tTV\t600\n"+
		"2026-01-01 11:00:00\tbob\tmovie-main\tMovie\tA\tDirectPlay\tWeb\tTV\t600\n"+
		"2026-01-01 12:00:00\talice\tmovie-kids\tMovie\tK\tDirectPlay\tWeb\tTV\t600\n")
	if res["excluded"] != float64(2) || res["imported"] != float64(1) {
		t.Errorf("response = %v", res)
	}
	if got := playedBy(t, db); !reflect.DeepEqual(got, []string{"alice/movie-main"}) {
		t.Errorf("plays = %v", got)
	}
}

func TestPlaybackReportingMerge_UntrackedUsersAndLibraries(t *testing.T) {
	db := excludeKidsAndBob(t)
	repos := repository.New(db)
	row := func(id, user, item string) models.JFPluginData {
		d := int64(600)
		return models.JFPluginData{RowId: id, DateCreated: sp("2026-01-01 10:00:00"), UserId: sp(user), ItemId: sp(item), ItemType: sp("Movie"), PlayDuration: &d}
	}
	if err := repos.PluginData.Upsert(t.Context(), []models.JFPluginData{
		row("1", "alice", "movie-main"), row("2", "bob", "movie-main"), row("3", "alice", "movie-kids"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := repos.PluginData.MergeIntoPlaybackActivity(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := playedBy(t, db); !reflect.DeepEqual(got, []string{"alice/movie-main"}) {
		t.Errorf("plays = %v", got)
	}
}
