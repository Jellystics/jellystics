package handler_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const tsvHeader = "DateCreated\tUserId\tItemId\tItemType\tItemName\tMethod\tClient\tDevice\tPlayDuration\n"

func tsvRow(date, user, item, name string, dur int64) string {
	return fmt.Sprintf("%s\t%s\t%s\tMovie\t%s\tDirectPlay\tWeb\tChrome\t%d\n", date, user, item, name, dur)
}

func tsvEnv(t *testing.T) (*gorm.DB, *repository.Container, *gin.Engine) {
	t.Helper()
	t.Setenv("TZ", "UTC")
	db := testutil.NewDB(t)
	repos := repository.New(db)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/import", handler.NewTasksApiHandler(nil, repos, db).ImportBackup)
	return db, repos, r
}

func tableDigest(t *testing.T, db *gorm.DB) string {
	t.Helper()
	var d string
	if err := db.Raw(`SELECT COALESCE(md5(string_agg(to_jsonb(x)::text, '|' ORDER BY "Id")), '') FROM jf_playback_activity x`).Scan(&d).Error; err != nil {
		t.Fatal(err)
	}
	return d
}

func rowCount(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	db.Raw(`SELECT count(*) FROM jf_playback_activity`).Scan(&n)
	return n
}

// The same Playback Reporting export imported again (user clicks twice, or
// imports the monthly export that overlaps the previous one) never creates a
// duplicate and never changes the totals.
func TestRealistic_Import_TSVReplayAndOverlapAreIdempotent(t *testing.T) {
	db, _, r := tsvEnv(t)
	first := tsvHeader +
		tsvRow("2026-07-12 20:00:20", "u1", "i1", "Amélie 🎬", 5400) +
		tsvRow("2026-07-12 23:30:00", "u1", "i1", "Amélie 🎬", 600) + // same item, same day, other play
		tsvRow("2026-07-13 08:00:00", "u2", "i2", "千と千尋", 7200) +
		tsvRow("2026-07-14 08:00:00", "u2", "i3", "Négatif", -1_200_000) // int32 overflow of the plugin
	out := postTSV(t, r, first)
	if out["imported"] != 4.0 {
		t.Fatalf("first import = %v", out)
	}
	n1, d1 := rowCount(t, db), tableDigest(t, db)
	var secs int64
	db.Raw(`SELECT sum("PlaybackDuration") FROM jf_playback_activity`).Scan(&secs)
	if n1 != 4 || secs != 5400+600+7200 {
		t.Fatalf("rows %d secs %d", n1, secs)
	}
	var rep int64
	db.Raw(`SELECT count(*) FROM jf_playback_activity WHERE "DurationRepaired"`).Scan(&rep)
	if rep != 1 {
		t.Fatalf("repaired rows = %d, want 1 (the negative duration)", rep)
	}

	// Windows line endings + BOM, as exported by some tools; same content.
	crlf := "\xef\xbb\xbf" + strings.ReplaceAll(first, "\n", "\r\n")
	postTSV(t, r, crlf)
	if n, d := rowCount(t, db), tableDigest(t, db); n != n1 || d != d1 {
		t.Fatalf("replay changed data: rows %d -> %d, same digest %v", n1, n, d == d1)
	}

	// Overlapping export: 4 known + 2 new plays.
	superset := first + tsvRow("2026-07-15 21:00:00", "u1", "i4", "Nouveau", 3000) + tsvRow("2026-07-16 21:00:00", "u3", "i1", "Amélie 🎬", 100)
	postTSV(t, r, superset)
	if n := rowCount(t, db); n != 6 {
		t.Fatalf("rows after overlapping import = %d, want 6", n)
	}
	db.Raw(`SELECT sum("PlaybackDuration") FROM jf_playback_activity`).Scan(&secs)
	if secs != 5400+600+7200+3000+100 {
		t.Fatalf("secs = %d", secs)
	}
	db.Raw(`SELECT count(*) FROM jf_playback_activity WHERE "DurationRepaired"`).Scan(&rep)
	if rep != 1 {
		t.Fatalf("repaired flag lost or spread: %d", rep)
	}
}

