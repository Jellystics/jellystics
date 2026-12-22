package handler_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

// An item gone from the catalog keeps the type the file gives it, and a line
// over 64 KB no longer cuts the import short.
func TestImportBackup_TypesAndLongLines(t *testing.T) {
	db := testutil.NewDB(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/import", handler.NewTasksApiHandler(nil, repository.New(db), nil).ImportBackup)
	line := func(item, itemType, name string) string {
		return "2026-01-01 10:00:00\tu1\t" + item + "\t" + itemType + "\t" + name + "\tDirectPlay\tWeb\tTV\t600\n"
	}
	res := postTSV(t, r, line("e", "Episode", "A")+line("a", "Audio", "B")+
		line("tv", "TvChannel", strings.Repeat("x", 100_000))+line("m", "Movie", "C"))
	if res["imported"] != float64(4) {
		t.Fatalf("response = %v", res)
	}
	var got []string
	if err := db.Raw(`SELECT "ItemId" || ':' || "MediaType" FROM jf_playback_activity ORDER BY 1`).Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	if want := []string{"a:Audio", "e:Episode", "m:Movie", "tv:Other"}; !reflect.DeepEqual(got, want) {
		t.Errorf("types = %v, want %v", got, want)
	}
}
