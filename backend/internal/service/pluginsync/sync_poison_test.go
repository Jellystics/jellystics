package pluginsync

import (
	"bytes"
	"fmt"
	"log"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// helpers

// servePages makes the raw plugin serve the given pages in order: page i is
// returned for since == i*100 and its cursor is (i+1)*100. Returns the call
// counter of the Plays endpoint.
func servePages(t *testing.T, p *rawPlugin, pages [][]string) *atomic.Int64 {
	t.Helper()
	var calls atomic.Int64
	last := int64(len(pages)) * 100
	p.cursor = last
	p.pages["Plays"] = func(since int64, _ int) string {
		calls.Add(1)
		i := int(since / 100)
		if since >= last || i >= len(pages) {
			return fmt.Sprintf(`{"items":[],"next":%d,"hasMore":false}`, since)
		}
		return fmt.Sprintf(`{"items":[%s],"next":%d,"hasMore":%v}`, strings.Join(pages[i], ","), (i+1)*100, i < len(pages)-1)
	}
	return &calls
}

// poisonPlay is a play Postgres rejects whatever the sanitising: a pause
// count overflowing the int4 column.
func poisonPlay(t *testing.T, id string, at time.Time, source string) string {
	t.Helper()
	pl := moviePlay(id, at, 60_000)
	pl.Source, pl.PauseCount = source, 3_000_000_000
	return playJSON(t, pl)
}

func goodPlay(t *testing.T, id string, at time.Time, ms int64, source string) string {
	t.Helper()
	pl := moviePlay(id, at, ms)
	pl.Source = source
	pl.ItemId = "item-" + id
	return playJSON(t, pl)
}

func durationOf(t *testing.T, db *gorm.DB, id string) int64 {
	t.Helper()
	var d int64
	if err := db.Raw(`SELECT COALESCE("PlaybackDuration", -1) FROM jf_playback_activity WHERE "Id" = ?`, id).Scan(&d).Error; err != nil {
		t.Fatal(err)
	}
	return d
}

func mustRun(t *testing.T, s *Service) Result {
	t.Helper()
	res, err := s.Run(ctx)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	return res
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

// ---------------------------------------------------------------------------
// duplicated ids

// The same id three times in one page, with three different contents: the last
// one wins; the others of the page are untouched.
func TestPoison_TripleDuplicateIdLastWins(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{{
		goodPlay(t, "dup", t0, 10_000, "plugin"),
		goodPlay(t, "other", t0.Add(time.Hour), 70_000, "plugin"),
		goodPlay(t, "dup", t0, 20_000, "plugin"),
		goodPlay(t, "dup", t0, 95_000, "plugin"),
	}})
	mustRun(t, s)
	if n := countRows(t, db, "true"); n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
	if d := durationOf(t, db, "dup"); d != 95 {
		t.Errorf("dup = %d s, want 95 (the last version)", d)
	}
	if st := state(t, s); st.LastError != nil || st.CursorPlays != 100 || !st.Healthy {
		t.Errorf("state = %+v", st)
	}
}

func TestPoison_TripleDuplicateImportLastWins(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{{
		goodPlay(t, "pbr-9", t0, 300_000, "import-pbr"),
		goodPlay(t, "pbr-9", t0, 400_000, "import-pbr"),
		goodPlay(t, "pbr-9", t0, 500_000, "import-pbr"),
		goodPlay(t, "js-1", t0.Add(5*time.Hour), 200_000, "import-jellystics"),
		goodPlay(t, "js-1", t0.Add(5*time.Hour), 250_000, "import-jellystics"),
	}})
	mustRun(t, s)
	if n := countRows(t, db, "true"); n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
	if d := durationOf(t, db, "pbr-9"); d != 500 {
		t.Errorf("pbr-9 = %d, want 500", d)
	}
	if d := durationOf(t, db, "js-1"); d != 250 {
		t.Errorf("js-1 = %d, want 250", d)
	}
}

