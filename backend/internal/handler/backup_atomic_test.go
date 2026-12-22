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
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// dumpAll digests every table of the schema (except the restore's own
// jf_logging journal), so "the database is unchanged" is checked everywhere,
// not only on the tables a restore is supposed to touch.
func (e *rbEnv) dumpAll() map[string]string {
	e.t.Helper()
	var tables []string
	if err := e.db.Raw(`SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'jf_logging' ORDER BY 1`).Scan(&tables).Error; err != nil {
		e.t.Fatal(err)
	}
	out := make(map[string]string, len(tables))
	for _, tb := range tables {
		out[tb] = e.digest(`"` + tb + `"`)
	}
	return out
}

func (e *rbEnv) assertUnchanged(before map[string]string, what string) {
	e.t.Helper()
	after := e.dumpAll()
	for tb, d := range before {
		if after[tb] != d {
			e.t.Errorf("%s: table %s changed", what, tb)
		}
	}
}

// sqlGenerate adds n plays (and n/10 catalog items with item info) directly in SQL.
func (e *rbEnv) sqlGenerate(n int) {
	e.t.Helper()
	if err := e.db.Exec(fmt.Sprintf(`
		INSERT INTO jf_playback_activity ("Id","UserId","UserName","ItemId","MediaType","NowPlayingItemId","NowPlayingItemName","PlaybackDuration",
			"StartedAt","EndedAt","IsView","source","ActivityDateInserted","RunTimeTicks","MediaStreams")
		SELECT 'g' || g, 'u1', 'U', 'item-' || (g %% 900), 'Movie', 'item-' || (g %% 900), 'Film ' || g, 300 + g %% 5000,
		       timestamptz '2020-01-01' + g * interval '10 minutes', timestamptz '2020-01-01' + g * interval '10 minutes' + interval '5 minutes', true,
		       'watchdog', to_char(timestamptz '2020-01-01' + g * interval '10 minutes', 'YYYY-MM-DD HH24:MI:SS') || '+00:00', 72000000000,
		       '[{"Type":"Video","Width":1920,"Height":1080}]'::json
		FROM generate_series(1, %d) g`, n)).Error; err != nil {
		e.t.Fatal(err)
	}
	if err := e.db.Exec(fmt.Sprintf(`
		INSERT INTO jf_library_items ("Id","Name","ParentId","Type","RunTimeTicks")
		SELECT 'big-item-' || g, 'Item ' || g, 'lib-movies', 'Movie', 72000000000 FROM generate_series(1, %d) g`, n/10)).Error; err != nil {
		e.t.Fatal(err)
	}
	if err := e.db.Exec(fmt.Sprintf(`
		INSERT INTO jf_item_info ("Id","Path","Name","Size","Bitrate","MediaStreams","Type")
		SELECT 'big-item-' || g, '/media/' || g || '.mkv', 'Item ' || g, 4000000000 + g, 8000000,
		       '[{"Type":"Video","Width":1920},{"Type":"Audio","Channels":6}]'::json, 'Movie' FROM generate_series(1, %d) g`, n/10)).Error; err != nil {
		e.t.Fatal(err)
	}
}

// ---- atomicity ------------------------------------------------------------

var poisonTables = []string{
	"jf_users", "jf_libraries", "jf_library_items", "jf_library_seasons", "jf_library_episodes",
	"jf_item_info", "jf_playback_reporting_plugin_data", "jf_playback_activity",
}