// Overlong imported durations are repaired against the item runtime and the
// repair survives a re-import of the same file.
func TestRealistic_Import_TSVOverlongDurationRepairedAndStable(t *testing.T) {
	db, _, r := tsvEnv(t)
	db.Create(&models.JFLibraryItem{Id: "film", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(2 * 3600 * secTicks), Genres: datatypes.JSON("[]")})
	tsv := tsvHeader +
		tsvRow("2026-07-12 20:00:20", "u1", "film", "Film", 90_000) + // 25 h on a 2 h film
		tsvRow("2026-07-13 20:00:20", "u1", "film", "Film", 7000) // fine
	for i := 0; i < 3; i++ {
		postTSV(t, r, tsv)
		var got []struct {
			Id       string
			Dur      int64
			Repaired bool
			View     bool
		}
		db.Raw(`SELECT "Id" AS id, "PlaybackDuration" AS dur, "DurationRepaired" AS repaired, "IsView" AS view FROM jf_playback_activity ORDER BY "Id"`).Scan(&got)
		if len(got) != 2 {
			t.Fatalf("round %d: rows = %d", i, len(got))
		}
		if got[0].Dur != 7200 || !got[0].Repaired || !got[0].View {
			t.Fatalf("round %d: overlong row = %+v, want 7200 s repaired", i, got[0])
		}
		if got[1].Dur != 7000 || got[1].Repaired {
			t.Fatalf("round %d: normal row touched = %+v", i, got[1])
		}
	}
}

// TSV dates have no zone: they are server local time. A play the tracker
// recorded in UTC must be recognised as the same one (no double counting),
// also across a DST change.
func TestRealistic_Import_TSVLocalTimeVsTracker(t *testing.T) {
	for _, tc := range []struct {
		name, local string
		utc         time.Time
	}{
		{"winter", "2026-12-20 21:00:20", time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)},
		{"summer", "2026-07-12 21:00:20", time.Date(2026, 7, 12, 19, 0, 0, 0, time.UTC)},
		{"after-dst-end", "2026-10-25 20:00:20", time.Date(2026, 10, 25, 19, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TZ", "Europe/Paris")
			db := testutil.NewDB(t)
			repos := repository.New(db)
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.POST("/import", handler.NewTasksApiHandler(nil, repos, db).ImportBackup)
			end := tc.utc.Add(time.Hour)
			db.Create(&models.JFPlaybackActivity{Id: "tracked", UserId: sp("u1"), ItemId: sp("film"), NowPlayingItemId: sp("film"), MediaType: sp("Movie"),
				StartedAt: &tc.utc, EndedAt: &end, PlaybackDuration: i64(3600), IsView: true, Source: "watchdog"})
			out := postTSV(t, r, tsvHeader+tsvRow(tc.local, "u1", "film", "Film", 3590))
			if n := rowCount(t, db); n != 1 {
				t.Fatalf("rows = %d, want 1 (the tracked play); response %v", n, out)
			}
		})
	}
}

