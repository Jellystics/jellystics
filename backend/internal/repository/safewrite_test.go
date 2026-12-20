package repository_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// helpers

func sp(s string) *string { return &s }
func ip(v int64) *int64   { return &v }

// play builds a plugin-like play: dur seconds watched.
func play(id string, dur int64) models.JFPlaybackActivity {
	start := time.Date(2026, 11, 20, 20, 0, 0, 0, time.UTC)
	end := start.Add(time.Duration(dur) * time.Second)
	return models.JFPlaybackActivity{
		Id: id, UserId: sp("u1"), ItemId: sp("i1"), NowPlayingItemName: sp("Movie"), MediaType: sp("Movie"),
		PlaybackDuration: ip(dur), StartedAt: &start, EndedAt: &end, Source: "jellystics-plugin",
	}
}

// poisoned is a row Postgres rejects whatever the sanitising: broken JSON in
// a jsonb column.
func poisoned(id string) models.JFPlaybackActivity {
	p := play(id, 60)
	p.MediaStreams = datatypes.JSON(`{this is not json`)
	return p
}

func count(t *testing.T, db *gorm.DB, where string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&models.JFPlaybackActivity{}).Where(where, args...).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func sumDur(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	if err := db.Raw(`SELECT COALESCE(SUM("PlaybackDuration"),0) FROM jf_playback_activity`).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func digest(t *testing.T, db *gorm.DB) string {
	t.Helper()
	var d string
	if err := db.Raw(`SELECT COALESCE(md5(string_agg(to_jsonb(a)::text, '|' ORDER BY "Id")), '') FROM jf_playback_activity a`).Scan(&d).Error; err != nil {
		t.Fatal(err)
	}
	return d
}

// captureLog collects the standard logger output during the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

// ---------------------------------------------------------------------------
// duplicated keys inside one batch

func TestWrite_Playback_DuplicateIdsLastWins(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	// double, triple and distinct contents: the last version of each id wins.
	err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{
		play("a", 10), play("b", 20), play("a", 30), play("c", 40), play("a", 50), play("b", 25),
	})
	if err != nil {
		t.Fatalf("duplicated ids must not fail the batch: %v", err)
	}
	want := map[string]int64{"a": 50, "b": 25, "c": 40}
	if n := count(t, db, "true"); n != 3 {
		t.Fatalf("rows = %d, want 3", n)
	}
	for id, d := range want {
		var got int64
		db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = ?`, id).Scan(&got)
		if got != d {
			t.Errorf("%s duration = %d, want %d (last version)", id, got, d)
		}
	}
	if s := sumDur(t, db); s != 115 {
		t.Errorf("total = %d, want 115", s)
	}
}

// The same ids sent again in a later batch update the rows (no duplicate).
func TestWrite_Playback_DuplicatesAcrossTwoBatches(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("a", 10), play("b", 20)}); err != nil {
		t.Fatal(err)
	}
	if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("b", 22), play("b", 24), play("c", 30)}); err != nil {
		t.Fatal(err)
	}
	if n, s := count(t, db, "true"), sumDur(t, db); n != 3 || s != 10+24+30 {
		t.Fatalf("rows = %d, total = %d; want 3 rows, 64 s", n, s)
	}
}

func TestWrite_Watchdog_DuplicateIdsLastWins(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	mk := func(id string, ms int64) models.JFActivityWatchdog {
		return models.JFActivityWatchdog{Id: id, WatchedMs: ms, UserId: sp("u")}
	}
	if err := repos.Watchdog.Upsert(context.Background(), []models.JFActivityWatchdog{mk("s1", 1000), mk("s1", 2000), mk("s1", 3000), mk("s2", 5)}); err != nil {
		t.Fatalf("duplicated watchdog id: %v", err)
	}
	var rows []models.JFActivityWatchdog
	db.Order(`"Id"`).Find(&rows)
	if len(rows) != 2 || rows[0].WatchedMs != 3000 || rows[1].WatchedMs != 5 {
		t.Fatalf("rows = %+v", rows)
	}
}

// A duplicated entity in a Jellyfin answer (users, libraries, items, seasons,
// episodes, artists, tracks, item infos, plugin data, events, logins) never
// blocks the sync.
func TestWrite_AllUpserts_DuplicateKeysDoNotFail(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	steps := []struct {
		name string
		fn   func() error
	}{
		{"users", func() error {
			return repos.User.Upsert(ctx, []models.JFUser{{Id: "u", Name: sp("a")}, {Id: "u", Name: sp("b")}})
		}},
		{"libraries", func() error {
			return repos.Library.Upsert(ctx, []models.JFLibrary{{Id: "l", Name: sp("a")}, {Id: "l", Name: sp("b")}})
		}},
		{"items", func() error {
			return repos.Item.Upsert(ctx, []models.JFLibraryItem{{Id: "i", Name: sp("a"), Genres: datatypes.JSON("[]")}, {Id: "i", Name: sp("b"), Genres: datatypes.JSON("[]")}})
		}},
		{"seasons", func() error {
			return repos.Season.Upsert(ctx, []models.JFLibrarySeason{{Id: "s", Name: sp("a")}, {Id: "s", Name: sp("b")}})
		}},
		{"episodes", func() error {
			return repos.Episode.Upsert(ctx, []models.JFLibraryEpisode{{Id: "e", Name: sp("a")}, {Id: "e", Name: sp("b")}})
		}},
		{"artists", func() error {
			return repos.MusicArtist.Upsert(ctx, []models.JFMusicArtist{{Id: "ar", Name: sp("a"), Genres: datatypes.JSON("[]")}, {Id: "ar", Name: sp("b"), Genres: datatypes.JSON("[]")}})
		}},
		{"tracks", func() error {
			return repos.MusicTrack.Upsert(ctx, []models.JFMusicTrack{{Id: "t", Name: sp("a"), Genres: datatypes.JSON("[]")}, {Id: "t", Name: sp("b"), Genres: datatypes.JSON("[]")}})
		}},
		{"item infos", func() error {
			return repos.ItemInfo.Upsert(ctx, []models.JFItemInfo{{Id: "ii", Name: sp("a")}, {Id: "ii", Name: sp("b")}})
		}},
		{"plugin data", func() error {
			return repos.PluginData.Upsert(ctx, []models.JFPluginData{{RowId: "1", ItemName: sp("a")}, {RowId: "1", ItemName: sp("b")}})
		}},
		{"library events", func() error {
			return repos.PluginSync.UpsertLibraryEvents(ctx, []models.JFLibraryEvent{{Id: "le", Kind: "a", At: time.Now()}, {Id: "le", Kind: "b", At: time.Now()}})
		}},
		{"user data events", func() error {
			return repos.PluginSync.UpsertUserDataEvents(ctx, []models.JFUserDataEvent{{Id: "ue", Kind: "a", At: time.Now()}, {Id: "ue", Kind: "b", At: time.Now()}})
		}},
		{"logins", func() error {
			return repos.PluginSync.UpsertLogins(ctx, []models.JFUserLogin{{Id: "lg", At: time.Now(), UserName: sp("a")}, {Id: "lg", At: time.Now(), UserName: sp("b")}})
		}},
	}
	for _, s := range steps {
		if err := s.fn(); err != nil {
			t.Errorf("%s: %v", s.name, err)
		}
	}
	var name string
	db.Raw(`SELECT "Name" FROM jf_users WHERE "Id" = 'u'`).Scan(&name)
	if name != "b" {
		t.Errorf("user name = %q, want the last version", name)
	}
	db.Raw(`SELECT "Name" FROM jf_library_items WHERE "Id" = 'i'`).Scan(&name)
	if name != "b" {
		t.Errorf("item name = %q, want the last version", name)
	}
}

// ---------------------------------------------------------------------------
// NUL bytes and broken UTF-8

// Every text column of a play, set to a value with a NUL byte and broken
// UTF-8, is stored cleaned: no failure, no loss of the other rows.
func TestWrite_Playback_NULInEveryTextField(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()

	strFields := []string{}
	typ := reflect.TypeOf(models.JFPlaybackActivity{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Type == reflect.TypeOf((*string)(nil)) {
			strFields = append(strFields, f.Name)
		}
	}
	if len(strFields) < 20 {
		t.Fatalf("expected many text fields, got %v", strFields)
	}
	for _, name := range strFields {
		t.Run(name, func(t *testing.T) {
			p := play("p-"+name, 60)
			reflect.ValueOf(&p).Elem().FieldByName(name).Set(reflect.ValueOf(sp("a\x00b\xffc")))
			if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("before-"+name, 10), p, play("after-"+name, 10)}); err != nil {
				t.Fatalf("NUL in %s: %v", name, err)
			}
			var got models.JFPlaybackActivity
			if err := db.Where(`"Id" = ?`, "p-"+name).First(&got).Error; err != nil {
				t.Fatalf("row missing: %v", err)
			}
			v := reflect.ValueOf(got).FieldByName(name).Interface().(*string)
			if v == nil || *v != "ab�c" {
				t.Errorf("%s = %v, want %q", name, v, "ab�c")
			}
			if n := count(t, db, `"Id" IN ?`, []string{"before-" + name, "after-" + name}); n != 2 {
				t.Errorf("neighbours stored = %d, want 2", n)
			}
		})
	}
	// Source is a plain string column too.
	p := play("src", 5)
	p.Source = "jelly\x00stics-plugin"
	if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{p}); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `"Id" = 'src' AND source = 'jellystics-plugin'`); n != 1 {
		t.Error("source not cleaned")
	}
}

// NUL escapes inside the JSON documents (media streams, transcode reasons...):
// jsonb rejects \u0000, the cleaned document is stored and stays queryable.
func TestWrite_Playback_NULInJSONColumns(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	p := play("j", 60)
	p.MediaStreams = datatypes.JSON(`[{"Type":"Audio","Language":"fr\u0000a","DisplayTitle":"Français \\u0000 stereo"}]`)
	p.TranscodeReasons = datatypes.JSON(`["Container\u0000NotSupported","AudioCodecNotSupported"]`)
	p.PlayState = datatypes.JSON(`{"Note":"a\u0000"}`)
	p.TranscodingInfo = datatypes.JSON(`{"VideoCodec":"h\u0000264"}`)
	if err := repos.Playback.Upsert(context.Background(), []models.JFPlaybackActivity{play("n1", 1), p, play("n2", 1)}); err != nil {
		t.Fatalf("NUL escape in JSON: %v", err)
	}
	var lang, reason, note, codec string
	db.Raw(`SELECT "MediaStreams"->0->>'Language', "TranscodeReasons"->>0, "PlayState"->>'Note', "TranscodingInfo"->>'VideoCodec' FROM jf_playback_activity WHERE "Id" = 'j'`).
		Row().Scan(&lang, &reason, &note, &codec)
	if lang != "fra" || reason != "ContainerNotSupported" || note != "a" || codec != "h264" {
		t.Errorf("stored = %q %q %q %q", lang, reason, note, codec)
	}
	var title string
	db.Raw(`SELECT "MediaStreams"->0->>'DisplayTitle' FROM jf_playback_activity WHERE "Id" = 'j'`).Scan(&title)
	if !strings.Contains(title, `\u0000`) { // an escaped backslash + "u0000" is plain text, kept
		t.Errorf("literal text altered: %q", title)
	}
	if n := count(t, db, "true"); n != 3 {
		t.Errorf("rows = %d, want 3", n)
	}
}

func TestWrite_Catalog_NULInNames(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	if err := repos.User.Upsert(ctx, []models.JFUser{{Id: "u1", Name: sp("al\x00ice")}, {Id: "u2", Name: sp("bob")}}); err != nil {
		t.Fatalf("users: %v", err)
	}
	if err := repos.Item.Upsert(ctx, []models.JFLibraryItem{{Id: "i1", Name: sp("Bad\x00Name"), Genres: datatypes.JSON(`["Dra\u0000ma"]`)}, {Id: "i2", Name: sp("ok"), Genres: datatypes.JSON("[]")}}); err != nil {
		t.Fatalf("items: %v", err)
	}
	if err := repos.ItemInfo.Upsert(ctx, []models.JFItemInfo{{Id: "i1", Path: sp("/media/Movies/Bad\x00/film.mkv"), MediaStreams: datatypes.JSON(`[{"Language":"e\u0000n"}]`)}}); err != nil {
		t.Fatalf("item info paths: %v", err)
	}
	var n, p, g string
	db.Raw(`SELECT "Name" FROM jf_users WHERE "Id" = 'u1'`).Scan(&n)
	db.Raw(`SELECT "Path" FROM jf_item_info WHERE "Id" = 'i1'`).Scan(&p)
	db.Raw(`SELECT "Genres"->>0 FROM jf_library_items WHERE "Id" = 'i1'`).Scan(&g)
	if n != "alice" || p != "/media/Movies/Bad/film.mkv" || g != "Drama" {
		t.Errorf("stored %q %q %q", n, p, g)
	}
}

// ---------------------------------------------------------------------------
// poisoned rows

func TestWrite_PoisonRowIsIsolated(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	logs := captureLog(t)
	batch := []models.JFPlaybackActivity{play("good-1", 10), poisoned("bad"), play("good-2", 20)}
	if err := repos.Playback.Upsert(context.Background(), batch); err != nil {
		t.Fatalf("a poison row must not fail the batch: %v", err)
	}
	if n := count(t, db, `"Id" IN ('good-1','good-2')`); n != 2 {
		t.Fatalf("good rows stored = %d, want 2", n)
	}
	if n := count(t, db, `"Id" = 'bad'`); n != 0 {
		t.Fatal("poison row stored")
	}
	if !strings.Contains(logs.String(), `skipping unwritable row "bad"`) {
		t.Errorf("the faulty row is not named in the log:\n%s", logs.String())
	}
}

func TestWrite_SeveralPoisonRowsAndPositions(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	var batch []models.JFPlaybackActivity
	var want int64
	for i := 0; i < 60; i++ {
		if i%7 == 0 || i == 59 || i == 1 { // first, adjacent, last and scattered poisons
			batch = append(batch, poisoned(fmt.Sprintf("bad-%02d", i)))
			continue
		}
		batch = append(batch, play(fmt.Sprintf("ok-%02d", i), int64(10+i)))
		want += int64(10 + i)
	}
	if err := repos.Playback.Upsert(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `"Id" LIKE 'bad-%'`); n != 0 {
		t.Errorf("%d poison rows stored", n)
	}
	exp := int64(0)
	for _, b := range batch {
		if !strings.HasPrefix(b.Id, "bad-") {
			exp++
		}
	}
	if exp != 49 { // 60 minus 0,7,14,21,28,35,42,49,56 (9) minus 1 and 59
		t.Fatalf("test setup: %d good rows", exp)
	}
	if got := count(t, db, `"Id" LIKE 'ok-%'`); got != exp {
		t.Errorf("good rows = %d, want %d", got, exp)
	}
	if s := sumDur(t, db); s != want {
		t.Errorf("total duration = %d, want %d", s, want)
	}
}

// Every row is bad: the call succeeds (so the caller advances its cursor),
// stores nothing and terminates (no retry loop).
func TestWrite_AllRowsPoisoned(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	var batch []models.JFPlaybackActivity
	for i := 0; i < 30; i++ {
		batch = append(batch, poisoned(fmt.Sprintf("bad-%d", i)))
	}
	done := make(chan error, 1)
	go func() { done <- repos.Playback.Upsert(context.Background(), batch) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("all-poison batch must succeed: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("all-poison batch did not terminate")
	}
	if n := count(t, db, "true"); n != 0 {
		t.Fatalf("rows = %d", n)
	}
}

// A duplicate pair plus a poison row in one page: duplicates collapse, the
// poison row is isolated, everything else arrives.
func TestWrite_DuplicateAndPoisonInSamePage(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	batch := []models.JFPlaybackActivity{play("a", 10), poisoned("bad"), play("a", 99), play("b", 5), poisoned("bad"), play("a", 100)}
	if err := repos.Playback.Upsert(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if n, s := count(t, db, "true"), sumDur(t, db); n != 2 || s != 105 {
		t.Fatalf("rows = %d, total = %d; want 2 rows, 105 s", n, s)
	}
}

// A poison update of an existing row leaves the stored version untouched.
func TestWrite_PoisonUpdateKeepsExistingRow(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("a", 42)}); err != nil {
		t.Fatal(err)
	}
	bad := poisoned("a")
	if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("z", 1), bad}); err != nil {
		t.Fatal(err)
	}
	var d int64
	db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'a'`).Scan(&d)
	if d != 42 {
		t.Errorf("existing row = %d, want untouched 42", d)
	}
}