// The duplicate spans two pages (an open checkpoint, then its closed version):
// one row, the later page wins, cursor at the end.
func TestPoison_DuplicatesAcrossTwoPages(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{
		{goodPlay(t, "a", t0, 10_000, "plugin"), goodPlay(t, "b", t0.Add(time.Hour), 20_000, "plugin")},
		{goodPlay(t, "a", t0, 90_000, "plugin"), goodPlay(t, "c", t0.Add(2*time.Hour), 30_000, "plugin")},
	})
	mustRun(t, s)
	if n, secs := countRows(t, db, "true"), totalSeconds(t, db); n != 3 || secs != 90+20+30 {
		t.Fatalf("rows = %d, total = %d s; want 3 rows, 140 s", n, secs)
	}
}

// A page mixing the three sources with duplicates of each.
func TestPoison_DuplicatesInEverySourceOfOnePage(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{{
		goodPlay(t, "p1", t0, 10_000, "plugin"),
		goodPlay(t, "pbr-1", t0.Add(24*time.Hour), 100_000, "import-pbr"),
		goodPlay(t, "js-1", t0.Add(48*time.Hour), 100_000, "import-jellystics"),
		goodPlay(t, "p1", t0, 11_000, "plugin"),
		goodPlay(t, "pbr-1", t0.Add(24*time.Hour), 101_000, "import-pbr"),
		goodPlay(t, "js-1", t0.Add(48*time.Hour), 102_000, "import-jellystics"),
	}})
	mustRun(t, s)
	if n := countRows(t, db, "true"); n != 3 {
		t.Fatalf("rows = %d, want 3", n)
	}
	if durationOf(t, db, "p1") != 11 || durationOf(t, db, "pbr-1") != 101 || durationOf(t, db, "js-1") != 102 {
		t.Errorf("durations = %d %d %d", durationOf(t, db, "p1"), durationOf(t, db, "pbr-1"), durationOf(t, db, "js-1"))
	}
}

// ---------------------------------------------------------------------------
// NUL bytes / broken UTF-8

// Every text field of a plugin play carries a NUL: the play is stored cleaned
// for each of them, and the sync is healthy.
func TestPoison_NulInEveryTextField(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	typ := reflect.TypeOf(jellyfin.JellysticsPlay{})
	var items []string
	var ids []string
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Type != reflect.TypeOf((*string)(nil)) {
			continue
		}
		pl := moviePlay("nul-"+f.Name, t0.Add(time.Duration(len(items))*time.Hour), 60_000)
		pl.ItemId = fmt.Sprintf("item-%d", len(items))
		val := "a\x00b"
		if f.Name == "ItemType" {
			val = "Mov\x00ie" // must stay a tracked type once cleaned
		}
		reflect.ValueOf(&pl).Elem().Field(i).Set(reflect.ValueOf(sptr(val)))
		items = append(items, playJSON(t, pl))
		ids = append(ids, pl.Id)
	}
	if len(items) < 25 {
		t.Fatalf("only %d text fields exercised", len(items))
	}
	// Non-pointer text fields too.
	for _, field := range []string{"UserId", "ItemId", "State", "Source"} {
		pl := moviePlay("nul-str-"+field, t0.Add(time.Duration(len(items))*time.Hour), 60_000)
		pl.ItemId = fmt.Sprintf("item-%d", len(items))
		reflect.ValueOf(&pl).Elem().FieldByName(field).SetString("a\x00b")
		if field == "Source" {
			pl.Source = "plu\x00gin"
		}
		items = append(items, playJSON(t, pl))
		ids = append(ids, pl.Id)
	}
	servePages(t, p, [][]string{items})
	mustRun(t, s)
	if n := countRows(t, db, `"Id" LIKE 'nul-%'`); n != int64(len(ids)) {
		t.Fatalf("stored %d of %d plays with a NUL field", n, len(ids))
	}
	if st := state(t, s); st.LastError != nil || st.CursorPlays != 100 {
		t.Errorf("state = %+v", st)
	}
	var user string
	db.Raw(`SELECT "UserName" FROM jf_playback_activity WHERE "Id" = 'nul-UserName'`).Scan(&user)
	if user != "ab" {
		t.Errorf("UserName = %q, want ab", user)
	}
}

