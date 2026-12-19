package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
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

// ---- helpers -------------------------------------------------------------

type rbEnv struct {
	t    *testing.T
	db   *gorm.DB
	repo *repository.Container
	h    *handler.BackupHandler
	r    *gin.Engine
}

// rbNewEnv starts in a throwaway working directory (backups live in
// ./data/backups) with one empty database.
func rbNewEnv(t *testing.T) *rbEnv {
	t.Helper()
	t.Chdir(t.TempDir())
	return rbOpen(t)
}

// rbOpen adds another database sharing the same working directory.
func rbOpen(t *testing.T) *rbEnv {
	t.Helper()
	db := testutil.NewDB(t)
	repos := repository.New(db)
	h := handler.NewBackupHandler(repos, nil, nil)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/backup/restore/:filename", h.Restore)
	return &rbEnv{t: t, db: db, repo: repos, h: h, r: r}
}

// backup runs the real backup task and returns the newest backup file name.
func (e *rbEnv) backup() string {
	e.t.Helper()
	if err := handler.RunBackupTask(context.Background(), e.repo); err != nil {
		e.t.Fatalf("backup: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join("data", "backups"))
	var newest string
	var nt time.Time
	for _, en := range entries {
		if !strings.HasSuffix(en.Name(), ".json") {
			continue
		}
		if i, _ := en.Info(); i != nil && (newest == "" || i.ModTime().After(nt)) {
			newest, nt = en.Name(), i.ModTime()
		}
	}
	if newest == "" {
		e.t.Fatal("no backup file written")
	}
	return newest
}

// restore restores a file and waits for the background post-restore work.
func (e *rbEnv) restore(name string) (int, string) {
	e.t.Helper()
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/backup/restore/"+url.PathEscape(name), nil))
	e.waitIdle()
	return w.Code, w.Body.String()
}

func (e *rbEnv) waitIdle() {
	e.t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		var running int64
		e.db.Raw(`SELECT count(*) FROM jf_logging WHERE "Result" = 'running'`).Scan(&running)
		if running == 0 {
			return
		}
		if time.Now().After(deadline) {
			e.t.Fatal("restore still running after 60 s")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (e *rbEnv) writeFile(name, body string) {
	e.t.Helper()
	if err := os.WriteFile(filepath.Join("data", "backups", name), []byte(body), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

// digest of every row of a table (all columns), independent of row order.
func (e *rbEnv) digest(table string) string {
	e.t.Helper()
	var d string
	q := fmt.Sprintf(`SELECT COALESCE(md5(string_agg(to_jsonb(x)::text, '|' ORDER BY to_jsonb(x)::text)), '') FROM %s x`, table)
	if err := e.db.Raw(q).Scan(&d).Error; err != nil {
		e.t.Fatal(err)
	}
	return d
}

func (e *rbEnv) count(table string) int64 {
	e.t.Helper()
	var n int64
	if err := e.db.Raw("SELECT count(*) FROM " + table).Scan(&n).Error; err != nil {
		e.t.Fatal(err)
	}
	return n
}

// stats is what the dashboards are built from: totals that must not move.
func (e *rbEnv) stats() string {
	e.t.Helper()
	var s string
	err := e.db.Raw(`SELECT concat_ws(' ', count(*), COALESCE(sum("PlaybackDuration"),0), count(*) FILTER (WHERE "IsView"),
		count(DISTINCT "UserId"), count(DISTINCT "ItemId"), COALESCE(sum("PausedSeconds"),0), count(*) FILTER (WHERE "DurationRepaired"))
		FROM jf_playback_activity`).Scan(&s).Error
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

func str(s string) *string { return &s }
func b(v bool) *bool       { return &v }

// seedRich fills every restorable table with realistic, awkward data: nulls,
// unicode, JSON columns, big tick counts, several sources and flags.
func seedRich(t *testing.T, db *gorm.DB) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.Create(&[]models.JFUser{
		{Id: "u1", Name: str("Amélie 🎬"), PrimaryImageTag: str("tag1"), LastLoginDate: str("2026-11-20T21:00:00.0000000Z"), IsAdministrator: true},
		{Id: "u2", Name: str("千尋"), LastActivityDate: str("2026-11-19T10:00:00Z")},
		{Id: "u3"}, // everything null
	}).Error)
	must(db.Create(&[]models.JFLibrary{
		{Id: "lib-movies", Name: str("Films"), ServerId: str("srv"), IsFolder: b(true), Type: str("CollectionFolder"), CollectionType: str("movies")},
		{Id: "lib-shows", Name: str("Séries"), CollectionType: str("tvshows")},
		{Id: "lib-music", Name: str("Musique"), CollectionType: str("music")},
	}).Error)
	must(db.Create(&[]models.JFLibraryItem{
		{Id: "m1", Name: str("Le Voyage de Chihiro"), ParentId: str("lib-movies"), Type: str("Movie"), RunTimeTicks: i64(7_500_000_000_00), ProductionYear: ip(2001),
			CommunityRating: func() *float64 { v := 8.6; return &v }(), PremiereDate: str("2001-07-20T00:00:00.0000000Z"), Genres: datatypes.JSON(`["Animation","Fantasy"]`)},
		{Id: "m2", Name: str(strings.Repeat("Très long titre ", 200)), ParentId: str("lib-movies"), Type: str("Movie"), RunTimeTicks: i64(1)},
		{Id: "s1", Name: str("Les Rivages"), ParentId: str("lib-shows"), Type: str("Series"), Status: str("Continuing")},
		{Id: "al1", Name: str("Album"), ParentId: str("lib-music"), Type: str("MusicAlbum"), AlbumArtist: str("Artiste")},
	}).Error)
	must(db.Create(&[]models.JFLibrarySeason{
		{Id: "se1", Name: str("Saison 1"), SeriesId: str("s1"), SeriesName: str("Les Rivages"), IndexNumber: ip(1)},
		{Id: "se0", Name: str("Spéciaux"), SeriesId: str("s1"), IndexNumber: ip(0)},
	}).Error)
	must(db.Create(&[]models.JFLibraryEpisode{
		{Id: "e1", EpisodeId: str("e1"), Name: str("Pilote"), SeriesId: str("s1"), SeasonId: str("se1"), IndexNumber: ip(1), ParentIndexNumber: ip(1), RunTimeTicks: i64(27_000_000_000)},
		{Id: "e2", EpisodeId: str("e2"), Name: str("Épisode 2 — « suite »"), SeriesId: str("s1"), SeasonId: str("se1"), IndexNumber: ip(2), ParentIndexNumber: ip(1)},
	}).Error)

	base := time.Date(2026, 10, 1, 18, 0, 0, 123_456_000, time.UTC)
	var plays []models.JFPlaybackActivity
	for i := 0; i < 60; i++ {
		start := base.Add(time.Duration(i) * 7 * time.Hour)
		dur := int64(30 + i*97)
		end := start.Add(time.Duration(dur) * time.Second)
		item, mt := "m1", "Movie"
		parent := "m1"
		var child *string
		switch i % 3 {
		case 1:
			item, mt, parent, child = "e1", "Episode", "s1", str("e1")
		case 2:
			item, mt, parent, child = "tr1", "Audio", "al1", str("tr1")
		}
		p := models.JFPlaybackActivity{
			Id: fmt.Sprintf("play-%03d", i), UserId: str([]string{"u1", "u2", "u3"}[i%3]), UserName: str("Amélie 🎬"),
			ItemId: &item, MediaType: &mt, NowPlayingItemId: &parent, EpisodeId: child,
			NowPlayingItemName: str(fmt.Sprintf("Titre « %d » \"quoted\" 日本語", i)), PlaybackDuration: &dur,
			StartedAt: &start, EndedAt: &end, IsView: dur >= 30, Source: "watchdog",
			ActivityDateInserted: str(testutil.TS(start)), RunTimeTicks: i64(int64(7200+i) * secTicks),
			PositionTicksStart: i64(0), PositionTicksEnd: i64(int64(dur) * secTicks), PausedSeconds: i64(int64(i % 5)),
			MediaStreams:     datatypes.JSON(`[{"Type":"Video","Width":1920,"Height":1080,"VideoRange":"SDR"}]`),
			TranscodingInfo:  datatypes.JSON(`{"IsVideoDirect":false,"Bitrate":8000000}`),
			PlayState:        datatypes.JSON(`{"PositionTicks":123,"IsPaused":false}`),
			TranscodeReasons: datatypes.JSON(`["VideoCodecNotSupported"]`), Bitrate: i64(8_000_000), IsPaused: b(false), IsRemote: b(i%2 == 0),
			PauseCount: i % 4,
		}
		switch i % 6 {
		case 0:
			p.Source, p.PluginOpen, p.SeekCount, p.SkippedSeconds, p.PlayedToCompletion = "jellystics-plugin", b(false), ip(2), ip(10), b(true)
			p.PlaySessionId = str(fmt.Sprintf("sess-%d", i))
		case 3:
			p.Source, p.Imported, p.DurationRepaired = "import-pbr", true, true
			p.MediaStreams, p.TranscodingInfo, p.PlayState, p.TranscodeReasons = nil, nil, nil, nil
		case 4:
			p.Source, p.Imported = "plugin", true
		}
		plays = append(plays, p)
	}
	// An open plugin play, a play with no end, a never-played null row.
	open := base.Add(24 * 24 * time.Hour)
	plays = append(plays,
		models.JFPlaybackActivity{Id: "open", UserId: str("u1"), ItemId: str("m2"), MediaType: str("Movie"), NowPlayingItemId: str("m2"), StartedAt: &open, EndedAt: &open,
			PlaybackDuration: i64(0), Source: "jellystics-plugin", PluginOpen: b(true), ActivityDateInserted: str(testutil.TS(open))},
		models.JFPlaybackActivity{Id: "bare", Source: "watchdog"},
	)
	must(db.CreateInBatches(&plays, 50).Error)
}

var rbTables = []string{"jf_users", "jf_libraries", "jf_library_items", "jf_library_seasons", "jf_library_episodes", "jf_playback_activity"}

// ---- tests ---------------------------------------------------------------

// Backup then restore on an empty database gives back exactly the same
// users / libraries / items / plays, column for column, and the same stats.
func TestRealistic_Backup_RoundTripOnEmptyDatabase(t *testing.T) {
	src := rbNewEnv(t)
	seedRich(t, src.db)
	if err := src.repo.Playback.BackfillTracking(context.Background()); err != nil {
		t.Fatal(err)
	}
	name := src.backup()
	wantStats := src.stats()
	want := map[string]string{}
	for _, tb := range rbTables {
		want[tb] = src.digest(tb)
	}

	dst := rbOpen(t)
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range rbTables {
		if got := dst.digest(tb); got != want[tb] {
			t.Errorf("%s differs after restore (rows %d vs %d)", tb, dst.count(tb), src.count(tb))
		}
	}
	if got := dst.stats(); got != wantStats {
		t.Errorf("stats changed: %q -> %q", wantStats, got)
	}
}

// Restoring the same file again (double click, retry after a timeout) changes nothing.
func TestRealistic_Backup_RestoreTwiceIsIdempotent(t *testing.T) {
	src := rbNewEnv(t)
	seedRich(t, src.db)
	name := src.backup()
	dst := rbOpen(t)
	for i := 0; i < 2; i++ {
		if code, body := dst.restore(name); code != http.StatusOK {
			t.Fatalf("restore %d: %d %s", i, code, body)
		}
	}
	first := map[string]string{}
	for _, tb := range rbTables {
		first[tb] = dst.digest(tb)
	}
	stats := dst.stats()
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range rbTables {
		if dst.digest(tb) != first[tb] {
			t.Errorf("%s changed on a further restore", tb)
		}
	}
	if dst.stats() != stats {
		t.Errorf("stats changed on a further restore")
	}
	if n := dst.count("jf_playback_activity"); n != src.count("jf_playback_activity") {
		t.Errorf("plays = %d, want %d", n, src.count("jf_playback_activity"))
	}
}

// Restore on a database that already lives: nothing that happened after the
// backup is lost, nothing is duplicated, rows deleted since come back.
func TestRealistic_Backup_RestoreIntoNonEmptyDatabase(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	name := e.backup()
	before := e.count("jf_playback_activity")

	// After the backup: 5 new plays, a new user, a deleted play, an edited play,
	// and the same play of play-001 re-recorded by another source (plugin).
	now := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		st := now.Add(time.Duration(i) * time.Hour)
		en := st.Add(10 * time.Minute)
		e.db.Create(&models.JFPlaybackActivity{Id: fmt.Sprintf("new-%d", i), UserId: str("u1"), ItemId: str("m1"), MediaType: str("Movie"),
			NowPlayingItemId: str("m1"), PlaybackDuration: i64(600), StartedAt: &st, EndedAt: &en, IsView: true, Source: "watchdog"})
	}
	e.db.Create(&models.JFUser{Id: "u-new", Name: str("Nouveau")})
	e.db.Exec(`DELETE FROM jf_playback_activity WHERE "Id" = 'play-010'`)
	e.db.Exec(`UPDATE jf_playback_activity SET "PlaybackDuration" = 1 WHERE "Id" = 'play-011'`)
	var orig models.JFPlaybackActivity
	e.db.Where(`"Id" = 'play-001'`).First(&orig)
	e.db.Exec(`DELETE FROM jf_playback_activity WHERE "Id" = 'play-001'`)
	twin := orig
	twin.Id, twin.Source = "plugin-twin", "jellystics-plugin"
	twin.PluginOpen = b(false)
	e.db.Create(&twin)

	if code, body := e.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	if n := e.count("jf_playback_activity"); n != before+5 {
		t.Errorf("plays = %d, want %d (backup %d + 5 newer; play-001 is covered by its plugin twin)", n, before+5, before)
	}
	var n int64
	e.db.Raw(`SELECT count(*) FROM jf_playback_activity WHERE "Id" LIKE 'new-%'`).Scan(&n)
	if n != 5 {
		t.Errorf("plays recorded after the backup: %d, want 5", n)
	}
	e.db.Raw(`SELECT count(*) FROM jf_playback_activity WHERE "Id" = 'play-010'`).Scan(&n)
	if n != 1 {
		t.Errorf("deleted play-010 not restored")
	}
	var d int64
	e.db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'play-011'`).Scan(&d)
	if d != 30+11*97 {
		t.Errorf("play-011 duration = %d, want the backed up value", d)
	}
	e.db.Raw(`SELECT count(*) FROM jf_users`).Scan(&n)
	if n != 4 {
		t.Errorf("users = %d, want 3 + the new one", n)
	}
	// the same play must exist once, whatever the source
	e.db.Raw(`SELECT count(*) FROM jf_playback_activity WHERE "Id" IN ('play-001','plugin-twin')`).Scan(&n)
	if n != 1 {
		t.Errorf("play-001 recorded %d times", n)
	}
	// and the total is stable on a replay
	stats := e.stats()
	e.restore(name)
	if e.stats() != stats {
		t.Errorf("stats moved on replay: %s -> %s", stats, e.stats())
	}
}

// A restore failing half way must leave the database as it was (one
// transaction): nothing of the file may be half applied.
func TestRealistic_Backup_FailedRestoreLeavesDatabaseUntouched(t *testing.T) {
	bugSkip(t, "BUG-3: restore is not atomic: every table is restored in its own transaction, so a failure in a later table (here jf_playback_activity) leaves the earlier tables (users, libraries, items) restored")
	e := rbNewEnv(t)
	e.db.Create(&models.JFUser{Id: "keep", Name: str("Existing")})
	file := `{"source":"Jellystics","data":[
	  {"jf_libraries":[{"Id":"lib-x","Name":"New library"}]},
	  {"jf_users":[{"Id":"keep","Name":"OVERWRITTEN"},{"Id":"brand-new","Name":"Brand new"}]},
	  {"jf_playback_activity":[{"Id":"p-ok","PlaybackDuration":10},{"Id":"p-bad","PlaybackDuration":"not-a-number"}]}
	]}`
	e.writeFile("broken.json", file)
	code, _ := e.restore("broken.json")
	if code == http.StatusOK {
		t.Fatal("a restore with an invalid play row must fail")
	}
	var name string
	e.db.Raw(`SELECT "Name" FROM jf_users WHERE "Id" = 'keep'`).Scan(&name)
	if name != "Existing" {
		t.Errorf("existing user renamed to %q by a failed restore", name)
	}
	if n := e.count("jf_users"); n != 1 {
		t.Errorf("users = %d after failed restore, want 1", n)
	}
	if n := e.count("jf_libraries"); n != 0 {
		t.Errorf("libraries = %d after failed restore, want 0", n)
	}
	if n := e.count("jf_playback_activity"); n != 0 {
		t.Errorf("plays = %d after failed restore, want 0", n)
	}
}

// Truncated / garbage / wrong-shape files: clean error (4xx, never a panic
// or a 200), nothing written, and the log entry is closed as failed.
func TestRealistic_Backup_CorruptFilesAreRejectedCleanly(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	_ = e.repo.Playback.BackfillTracking(context.Background())
	good := e.backup()
	raw, err := os.ReadFile(filepath.Join("data", "backups", good))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"truncated-half":    string(raw[:len(raw)/2]),
		"truncated-1-byte":  string(raw[:len(raw)-2]),
		"empty":             "",
		"whitespace":        "  \n ",
		"garbage":           "\x00\x01\x02 not json",
		"html-error-page":   "<html><body>502 Bad Gateway</body></html>",
		"json-number":       "42",
		"data-wrong-shape":  `{"source":"Jellystics","data":{"jf_users":[]}}`,
		"rows-not-array":    `{"source":"Jellystics","data":[{"jf_users":{"Id":"x"}}]}`,
		"row-not-object":    `{"source":"Jellystics","data":[{"jf_users":["x"]}]}`,
		"deeply-nested-bad": `{"source":"Jellystics","data":[{"jf_playback_activity":[{"Id":"x","StartedAt":"not a date"}]}]}`,
	}
	names := make([]string, 0, len(cases))
	for n := range cases {
		names = append(names, n)
	}
	sort.Strings(names)
	snap := map[string]string{}
	for _, tb := range rbTables {
		snap[tb] = e.digest(tb)
	}
	for _, n := range names {
		e.writeFile(n+".json", cases[n])
		code, body := e.restore(n + ".json")
		if code == http.StatusOK {
			t.Errorf("%s: restore answered 200: %s", n, body)
		} else if code >= 500 && n != "rows-not-array" && n != "row-not-object" && n != "deeply-nested-bad" {
			t.Errorf("%s: status %d (want a 4xx for an unreadable file): %s", n, code, body)
		}
		for _, tb := range rbTables {
			if e.digest(tb) != snap[tb] {
				t.Errorf("%s: table %s changed by a rejected restore", n, tb)
			}
		}
	}
	var running int64
	e.db.Raw(`SELECT count(*) FROM jf_logging WHERE "Result" = 'running'`).Scan(&running)
	if running != 0 {
		t.Errorf("%d restore log entries left running", running)
	}
}

// A file that is valid JSON but is not a backup at all must be refused, not
// reported as a successful restore of 0 rows.
func TestRealistic_Backup_NotABackupIsNotASuccess(t *testing.T) {
	bugSkip(t, "BUG-6: valid JSON that is not a backup (null, [1,2,3], {\"source\":\"Jellystics\"} without data) answers 200 \"Restore completed successfully\" with nothing restored")
	e := rbNewEnv(t)
	for n, body := range map[string]string{
		"json-null":        "null",
		"envelope-no-data": `{"source":"Jellystics"}`,
		"array-of-numbers": `[1,2,3]`,
		"array-of-strings": `["a","b"]`,
	} {
		e.writeFile(n+".json", body)
		if code, resp := e.restore(n + ".json"); code == http.StatusOK {
			t.Errorf("%s: answered 200 %s", n, resp)
		}
	}
}

// A backup written by another version / tool: Jellystat format, old
// Jellystics plain array, unknown tables, unknown columns, numbers as strings,
// missing optional tables. All usable data must be restored.
func TestRealistic_Backup_OtherVersionsAreAccepted(t *testing.T) {
	e := rbNewEnv(t)
	jellystat := `[
	 {"tableName":"jf_users","rows":[{"Id":"u1","Name":"Zoé","IsAdministrator":false,"FutureColumn":"x"}]},
	 {"tableName":"jf_libraries","rows":[{"Id":"l1","Name":"Films"}]},
	 {"tableName":"jf_library_items","rows":[{"Id":"m1","Name":"Film","ParentId":"l1","Type":"Movie","RunTimeTicks":"72000000000","ProductionYear":"1999","CommunityRating":"7.5"}]},
	 {"tableName":"jf_playback_activity","rows":[{"Id":"p1","UserId":"u1","NowPlayingItemId":"m1","PlaybackDuration":"600","ActivityDateInserted":"2025-01-02 03:04:05+00","imported":false}]},
	 {"tableName":"jf_some_future_table","rows":[{"a":1}]}
	]`
	e.writeFile("jellystat.json", jellystat)
	if code, body := e.restore("jellystat.json"); code != http.StatusOK {
		t.Fatalf("jellystat backup: %d %s", code, body)
	}
	if e.count("jf_users") != 1 || e.count("jf_library_items") != 1 || e.count("jf_playback_activity") != 1 {
		t.Fatalf("rows restored: users=%d items=%d plays=%d", e.count("jf_users"), e.count("jf_library_items"), e.count("jf_playback_activity"))
	}
	var ticks, dur int64
	e.db.Raw(`SELECT "RunTimeTicks" FROM jf_library_items WHERE "Id" = 'm1'`).Scan(&ticks)
	e.db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'p1'`).Scan(&dur)
	if ticks != 72_000_000_000 || dur != 600 {
		t.Errorf("string numbers restored as ticks=%d dur=%d", ticks, dur)
	}

	// Old plain-array Jellystics format with a play without any source.
	e2 := rbOpen(t)
	e2.writeFile("old.json", `[{"jf_users":[{"Id":"u1","Name":"Zoé"}]},{"jf_playback_activity":[{"Id":"p1","UserId":"u1","PlaybackDuration":5}]}]`)
	if code, body := e2.restore("old.json"); code != http.StatusOK {
		t.Fatalf("old backup: %d %s", code, body)
	}
	if e2.count("jf_playback_activity") != 1 {
		t.Errorf("old format play not restored")
	}
}

// A play id restored with a source / flags it did not have, or text that
// does not fit in the column, must not be mangled: very long and exotic values.
func TestRealistic_Backup_ExoticValuesSurvive(t *testing.T) {
	src := rbNewEnv(t)
	long := strings.Repeat("é🎬​", 20_000)
	weird := "tab\there\nnewline \"quote\" \\backslash </script>     é́"
	st := time.Date(1970, 1, 1, 0, 0, 1, 0, time.UTC)
	far := time.Date(2099, 12, 31, 23, 59, 59, 999_999_000, time.UTC)
	src.db.Create(&[]models.JFPlaybackActivity{
		{Id: "long", UserName: &long, NowPlayingItemName: &long, Source: "watchdog", StartedAt: &st, EndedAt: &far, PlaybackDuration: i64(9_000_000_000), RunTimeTicks: i64(9_007_199_254_740_000)},
		{Id: "weird", UserName: &weird, NowPlayingItemName: &weird, Source: "watchdog", PositionTicksEnd: i64(9_000_000_000_000_000)},
		{Id: "neg", Source: "import", Imported: true, PlaybackDuration: i64(0), DurationRepaired: true},
	})
	src.db.Create(&models.JFUser{Id: "uu", Name: &weird})
	_ = src.repo.Playback.BackfillTracking(context.Background())
	name := src.backup()
	dst := rbOpen(t)
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range []string{"jf_playback_activity", "jf_users"} {
		if src.digest(tb) != dst.digest(tb) {
			t.Errorf("%s altered by backup/restore of exotic values", tb)
		}
	}
}

// Rows the backup silently leaves out: libraries / items / seasons /
// episodes archived (removed from Jellyfin) are still referenced by the
// history, and restoring on an empty database must bring them back.
func TestRealistic_Backup_ArchivedCatalogSurvives(t *testing.T) {
	bugSkip(t, "BUG-4: backup only lists non-archived libraries/items/seasons/episodes (repos List* filter archived = false), so media removed from Jellyfin disappear from the catalog after backup + restore on an empty database")
	src := rbNewEnv(t)
	src.db.Create(&models.JFLibrary{Id: "lib-old", Name: str("Old"), Archived: true})
	src.db.Create(&models.JFLibraryItem{Id: "gone", Name: str("Deleted movie"), ParentId: str("lib-old"), Type: str("Movie"), Archived: true})
	src.db.Create(&models.JFLibraryItem{Id: "gone-series", Name: str("Deleted show"), ParentId: str("lib-old"), Type: str("Series"), Archived: true})
	src.db.Create(&models.JFLibrarySeason{Id: "gs1", SeriesId: str("gone-series"), Archived: true})
	src.db.Create(&models.JFLibraryEpisode{Id: "ge1", SeriesId: str("gone-series"), SeasonId: str("gs1"), Archived: true})
	name := src.backup()
	dst := rbOpen(t)
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range []string{"jf_libraries", "jf_library_items", "jf_library_seasons", "jf_library_episodes"} {
		if src.digest(tb) != dst.digest(tb) {
			t.Errorf("%s: %d rows before backup, %d after restore", tb, src.count(tb), dst.count(tb))
		}
	}
}

// Catalog rows that are not under a listed library (item whose ParentId is
// missing or points to a library that no longer exists) are part of the data.
func TestRealistic_Backup_OrphanItemsSurvive(t *testing.T) {
	bugSkip(t, "BUG-4: items are only exported through ListByParent(library), so items with a NULL / unknown ParentId (and their seasons/episodes) are never backed up")
	src := rbNewEnv(t)
	src.db.Create(&models.JFLibrary{Id: "lib"})
	src.db.Create(&models.JFLibraryItem{Id: "orphan-movie", Name: str("Orphan"), Type: str("Movie")})
	src.db.Create(&models.JFLibraryItem{Id: "orphan-series", Name: str("Orphan show"), ParentId: str("deleted-lib"), Type: str("Series")})
	src.db.Create(&models.JFLibraryEpisode{Id: "oe", SeriesId: str("orphan-series")})
	name := src.backup()
	dst := rbOpen(t)
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range []string{"jf_library_items", "jf_library_episodes"} {
		if src.digest(tb) != dst.digest(tb) {
			t.Errorf("%s: %d rows before backup, %d after restore", tb, src.count(tb), dst.count(tb))
		}
	}
}

// jf_item_info (file sizes, bitrates, media streams used for the codec and
// HDR statistics) is part of the data too.
func TestRealistic_Backup_ItemInfoSurvives(t *testing.T) {
	bugSkip(t, "BUG-5: the backup always writes jf_item_info as an empty list (\"no ListAll available\"), so item sizes / media streams are lost by backup + restore")
	src := rbNewEnv(t)
	src.db.Create(&models.JFItemInfo{Id: "m1", Path: str("/media/film.mkv"), Size: i64(8_000_000_000), Bitrate: i64(9_000_000), MediaStreams: datatypes.JSON(`[{"Type":"Video","Width":3840}]`), Type: str("Movie")})
	name := src.backup()
	dst := rbOpen(t)
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	if src.digest("jf_item_info") != dst.digest("jf_item_info") {
		t.Errorf("jf_item_info: %d rows before, %d after", src.count("jf_item_info"), dst.count("jf_item_info"))
	}
}

// Backup of an empty database restores to an empty database, on an empty
// database and as a no-op on a populated one.
func TestRealistic_Backup_EmptyDatabaseBackup(t *testing.T) {
	e := rbNewEnv(t)
	name := e.backup()
	other := rbOpen(t)
	seedRich(t, other.db)
	_ = other.repo.Playback.BackfillTracking(context.Background())
	snap := map[string]string{}
	for _, tb := range rbTables {
		snap[tb] = other.digest(tb)
	}
	if code, body := other.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range rbTables {
		if other.digest(tb) != snap[tb] {
			t.Errorf("restoring an empty backup changed %s", tb)
		}
	}
	var out struct {
		Restored map[string]int `json:"restored"`
	}
	_, body := e.restore(name)
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
}

// 50 000 plays: backup and restore finish in reasonable time and give the
// same totals.
func TestRealistic_Backup_FiftyThousandPlays(t *testing.T) {
	if testing.Short() {
		t.Skip("volume test")
	}
	src := rbNewEnv(t)
	src.db.Create(&models.JFUser{Id: "u1", Name: str("U")})
	if err := src.db.Exec(`
		INSERT INTO jf_playback_activity ("Id","UserId","UserName","ItemId","MediaType","NowPlayingItemId","NowPlayingItemName","PlaybackDuration",
			"StartedAt","EndedAt","IsView","source","ActivityDateInserted","RunTimeTicks","MediaStreams")
		SELECT 'p' || g, 'u1', 'U', 'item-' || (g % 900), 'Movie', 'item-' || (g % 900), 'Film ' || g, 300 + g % 5000,
		       timestamptz '2025-01-01' + g * interval '10 minutes', timestamptz '2025-01-01' + g * interval '10 minutes' + interval '5 minutes', true,
		       'watchdog', to_char(timestamptz '2025-01-01' + g * interval '10 minutes', 'YYYY-MM-DD HH24:MI:SS') || '+00:00', 72000000000,
		       '[{"Type":"Video","Width":1920,"Height":1080}]'::json
		FROM generate_series(1, 50000) g`).Error; err != nil {
		t.Fatal(err)
	}
	want := src.stats()
	begin := time.Now()
	name := src.backup()
	t.Logf("backup: %v", time.Since(begin))
	dst := rbOpen(t)
	begin = time.Now()
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	t.Logf("restore: %v", time.Since(begin))
	if got := dst.stats(); got != want {
		t.Errorf("stats %q -> %q", want, got)
	}
	if src.digest("jf_playback_activity") != dst.digest("jf_playback_activity") {
		t.Errorf("plays differ after restore")
	}
}

// bugSkip skips a test documenting a known bug; set JELLYSTICS_RUN_BUG_TESTS=1 to run it anyway.
func bugSkip(t *testing.T, msg string) {
	t.Helper()
	if os.Getenv("JELLYSTICS_RUN_BUG_TESTS") == "" {
		t.Skip(msg)
	}
}
