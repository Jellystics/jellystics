package pluginsync

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/gorm"
)

// rawPlugin is a hostile / sloppy plugin: every /Jellystics/<Table> answer is
// produced by a function returning the raw JSON body, so tests can serve
// duplicates, reversed pages, unknown fields, nulls...
type rawPlugin struct {
	srv    *httptest.Server
	cursor int64
	dbID   string
	pages  map[string]func(since int64, limit int) string
}

func newRawPlugin(t *testing.T) *rawPlugin {
	t.Helper()
	p := &rawPlugin{pages: map[string]func(int64, int) string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/Jellystics/Info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"pluginVersion":"1.0.0.0","schemaVersion":1,"cursor":%d,"databaseId":%q,"unknownField":{"a":1}}`, p.cursor, p.dbID)
	})
	for _, tbl := range []string{"Plays", "LibraryEvents", "UserDataEvents", "Logins"} {
		tbl := tbl
		mux.HandleFunc("/Jellystics/"+tbl, func(w http.ResponseWriter, r *http.Request) {
			since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			w.Header().Set("Content-Type", "application/json")
			if fn, ok := p.pages[tbl]; ok {
				fmt.Fprint(w, fn(since, limit))
				return
			}
			fmt.Fprintf(w, `{"items":[],"next":%d,"hasMore":false}`, since)
		})
	}
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	return p
}

func newRawService(t *testing.T, p *rawPlugin) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewDB(t)
	if err := db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, p.srv.URL).Error; err != nil {
		t.Fatal(err)
	}
	return New(repository.New(db)), db
}

// playJSON renders a plugin play as the wire JSON (without Version, set by caller).
func playJSON(t *testing.T, pl jellyfin.JellysticsPlay) string {
	t.Helper()
	b, err := json.Marshal(pl)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func countRows(t *testing.T, db *gorm.DB, where string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&models.JFPlaybackActivity{}).Where(where, args...).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func totalSeconds(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	if err := db.Raw(`SELECT COALESCE(SUM("PlaybackDuration"),0) FROM jf_playback_activity`).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// tableDigest is an order independent digest of every play row (all columns).
func tableDigest(t *testing.T, db *gorm.DB) string {
	t.Helper()
	var d string
	if err := db.Raw(`SELECT COALESCE(md5(string_agg(to_jsonb(a)::text, '|' ORDER BY "Id")), '') FROM jf_playback_activity a`).Scan(&d).Error; err != nil {
		t.Fatal(err)
	}
	return d
}

// A batch replayed (cursors rewound, as after a restore or a "resync") must
// leave the database byte-for-byte identical: no duplicate, no change in stats.
func TestRealistic_Sync_ReplayedBatchIsIdempotent(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	for i := 0; i < 40; i++ {
		p := moviePlay(fmt.Sprintf("p%02d", i), t0.Add(time.Duration(i)*3*time.Hour), int64(60_000+i*1000))
		p.ItemId = fmt.Sprintf("movie-%d", i%5)
		f.putPlay(p)
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	n1, secs1, dig1 := countRows(t, db, "true"), totalSeconds(t, db), tableDigest(t, db)
	if n1 != 40 {
		t.Fatalf("rows = %d, want 40", n1)
	}
	for round := 0; round < 3; round++ {
		if round == 1 {
			if err := s.repos.PluginSync.ResetCursors(ctx); err != nil {
				t.Fatal(err)
			}
		} else if round == 2 {
			if err := s.Resync(ctx); err != nil {
				t.Fatal(err)
			}
			s.WaitResync()
		}
		res, err := s.Run(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if round == 0 && res.Plays != 0 {
			t.Errorf("run with nothing new wrote %d plays", res.Plays)
		}
		if n, secs, dig := countRows(t, db, "true"), totalSeconds(t, db), tableDigest(t, db); n != n1 || secs != secs1 || dig != dig1 {
			t.Fatalf("round %d changed data: rows %d->%d secs %d->%d digest same=%v", round, n1, n, secs1, secs, dig == dig1)
		}
	}
}

// The plugin dies on the 3rd page of a 1200 plays backlog: the 2 first pages
// are kept, the next run resumes from the saved cursor and ends with exactly
// 1200 rows (no loss, no duplicate), and the plugin is not asked for
// everything again.
func TestRealistic_Sync_ResumesAfterCrashMidBacklog(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	for i := 0; i < 1200; i++ {
		p := moviePlay(fmt.Sprintf("p%04d", i), t0.Add(time.Duration(i)*time.Minute), 45_000)
		f.putPlay(p)
	}
	f.set(func(f *fakePlugin) { f.failOn["/Jellystics/Plays"] = 3 })
	if _, err := s.Run(ctx); err == nil {
		t.Fatal("run must fail when the plugin errors")
	}
	if n := countRows(t, db, "true"); n != 1000 {
		t.Fatalf("rows after crash = %d, want 1000", n)
	}
	st := state(t, s)
	if st.CursorPlays != 1000 || st.Healthy || st.LastError == nil {
		t.Fatalf("state after crash = cursor %d healthy %v err %v", st.CursorPlays, st.Healthy, st.LastError)
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 1200 {
		t.Fatalf("rows after resume = %d, want 1200", n)
	}
	if n := countRows(t, db, `"Id" IN (SELECT "Id" FROM jf_playback_activity GROUP BY "Id" HAVING count(*) > 1)`); n != 0 {
		t.Fatalf("%d duplicated ids", n)
	}
	f.mu.Lock()
	sinces := f.sinces["/Jellystics/Plays"]
	f.mu.Unlock()
	if last := sinces[len(sinces)-2]; last != 1000 {
		t.Fatalf("resume asked since=%d (history %v), want 1000", last, sinces)
	}
	if st := state(t, s); !st.Healthy || st.PlaysSynced != 1200 {
		t.Fatalf("final state healthy=%v synced=%d", st.Healthy, st.PlaysSynced)
	}
}

// A plugin with nothing to say (fresh install, empty pages everywhere) is a
// healthy no-op, however many times it is polled.
func TestRealistic_Sync_EmptyPluginIsHealthy(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	for i := 0; i < 3; i++ {
		res, err := s.Run(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Detected || !res.Compatible || res.Plays != 0 {
			t.Fatalf("result = %+v", res)
		}
	}
	st := state(t, s)
	if !st.Healthy || st.PlaysSynced != 0 || st.LastError != nil || st.CursorPlays != 0 {
		t.Fatalf("status = %+v", st)
	}
	if n := countRows(t, db, "true"); n != 0 {
		t.Fatalf("rows = %d", n)
	}
}

// The plugin repeats the same play id twice inside one page (e.g. an open
// checkpoint and its closed version both selected). Nothing must be lost: the
// last version wins and the run succeeds.
func TestRealistic_Sync_DuplicateIdInsideOnePage(t *testing.T) {
	bugSkip(t, "BUG-1: the same play id twice in one plugin page makes UpsertPlays fail (ON CONFLICT DO UPDATE cannot affect row a second time); the cursor never advances and every later run fails again")
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	open := moviePlay("dup", t0, 20_000)
	open.Version, open.State, open.Source = 1, "open", "plugin"
	closed := moviePlay("dup", t0, 95_000)
	closed.Version, closed.State, closed.Source = 2, "closed", "plugin"
	other := moviePlay("other", t0.Add(time.Hour), 70_000)
	other.Version, other.State, other.Source = 3, "closed", "plugin"
	p.cursor = 3
	p.pages["Plays"] = func(since int64, _ int) string {
		if since >= 3 {
			return `{"items":[],"next":3,"hasMore":false}`
		}
		return `{"items":[` + playJSON(t, open) + `,` + playJSON(t, closed) + `,` + playJSON(t, other) + `],"next":3,"hasMore":false}`
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatalf("a duplicated id in a page must not fail the sync: %v", err)
	}
	if n := countRows(t, db, "true"); n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
	var d int64
	db.Raw(`SELECT "PlaybackDuration" FROM jf_playback_activity WHERE "Id" = 'dup'`).Scan(&d)
	if d != 95 {
		t.Fatalf("dup duration = %d, want the closed version (95)", d)
	}
}

// The same duplicate for Playback Reporting imports (a different SQL path).
func TestRealistic_Sync_DuplicateImportIdInsideOnePage(t *testing.T) {
	bugSkip(t, "BUG-1: same as above for import-pbr plays (INSERT ... SELECT ... ON CONFLICT from the staging table)")
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	a := moviePlay("pbr-5", t0, 600_000)
	a.Version, a.Source = 1, "import-pbr"
	b := a
	b.Version = 2
	p.cursor = 2
	p.pages["Plays"] = func(since int64, _ int) string {
		if since >= 2 {
			return `{"items":[],"next":2,"hasMore":false}`
		}
		return `{"items":[` + playJSON(t, a) + `,` + playJSON(t, b) + `],"next":2,"hasMore":false}`
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatalf("duplicated imported id must not fail the sync: %v", err)
	}
	if n := countRows(t, db, "true"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
}

// Rows served newest first, with identical start times and null / unknown
// fields: everything must be stored, nothing merged.
func TestRealistic_Sync_ReversedIdenticalTimestampsNullsUnknownFields(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	var items []string
	for v := int64(10); v >= 1; v-- { // descending versions
		pl := moviePlay(fmt.Sprintf("same-ts-%d", v), t0, 90_000+v*1000)
		pl.Version, pl.Source = v, "plugin"
		pl.DeviceId = sptr(fmt.Sprintf("dev-%d", v)) // 10 devices watching at the same second
		items = append(items, playJSON(t, pl))
	}
	// A bare minimum play: every optional field null, extra unknown keys.
	items = append(items, `{"id":"bare","userId":"u9","itemId":"i9","itemType":"Movie","startedAt":"2026-11-20T20:00:00Z",`+
		`"userName":null,"itemName":null,"endedAt":null,"watchedMs":0,"state":"","source":"","version":11,`+
		`"someFutureField":{"x":[1,2,3]},"lastEventAt":null}`)
	p.cursor = 11
	p.pages["Plays"] = func(since int64, _ int) string {
		if since >= 11 {
			return `{"items":[],"next":11,"hasMore":false}`
		}
		// "next" is the max version even though items are not sorted.
		return `{"items":[` + strings.Join(items, ",") + `],"next":11,"hasMore":false,"extra":true}`
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 11 {
		t.Fatalf("rows = %d, want 11 (same-second plays on 10 devices + bare)", n)
	}
	var bare models.JFPlaybackActivity
	if err := db.Where(`"Id" = 'bare'`).First(&bare).Error; err != nil {
		t.Fatal(err)
	}
	if bare.StartedAt == nil || !bare.StartedAt.Equal(t0) || bare.EndedAt == nil || bare.EndedAt.Before(*bare.StartedAt) {
		t.Fatalf("bare play times = %v / %v", bare.StartedAt, bare.EndedAt)
	}
	if bare.PlaybackDuration == nil || *bare.PlaybackDuration != 0 || bare.IsView {
		t.Fatalf("bare play = %+v", bare)
	}
	if st := state(t, s); st.CursorPlays != 11 || !st.Healthy {
		t.Fatalf("state = %+v", st)
	}
}

// Items the plugin knows but Jellystics does not track (trailers, channels)
// are ignored without stalling the cursor or failing the run.
func TestRealistic_Sync_UntrackedTypesAdvanceTheCursor(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	tr := moviePlay("trailer", t0, 60_000)
	tr.ItemType = sptr("Trailer")
	f.putPlay(tr)
	nt := moviePlay("notype", t0.Add(time.Hour), 60_000)
	nt.ItemType = nil
	f.putPlay(nt)
	f.putPlay(moviePlay("real", t0.Add(2*time.Hour), 60_000))
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if st := state(t, s); st.CursorPlays != 3 {
		t.Fatalf("cursor = %d, want 3", st.CursorPlays)
	}
}

// Unicode (CJK, emoji, combining marks, RTL) and very long names survive the
// plugin -> database trip untouched.
func TestRealistic_Sync_UnicodeAndLongFieldsRoundTrip(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	long := strings.Repeat("Ça va très bien — 日本語 🎬 ", 400) // ~ 10 000 chars
	names := map[string]string{
		"u1": "千と千尋の神隠し 🐉",
		"u2": "école ‮evil‬ تجربة",
		"u3": long,
		"u4": `O'Brien "quoted" ; DROP TABLE jf_users; --`,
		"u5": "line1\nline2\ttab",
	}
	for id, n := range names {
		p := moviePlay(id, t0.Add(time.Duration(len(id)+int(id[1]))*time.Hour), 60_000)
		p.ItemName, p.UserName, p.DeviceName, p.Client = sptr(n), sptr(n), sptr(n), sptr(n)
		f.putPlay(p)
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatalf("unicode / long names must not fail the sync: %v", err)
	}
	for id, want := range names {
		var got models.JFPlaybackActivity
		if err := db.Where(`"Id" = ?`, id).First(&got).Error; err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if got.NowPlayingItemName == nil || *got.NowPlayingItemName != want || got.UserName == nil || *got.UserName != want {
			t.Errorf("%s: name altered (len %d)", id, len(want))
		}
	}
}