// Targeted: the fields the stats read (names, client, device, languages).
func TestPoison_NulCleanedValuesAreExact(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	pl := moviePlay("exact", t0, 120_000)
	pl.UserName, pl.ItemName, pl.Client = sptr("al\x00ice"), sptr("Bad\x00Name"), sptr("Jelly\x00fin")
	pl.DeviceName, pl.DeviceId = sptr("Living\x00Room"), sptr("dev\x00-1")
	pl.AudioLanguage, pl.SubtitleLanguage = sptr("fr\x00a"), sptr("en\x00g")
	pl.SeriesName, pl.AlbumName = sptr("Se\x00ries"), sptr("Al\x00bum")
	pl.RemoteEndPoint, pl.ApplicationVersion = sptr("1.2.3.\x004"), sptr("10.\x009")
	pl.TranscodeReasons = jellyfin.EmbeddedJSON(`["AudioCodec\u0000NotSupported","ContainerNotSupported"]`)
	pl.StreamChanges = jellyfin.EmbeddedJSON(`[{"note":"x\u0000y"}]`)
	servePages(t, p, [][]string{{playJSON(t, pl)}})
	mustRun(t, s)
	got := plays(t, db)
	if len(got) != 1 {
		t.Fatalf("plays = %d", len(got))
	}
	g := got[0]
	check := func(name string, v *string, want string) {
		t.Helper()
		if v == nil || *v != want {
			t.Errorf("%s = %v, want %q", name, v, want)
		}
	}
	check("UserName", g.UserName, "alice")
	check("NowPlayingItemName", g.NowPlayingItemName, "BadName")
	check("Client", g.Client, "Jellyfin")
	check("DeviceName", g.DeviceName, "LivingRoom")
	check("DeviceId", g.DeviceId, "dev-1")
	check("AudioLanguage", g.AudioLanguage, "fra")
	check("SubtitleLanguage", g.SubtitleLanguage, "eng")
	check("RemoteEndPoint", g.RemoteEndPoint, "1.2.3.4")
	check("ApplicationVersion", g.ApplicationVersion, "10.9")
	if !strings.Contains(string(g.TranscodeReasons), "AudioCodecNotSupported") {
		t.Errorf("TranscodeReasons = %s", g.TranscodeReasons)
	}
}

// Broken UTF-8 sent by the plugin (not valid UTF-8 on the wire) is stored with
// the replacement character, not rejected.
func TestPoison_BrokenUTF8OnTheWire(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	raw := `{"id":"u8","userId":"u1","itemId":"i1","itemType":"Movie","itemName":"caf` + "\xc3" + `-bad` + "\xff\xfe" + `","startedAt":"2026-11-20T20:00:00Z",` +
		`"watchedMs":90000,"state":"closed","source":"plugin","version":1,"lastEventAt":"2026-11-20T20:01:30Z"}`
	servePages(t, p, [][]string{{raw}})
	mustRun(t, s)
	var name string
	db.Raw(`SELECT "NowPlayingItemName" FROM jf_playback_activity WHERE "Id" = 'u8'`).Scan(&name)
	if !strings.HasPrefix(name, "caf") || strings.ContainsRune(name, 0) {
		t.Fatalf("name = %q", name)
	}
}

// Ids with NUL (play id, user, item): lookups and keys must not break the page.
func TestPoison_NulInIds(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	pl := moviePlay("pl\x00ay", t0, 60_000)
	pl.UserId, pl.ItemId = "us\x00er", "mov\x00ie"
	ok := moviePlay("fine", t0.Add(time.Hour), 60_000)
	servePages(t, p, [][]string{{playJSON(t, pl), playJSON(t, ok)}})
	mustRun(t, s)
	if n := countRows(t, db, `"Id" IN ('play','fine')`); n != 2 {
		t.Fatalf("stored = %d, want 2", n)
	}
	var u, i string
	db.Raw(`SELECT "UserId","ItemId" FROM jf_playback_activity WHERE "Id" = 'play'`).Row().Scan(&u, &i)
	if u != "user" || i != "movie" {
		t.Errorf("ids = %q %q", u, i)
	}
}

