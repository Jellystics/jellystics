package router

// Tests of the /metrics label policy (homonymous users / libraries / clients)
// and of the "no fake zeros" policy. They are written from the expected
// behaviour: a label designates ONE entity, in every family, over time; a
// failed section exports no series (never a zero); an exposition never has a
// duplicate series (parseExposition is strict about it).

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/gorm"
)

// lfx is a tiny fixture: libraries (each with one movie), users and plays of
// 600 s. Every user is given a DISTINCT number of views by the tests, so the
// label of a user can be recovered from the exposition by its value alone.
type lfx struct {
	t  *testing.T
	db *gorm.DB
	fx *fixture
	n  int
}

func newLfx(t *testing.T) *lfx {
	t.Helper()
	db := testutil.NewDB(t)
	return &lfx{t: t, db: db, fx: &fixture{t: t, db: db, gt: newGT(), names: map[string]string{}}}
}

func (l *lfx) lib(id, name string) {
	l.t.Helper()
	mustExec(l.t, l.db, `INSERT INTO jf_libraries ("Id","Name","CollectionType") VALUES (?,?,'movies')`, id, name)
	mustExec(l.t, l.db, `INSERT INTO jf_library_items ("Id","Name","Type","ParentId") VALUES (?,?,'Movie',?)`, "m-"+id, "Movie "+id, id)
}

func (l *lfx) user(id, name string) {
	l.t.Helper()
	mustExec(l.t, l.db, `INSERT INTO jf_users ("Id","Name") VALUES (?,?)`, id, name)
}

// play adds k views (600 s each) of user in library lib with the given client.
func (l *lfx) play(user, lib, client string, k int) {
	l.t.Helper()
	for i := 0; i < k; i++ {
		l.n++
		l.fx.addPlay(playSpec{id: fmt.Sprintf("lp%d", l.n), userID: user, rowName: "row-name-" + user, item: "m-" + lib, mediaType: "Movie",
			library: lib, start: testutil.RecentDay(1).Add(time.Duration(l.n) * time.Second), dur: 600, method: "DirectPlay", client: client, runtimeSec: 7200})
	}
}

// userSetup inserts users (id -> name) and one view count per user (id ->
// views, all distinct) in a single library.
func (l *lfx) userSetup(users [][2]string, views map[string]int) {
	l.t.Helper()
	l.lib("lib", "Films")
	for _, u := range users {
		l.user(u[0], u[1])
	}
	ids := make([]string, 0, len(views))
	for id := range views {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		l.play(id, "lib", "Web", views[id])
	}
}

// userLabels recovers, for each user id, its label from jellyfin_plays_by_user_total
// (by the user's distinct view count) and requires every other user-labelled
// family to agree on it: user_views, user_watch_seconds, hours_by_user,
// user_play_method_views, and no label to be shared by two users.
func userLabels(t *testing.T, ex *exposition, views map[string]int) map[string]string {
	t.Helper()
	plays := ex.byLabel("jellyfin_plays_by_user_total", "user")
	byViews := map[float64]string{}
	for label, v := range plays {
		if prev, dup := byViews[v]; dup {
			t.Fatalf("two labels (%q, %q) carry the same value %v although every user has distinct views", prev, label, v)
		}
		byViews[v] = label
	}
	if len(plays) != len(views) {
		t.Errorf("jellyfin_plays_by_user_total has %d series, want %d (one per user): %v", len(plays), len(views), plays)
	}
	uv := ex.byLabel("jellystics_user_views", "user")
	uw := ex.byLabel("jellystics_user_watch_seconds", "user")
	hrs := ex.byLabel("jellyfin_hours_by_user_total", "user")
	pm := map[string]float64{}
	for k, v := range ex.series {
		if !strings.HasPrefix(k, "jellystics_user_play_method_views{") {
			continue
		}
		for label := range plays {
			if strings.Contains(k, fmt.Sprintf("user=%q", label)) {
				pm[label] += v
			}
		}
	}
	out := map[string]string{}
	for id, n := range views {
		label, ok := byViews[float64(n)]
		if !ok {
			t.Errorf("user %s (%d views) has no label in jellyfin_plays_by_user_total: %v", id, n, plays)
			continue
		}
		out[id] = label
		if uv[label] != float64(n) {
			t.Errorf("label %q (user %s): jellystics_user_views = %v, want %d", label, id, uv[label], n)
		}
		if uw[label] != float64(n*600) {
			t.Errorf("label %q (user %s): jellystics_user_watch_seconds = %v, want %d", label, id, uw[label], n*600)
		}
		if got, want := hrs[label], float64(n*600)/3600; got < want-1e-9 || got > want+1e-9 {
			t.Errorf("label %q (user %s): hours_by_user = %v, want %v", label, id, got, want)
		}
		if pm[label] != float64(n) {
			t.Errorf("label %q (user %s): sum(user_play_method_views) = %v, want %d", label, id, pm[label], n)
		}
	}
	return out
}