// poisonedFile is a backup whose every table holds valid rows overlapping the
// existing data (renames, flag flips, new ids) plus one bad row in `bad`.
// kind "type": a value of the wrong JSON type for its column (refused when the
// file is read); kind "write": a row marked POISON-ROW that a trigger installed
// by installPoisonGuard makes PostgreSQL refuse when the row is written.
func poisonedFile(bad, kind string) string {
	rows := map[string]string{
		"jf_users":                          `{"Id":"u1","Name":"RENAMED"},{"Id":"zz","Name":"New user"}`,
		"jf_libraries":                      `{"Id":"lib-movies","Name":"RENAMED"},{"Id":"lib-new","Name":"New lib"}`,
		"jf_library_items":                  `{"Id":"m1","Name":"RENAMED","Archived":true},{"Id":"it-new","Name":"x"}`,
		"jf_library_seasons":                `{"Id":"se1","Name":"RENAMED"},{"Id":"se-new"}`,
		"jf_library_episodes":               `{"Id":"e1","Name":"RENAMED"},{"Id":"e-new"}`,
		"jf_item_info":                      `{"Id":"m1","Size":1},{"Id":"ii-new","Size":2}`,
		"jf_playback_reporting_plugin_data": `{"RowId":"r1","ItemName":"x"}`,
		"jf_playback_activity":              `{"Id":"play-001","PlaybackDuration":1},{"Id":"p-new","PlaybackDuration":5}`,
	}
	poison := map[string][2]string{
		"jf_users":                          {`{"Id":"bad","IsAdministrator":"maybe"}`, `{"Id":"bad","Name":"POISON-ROW"}`},
		"jf_libraries":                      {`{"Id":"bad","IsFolder":"maybe"}`, `{"Id":"bad","Name":"POISON-ROW"}`},
		"jf_library_items":                  {`{"Id":"bad","RunTimeTicks":"abc"}`, `{"Id":"bad","Name":"POISON-ROW"}`},
		"jf_library_seasons":                {`{"Id":"bad","IndexNumber":"abc"}`, `{"Id":"bad","Name":"POISON-ROW"}`},
		"jf_library_episodes":               {`{"Id":"bad","IndexNumber":"abc"}`, `{"Id":"bad","Name":"POISON-ROW"}`},
		"jf_item_info":                      {`{"Id":"bad","Size":"abc"}`, `{"Id":"bad","Name":"POISON-ROW"}`},
		"jf_playback_reporting_plugin_data": {`{"RowId":"bad","PlayDuration":"abc"}`, `{"RowId":"bad","ItemName":"POISON-ROW"}`},
		"jf_playback_activity":              {`{"Id":"bad","PlaybackDuration":"not-a-number"}`, `{"Id":"bad","NowPlayingItemName":"POISON-ROW"}`},
	}
	idx := 0
	if kind == "write" {
		idx = 1
	}
	var parts []string
	for _, tb := range poisonTables {
		r := rows[tb]
		if tb == bad {
			r += "," + poison[tb][idx]
		}
		parts = append(parts, fmt.Sprintf(`{%q:[%s]}`, tb, r))
	}
	return `{"source":"Jellystics","version":2,"data":[` + strings.Join(parts, ",") + `]}`
}

// A bad row in ANY table, found when the file is read or only when the row is
// written, must reject the whole restore with a 4xx and leave every table of
// the database byte-identical (renamed users, flipped flags, new rows
// included).
func TestRealistic_Backup_FailureInEachTableRollsEverythingBack(t *testing.T) {
	e := rbNewEnv(t)
	installPoisonGuard(t, e.db)
	seedRich(t, e.db)
	e.db.Create(&models.JFItemInfo{Id: "m1", Name: str("Chihiro"), Size: i64(5)})
	e.db.Create(&models.JFPluginData{RowId: "r0", ItemName: str("old"), Source: "plugin"})
	_ = e.repo.Playback.BackfillTracking(context.Background())
	before := e.dumpAll()

	for _, kind := range []string{"type", "write"} {
		for _, tb := range poisonTables {
			t.Run(kind+"/"+tb, func(t *testing.T) {
				name := kind + "-" + tb + ".json"
				e.writeFile(name, poisonedFile(tb, kind))
				code, body := e.restore(name)
				if code < 400 || code >= 500 {
					t.Fatalf("status %d, want a 4xx (invalid content): %s", code, body)
				}
				if !strings.Contains(body, "error") {
					t.Errorf("no error message: %s", body)
				}
				e.assertUnchanged(before, name)
			})
		}
	}
	// The same files without the bad row do apply, proving the rollback
	// above comes from the bad row and not from the file shape.
	good := poisonedFile("none", "type")
	e.writeFile("good.json", good)
	if code, body := e.restore("good.json"); code != http.StatusOK {
		t.Fatalf("good file: %d %s", code, body)
	}
	var name string
	e.db.Raw(`SELECT "Name" FROM jf_users WHERE "Id" = 'u1'`).Scan(&name)
	if name != "RENAMED" {
		t.Errorf("good file not applied: user name %q", name)
	}
}

// Every failed restore closes its log entry as failed (never left "running").
func TestRealistic_Backup_FailedRestoreIsLogged(t *testing.T) {
	e := rbNewEnv(t)
	installPoisonGuard(t, e.db)
	e.writeFile("bad.json", poisonedFile("jf_playback_activity", "write"))
	for i := 0; i < 3; i++ {
		e.restore("bad.json")
	}
	var failed, running int64
	e.db.Raw(`SELECT count(*) FROM jf_logging WHERE "Name" = 'Import JSON Backup' AND "Result" = 'failed'`).Scan(&failed)
	e.db.Raw(`SELECT count(*) FROM jf_logging WHERE "Result" = 'running'`).Scan(&running)
	if failed != 3 || running != 0 {
		t.Errorf("failed=%d running=%d, want 3 and 0", failed, running)
	}
}