// NUL in the other tables (library / user-data events, logins): they do not
// fail the run either.
func TestPoison_NulInAnnexTables(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{{goodPlay(t, "x", t0, 60_000, "plugin")}})
	p.pages["LibraryEvents"] = func(since int64, _ int) string {
		if since > 0 {
			return `{"items":[],"next":2,"hasMore":false}`
		}
		return `{"items":[{"id":"le1","kind":"added","at":"2026-11-20T20:00:00Z","itemName":"Bad\u0000Name","version":1},` +
			`{"id":"le1","kind":"added","at":"2026-11-20T20:00:00Z","itemName":"Dup","version":2}],"next":2,"hasMore":false}`
	}
	p.pages["Logins"] = func(since int64, _ int) string {
		if since > 0 {
			return `{"items":[],"next":1,"hasMore":false}`
		}
		return `{"items":[{"id":"lg1","at":"2026-11-20T20:00:00Z","userName":"al\u0000ice","client":"c\u0000","deviceName":"d\u0000","success":true,"version":1}],"next":1,"hasMore":false}`
	}
	p.pages["UserDataEvents"] = func(since int64, _ int) string {
		if since > 0 {
			return `{"items":[],"next":1,"hasMore":false}`
		}
		return `{"items":[{"id":"ud1","at":"2026-11-20T20:00:00Z","userId":"u\u00001","itemId":"i","kind":"played","reason":"r\u0000","version":1}],"next":1,"hasMore":false}`
	}
	p.cursor = 100
	mustRun(t, s)
	var n string
	db.Raw(`SELECT "ItemName" FROM jf_library_events WHERE "Id" = 'le1'`).Scan(&n)
	if n != "Dup" {
		t.Errorf("library event name = %q, want the last duplicate", n)
	}
	var c int64
	db.Raw(`SELECT count(*) FROM jf_user_logins`).Scan(&c)
	if c != 1 {
		t.Errorf("logins = %d", c)
	}
	db.Raw(`SELECT count(*) FROM jf_user_data_events`).Scan(&c)
	if c != 1 {
		t.Errorf("user data events = %d", c)
	}
	if st := state(t, s); st.LastError != nil {
		t.Errorf("last error = %v", *st.LastError)
	}
}

// ---------------------------------------------------------------------------
// poisoned rows the sanitising cannot repair (safety net)

// A row Postgres rejects must not hide the valid plays around it, for each
// source.
func TestPoison_RowIsolatedForEverySource(t *testing.T) {
	for _, src := range []string{"plugin", "import-pbr", "import-jellystics"} {
		t.Run(src, func(t *testing.T) {
			p := newRawPlugin(t)
			s, db := newRawService(t, p)
			prefix := map[string]string{"plugin": "", "import-pbr": "pbr-", "import-jellystics": "js-"}[src]
			servePages(t, p, [][]string{{
				goodPlay(t, prefix+"good-1", t0, 60_000, src),
				poisonPlay(t, prefix+"bad", t0.Add(time.Hour), src),
				goodPlay(t, prefix+"good-2", t0.Add(2*time.Hour), 70_000, src),
			}})
			logs := captureLog(t)
			res := mustRun(t, s)
			if n := countRows(t, db, "true"); n != 2 {
				t.Fatalf("rows = %d, want the 2 good plays", n)
			}
			if countRows(t, db, `"Id" LIKE '%bad'`) != 0 {
				t.Error("the poison play was stored")
			}
			if res.Plays != 2 {
				t.Errorf("Result.Plays = %d, want 2 (skipped rows are not counted)", res.Plays)
			}
			if st := state(t, s); st.LastError != nil || st.CursorPlays != 100 || !st.Healthy {
				t.Errorf("state = %+v: the cursor must advance past the poison row", st)
			}
			if !strings.Contains(logs.String(), prefix+"bad") {
				t.Errorf("the faulty row is not named in the log:\n%.600s", logs.String())
			}
		})
	}
}