func requireSameLabels(t *testing.T, what string, before, after map[string]string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if before[id] != after[id] {
			t.Errorf("%s: user %s changed label %q -> %q", what, id, before[id], after[id])
		}
	}
}

func scrapeOK(t *testing.T, env *exporterEnv) *exposition {
	t.Helper()
	code, body, _ := env.scrape()
	if code != http.StatusOK {
		t.Fatalf("GET /metrics = %d: %.300s", code, body)
	}
	return parseExposition(t, body)
}

// Four homonyms plus real users named exactly like the labels one could
// generate for them: every user keeps a distinct label, the scrape is a 200,
// and the sum of the series of every family is the global total.
func TestMetricsLabels_ManyHomonymsAndLookalikeNames(t *testing.T) {
	l := newLfx(t)
	views := map[string]int{"a1": 1, "a2": 2, "a3": 3, "a4": 4, "r1": 5, "r2": 6, "r3": 7, "r4": 8, "solo": 9}
	l.userSetup([][2]string{
		{"a1", "Twin"}, {"a2", "Twin"}, {"a3", "Twin"}, {"a4", "Twin"},
		{"r1", "Twin (2)"}, {"r2", "Twin (3)"},
		{"r3", "Twin (a1)"}, {"r4", "Twin (a2)"}, // what a naive id suffix would generate
		{"solo", "Solo"},
	}, views)
	env := newExporterEnv(t, l.db, 0)
	ex := scrapeOK(t, env)
	labels := userLabels(t, ex, views)

	// Non-homonymous users keep their real name verbatim.
	for id, name := range map[string]string{"r1": "Twin (2)", "r2": "Twin (3)", "r3": "Twin (a1)", "r4": "Twin (a2)", "solo": "Solo"} {
		if labels[id] != name {
			t.Errorf("user %s: label %q, want its own name %q", id, labels[id], name)
		}
	}
	seen := map[string]string{}
	for id, label := range labels {
		if other, dup := seen[label]; dup {
			t.Errorf("users %s and %s share the label %q", id, other, label)
		}
		seen[label] = id
	}
	// Sum property: deduplicated labels lose nothing.
	total := float64(l.fx.gt.views)
	for _, fam := range []string{"jellyfin_plays_by_user_total", "jellystics_user_views", "jellystics_user_play_method_views", "jellyfin_plays_by_library_total", "jellystics_library_views"} {
		if got := ex.sum(fam); got != total {
			t.Errorf("sum(%s) = %v, want the global total %v", fam, got, total)
		}
	}
	if got := ex.mustVal(t, "jellystics_views"); got != total {
		t.Errorf("jellystics_views = %v, want %v", got, total)
	}
	if got := ex.sum("jellystics_user_watch_seconds"); got != float64(l.fx.gt.watch) {
		t.Errorf("sum(user_watch_seconds) = %v, want %d", got, l.fx.gt.watch)
	}
	requireNoQueryErrors(t, ex)
}

// Ids sharing their first characters, and a real user named like the
// generated label, must not produce a duplicate.
func TestMetricsLabels_SharedIDPrefixAndGeneratedNameCollision(t *testing.T) {
	l := newLfx(t)
	views := map[string]int{"abcdefgh-1": 1, "abcdefgh-2": 2, "abcdefgh-3": 3, "real": 4, "real2": 5}
	l.userSetup([][2]string{
		{"abcdefgh-1", "X"}, {"abcdefgh-2", "X"}, {"abcdefgh-3", "X"},
		{"real", "X (abcdefgh)"}, {"real2", "X (abcdefgh-1)"},
	}, views)
	ex := scrapeOK(t, newExporterEnv(t, l.db, 0))
	labels := userLabels(t, ex, views)
	if labels["real"] != "X (abcdefgh)" || labels["real2"] != "X (abcdefgh-1)" {
		t.Errorf("real users must keep their name: %v", labels)
	}
	if len(uniq(labels)) != len(views) {
		t.Errorf("labels not unique: %v", labels)
	}
}