// ---- concurrency ----------------------------------------------------------

// The tracker keeps writing plays while a large restore runs: no write is
// lost, none fails (no deadlock / lock timeout), the restore succeeds.
func TestRealistic_Backup_RestoreWhileTrackerWrites(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	e.sqlGenerate(20_000)
	name := e.backup()
	backupPlays := e.count("jf_playback_activity")

	var wg sync.WaitGroup
	var written, failed atomic.Int64
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		base := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			st := base.Add(time.Duration(i) * time.Hour)
			en := st.Add(5 * time.Minute)
			err := e.repo.Playback.Upsert(context.Background(), []models.JFPlaybackActivity{{
				Id: fmt.Sprintf("trk-%d", i), UserId: str("u1"), ItemId: str("trk-item"), MediaType: str("Movie"), NowPlayingItemId: str("trk-item"),
				PlaybackDuration: i64(300), StartedAt: &st, EndedAt: &en, IsView: true, Source: "watchdog",
			}})
			if err != nil {
				failed.Add(1)
				t.Errorf("tracker write %d failed: %v", i, err)
			} else {
				written.Add(1)
			}
			// also keep touching a row the backup contains
			if err := e.db.Exec(`UPDATE jf_playback_activity SET "PausedSeconds" = ? WHERE "Id" = 'g7'`, i).Error; err != nil {
				failed.Add(1)
				t.Errorf("tracker update failed: %v", err)
			}
			time.Sleep(2 * time.Millisecond)
		}
	}()
	time.Sleep(50 * time.Millisecond)
	code, body := e.restore(name)
	close(stop)
	wg.Wait()
	if code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	if written.Load() == 0 {
		t.Fatal("tracker never wrote: test proves nothing")
	}
	var trk int64
	e.db.Raw(`SELECT count(*) FROM jf_playback_activity WHERE "Id" LIKE 'trk-%'`).Scan(&trk)
	if trk != written.Load() {
		t.Errorf("tracker plays in database = %d, written = %d (lost by the restore)", trk, written.Load())
	}
	if got := e.count("jf_playback_activity"); got != backupPlays+trk {
		t.Errorf("plays = %d, want %d backup + %d tracker", got, backupPlays, trk)
	}
	t.Logf("%d tracker writes during the restore", written.Load())
}

// Two restores of the same file launched together (double click) end in the
// same state as one.
func TestRealistic_Backup_ConcurrentRestoresSameFile(t *testing.T) {
	src := rbNewEnv(t)
	seedRich(t, src.db)
	_ = src.repo.Playback.BackfillTracking(context.Background())
	name := src.backup()
	dst := rbOpen(t)
	var wg sync.WaitGroup
	codes := make([]int, 3)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := dst.serve(name)
			codes[i] = w
		}()
	}
	wg.Wait()
	dst.waitIdle()
	for i, c := range codes {
		if c != http.StatusOK {
			t.Errorf("restore %d: status %d", i, c)
		}
	}
	for _, tb := range rbTables {
		if src.digest(tb) != dst.digest(tb) {
			t.Errorf("%s differs after concurrent restores", tb)
		}
	}
}

// ---- idempotence / equivalence -------------------------------------------

func TestRealistic_Backup_RestoreOnPopulatedDatabaseIsIdempotentEverywhere(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	e.db.Create(&models.JFItemInfo{Id: "m1", Size: i64(5), MediaStreams: datatypes.JSON(`[{"Type":"Video"}]`)})
	_ = e.repo.Playback.BackfillTracking(context.Background())
	name := e.backup()
	if code, body := e.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	first := e.dumpAll()
	for i := 0; i < 3; i++ {
		if code, body := e.restore(name); code != http.StatusOK {
			t.Fatalf("restore %d: %d %s", i, code, body)
		}
		e.assertUnchanged(first, fmt.Sprintf("replay %d", i))
	}
}