// Several poison rows scattered in one page and in a following page.
func TestPoison_SeveralPoisonRowsAcrossPages(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	var page1, page2 []string
	var wantN, wantSecs int64
	for i := 0; i < 40; i++ {
		at := t0.Add(time.Duration(i) * time.Hour)
		if i%5 == 0 {
			page1 = append(page1, poisonPlay(t, fmt.Sprintf("bad-a-%d", i), at, "plugin"))
			continue
		}
		page1 = append(page1, goodPlay(t, fmt.Sprintf("ok-a-%d", i), at, int64(60+i)*1000, "plugin"))
		wantN++
		wantSecs += int64(60 + i)
	}
	for i := 0; i < 25; i++ {
		at := t0.Add(time.Duration(100+i) * time.Hour)
		if i == 0 || i == 24 || i == 12 {
			page2 = append(page2, poisonPlay(t, fmt.Sprintf("bad-b-%d", i), at, "plugin"))
			continue
		}
		page2 = append(page2, goodPlay(t, fmt.Sprintf("ok-b-%d", i), at, int64(100+i)*1000, "plugin"))
		wantN++
		wantSecs += int64(100 + i)
	}
	servePages(t, p, [][]string{page1, page2})
	mustRun(t, s)
	if n, secs := countRows(t, db, "true"), totalSeconds(t, db); n != wantN || secs != wantSecs {
		t.Fatalf("rows = %d, total = %d s; want %d rows, %d s (computed from the input)", n, secs, wantN, wantSecs)
	}
	if st := state(t, s); st.CursorPlays != 200 || st.LastError != nil {
		t.Errorf("state = %+v", st)
	}
}

// Every row of the page is bad: the run succeeds, the cursor still advances
// and the next run does not loop on the same page.
func TestPoison_AllRowsBadStillAdvancesTheCursor(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	var bad []string
	for i := 0; i < 30; i++ {
		bad = append(bad, poisonPlay(t, fmt.Sprintf("bad-%d", i), t0.Add(time.Duration(i)*time.Hour), "plugin"))
	}
	calls := servePages(t, p, [][]string{bad})
	done := make(chan struct{})
	go func() {
		defer close(done)
		mustRun(t, s)
	}()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("a page of poison rows did not terminate")
	}
	if n := countRows(t, db, "true"); n != 0 {
		t.Fatalf("rows = %d", n)
	}
	st := state(t, s)
	if st.CursorPlays != 100 || st.LastError != nil {
		t.Fatalf("state = %+v: cursor must be past the bad page", st)
	}
	before := calls.Load()
	mustRun(t, s)
	if got := calls.Load() - before; got != 1 {
		t.Errorf("second run read %d pages, want 1 (the empty tail only)", got)
	}
}

// The poison page sits in the middle of a long backlog: what follows still
// arrives in the same run.
func TestPoison_BacklogBehindABadPageIsReached(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	pages := [][]string{
		{goodPlay(t, "g1", t0, 60_000, "plugin")},
		{poisonPlay(t, "b1", t0.Add(time.Hour), "plugin"), poisonPlay(t, "b2", t0.Add(2*time.Hour), "plugin")},
		{goodPlay(t, "g2", t0.Add(3*time.Hour), 60_000, "plugin")},
	}
	servePages(t, p, pages)
	mustRun(t, s)
	if n := countRows(t, db, `"Id" IN ('g1','g2')`); n != 2 {
		t.Fatal("the backlog behind the poison page was not stored")
	}
	if st := state(t, s); st.CursorPlays != 300 {
		t.Errorf("cursor = %d, want 300", st.CursorPlays)
	}
}