func uniq(m map[string]string) map[string]bool {
	out := map[string]bool{}
	for _, v := range m {
		out[v] = true
	}
	return out
}

// A label follows one user: whatever the ranking does, the series of a user
// keeps its label.
func TestMetricsLabels_StableWhenRankingChanges(t *testing.T) {
	l := newLfx(t)
	views := map[string]int{"t1": 1, "t2": 2, "t3": 3, "t4": 4}
	l.userSetup([][2]string{{"t1", "Twin"}, {"t2", "Twin"}, {"t3", "Twin"}, {"t4", "Twin"}}, views)
	env := newExporterEnv(t, l.db, 0)
	ref := userLabels(t, scrapeOK(t, env), views)
	if len(uniq(ref)) != 4 {
		t.Fatalf("labels not unique: %v", ref)
	}
	// Reverse the ranking, then shuffle it again.
	for round, add := range []map[string]int{{"t1": 10, "t2": 7}, {"t3": 20}, {"t4": 30, "t1": 1}} {
		for id, k := range add {
			l.play(id, "lib", "Web", k)
			views[id] += k
		}
		got := userLabels(t, scrapeOK(t, env), views)
		requireSameLabels(t, fmt.Sprintf("round %d", round), ref, got, "t1", "t2", "t3", "t4")
	}
}

// Renaming one homonym must not move the labels of the others (the suffix
// comes from the id); a user whose name becomes unique gets its plain name
// back, and the other way round.
func TestMetricsLabels_RenameBetweenScrapes(t *testing.T) {
	l := newLfx(t)
	views := map[string]int{"t1": 1, "t2": 2, "t3": 3, "u": 4}
	l.userSetup([][2]string{{"t1", "Twin"}, {"t2", "Twin"}, {"t3", "Twin"}, {"u", "Uno"}}, views)
	env := newExporterEnv(t, l.db, 0)
	a := userLabels(t, scrapeOK(t, env), views)
	if a["u"] != "Uno" {
		t.Fatalf("unique user label = %q", a["u"])
	}

	// t2 leaves the group: t1 and t3 keep their labels, t2 gets its new name.
	mustExec(t, l.db, `UPDATE jf_users SET "Name"='Solo' WHERE "Id"='t2'`)
	b := userLabels(t, scrapeOK(t, env), views)
	requireSameLabels(t, "t2 renamed", a, b, "t1", "t3", "u")
	if b["t2"] != "Solo" {
		t.Errorf("renamed user label = %q, want Solo", b["t2"])
	}

	// t3 leaves too: t1 is now alone with "Twin" and gets the plain name.
	mustExec(t, l.db, `UPDATE jf_users SET "Name"='Tres' WHERE "Id"='t3'`)
	c := userLabels(t, scrapeOK(t, env), views)
	if c["t1"] != "Twin" || c["t3"] != "Tres" {
		t.Errorf("after the group shrank to one user: %v", c)
	}

	// u takes the name of t1: both homonyms, ids decide, nobody swaps names.
	mustExec(t, l.db, `UPDATE jf_users SET "Name"='Twin' WHERE "Id"='u'`)
	d := userLabels(t, scrapeOK(t, env), views)
	if d["u"] == d["t1"] || !strings.HasPrefix(d["u"], "Twin") || !strings.HasPrefix(d["t1"], "Twin") {
		t.Errorf("new homonyms: %v", d)
	}
	// ... and back.
	mustExec(t, l.db, `UPDATE jf_users SET "Name"='Uno' WHERE "Id"='u'`)
	e := userLabels(t, scrapeOK(t, env), views)
	if e["u"] != "Uno" || e["t1"] != "Twin" {
		t.Errorf("after the rename back: %v", e)
	}
}