// normalized returns table -> sorted rows of a backup file, without the
// envelope details that legitimately differ between two backups.
func normalized(t *testing.T, name string) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("data", "backups", name))
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Source  string
		Version int
		Data    []map[string][]json.RawMessage
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, entry := range env.Data {
		for tb, rows := range entry {
			for _, r := range rows {
				var v any
				_ = json.Unmarshal(r, &v)
				b, _ := json.Marshal(v) // canonical key order
				out[tb] = append(out[tb], string(b))
			}
			if _, ok := out[tb]; !ok {
				out[tb] = []string{}
			}
			sort.Strings(out[tb])
		}
	}
	return out
}

func seedCatalogExtras(t *testing.T, e *rbEnv) {
	t.Helper()
	// Music catalog and plugin history.
	e.db.Create(&models.JFMusicArtist{Id: "ar1", LibraryId: str("lib-music"), Name: str("Artist")})
	e.db.Create(&models.JFMusicTrack{Id: "tr-gone", LibraryId: str("lib-music"), ArtistId: str("ar1"), Name: str("Deleted track"), Genres: datatypes.JSON(`["Jazz"]`), Archived: true})
	at := time.Date(2026, 3, 1, 10, 0, 0, 123456000, time.UTC)
	e.db.Create(&models.JFLibraryEvent{Id: "ev1", Kind: "removed", At: at, ItemId: str("tr-gone"), Version: 4})
	e.db.Create(&models.JFUserDataEvent{Id: "ud1", At: at, UserId: str("u1"), ItemId: str("m1"), Kind: "played", Version: 5})
	e.db.Create(&models.JFUserLogin{Id: "lg1", At: at, UserId: str("u1"), Success: true, Version: 6})
	e.db.Create(&models.JFLibrary{Id: "lib-old", Name: str("Old"), Archived: true})
	e.db.Create(&models.JFLibraryItem{Id: "gone", Name: str("Deleted movie"), ParentId: str("lib-old"), Type: str("Movie"), Archived: true})
	e.db.Create(&models.JFLibraryItem{Id: "gone-series", Name: str("Deleted show"), ParentId: str("lib-old"), Type: str("Series"), Archived: true})
	e.db.Create(&models.JFLibrarySeason{Id: "gs1", SeriesId: str("gone-series"), Archived: true})
	e.db.Create(&models.JFLibraryEpisode{Id: "ge1", SeriesId: str("gone-series"), SeasonId: str("gs1"), Archived: true})
	e.db.Create(&models.JFLibraryItem{Id: "orphan-movie", Name: str("Orphan"), Type: str("Movie")})
	e.db.Create(&models.JFLibraryItem{Id: "orphan-series", Name: str("Orphan show"), ParentId: str("deleted-lib"), Type: str("Series")})
	e.db.Create(&models.JFLibraryEpisode{Id: "oe", SeriesId: str("orphan-series")})
	e.db.Create(&models.JFLibrarySeason{Id: "os", SeriesId: str("orphan-series")})
	e.db.Create(&models.JFItemInfo{Id: "m1", Path: str("/media/film.mkv"), Name: str("Chihiro"), Size: i64(8_000_000_000), Bitrate: i64(9_000_000), MediaStreams: datatypes.JSON(`[{"Type":"Video","Width":3840}]`), Type: str("Movie")})
	e.db.Create(&models.JFItemInfo{Id: "gone", Size: i64(1)})
	e.db.Create(&models.JFItemInfo{Id: "no-such-item", Size: i64(2)}) // info of an item that is not (any more) in the catalog
	e.db.Create(&models.JFPluginData{RowId: "r1", ItemName: str("pending"), PlayDuration: i64(30), Source: "plugin"})
}