// Duplicate ids AND a poison row in the same page, all three sources: the
// duplicates collapse, the poison is isolated, nothing else is lost.
func TestPoison_DuplicatesAndPoisonInTheSamePage(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{{
		goodPlay(t, "a", t0, 10_000, "plugin"),
		poisonPlay(t, "bad", t0.Add(time.Hour), "plugin"),
		goodPlay(t, "a", t0, 55_000, "plugin"),
		goodPlay(t, "pbr-1", t0.Add(24*time.Hour), 100_000, "import-pbr"),
		poisonPlay(t, "pbr-bad", t0.Add(25*time.Hour), "import-pbr"),
		goodPlay(t, "pbr-1", t0.Add(24*time.Hour), 120_000, "import-pbr"),
		poisonPlay(t, "bad", t0.Add(time.Hour), "plugin"),
		goodPlay(t, "z", t0.Add(48*time.Hour), 30_000, "plugin"),
	}})
	mustRun(t, s)
	if n, secs := countRows(t, db, "true"), totalSeconds(t, db); n != 3 || secs != 55+120+30 {
		t.Fatalf("rows = %d, total = %d s; want 3 rows, 205 s", n, secs)
	}
}

// ---------------------------------------------------------------------------
// crash / replay / idempotence

// The sync dies on the second page (plugin 500): the first page and its cursor
// are kept; the next run resumes and the final state equals the ground truth.
func TestPoison_ResumeAfterCrashMidBacklog(t *testing.T) {
	f := newFakePlugin(t)
	f.set(func(f *fakePlugin) { f.pageSize = 100 })
	s, db := newTestService(t, f)
	var wantSecs int64
	for i := 0; i < 350; i++ {
		pl := moviePlay(fmt.Sprintf("p%03d", i), t0.Add(time.Duration(i)*3*time.Hour), int64(60_000+i*1000))
		pl.ItemId = fmt.Sprintf("movie-%d", i%7)
		pl.Version = 0
		if i%50 == 7 {
			pl.PauseCount = 3_000_000_000 // poison: never stored
		} else {
			wantSecs += int64(60 + i)
		}
		f.putPlay(pl)
	}
	f.set(func(f *fakePlugin) { f.failOn["/Jellystics/Plays"] = 2 })
	if _, err := s.Run(ctx); err == nil {
		t.Fatal("the injected plugin failure did not surface")
	}
	st := state(t, s)
	if st.CursorPlays != 100 {
		t.Fatalf("cursor after the crash = %d, want 100 (page 1 kept)", st.CursorPlays)
	}
	mustRun(t, s)
	var want int64
	for i := 0; i < 350; i++ {
		if i%50 != 7 {
			want++
		}
	}
	if n, secs := countRows(t, db, "true"), totalSeconds(t, db); n != want || secs != wantSecs {
		t.Fatalf("rows = %d, total = %d s; want %d rows, %d s", n, secs, want, wantSecs)
	}
}

// Rewinding the cursors (restore / "resync") over data holding duplicates, NUL
// and poison replays to the exact same table.
func TestPoison_ReplayIsIdempotent(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	servePages(t, p, [][]string{
		{
			goodPlay(t, "a", t0, 10_000, "plugin"), goodPlay(t, "a", t0, 20_000, "plugin"),
			poisonPlay(t, "bad", t0.Add(time.Hour), "plugin"),
			func() string {
				pl := moviePlay("nul", t0.Add(2*time.Hour), 30_000)
				pl.ItemName = sptr("N\x00UL")
				return playJSON(t, pl)
			}(),
		},
		{goodPlay(t, "pbr-3", t0.Add(72*time.Hour), 200_000, "import-pbr"), goodPlay(t, "pbr-3", t0.Add(72*time.Hour), 210_000, "import-pbr")},
	})
	mustRun(t, s)
	n1, secs1, dig1 := countRows(t, db, "true"), totalSeconds(t, db), tableDigest(t, db)
	if n1 != 3 {
		t.Fatalf("rows = %d, want 3", n1)
	}
	for i := 0; i < 3; i++ {
		if err := s.repos.PluginSync.ResetCursors(ctx); err != nil {
			t.Fatal(err)
		}
		mustRun(t, s)
		if countRows(t, db, "true") != n1 || totalSeconds(t, db) != secs1 || tableDigest(t, db) != dig1 {
			t.Fatalf("replay #%d changed the table", i+1)
		}
	}
}