// Deleting a user (and its history) leaves the labels of the others alone.
func TestMetricsLabels_UserDeleted(t *testing.T) {
	l := newLfx(t)
	views := map[string]int{"t1": 1, "t2": 2, "t3": 3, "t4": 4}
	l.userSetup([][2]string{{"t1", "Twin"}, {"t2", "Twin"}, {"t3", "Twin"}, {"t4", "Twin"}}, views)
	env := newExporterEnv(t, l.db, 0)
	before := userLabels(t, scrapeOK(t, env), views)

	mustExec(t, l.db, `DELETE FROM jf_playback_activity WHERE "UserId"='t2'`)
	mustExec(t, l.db, `DELETE FROM jf_users WHERE "Id"='t2'`)
	delete(views, "t2")
	after := userLabels(t, scrapeOK(t, env), views)
	requireSameLabels(t, "t2 deleted", before, after, "t1", "t3", "t4")

	// Only one user left with the name: the plain name comes back.
	for _, id := range []string{"t3", "t4"} {
		mustExec(t, l.db, `DELETE FROM jf_playback_activity WHERE "UserId"=?`, id)
		mustExec(t, l.db, `DELETE FROM jf_users WHERE "Id"=?`, id)
		delete(views, id)
	}
	last := userLabels(t, scrapeOK(t, env), views)
	if last["t1"] != "Twin" {
		t.Errorf("last homonym label = %q, want the plain name", last["t1"])
	}
}

// The labels do not depend on the order in which the rows were inserted
// (nor on physical row order): two databases with the same data, filled in
// reverse orders, export the same series.
func TestMetricsLabels_InsertionOrderIndependent(t *testing.T) {
	users := [][2]string{{"t1", "Twin"}, {"t2", "Twin"}, {"t3", "Twin"}, {"r", "Twin (2)"}, {"s", "Sam"}}
	views := map[string]int{"t1": 3, "t2": 1, "t3": 2, "r": 5, "s": 4}
	build := func(rev bool) *exposition {
		l := newLfx(t)
		us := append([][2]string(nil), users...)
		if rev {
			for i, j := 0, len(us)-1; i < j; i, j = i+1, j-1 {
				us[i], us[j] = us[j], us[i]
			}
		}
		l.lib("lib", "Films")
		for _, u := range us {
			l.user(u[0], u[1])
		}
		ids := []string{"t1", "t2", "t3", "r", "s"}
		if rev {
			ids = []string{"s", "r", "t3", "t2", "t1"}
		}
		for _, id := range ids {
			l.play(id, "lib", "Web", views[id])
		}
		return scrapeOK(t, newExporterEnv(t, l.db, 0))
	}
	a, b := build(false), build(true)
	for _, fam := range []string{"jellyfin_plays_by_user_total", "jellyfin_hours_by_user_total", "jellystics_user_views", "jellystics_user_watch_seconds"} {
		x, y := a.byLabel(fam, "user"), b.byLabel(fam, "user")
		if fmt.Sprint(x) != fmt.Sprint(y) {
			t.Errorf("%s depends on insertion order:\n%v\n%v", fam, x, y)
		}
	}
	for k, v := range a.series {
		if strings.HasPrefix(k, "jellystics_user_play_method_views{") && b.series[k] != v {
			t.Errorf("%s: %v vs %v depending on insertion order", k, v, b.series[k])
		}
	}
}

// Quotes, newlines, backslashes and non-ASCII in homonymous names survive the
// suffixing, and the exposition stays valid.
func TestMetricsLabels_UnicodeQuotesNewlinesHomonyms(t *testing.T) {
	l := newLfx(t)
	nasty := "Zoë \"Z\"\nline2 \\ 日本語 🎬"
	views := map[string]int{"n1": 1, "n2": 2, "n3": 3}
	l.userSetup([][2]string{{"n1", nasty}, {"n2", nasty}, {"n3", nasty + " (2)"}}, views)
	ex := scrapeOK(t, newExporterEnv(t, l.db, 0))
	labels := userLabels(t, ex, views)
	if labels["n3"] != nasty+" (2)" {
		t.Errorf("n3 label = %q", labels["n3"])
	}
	for _, id := range []string{"n1", "n2"} {
		if !strings.HasPrefix(labels[id], nasty+" (") {
			t.Errorf("homonym %s label %q lost the original name", id, labels[id])
		}
	}
	if len(uniq(labels)) != 3 {
		t.Errorf("labels not unique: %v", labels)
	}
}