// The legacy Playback Reporting merge (rows read from the official plugin's
// database) can run on every sync: it must stay a no-op after the first time.
func TestRealistic_Import_PBRMergeReplayIdempotent(t *testing.T) {
	t.Setenv("TZ", "UTC")
	db := testutil.NewDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	db.Create(&models.JFLibraryItem{Id: "mov", Name: sp("Film"), Type: sp("Movie"), RunTimeTicks: i64(7200 * secTicks), Genres: datatypes.JSON("[]")})
	var rows []models.JFPluginData
	for i := 0; i < 8; i++ {
		d := int64(1000 + i)
		rows = append(rows, models.JFPluginData{RowId: fmt.Sprint(100 + i), ItemId: sp("mov"), UserId: sp("u1"), ItemType: sp("Movie"),
			PlayDuration: &d, DateCreated: sp(fmt.Sprintf("2026-01-%02d 20:00:20", 5+i))})
	}
	// Two genuinely different plays 10 minutes apart, and two logged with the very same second.
	d := int64(600)
	rows = append(rows,
		models.JFPluginData{RowId: "200", ItemId: sp("mov"), UserId: sp("u2"), ItemType: sp("Movie"), PlayDuration: &d, DateCreated: sp("2026-02-01 20:00:20")},
		models.JFPluginData{RowId: "201", ItemId: sp("mov"), UserId: sp("u2"), ItemType: sp("Movie"), PlayDuration: &d, DateCreated: sp("2026-02-01 20:10:20")},
	)
	if err := repos.PluginData.Upsert(ctx, rows); err != nil {
		t.Fatal(err)
	}
	if err := repos.PluginData.MergeIntoPlaybackActivity(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repos.Playback.BackfillTracking(ctx); err != nil {
		t.Fatal(err)
	}
	n1, d1 := rowCount(t, db), tableDigest(t, db)
	if n1 != 10 {
		t.Fatalf("rows = %d, want 10", n1)
	}
	for i := 0; i < 3; i++ {
		// the PBR plugin re-sends everything every time
		if err := repos.PluginData.Upsert(ctx, rows); err != nil {
			t.Fatal(err)
		}
		if err := repos.PluginData.MergeIntoPlaybackActivity(ctx); err != nil {
			t.Fatal(err)
		}
		if err := repos.Playback.BackfillTracking(ctx); err != nil {
			t.Fatal(err)
		}
		if n, d := rowCount(t, db), tableDigest(t, db); n != n1 || d != d1 {
			t.Fatalf("merge %d changed data: rows %d -> %d", i, n1, n)
		}
	}
}

// A Playback Reporting play first imported by Jellystics as TSV, then reported
// by the plugin's own PBR import (import-pbr): one row, the plugin one wins,
// and importing the old TSV again does not bring the play back twice.
func TestRealistic_Import_TSVThenPluginPBRNeverDoubles(t *testing.T) {
	db, repos, r := tsvEnv(t)
	ctx := context.Background()
	postTSV(t, r, tsvHeader+tsvRow("2026-07-12 20:00:20", "u1", "film", "Film", 5400))
	if n := rowCount(t, db); n != 1 {
		t.Fatalf("rows = %d", n)
	}
	start := time.Date(2026, 7, 12, 20, 0, 0, 0, time.UTC)
	end := start.Add(5400 * time.Second)
	pbr := models.JFPlaybackActivity{Id: "pbr-42", UserId: sp("u1"), ItemId: sp("film"), NowPlayingItemId: sp("film"), MediaType: sp("Movie"),
		PlaybackDuration: i64(5400), StartedAt: &start, EndedAt: &end, IsView: true, Source: "import-pbr", Imported: true}
	if _, err := repos.PluginSync.UpsertPlays(ctx, []models.JFPlaybackActivity{pbr}); err != nil {
		t.Fatal(err)
	}
	if n := rowCount(t, db); n != 1 {
		t.Fatalf("rows after plugin import = %d, want the TSV row replaced", n)
	}
	for i := 0; i < 2; i++ {
		postTSV(t, r, tsvHeader+tsvRow("2026-07-12 20:00:20", "u1", "film", "Film", 5400))
		if n := rowCount(t, db); n != 1 {
			t.Fatalf("re-import %d: rows = %d, want 1", i, n)
		}
	}
	var src string
	db.Raw(`SELECT source FROM jf_playback_activity`).Scan(&src)
	if src != "import-pbr" {
		t.Fatalf("remaining row source = %q, want import-pbr", src)
	}
}

// The tracker's accurate play beats the same play imported from a TSV, and the
// stats do not change when the TSV is imported before or after the tracker.
func TestRealistic_Import_TSVAfterAndBeforeTrackerSameTotals(t *testing.T) {
	for _, order := range []string{"tracker-first", "tsv-first"} {
		t.Run(order, func(t *testing.T) {
			db, repos, r := tsvEnv(t)
			start := time.Date(2026, 7, 12, 20, 0, 0, 0, time.UTC)
			end := start.Add(5390 * time.Second)
			tracked := models.JFPlaybackActivity{Id: "tracked", UserId: sp("u1"), ItemId: sp("film"), NowPlayingItemId: sp("film"), MediaType: sp("Movie"),
				StartedAt: &start, EndedAt: &end, PlaybackDuration: i64(5390), IsView: true, Source: "watchdog"}
			tsv := tsvHeader + tsvRow("2026-07-12 20:00:20", "u1", "film", "Film", 5400)
			if order == "tracker-first" {
				db.Create(&tracked)
				postTSV(t, r, tsv)
			} else {
				postTSV(t, r, tsv)
				// the tracker writes through the regular path (FilterTrackerPlays does not
				// know about imports): the same play must still end up counted once
				if err := repos.Playback.Upsert(context.Background(), []models.JFPlaybackActivity{tracked}); err != nil {
					t.Fatal(err)
				}
				postTSV(t, r, tsv)
			}
			var n, secs int64
			db.Raw(`SELECT count(*), COALESCE(sum("PlaybackDuration"),0) FROM jf_playback_activity`).Row().Scan(&n, &secs)
			if n != 1 || secs != 5390 {
				t.Fatalf("rows %d, seconds %d; want 1 row with the tracker's 5390 s", n, secs)
			}
		})
	}
}