// ---------------------------------------------------------------------------
// volume and no-loss accounting

// 5000 healthy plays are written page by page, never row by row, and the
// count / total match the truth computed from the input.
func TestPoison_HealthyVolumeStaysBatchedAndExact(t *testing.T) {
	if testing.Short() {
		t.Skip("volume test")
	}
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	var wantSecs int64
	for i := 0; i < 5000; i++ {
		pl := moviePlay(fmt.Sprintf("v%05d", i), t0.Add(time.Duration(i)*time.Hour), int64(60_000+(i%90)*1000))
		pl.ItemId = fmt.Sprintf("movie-%d", i%40)
		pl.UserId = fmt.Sprintf("user-%d", i%9)
		f.putPlay(pl)
		wantSecs += int64(60 + i%90)
	}
	logs := captureLog(t)
	start := time.Now()
	mustRun(t, s)
	if el := time.Since(start); el > 90*time.Second {
		t.Errorf("5000 plays took %v", el)
	}
	if strings.Contains(logs.String(), "row by row") {
		t.Errorf("a healthy sync fell back to row-by-row writes:\n%.400s", logs.String())
	}
	if n, secs := countRows(t, db, "true"), totalSeconds(t, db); n != 5000 || secs != wantSecs {
		t.Fatalf("rows = %d, total = %d s; want 5000, %d s", n, secs, wantSecs)
	}
}

// No play lost, none duplicated: a randomised-looking (but deterministic)
// backlog with duplicates, NUL names and poison rows, compared with a ground
// truth built independently inside the test.
func TestPoison_NoPlayLostNorDuplicated(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	truth := map[string]int64{} // id -> seconds of the version that must win
	var pages [][]string
	n := 0
	for pg := 0; pg < 4; pg++ {
		var page []string
		for j := 0; j < 120; j++ {
			n++
			id := fmt.Sprintf("p%04d", n%170) // ids repeat within and across pages
			at := t0.Add(time.Duration(n%170) * 2 * time.Hour)
			switch {
			case n%37 == 0: // poison
				page = append(page, poisonPlay(t, fmt.Sprintf("poison-%d", n), at, "plugin"))
			default:
				ms := int64(60_000 + n*100)
				pl := moviePlay(id, at, ms)
				pl.ItemId = "item-" + id
				if n%11 == 0 {
					pl.ItemName = sptr("Na\x00me")
					pl.Client = sptr("\x00")
				}
				page = append(page, playJSON(t, pl))
				truth[id] = roundedSecs(ms) // the later occurrence overrides
			}
		}
		pages = append(pages, page)
	}
	servePages(t, p, pages)
	mustRun(t, s)
	var wantSecs int64
	for _, v := range truth {
		wantSecs += v
	}
	if got := countRows(t, db, "true"); got != int64(len(truth)) {
		t.Fatalf("rows = %d, want %d distinct plays", got, len(truth))
	}
	if secs := totalSeconds(t, db); secs != wantSecs {
		t.Fatalf("total = %d s, want %d", secs, wantSecs)
	}
	for id, v := range truth {
		if d := durationOf(t, db, id); d != v {
			t.Fatalf("%s = %d s, want %d", id, d, v)
		}
	}
	if countRows(t, db, `"Id" LIKE 'poison-%'`) != 0 {
		t.Error("poison rows stored")
	}
}

func roundedSecs(ms int64) int64 { return (ms + 500) / 1000 }