// Libraries sharing a name (and a real library named like the suffix) get
// distinct labels, the same in both library families.
func TestMetricsLabels_HomonymLibraries(t *testing.T) {
	l := newLfx(t)
	libs := [][2]string{{"L1", "Films"}, {"L2", "Films"}, {"L3", "Films"}, {"L4", "Films (2)"}, {"L5", "Films (L1)"}, {"L6", "Docs \"HD\"\nx"}}
	for _, lb := range libs {
		l.lib(lb[0], lb[1])
	}
	l.user("u", "Uma")
	counts := map[string]int{"L1": 1, "L2": 2, "L3": 3, "L4": 4, "L5": 5, "L6": 6}
	for id, k := range counts {
		l.play("u", id, "Web", k)
	}
	ex := scrapeOK(t, newExporterEnv(t, l.db, 0))
	pl := ex.byLabel("jellyfin_plays_by_library_total", "library")
	lv := ex.byLabel("jellystics_library_views", "library")
	lw := ex.byLabel("jellystics_library_watch_seconds", "library")
	if len(pl) != 6 || len(lv) != 6 {
		t.Fatalf("want 6 libraries in both families: %v / %v", pl, lv)
	}
	byViews := map[float64]string{}
	for label, v := range pl {
		byViews[v] = label
	}
	for id, k := range counts {
		label := byViews[float64(k)]
		if lv[label] != float64(k) || lw[label] != float64(k*600) {
			t.Errorf("library %s (%d views) label %q: library_views=%v watch=%v: families disagree", id, k, label, lv[label], lw[label])
		}
	}
	if pl["Films (2)"] != 4 || pl["Films (L1)"] != 5 || pl["Docs \"HD\"\nx"] != 6 {
		t.Errorf("real names must stay verbatim: %v", pl)
	}
	if ex.sum("jellyfin_plays_by_library_total") != float64(l.fx.gt.views) {
		t.Errorf("sum over library labels != total views")
	}
}

// Clients are keyed by their name: look-alike names stay distinct series and
// agree between the two client families.
func TestMetricsLabels_LookalikeClients(t *testing.T) {
	l := newLfx(t)
	l.lib("lib", "Films")
	l.user("u", "Uma")
	counts := map[string]int{"Web": 1, "Web (2)": 2, "Web (u)": 3, "web": 4, "Web ": 5, "Web\n(2)": 6}
	for c, k := range counts {
		l.play("u", "lib", c, k)
	}
	ex := scrapeOK(t, newExporterEnv(t, l.db, 0))
	a := ex.byLabel("jellyfin_plays_by_client_total", "client")
	b := ex.byLabel("jellystics_client_views", "client")
	for c, k := range counts {
		if a[c] != float64(k) || b[c] != float64(k) {
			t.Errorf("client %q: plays_by_client=%v client_views=%v want %d", c, a[c], b[c], k)
		}
	}
}

// ── failures: no fake zeros ──────────────────────────────────────────────────

// acts-based series: they must be absent (not 0) when the acts query fails.
var actsFamilies = []string{
	"jellystics_views", "jellystics_clicks", "jellystics_watch_seconds", "jellystics_paused_seconds", "jellystics_seeks",
	"jellystics_last_play_timestamp_seconds", "jellystics_pauses",
	"jellyfin_completed_plays_total", "jellyfin_abandoned_plays_total", "jellyfin_completion_rate_percent",
	"jellyfin_binge_sessions_total", "jellyfin_plays_by_media_type_total", "jellyfin_plays_by_library_total",
	"jellyfin_plays_by_client_total", "jellyfin_plays_by_playback_method_total", "jellyfin_heatmap_plays",
	"jellyfin_plays_by_hour", "jellyfin_plays_by_day_of_week", "jellyfin_item_play_count",
	"jellystics_user_views", "jellystics_user_watch_seconds", "jellystics_library_views", "jellystics_client_views",
	"jellystics_media_type_views", "jellystics_play_method_views", "jellystics_user_play_method_views",
	"jellystics_origin_views", "jellystics_hw_accel_views", "jellystics_source_views",
	"jellyfin_items_by_type_total", "jellyfin_unwatched_items_by_type",
}

func renameTable(t *testing.T, db *gorm.DB, from, to string) {
	t.Helper()
	mustExec(t, db, fmt.Sprintf(`ALTER TABLE %s RENAME TO %s`, from, to))
}