// backup -> restore (empty db) -> backup gives an equivalent file, with the
// archived, orphan and item_info rows, and the whole database equals the source.
func TestRealistic_Backup_BackupRestoreBackupIsEquivalent(t *testing.T) {
	src := rbNewEnv(t)
	seedRich(t, src.db)
	seedCatalogExtras(t, src)
	_ = src.repo.Playback.BackfillTracking(context.Background())
	first := src.backup()

	dst := rbOpen(t)
	if code, body := dst.restore(first); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	// Second backup must be taken after the first one is old enough to get its own file name.
	time.Sleep(1100 * time.Millisecond)
	second := dst.backup()
	if first == second {
		t.Fatal("second backup reused the first file")
	}
	a, b2 := normalized(t, first), normalized(t, second)
	if len(a) != 13 {
		t.Errorf("first backup has %d tables, want 13: %v", len(a), keys(a))
	}
	for tb, rows := range a {
		if len(rows) != len(b2[tb]) {
			t.Errorf("%s: %d rows then %d rows", tb, len(rows), len(b2[tb]))
			continue
		}
		for i := range rows {
			if rows[i] != b2[tb][i] {
				t.Errorf("%s row %d differs:\n  %s\n  %s", tb, i, rows[i], b2[tb][i])
				break
			}
		}
	}
	for _, tb := range []string{"jf_users", "jf_libraries", "jf_library_items", "jf_library_seasons", "jf_library_episodes", "jf_item_info", "jf_playback_activity", "jf_playback_reporting_plugin_data",
		"jf_music_artists", "jf_music_tracks", "jf_library_events", "jf_user_data_events", "jf_user_logins"} {
		if src.digest(tb) != dst.digest(tb) {
			t.Errorf("%s: %d rows in source, %d after restore", tb, src.count(tb), dst.count(tb))
		}
	}
	// the faithful rows are really in the file
	for tb, want := range map[string]int{"jf_libraries": 4, "jf_library_items": 8, "jf_library_seasons": 4, "jf_library_episodes": 4, "jf_item_info": 3} {
		if len(a[tb]) != want {
			t.Errorf("%s has %d rows in the backup, want %d", tb, len(a[tb]), want)
		}
	}
}