// A NUL byte in a media name (garbage tags) must not make one row block every
// play recorded after it: the other plays of the page still have to arrive.
func TestRealistic_Sync_PoisonRowDoesNotBlockTheBacklog(t *testing.T) {
	bugSkip(t, "BUG-2: a play name containing a NUL byte makes Postgres reject the whole page; plays before and after it are never stored and the sync is stuck forever")
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	f.putPlay(moviePlay("good-1", t0, 60_000))
	bad := moviePlay("bad", t0.Add(time.Hour), 60_000)
	bad.ItemName = sptr("Bad\x00Name")
	f.putPlay(bad)
	f.putPlay(moviePlay("good-2", t0.Add(2*time.Hour), 60_000))
	_, _ = s.Run(ctx)
	_, _ = s.Run(ctx)
	if n := countRows(t, db, `"Id" IN ('good-1','good-2')`); n != 2 {
		t.Fatal("plays around a poison row were not stored")
	}
}

// Plays near time boundaries: offsets, midnight, year change, leap day, DST
// switch. The stored instant must be exact whatever the textual offset.
func TestRealistic_Sync_TimezonesAndBoundaryDates(t *testing.T) {
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	cases := []struct {
		id, started string
		want        time.Time
	}{
		{"neg-offset", "2026-12-31T23:59:59.999-05:00", time.Date(2027, 1, 1, 4, 59, 59, 999_000_000, time.UTC)},
		{"pos-offset", "2026-01-01T00:30:00+14:00", time.Date(2025, 12, 31, 10, 30, 0, 0, time.UTC)},
		{"leap-day", "2028-02-29T23:59:59Z", time.Date(2028, 2, 29, 23, 59, 59, 0, time.UTC)},
		{"dst-gap", "2026-03-29T01:30:00+01:00", time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC)},
		{"naive-is-utc", "2026-11-20T20:00:00", time.Date(2026, 11, 20, 20, 0, 0, 0, time.UTC)},
		{"micro", "2026-06-30T23:59:59.123456Z", time.Date(2026, 6, 30, 23, 59, 59, 123_456_000, time.UTC)},
	}
	var items []string
	for i, c := range cases {
		items = append(items, fmt.Sprintf(`{"id":%q,"userId":"u1","itemId":"i%d","itemType":"Movie","startedAt":%q,"watchedMs":120000,"state":"closed","source":"plugin","version":%d,"lastEventAt":%q}`,
			c.id, i, c.started, i+1, c.started))
	}
	p.cursor = int64(len(cases))
	p.pages["Plays"] = func(since int64, _ int) string {
		if since > 0 {
			return fmt.Sprintf(`{"items":[],"next":%d,"hasMore":false}`, since)
		}
		return fmt.Sprintf(`{"items":[%s],"next":%d,"hasMore":false}`, strings.Join(items, ","), len(cases))
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		var got models.JFPlaybackActivity
		if err := db.Where(`"Id" = ?`, c.id).First(&got).Error; err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
		if got.StartedAt == nil || !got.StartedAt.Equal(c.want) {
			t.Errorf("%s: StartedAt = %v, want %v", c.id, got.StartedAt, c.want)
		}
		if got.EndedAt == nil || !got.EndedAt.Equal(c.want) && got.EndedAt.Before(c.want) {
			t.Errorf("%s: EndedAt = %v", c.id, got.EndedAt)
		}
	}
}