// Whatever table the acts CTE depends on is missing: every acts-based family
// is absent, the errors are counted, and the scrape still answers 200.
func TestMetricsFailure_ActsTablesMissingExportsNoZeros(t *testing.T) {
	for _, table := range []string{"jf_music_tracks", "jf_library_episodes", "jf_users", "jf_library_items"} {
		t.Run(table, func(t *testing.T) {
			db := testutil.NewDB(t)
			fx := seedRealistic(t, db)
			if fx.gt.views == 0 {
				t.Fatal("no data")
			}
			renameTable(t, db, table, table+"_gone")
			env := newExporterEnv(t, db, 30*time.Second)
			ex := scrapeOK(t, env)
			total := 0.0
			for _, s := range []string{"overall", "dimensions", "media_type", "completion", "binge", "client", "time_patterns"} {
				v, ok := ex.val("jellystics_exporter_query_errors", "section", s)
				if !ok || v < 1 {
					t.Errorf("query_errors{%s} = %v (present=%v), want >= 1", s, v, ok)
				}
				total += v
			}
			for _, fam := range actsFamilies {
				if n := ex.count(fam); n != 0 {
					// jf_users / jf_library_items also feed inventory: only
					// require absence for the tables the family needs.
					if strings.HasPrefix(fam, "jellyfin_items_by_type") || strings.HasPrefix(fam, "jellyfin_unwatched") {
						continue
					}
					t.Errorf("%s has %d series although the playback queries failed (fake data): %v", fam, n, ex.byLabel(fam, "user"))
				}
			}
			if total == 0 {
				t.Errorf("no error counted")
			}
		})
	}
}

// A failing section removes only its own series; every other section stays
// exact, and a series is never exported as a fake zero.
func TestMetricsFailure_SingleSectionDoesNotAffectOthers(t *testing.T) {
	cases := []struct {
		col, section string
		absent       []string
	}{
		{"PauseCount", "quality", []string{"jellystics_pauses"}},
		{"Bitrate", "bitrate", []string{"jellystics_bitrate_avg_bps"}},
		{"HwAccel", "quality", []string{"jellystics_hw_accel_views"}},
		{"TranscodeReasons", "reasons", []string{"jellystics_transcode_reason_views"}},
	}
	for _, c := range cases {
		t.Run(c.col, func(t *testing.T) {
			db := testutil.NewDB(t)
			fx := seedRealistic(t, db)
			mustExec(t, db, fmt.Sprintf(`ALTER TABLE jf_playback_activity RENAME COLUMN "%s" TO "%s_gone"`, c.col, c.col))
			ex := scrapeOK(t, newExporterEnv(t, db, 0))
			if v := ex.mustVal(t, "jellystics_exporter_query_errors", "section", c.section); v < 1 {
				t.Errorf("query_errors{%s} = %v", c.section, v)
			}
			for _, fam := range c.absent {
				if n := ex.count(fam); n != 0 {
					t.Errorf("%s still exported (%d series) although its query failed", fam, n)
				}
			}
			if got := ex.mustVal(t, "jellystics_views"); got != float64(fx.gt.views) {
				t.Errorf("jellystics_views = %v, want %d", got, fx.gt.views)
			}
			if got := ex.mustVal(t, "jellystics_clicks"); got != float64(fx.gt.clicks) {
				t.Errorf("jellystics_clicks = %v, want %d", got, fx.gt.clicks)
			}
			for _, s := range []string{"overall", "dimensions", "users", "media_type", "completion", "binge"} {
				if v := ex.mustVal(t, "jellystics_exporter_query_errors", "section", s); v != 0 {
					t.Errorf("query_errors{%s} = %v, this section does not depend on %s", s, v, c.col)
				}
			}
		})
	}
}

// A failure that disappears is visible at the next scrape, not 30 s later,
// and a broken snapshot is never served from the cache.
func TestMetricsFailure_RecoveryIsImmediateAndBrokenSnapshotNotCached(t *testing.T) {
	db := testutil.NewDB(t)
	fx := seedRealistic(t, db)
	env := newExporterEnv(t, db, 30*time.Second)

	renameTable(t, db, "jf_music_tracks", "jf_music_tracks_gone")
	env.rec.Reset()
	broken := scrapeOK(t, env)
	first := env.rec.Count()
	if first == 0 {
		t.Fatal("no SQL recorded")
	}
	if broken.count("jellystics_views") != 0 {
		t.Fatalf("jellystics_views exported while broken")
	}
	env.rec.Reset()
	scrapeOK(t, env)
	if env.rec.Count() == 0 {
		t.Errorf("a snapshot with failed queries was served from the cache (it must be recomputed)")
	}

	renameTable(t, db, "jf_music_tracks_gone", "jf_music_tracks")
	ok := scrapeOK(t, env)
	requireNoQueryErrors(t, ok)
	if got := ok.mustVal(t, "jellystics_views"); got != float64(fx.gt.views) {
		t.Errorf("after recovery jellystics_views = %v, want %d", got, fx.gt.views)
	}
	if got := ok.mustVal(t, "jellyfin_plays_by_media_type_total", "type", "Movie"); got != float64(fx.gt.typeViews["Movie"]) {
		t.Errorf("after recovery media type Movie = %v, want %d", got, fx.gt.typeViews["Movie"])
	}
	// The healthy snapshot is cached again.
	env.rec.Reset()
	scrapeOK(t, env)
	if n := env.rec.Count(); n != 0 {
		t.Errorf("healthy snapshot not cached after recovery: %d SQL statements", n)
	}
	// And a new failure inside the TTL of a healthy snapshot is not visible
	// (the cache hides it) but also never produces zeros.
	renameTable(t, db, "jf_music_tracks", "jf_music_tracks_gone")
	hidden := scrapeOK(t, env)
	if got := hidden.mustVal(t, "jellystics_views"); got != float64(fx.gt.views) {
		t.Errorf("cached healthy snapshot changed to %v", got)
	}
}