func keys(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// The archived flag is kept as it was (true stays true, false stays false),
// and the UI listings keep hiding archived rows after a restore.
func TestRealistic_Backup_ArchivedFlagKeptAndListingsStillFilter(t *testing.T) {
	src := rbNewEnv(t)
	seedRich(t, src.db)
	seedCatalogExtras(t, src)
	name := src.backup()
	dst := rbOpen(t)
	if code, body := dst.restore(name); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	for _, tb := range []string{"jf_libraries", "jf_library_items", "jf_library_seasons", "jf_library_episodes"} {
		var a, b2 int64
		src.db.Raw(`SELECT count(*) FROM ` + tb + ` WHERE archived`).Scan(&a)
		dst.db.Raw(`SELECT count(*) FROM ` + tb + ` WHERE archived`).Scan(&b2)
		if a == 0 || a != b2 {
			t.Errorf("%s: archived rows %d -> %d", tb, a, b2)
		}
	}
	libs, err := dst.repo.Library.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range libs {
		if l.Id == "lib-old" || l.Archived {
			t.Errorf("Library.List returned archived library %s", l.Id)
		}
	}
	items, _ := dst.repo.Item.ListByParent(context.Background(), "lib-old")
	if len(items) != 0 {
		t.Errorf("ListByParent returned %d archived items", len(items))
	}
}

// ---- formats --------------------------------------------------------------

// A backup written before this change (no "version", no jf_item_info key, no
// archived rows) still restores fully, and restoring it does not wipe what
// the newer tables hold.
func TestRealistic_Backup_PreviousFormatWithoutNewKeys(t *testing.T) {
	e := rbNewEnv(t)
	e.db.Create(&models.JFItemInfo{Id: "keep", Size: i64(42)})
	old := `{"source":"Jellystics","data":[
	  {"jf_libraries":[{"Id":"l1","Name":"Films"}]},
	  {"jf_library_items":[{"Id":"m1","Name":"Film","ParentId":"l1","Type":"Movie"}]},
	  {"jf_library_seasons":[]},{"jf_library_episodes":[]},
	  {"jf_users":[{"Id":"u1","Name":"A"}]},
	  {"jf_playback_activity":[{"Id":"p1","UserId":"u1","NowPlayingItemId":"m1","PlaybackDuration":9}]},
	  {"jf_playback_reporting_plugin_data":[]},
	  {"jf_item_info":[]}]}`
	e.writeFile("v1.json", old)
	if code, body := e.restore("v1.json"); code != http.StatusOK {
		t.Fatalf("v1 backup: %d %s", code, body)
	}
	if e.count("jf_library_items") != 1 || e.count("jf_playback_activity") != 1 || e.count("jf_users") != 1 {
		t.Errorf("v1 rows missing")
	}
	var arch bool
	e.db.Raw(`SELECT archived FROM jf_library_items WHERE "Id" = 'm1'`).Scan(&arch)
	if arch {
		t.Errorf("row without archived key restored as archived")
	}
	if e.count("jf_item_info") != 1 {
		t.Errorf("an empty jf_item_info list must not delete existing rows")
	}
	// and with no item_info key at all
	e.writeFile("v0.json", `[{"jf_users":[{"Id":"u2"}]}]`)
	if code, body := e.restore("v0.json"); code != http.StatusOK {
		t.Fatalf("plain array backup: %d %s", code, body)
	}
	// saved by a Windows editor: UTF-8 byte order mark
	e.writeFile("bom.json", "\xef\xbb\xbf"+`[{"jf_users":[{"Id":"u3"}]}]`)
	if code, body := e.restore("bom.json"); code != http.StatusOK {
		t.Fatalf("backup with a byte order mark: %d %s", code, body)
	}
	if e.count("jf_users") != 3 {
		t.Errorf("users = %d, want 3", e.count("jf_users"))
	}
}

func TestRealistic_Backup_VersionHandling(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	before := e.dumpAll()
	body := func(v string) string {
		return `{"source":"Jellystics","version":` + v + `,"data":[{"jf_users":[{"Id":"u1","Name":"VERSIONED"}]}]}`
	}
	for _, v := range []string{"3", "99", "2147483648", `"two"`, "-1.5", "[]"} {
		e.writeFile("v.json", body(v))
		code, resp := e.restore("v.json")
		if v == "-1.5" || v == "[]" || v == `"two"` || v == "3" || v == "99" || v == "2147483648" {
			if code != http.StatusBadRequest {
				t.Errorf("version %s: status %d (%s), want 400", v, code, resp)
			}
		}
		e.assertUnchanged(before, "version "+v)
	}
	for _, v := range []string{"1", "2", "0"} {
		e.writeFile("v.json", body(v))
		if code, resp := e.restore("v.json"); code != http.StatusOK {
			t.Errorf("version %s: status %d %s, want 200", v, code, resp)
		}
	}
}

func TestRealistic_Backup_MoreNotABackupShapes(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	before := e.dumpAll()
	for n, body := range map[string]string{
		"empty-array":         `[]`,
		"empty-object":        `{}`,
		"array-of-empty-objs": `[{}, {}]`,
		"array-of-null":       `[null]`,
		"array-of-arrays":     `[[1],[2]]`,
		"only-unknown-tables": `[{"jf_future":[{"a":1}]}]`,
		"envelope-empty-data": `{"source":"Jellystics","data":[]}`,
		"envelope-null-data":  `{"source":"Jellystics","data":null}`,
		"envelope-string":     `{"source":"Jellystics","data":"x"}`,
		"other-source":        `{"source":"Other","data":[{"jf_users":[{"Id":"x"}]}]}`,
		"jellystat-no-tables": `[{"tableName":""}]`,
		"bool":                `true`,
		"string":              `"backup"`,
		"trailing-garbage":    `{"source":"Jellystics","data":[{"jf_users":[{"Id":"x"}]}]} xx`,
	} {
		e.writeFile(n+".json", body)
		code, resp := e.restore(n + ".json")
		if code != http.StatusBadRequest {
			t.Errorf("%s: status %d (%s), want 400", n, code, resp)
		}
		e.assertUnchanged(before, n)
	}
}

// A file cut at any point is refused with a 4xx and writes nothing.
func TestRealistic_Backup_TruncatedAtManyPoints(t *testing.T) {
	e := rbNewEnv(t)
	seedRich(t, e.db)
	seedCatalogExtras(t, e)
	name := e.backup()
	raw, _ := os.ReadFile(filepath.Join("data", "backups", name))
	e.db.Exec(`UPDATE jf_users SET "Name" = 'changed after backup'`)
	before := e.dumpAll()
	for i := 1; i < 40; i++ {
		cut := len(raw) * i / 40
		e.writeFile("cut.json", string(raw[:cut]))
		code, resp := e.restore("cut.json")
		if code < 400 || code >= 500 {
			t.Fatalf("cut at %d/%d: status %d: %s", cut, len(raw), code, resp)
		}
	}
	e.assertUnchanged(before, "truncated files")
	// corrupted (not cut) at a few points: a stray brace, a NUL byte, a doubled comma.
	for i, mut := range []func(string) string{
		func(s string) string { return strings.Replace(s, `"Id"`, `"Id"}`, 1) },
		func(s string) string { return strings.Replace(s, `"jf_users"`, "\"jf_users\x00\"", 1) },
		func(s string) string { return strings.Replace(s, `},`, `},,`, 1) },
		func(s string) string { return strings.Replace(s, `"data": [`, `"data": {`, 1) },
	} {
		e.writeFile("mut.json", mut(string(raw)))
		if code, resp := e.restore("mut.json"); code < 400 || code >= 500 {
			t.Errorf("mutation %d: status %d: %s", i, code, resp)
		}
	}
	e.assertUnchanged(before, "corrupted files")
}

// Every column of a play / item / user given every kind of wrong JSON value
// is either accepted (and then stored) or refused with a 4xx and nothing
// written. Never a 5xx, never a panic, never a half restore.
func TestRealistic_Backup_UnexpectedJSONTypesPerColumn(t *testing.T) {
	if testing.Short() {
		t.Skip("long matrix")
	}
	e := rbNewEnv(t)
	seedRich(t, e.db)
	_ = e.repo.Playback.BackfillTracking(context.Background())

	rowOf := func(v any) map[string]any {
		b, _ := json.Marshal(v)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return m
	}
	var play models.JFPlaybackActivity
	e.db.Where(`"Id" = 'play-000'`).First(&play)
	var item models.JFLibraryItem
	e.db.Where(`"Id" = 'm1'`).First(&item)
	var user models.JFUser
	e.db.Where(`"Id" = 'u1'`).First(&user)
	var info = models.JFItemInfo{Id: "m1", Path: str("/p"), Name: str("n"), Size: i64(1), Bitrate: i64(2), MediaStreams: datatypes.JSON(`[]`), Type: str("Movie")}

	bad := []string{`null`, `"x"`, `1.5`, `true`, `[1]`, `{"a":1}`, `"\u0000"`}
	targets := []struct {
		table string
		row   map[string]any
	}{{"jf_playback_activity", rowOf(play)}, {"jf_library_items", rowOf(item)}, {"jf_users", rowOf(user)}, {"jf_item_info", rowOf(info)}}
	cases, accepted, refused := 0, 0, 0
	for _, tg := range targets {
		var cols []string
		for k := range tg.row {
			cols = append(cols, k)
		}
		sort.Strings(cols)
		for _, col := range cols {
			for _, bv := range bad {
				row := make(map[string]json.RawMessage, len(tg.row))
				for k, v := range tg.row {
					b, _ := json.Marshal(v)
					row[k] = b
				}
				row[col] = json.RawMessage(bv)
				rb, _ := json.Marshal(row)
				e.writeFile("t.json", fmt.Sprintf(`{"source":"Jellystics","version":2,"data":[{%q:[%s]}]}`, tg.table, rb))
				before := e.digest(tg.table)
				code := e.serve("t.json")
				resp := bv
				cases++
				switch {
				case code == http.StatusOK:
					accepted++
					e.waitIdle() // background backfill rewrites rows: let it finish before the next baseline
				case code == http.StatusBadRequest || code == http.StatusUnprocessableEntity:
					refused++
					if e.digest(tg.table) != before {
						t.Errorf("%s.%s=%s refused (%d) but the table changed", tg.table, col, bv, code)
					}
				default:
					t.Errorf("%s.%s=%s: status %d: %s", tg.table, col, bv, code, resp)
				}
			}
		}
	}
	e.waitIdle()
	t.Logf("%d cases: %d accepted, %d refused", cases, accepted, refused)
	// the typed numbers given as strings are the supported legacy coercion
	e.writeFile("coerce.json", `{"source":"Jellystics","data":[{"jf_library_items":[{"Id":"coerce","RunTimeTicks":"123","ProductionYear":"1999","CommunityRating":"7.5"}]},{"jf_playback_activity":[{"Id":"pc","PlaybackDuration":"77"}]}]}`)
	if code, resp := e.restore("coerce.json"); code != http.StatusOK {
		t.Fatalf("coercion: %d %s", code, resp)
	}
}

// ---- volume ---------------------------------------------------------------

// 50 000 plays + catalog + item info: one transaction must stay fast and its
// memory footprint bounded (the file is decoded once, then dropped).
func TestRealistic_Backup_LargeRestoreTimeAndMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("volume test")
	}
	src := rbNewEnv(t)
	seedRich(t, src.db)
	src.sqlGenerate(50_000)
	_ = src.repo.Playback.BackfillTracking(context.Background())
	name := src.backup()
	fi, _ := os.Stat(filepath.Join("data", "backups", name))
	t.Logf("backup file: %.1f MB", float64(fi.Size())/1e6)

	dst := rbOpen(t)
	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	var peak atomic.Uint64
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			if m.HeapInuse > peak.Load() {
				peak.Store(m.HeapInuse)
			}
			select {
			case <-stop:
				return
			case <-time.After(25 * time.Millisecond):
			}
		}
	}()
	begin := time.Now()
	code, body := dst.restore(name)
	elapsed := time.Since(begin)
	close(stop)
	<-done
	if code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	growth := int64(peak.Load()) - int64(base.HeapInuse)
	t.Logf("restore of %.1f MB: %v, heap growth %.0f MB", float64(fi.Size())/1e6, elapsed, float64(growth)/1e6)
	if elapsed > 90*time.Second {
		t.Errorf("restore took %v", elapsed)
	}
	if limit := int64(fi.Size())*12 + 150e6; growth > limit {
		t.Errorf("heap grew by %.0f MB for a %.1f MB file (limit %.0f MB)", float64(growth)/1e6, float64(fi.Size())/1e6, float64(limit)/1e6)
	}
	for _, tb := range []string{"jf_playback_activity", "jf_library_items", "jf_item_info"} {
		if src.digest(tb) != dst.digest(tb) {
			t.Errorf("%s differs after the large restore", tb)
		}
	}
}