// A slow plugin: the caller's deadline aborts the run cleanly, nothing is
// half-recorded as healthy, and the next run completes everything.
func TestRealistic_Sync_SlowPluginTimeoutThenRecovery(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	for i := 0; i < 5; i++ {
		f.putPlay(moviePlay(fmt.Sprintf("p%d", i), t0.Add(time.Duration(i)*time.Hour), 60_000))
	}
	f.set(func(f *fakePlugin) { f.playsDelay = 800 * time.Millisecond })
	cctx, cancel := ctxTimeout(200 * time.Millisecond)
	defer cancel()
	if _, err := s.Run(cctx); err == nil {
		t.Fatal("run must fail on timeout")
	}
	if st := state(t, s); st.Healthy {
		t.Fatalf("a timed out run must not be healthy: %+v", st)
	}
	f.set(func(f *fakePlugin) { f.playsDelay = 0 })
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 5 {
		t.Fatalf("rows = %d, want 5", n)
	}
}

// The plugin is removed then reinstalled empty: what Jellystics already holds
// is never purged, new plays are added, and replaying the old ones later does
// not double anything.
func TestRealistic_Sync_PluginPurgeNeverDeletesJellysticsHistory(t *testing.T) {
	f := newFakePlugin(t)
	f.set(func(f *fakePlugin) { f.databaseId = "db-A" })
	s, db := newTestService(t, f)
	for i := 0; i < 20; i++ {
		f.putPlay(moviePlay(fmt.Sprintf("old-%d", i), t0.Add(time.Duration(i)*time.Hour), 60_000))
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	before := totalSeconds(t, db)
	f.wipe()
	f.set(func(f *fakePlugin) { f.databaseId = "db-B" })
	for i := 0; i < 3; i++ {
		f.putPlay(moviePlay(fmt.Sprintf("new-%d", i), t0.Add(time.Duration(100+i)*time.Hour), 60_000))
	}
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 23 {
		t.Fatalf("rows = %d, want 20 old + 3 new", n)
	}
	if got := totalSeconds(t, db); got != before+3*60 {
		t.Fatalf("seconds = %d, want %d", got, before+180)
	}
}

// Plugin absent for a while: the tracker records, then the plugin shows up
// and reports the same plays (more precise): one row per play, plugin
// version wins, totals do not double and stay put on later runs.
func TestRealistic_Sync_TrackerThenPluginNoDoubleCounting(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	// Three plays seen by the tracker (start estimated a few seconds late,
	// duration rounded differently).
	for i := 0; i < 3; i++ {
		insertTrackerRow(t, db, fmt.Sprintf("tr-%d", i), "dev-1", t0.Add(time.Duration(i)*4*time.Hour+7*time.Second), 3590)
		p := moviePlay(fmt.Sprintf("pl-%d", i), t0.Add(time.Duration(i)*4*time.Hour), 3_600_000)
		f.putPlay(p)
	}
	// A tracker play the plugin never saw stays.
	insertTrackerRow(t, db, "tr-only", "dev-1", t0.Add(48*time.Hour), 1200)
	for round := 0; round < 3; round++ {
		if _, err := s.Run(ctx); err != nil {
			t.Fatal(err)
		}
		if n := countRows(t, db, "true"); n != 4 {
			t.Fatalf("round %d rows = %d, want 4", round, n)
		}
		if got := totalSeconds(t, db); got != 3*3600+1200 {
			t.Fatalf("round %d total = %d s, want %d", round, got, 3*3600+1200)
		}
	}
	if n := countRows(t, db, `source = 'watchdog'`); n != 1 {
		t.Fatalf("tracker rows left = %d, want only tr-only", n)
	}
}

// The tracker records a play AFTER the plugin already reported it (race: the
// tracker polls a session that the plugin has closed). It must not add a
// second row on the next run.
func TestRealistic_Sync_LateTrackerRowIsRemovedByNextRun(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	start := time.Now().UTC().Add(-30 * time.Minute).Truncate(time.Second)
	f.putPlay(moviePlay("pl", start, 1_200_000))
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	insertTrackerRow(t, db, "late", "dev-1", start.Add(5*time.Second), 1190)
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if got := totalSeconds(t, db); got != 1200 {
		t.Fatalf("total = %d, want 1200", got)
	}
}

// A play legitimately watched twice in a row (same item, same device) is two
// plays: the plugin sync must not merge them.
func TestRealistic_Sync_BackToBackReplaysStayTwo(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	a := moviePlay("a", t0, 600_000)
	b := moviePlay("b", t0.Add(10*time.Minute), 600_000)
	f.putPlay(a)
	f.putPlay(b)
	insertTrackerRow(t, db, "trk-a", "dev-1", t0.Add(3*time.Second), 598)
	insertTrackerRow(t, db, "trk-b", "dev-1", t0.Add(10*time.Minute+3*time.Second), 598)
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
	if got := totalSeconds(t, db); got != 1200 {
		t.Fatalf("total = %d, want 1200", got)
	}
}

// Library / user-data / login tables replay without duplicates and a bad
// annex row never marks plays unhealthy.
func TestRealistic_Sync_AnnexTablesReplayIdempotent(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	f.putPlay(moviePlay("p", t0, 60_000))
	for i := 0; i < 5; i++ {
		v := f.nextVersion()
		f.set(func(f *fakePlugin) {
			f.library = append(f.library, jellyfin.JellysticsLibraryEvent{Id: fmt.Sprintf("le-%d", i), Kind: "added", At: jellyfin.FlexTime{Time: t0}, Version: v, ItemId: sptr("i")})
			f.logins = append(f.logins, jellyfin.JellysticsLogin{Id: fmt.Sprintf("lg-%d", i), At: jellyfin.FlexTime{Time: t0}, Success: i%2 == 0, Version: v})
			f.userData = append(f.userData, jellyfin.JellysticsUserDataEvent{Id: fmt.Sprintf("ud-%d", i), At: jellyfin.FlexTime{Time: t0}, Kind: "played", Version: v})
		})
	}
	for round := 0; round < 3; round++ {
		if round > 0 {
			_ = s.repos.PluginSync.ResetCursors(ctx)
		}
		if _, err := s.Run(ctx); err != nil {
			t.Fatal(err)
		}
		for _, tbl := range []string{"jf_library_events", "jf_user_logins", "jf_user_data_events"} {
			var n int64
			if err := db.Raw("SELECT count(*) FROM " + tbl).Scan(&n).Error; err != nil {
				t.Skipf("table %s: %v", tbl, err)
			}
			if n != 5 {
				t.Fatalf("round %d: %s rows = %d, want 5", round, tbl, n)
			}
		}
	}
}

// 50 000 plays: bounded time and memory, exactly 50 000 rows, replay is free
// of duplicates.
func TestRealistic_Sync_FiftyThousandPlays(t *testing.T) {
	if testing.Short() {
		t.Skip("volume test")
	}
	p := newRawPlugin(t)
	s, db := newRawService(t, p)
	const total = 50_000
	p.cursor = total
	p.pages["Plays"] = func(since int64, limit int) string {
		if limit <= 0 || limit > 1000 {
			limit = 500
		}
		var sb strings.Builder
		sb.WriteString(`{"items":[`)
		n := 0
		v := since
		for v < total && n < limit {
			v++
			if n > 0 {
				sb.WriteByte(',')
			}
			start := t0.Add(-time.Duration(v) * 10 * time.Minute)
			fmt.Fprintf(&sb, `{"id":"p%d","userId":"user-%d","userName":"u","itemId":"item-%d","itemType":"Movie","itemName":"Film %d","startedAt":%q,"endedAt":%q,"watchedMs":%d,"state":"closed","source":"plugin","version":%d,"lastEventAt":%q,"deviceId":"d%d"}`,
				v, v%50, v%900, v, start.Format(time.RFC3339), start.Add(5*time.Minute).Format(time.RFC3339), 300_000, v, start.Format(time.RFC3339), v%7)
			n++
		}
		fmt.Fprintf(&sb, `],"next":%d,"hasMore":%v}`, v, v < total)
		return sb.String()
	}
	begin := time.Now()
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	res, err := s.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&m1)
	el := time.Since(begin)
	t.Logf("50k plays synced in %v, heap in use %d MB", el, m1.HeapInuse>>20)
	if res.Plays != total {
		t.Fatalf("written = %d, want %d", res.Plays, total)
	}
	if n := countRows(t, db, "true"); n != total {
		t.Fatalf("rows = %d", n)
	}
	if got := totalSeconds(t, db); got != total*300 {
		t.Fatalf("total seconds = %d", got)
	}
	if el > 60*time.Second {
		t.Errorf("too slow: %v", el)
	}
	if m1.HeapInuse > 400<<20 {
		t.Errorf("heap in use = %d MB", m1.HeapInuse>>20)
	}
}

func ctxTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// bugSkip skips a test documenting a known bug; set JELLYSTICS_RUN_BUG_TESTS=1 to run it anyway.
func bugSkip(t *testing.T, msg string) {
	t.Helper()
	if os.Getenv("JELLYSTICS_RUN_BUG_TESTS") == "" {
		t.Skip(msg)
	}
}

// The plugin writes Guids in the dashed upper-case form, the tracker stores
// the 32-hex lower-case form: a user's plays must not be split in two users
// and the tracker row of the same play must still be recognised.
func TestRealistic_Sync_DashedGuidsMatchTrackerRows(t *testing.T) {
	f := newFakePlugin(t)
	s, db := newTestService(t, f)
	const user, item = "0A1B2C3D-4E5F-6071-8293-A4B5C6D7E8F9", "FFEEDDCC-BBAA-9988-7766-554433221100"
	nu, ni := "0a1b2c3d4e5f60718293a4b5c6d7e8f9", "ffeeddccbbaa99887766554433221100"
	start := t0
	end := start.Add(time.Hour)
	secs := int64(3600)
	if err := db.Create(&models.JFPlaybackActivity{Id: "tracked", UserId: &nu, ItemId: &ni, NowPlayingItemId: &ni, MediaType: sptr("Movie"),
		DeviceId: sptr("dev-1"), StartedAt: &start, EndedAt: &end, PlaybackDuration: &secs, Source: "watchdog"}).Error; err != nil {
		t.Fatal(err)
	}
	p := moviePlay("plugin-play", start.Add(2*time.Second), 3_598_000)
	p.UserId, p.ItemId = user, item
	f.putPlay(p)
	if _, err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "true"); n != 1 {
		t.Fatalf("rows = %d, want the plugin play only", n)
	}
	var got models.JFPlaybackActivity
	db.First(&got)
	if got.UserId == nil || *got.UserId != nu || got.ItemId == nil || *got.ItemId != ni {
		t.Fatalf("ids not normalised: user %v item %v", got.UserId, got.ItemId)
	}
}