// ── cardinality: user x method follows the user cap ──────────────────────────

func TestMetricsLabels_UserPlayMethodSubsetOfUserViews(t *testing.T) {
	db := testutil.NewDB(t)
	mustExec(t, db, `INSERT INTO jf_libraries ("Id","Name","CollectionType") VALUES ('L','Films','movies')`)
	mustExec(t, db, `INSERT INTO jf_library_items ("Id","Name","Type","ParentId") VALUES ('M','Movie','Movie','L')`)
	mustExec(t, db, `INSERT INTO jf_users ("Id","Name") SELECT 'U'||lpad(g::text,4,'0'), 'user'||(g % 40) FROM generate_series(1,620) g`)
	// 620 users (many homonyms: 40 names) with exactly one view each, in two
	// methods, so every ranking is a tie that only a deterministic order solves.
	mustExec(t, db, `
		INSERT INTO jf_playback_activity ("Id","UserId","UserName","ItemId","MediaType","NowPlayingItemId","NowPlayingItemName",
			"Client","PlayMethod","PlaybackDuration","StartedAt","EndedAt","ActivityDateInserted","IsView",source)
		SELECT 'a'||g||'-'||k, 'U'||lpad(g::text,4,'0'), 'x', 'M', 'Movie', 'M', 'x', 'C', CASE WHEN k=0 THEN 'DirectPlay' ELSE 'Transcode' END, 600,
		       now() - make_interval(days => 1, mins => g), now() - make_interval(days => 1, mins => g) + interval '10 minutes',
		       to_char(now() - make_interval(days => 1, mins => g), 'YYYY-MM-DD HH24:MI:SS"+00:00"'), true, 'watchdog'
		FROM generate_series(1,620) g, generate_series(0,1) k`)
	var sets [2]map[string]bool
	for i := range sets {
		ex := scrapeOK(t, newExporterEnv(t, db, 0))
		uv := ex.byLabel("jellystics_user_views", "user")
		if len(uv) != 500 {
			t.Fatalf("jellystics_user_views has %d users, want the cap 500", len(uv))
		}
		users := map[string]bool{}
		perUser := map[string]float64{}
		for k, v := range ex.series {
			if !strings.HasPrefix(k, "jellystics_user_play_method_views{") {
				continue
			}
			a := strings.Index(k, `user=`) + len(`user=`)
			label, err := strconv.Unquote(k[a : len(k)-1]) // user is the last label
			if err != nil {
				t.Fatalf("bad label in %s: %v", k, err)
			}
			users[label] = true
			perUser[label] += v
		}
		if len(users) != 500 {
			t.Errorf("jellystics_user_play_method_views covers %d users, want exactly the 500 of user_views", len(users))
		}
		for label := range users {
			if _, ok := uv[label]; !ok {
				t.Errorf("user %q in user_play_method_views but not in user_views", label)
				break
			}
			if perUser[label] != uv[label] {
				t.Errorf("user %q: sum(user_play_method_views)=%v, user_views=%v", label, perUser[label], uv[label])
				break
			}
		}
		sets[i] = users
	}
	// The cut is deterministic: the same 500 users every time.
	for k := range sets[0] {
		if !sets[1][k] {
			t.Fatalf("the capped user set changed between two scrapes (%q)", k)
		}
	}
}