// serve restores a file and returns the status without waiting for the
// background work (usable from several goroutines).
func (e *rbEnv) serve(name string) int {
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/backup/restore/"+url.PathEscape(name), nil))
	return w.Code
}

// installPoisonGuard makes PostgreSQL refuse, at write time, any row of the
// restored tables that contains POISON-ROW: a data error that only shows up
// once the row is written, after the file was read and validated.
func installPoisonGuard(t *testing.T, db *gorm.DB) {
	t.Helper()
	stmts := []string{`
		CREATE OR REPLACE FUNCTION test_poison_guard() RETURNS trigger AS $$
		BEGIN
			IF to_jsonb(NEW)::text LIKE '%POISON-ROW%' THEN
				RAISE EXCEPTION 'poison row refused' USING ERRCODE = '23514';
			END IF;
			RETURN NEW;
		END $$ LANGUAGE plpgsql`}
	for _, tb := range poisonTables {
		stmts = append(stmts, `CREATE TRIGGER poison_guard BEFORE INSERT OR UPDATE ON `+tb+
			` FOR EACH ROW EXECUTE FUNCTION test_poison_guard()`)
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			t.Fatalf("poison guard: %v", err)
		}
	}
}

// A NUL byte in a restored text value is cleaned like on every other write
// path (sync, tracker, import): it must neither fail the restore nor be stored.
func TestRealistic_Backup_NulBytesAreCleanedNotFatal(t *testing.T) {
	e := rbNewEnv(t)
	body := `{"source":"Jellystics","version":2,"data":[
		{"jf_users":[{"Id":"nul-u","Name":"a\u0000b"}]},
		{"jf_libraries":[{"Id":"nul-lib","Name":"a\u0000b"}]},
		{"jf_library_items":[{"Id":"nul-it","Name":"a\u0000b"}]},
		{"jf_library_seasons":[{"Id":"nul-se","Name":"a\u0000b"}]},
		{"jf_library_episodes":[{"Id":"nul-ep","Name":"a\u0000b"}]},
		{"jf_item_info":[{"Id":"nul-ii","Name":"a\u0000b"}]},
		{"jf_playback_reporting_plugin_data":[{"RowId":"nul-pd","ItemName":"a\u0000b"}]},
		{"jf_playback_activity":[{"Id":"nul-play","NowPlayingItemName":"a\u0000b","PlaybackDuration":60}]}
	]}`
	e.writeFile("nul.json", body)
	if code, out := e.restore("nul.json"); code != http.StatusOK {
		t.Fatalf("a NUL byte must be cleaned, not fatal: %d %s", code, out)
	}
	for _, c := range []struct{ table, col, id, key string }{
		{"jf_users", "Name", "nul-u", "Id"},
		{"jf_libraries", "Name", "nul-lib", "Id"},
		{"jf_library_items", "Name", "nul-it", "Id"},
		{"jf_library_seasons", "Name", "nul-se", "Id"},
		{"jf_library_episodes", "Name", "nul-ep", "Id"},
		{"jf_item_info", "Name", "nul-ii", "Id"},
		{"jf_playback_reporting_plugin_data", "ItemName", "nul-pd", "rowid"},
		{"jf_playback_activity", "NowPlayingItemName", "nul-play", "Id"},
	} {
		var got string
		e.db.Raw(`SELECT "`+c.col+`" FROM `+c.table+` WHERE "`+c.key+`" = ?`, c.id).Scan(&got)
		if got != "ab" {
			t.Errorf("%s.%s = %q, want the NUL byte removed (\"ab\")", c.table, c.col, got)
		}
	}
}