// Poison rows are isolated for the other tables too (a garbled catalog entry
// must not block the whole catalog sync).
func TestWrite_PoisonRowInCatalogAndEvents(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	err := repos.Item.Upsert(ctx, []models.JFLibraryItem{
		{Id: "i1", Name: sp("a"), Genres: datatypes.JSON("[]")},
		{Id: "bad", Name: sp("x"), Genres: datatypes.JSON("{broken")},
		{Id: "i3", Name: sp("c"), Genres: datatypes.JSON("[]")},
	})
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	var n int64
	db.Raw(`SELECT count(*) FROM jf_library_items`).Scan(&n)
	if n != 2 {
		t.Errorf("items = %d, want 2", n)
	}
}

// A failure that is not about the data (cancelled context / connection) is
// returned, not swallowed row by row: nothing is skipped silently.
func TestWrite_NonDataErrorIsReturned(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("a", 1), play("b", 2)})
	if err == nil {
		t.Fatal("a cancelled context must surface as an error")
	}
	if n := count(t, db, "true"); n != 0 {
		t.Errorf("rows = %d", n)
	}
}

// Healthy volume: 5000 clean rows are written in batches, never row by row.
func TestWrite_HealthyPageStaysBatched(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	logs := captureLog(t)
	batch := make([]models.JFPlaybackActivity, 0, 5000)
	for i := 0; i < 5000; i++ {
		batch = append(batch, play(fmt.Sprintf("p-%05d", i), int64(i%90+1)))
	}
	start := time.Now()
	if err := repos.Playback.Upsert(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if el := time.Since(start); el > 20*time.Second {
		t.Errorf("5000 rows took %v", el)
	}
	if strings.Contains(logs.String(), "row by row") {
		t.Errorf("a healthy page went to row-by-row mode:\n%.500s", logs.String())
	}
	if n := count(t, db, "true"); n != 5000 {
		t.Errorf("rows = %d", n)
	}
}

// One poison row in a big page costs one row-by-row pass but loses nothing
// else, and the result matches an independent computation.
func TestWrite_BigPageWithOnePoisonRow(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	batch := make([]models.JFPlaybackActivity, 0, 1200)
	var want int64
	for i := 0; i < 1200; i++ {
		if i == 777 {
			batch = append(batch, poisoned("bad"))
			continue
		}
		d := int64(i%90 + 1)
		batch = append(batch, play(fmt.Sprintf("p-%05d", i), d))
		want += d
	}
	if err := repos.Playback.Upsert(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if n, s := count(t, db, "true"), sumDur(t, db); n != 1199 || s != want {
		t.Fatalf("rows = %d, total = %d; want 1199, %d", n, s, want)
	}
}

// Replaying the same batch leaves the table identical (idempotence), even with
// duplicates and a poison row inside.
func TestWrite_ReplayIsIdempotent(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	batch := []models.JFPlaybackActivity{play("a", 10), play("a", 11), poisoned("bad"), play("b", 20), play("c", 30)}
	if err := repos.Playback.Upsert(ctx, batch); err != nil {
		t.Fatal(err)
	}
	d1, n1, s1 := digest(t, db), count(t, db, "true"), sumDur(t, db)
	for i := 0; i < 3; i++ {
		if err := repos.Playback.Upsert(ctx, batch); err != nil {
			t.Fatal(err)
		}
	}
	if d2 := digest(t, db); d2 != d1 || count(t, db, "true") != n1 || sumDur(t, db) != s1 {
		t.Fatal("replaying the batch changed the table")
	}
}

// The input slice is not modified by the dedupe / cleaning of the repository.
func TestWrite_CallerSliceKeepsItsLength(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	batch := []models.JFPlaybackActivity{play("a", 1), play("a", 2), play("b", 3)}
	_ = repos.Playback.Upsert(context.Background(), batch)
	if len(batch) != 3 || *batch[0].PlaybackDuration != 1 {
		t.Fatalf("caller slice mutated: %+v", batch)
	}
}

// ---------------------------------------------------------------------------
// UpsertPlays (plugin sync): plugin plays + Playback Reporting imports

func importPlay(id string, dur int64) models.JFPlaybackActivity {
	p := play(id, dur)
	p.Source, p.Imported = repository.SourceImportPBR, true
	return p
}

func TestWrite_UpsertPlays_MixedSourcesDuplicatesAndPoison(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	imp1 := importPlay("pbr-1", 600)
	imp1.StartedAt = wtTime(time.Date(2026, 10, 1, 20, 0, 0, 0, time.UTC))
	imp2 := importPlay("pbr-2", 900)
	imp2.StartedAt = wtTime(time.Date(2026, 10, 2, 20, 0, 0, 0, time.UTC))
	badImp := importPlay("pbr-bad", 600)
	badImp.MediaStreams = datatypes.JSON(`{x`)
	badImp.StartedAt = wtTime(time.Date(2026, 10, 3, 20, 0, 0, 0, time.UTC))
	nul := importPlay("pbr-nul", 100)
	nul.NowPlayingItemName = sp("N\x00UL")
	nul.StartedAt = wtTime(time.Date(2026, 10, 4, 20, 0, 0, 0, time.UTC))
	batch := []models.JFPlaybackActivity{
		play("p-1", 10), imp1, poisoned("p-bad"), imp1dup(imp1, 650), play("p-1", 15), badImp, imp2, nul, imp2dup(imp2, 950),
	}
	res, err := repos.PluginSync.UpsertPlays(ctx, batch)
	if err != nil {
		t.Fatalf("mixed page: %v", err)
	}
	if res.Plugin != 1 || res.Imported != 3 {
		t.Errorf("result = %+v, want plugin 1 imported 3", res)
	}
	if n := count(t, db, "true"); n != 4 {
		t.Errorf("rows = %d, want 4 (p-1, pbr-1, pbr-2, pbr-nul)", n)
	}
	var d1, d2, dp int64
	db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'pbr-1'`).Scan(&d1)
	db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'pbr-2'`).Scan(&d2)
	db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'p-1'`).Scan(&dp)
	if d1 != 650 || d2 != 950 || dp != 15 {
		t.Errorf("durations = %d %d %d, want the last versions 650 950 15", d1, d2, dp)
	}
	var name string
	db.Raw(`SELECT "NowPlayingItemName" FROM jf_playback_activity WHERE "Id" = 'pbr-nul'`).Scan(&name)
	if name != "NUL" {
		t.Errorf("name = %q", name)
	}
	// Replay: identical.
	dig := digest(t, db)
	if _, err := repos.PluginSync.UpsertPlays(ctx, batch); err != nil {
		t.Fatal(err)
	}
	if digest(t, db) != dig {
		t.Error("replayed page changed the table")
	}
}

func wtTime(t time.Time) *time.Time { return &t }

func imp1dup(p models.JFPlaybackActivity, dur int64) models.JFPlaybackActivity {
	p.PlaybackDuration = ip(dur)
	return p
}

func imp2dup(p models.JFPlaybackActivity, dur int64) models.JFPlaybackActivity {
	p.PlaybackDuration = ip(dur)
	return p
}

// A value the driver refuses before sending it (int4 overflow) is a data
// error too: isolated, not fatal.
func TestWrite_DriverEncodeErrorIsIsolated(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	bad := play("overflow", 5)
	bad.PauseCount = 3_000_000_000
	if err := repos.Playback.Upsert(context.Background(), []models.JFPlaybackActivity{play("a", 1), bad, play("b", 2)}); err != nil {
		t.Fatalf("int4 overflow must be isolated: %v", err)
	}
	if n := count(t, db, "true"); n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
}

// The watchdog saves the good rows but reports the skipped ones, so the
// tracker does not notify starts it will replay.
func TestWrite_Watchdog_SkippedRowsAreReported(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	bad := models.JFActivityWatchdog{Id: "bad", PauseCount: 3_000_000_000}
	err := repos.Watchdog.Upsert(context.Background(), []models.JFActivityWatchdog{{Id: "ok", WatchedMs: 5}, bad})
	var sk *repository.SkippedRowsError
	if !errors.As(err, &sk) || sk.Count != 1 {
		t.Fatalf("err = %v, want a SkippedRowsError for 1 row", err)
	}
	var n int64
	db.Raw(`SELECT count(*) FROM jf_activity_watchdog WHERE "Id" = 'ok'`).Scan(&n)
	if n != 1 {
		t.Error("the good watchdog row was not saved")
	}
}

// Library / user-data / login events with a NUL and a duplicate.
func TestWrite_PluginEvents_NULAndDuplicates(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if err := repos.PluginSync.UpsertLibraryEvents(ctx, []models.JFLibraryEvent{
		{Id: "e1", Kind: "added", At: now, ItemName: sp("Bad\x00Name"), Version: 1},
		{Id: "e1", Kind: "added", At: now, ItemName: sp("Good"), Version: 2},
		{Id: "e2", Kind: "added", At: now, ItemName: sp("x\x00"), Version: 3},
	}); err != nil {
		t.Fatalf("library events: %v", err)
	}
	var n1, n2 string
	db.Raw(`SELECT "ItemName" FROM jf_library_events WHERE "Id" = 'e1'`).Scan(&n1)
	db.Raw(`SELECT "ItemName" FROM jf_library_events WHERE "Id" = 'e2'`).Scan(&n2)
	if n1 != "Good" || n2 != "x" {
		t.Errorf("names = %q %q", n1, n2)
	}
	if err := repos.PluginSync.UpsertLogins(ctx, []models.JFUserLogin{
		{Id: "l1", At: now, UserName: sp("al\x00ice"), Client: sp("c\xff"), DeviceName: sp("d\x00"), RemoteEndPoint: sp("1.2.3.4\x00"), Version: 1},
	}); err != nil {
		t.Fatalf("logins: %v", err)
	}
	if err := repos.PluginSync.UpsertUserDataEvents(ctx, []models.JFUserDataEvent{
		{Id: "d1", At: now, Kind: "played\x00", Reason: sp("r\x00"), Version: 1},
	}); err != nil {
		t.Fatalf("user data events: %v", err)
	}
}

// A sync drops the one row Postgres refuses and keeps going; a restore (strict
// writes) must instead fail on it and keep nothing from the same batch.
func TestWrite_StrictWritesFailInsteadOfSkipping(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	batch := []models.JFPlaybackActivity{play("good-1", 10), poisoned("bad"), play("good-2", 20)}

	err := repos.Playback.Upsert(repository.StrictWrites(context.Background()), batch)
	if err == nil {
		t.Fatal("strict writes: a refused row must be an error, not skipped")
	}
	if n := count(t, db, `"Id" IN ('good-1','good-2','bad')`); n != 0 {
		t.Errorf("strict writes left %d row(s) of the failed batch", n)
	}

	// The same batch outside strict mode keeps the tolerant behaviour.
	if err := repos.Playback.Upsert(context.Background(), batch); err != nil {
		t.Fatalf("lenient writes must isolate the row: %v", err)
	}
	if n := count(t, db, `"Id" IN ('good-1','good-2')`); n != 2 {
		t.Errorf("lenient writes stored %d good rows, want 2", n)
	}
}

// Strict mode only changes how a DATA error is reported: a cancelled context is
// an error in both modes.
func TestWrite_StrictWritesStillReportCancelledContext(t *testing.T) {
	db := setupTestDB(t)
	repos := repository.New(db)
	ctx, cancel := context.WithCancel(repository.StrictWrites(context.Background()))
	cancel()
	if err := repos.Playback.Upsert(ctx, []models.JFPlaybackActivity{play("x", 10)}); err == nil {
		t.Fatal("a cancelled context must fail")
	}
}
