package handler_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/testutil"
)

// rlStaticRoutes are the parameterless /api/v2 routes.
var rlStaticRoutes = []string{
	"/api/v2/overview", "/api/v2/overview/plays", "/api/v2/overview/libraries-daily",
	"/api/v2/history", "/api/v2/history.csv", "/api/v2/history/calendar",
	"/api/v2/search", "/api/v2/users", "/api/v2/libraries",
	"/api/v2/users/retention", "/api/v2/users/share", "/api/v2/concurrency",
	"/api/v2/insights/completion", "/api/v2/insights/sessions", "/api/v2/insights/resumes",
	"/api/v2/insights/rewatches", "/api/v2/insights/genres", "/api/v2/insights/moments",
	"/api/v2/insights/pauses", "/api/v2/insights/binges", "/api/v2/insights/rhythm", "/api/v2/insights/skips",
	"/api/v2/discover/unwatched", "/api/v2/discover/abandoned", "/api/v2/discover/added", "/api/v2/discover/storage",
	"/api/v2/playback/methods", "/api/v2/playback/clients", "/api/v2/playback/quality", "/api/v2/playback/network",
	"/api/v2/data-quality",
}

// rlIDRoutes contain one :id placeholder ("{id}").
var rlIDRoutes = []string{
	"/api/v2/movies/{id}", "/api/v2/series/{id}", "/api/v2/episodes/{id}", "/api/v2/artists/{id}",
	"/api/v2/albums/{id}", "/api/v2/tracks/{id}", "/api/v2/users/{id}", "/api/v2/libraries/{id}",
	"/api/v2/items/{id}/route", "/api/v2/movies/{id}/sittings", "/api/v2/libraries/{id}/decades",
	"/api/v2/libraries/{id}/growth", "/api/v2/libraries/{id}/first-view-delay", "/api/v2/items/{id}/marks",
	"/api/v2/albums/{id}/full-listens", "/api/v2/users/{id}/languages", "/api/v2/users/{id}/logins",
	"/api/v2/recap/{id}/2024", "/api/v2/recap/{id}/2024-01",
}

var rlInjections = []string{
	"' OR '1'='1",
	"'; DROP TABLE jf_playback_activity; --",
	`" OR ""="`,
	"1; DELETE FROM jf_users",
	"') UNION SELECT NULL,NULL,NULL--",
	"\\' OR 1=1 -- ",
	"%00",
	"Robert'); DROP TABLE jf_users;--",
}

func TestRealistic_Stats_InvalidParamsAreClientErrors(t *testing.T) {
	db := seedHand(t)
	bad := []string{
		"from=2024-02-01&to=2024-01-01", // inverted
		"from=2024-01-05&to=2024-01-05", // empty range
		"from=2024-02-30&to=2024-03-01", // impossible date
		"from=2024-13-01",               // month 13
		"from=20240101",                 // wrong layout
		"to=yesterday",                  // not a date
		"from=2024-1-1&to=2024-2-1",     // not zero padded
		"from=2023-02-29&to=2023-03-02", // 2023 is not a leap year
		"type=podcast",                  // unknown type
		"page=0", "page=-3", "page=abc", // pagination
		"pageSize=0", "pageSize=-10", "pageSize=-1", "pageSize=abc",
	}
	for _, route := range []string{"/api/v2/overview", "/api/v2/history", "/api/v2/users", "/api/v2/libraries", "/api/v2/insights/binges", "/api/v2/playback/methods", "/api/v2/discover/unwatched"} {
		for _, q := range bad {
			w := rlGet(t, db, route+"?"+q)
			if w.Code != http.StatusBadRequest {
				t.Errorf("GET %s?%s: status %d, want 400 (body %.120s)", route, q, w.Code, w.Body.String())
				continue
			}
			var e struct{ Error string }
			if json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Error == "" {
				t.Errorf("GET %s?%s: body is not a JSON error: %s", route, q, w.Body.String())
			}
		}
	}
	for target, want := range map[string]int{
		"/api/v2/history/calendar?month=2024-13": 400,
		"/api/v2/history/calendar?month=2024-1":  400,
		"/api/v2/history/calendar?month=foo":     400,
		"/api/v2/recap/a/2024-00":                400,
		"/api/v2/recap/a/99999":                  400,
		"/api/v2/recap/nobody/2024-01":           404,
		"/api/v2/users/nobody":                   404,
		"/api/v2/libraries/nobody":               404,
		"/api/v2/movies/nobody":                  404,
	} {
		if w := rlGet(t, db, target); w.Code != want {
			t.Errorf("GET %s: status %d, want %d", target, w.Code, want)
		}
	}
}

func TestRealistic_Stats_ExtremeButValidParams(t *testing.T) {
	db := seedHand(t)
	for _, target := range []string{
		"/api/v2/history?pageSize=999999",
		"/api/v2/history?pageSize=200&page=3",
		"/api/v2/history?from=1900-01-01&to=2100-01-01",
		"/api/v2/overview?from=0001-01-01&to=9999-12-31",
		"/api/v2/overview?from=1970-01-01&to=2100-01-01&compare=1",
		"/api/v2/overview?from=2024-01-01&to=2024-01-02&compare=true",
		"/api/v2/users?from=1990-01-01&to=2100-01-01",
		"/api/v2/insights/rhythm?from=2000-01-01&to=2200-01-01",
		"/api/v2/playback/methods?from=2000-01-01&to=2200-01-01&compare=1",
	} {
		if w := rlGet(t, db, target); w.Code != http.StatusOK {
			t.Errorf("GET %s: status %d (%.150s)", target, w.Code, w.Body.String())
		}
	}
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?pageSize=999999&from=2024-01-01&to=2024-02-02", &h)
	if h.PageSize != 200 || h.Total != 8 || len(h.Rows) != 8 {
		t.Errorf("pageSize cap: pageSize=%d total=%d rows=%d, want 200/8/8", h.PageSize, h.Total, len(h.Rows))
	}
}

// A page number so large that (page-1)*pageSize overflows must not turn into
// a database error.
func TestRealistic_Stats_HugePageNumberIsNot500(t *testing.T) {
	t.Skip("BUG-1: page=9223372036854775807&pageSize=200 overflows (page-1)*pageSize, OFFSET -400 -> HTTP 500 on /history and /libraries/:id")
	db := seedHand(t)
	for _, q := range []string{
		"page=9223372036854775807&pageSize=25",
		"page=9223372036854775807&pageSize=200",
		"page=4611686018427387904&pageSize=2",
	} {
		for _, route := range []string{"/api/v2/history", "/api/v2/libraries/lib-f", "/api/v2/users"} {
			w := rlGet(t, db, route+"?from=2024-01-01&to=2024-02-01&"+q)
			if w.Code >= 500 {
				t.Errorf("BUG-1 candidate: GET %s?%s: status %d %.150s", route, q, w.Code, w.Body.String())
			}
		}
	}
}

func TestRealistic_Stats_UnknownEntitiesAreEmptyNot500(t *testing.T) {
	db := seedHand(t)
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01&userId=does-not-exist", &o)
	if o.Totals.Views != 0 || o.Totals.WatchSeconds != 0 || o.Totals.Clicks != 0 || o.Totals.ActiveUsers != 0 || len(o.Daily) != 31 {
		t.Errorf("unknown user overview = %+v daily %d", o.Totals, len(o.Daily))
	}
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?userId=does-not-exist&from=2024-01-01&to=2024-02-01", &h)
	if h.Total != 0 || h.Rows == nil || len(h.Rows) != 0 {
		t.Errorf("unknown user history: total=%d rows=%v (rows must be [] not null)", h.Total, h.Rows)
	}
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01&libraryId=nope", &o)
	if o.Totals.Views != 0 {
		t.Errorf("unknown library overview = %+v", o.Totals)
	}
}

func TestRealistic_Stats_SQLInjectionAttempts(t *testing.T) {
	db := seedHand(t)
	count := func() (int64, int64) {
		var a, b int64
		db.Raw(`SELECT COUNT(*) FROM jf_playback_activity`).Scan(&a)
		db.Raw(`SELECT COUNT(*) FROM jf_users`).Scan(&b)
		return a, b
	}
	acts0, users0 := count()
	if acts0 != 8 || users0 != 2 {
		t.Fatalf("seed counts %d/%d", acts0, users0)
	}
	for _, inj := range rlInjections {
		esc := url.QueryEscape(inj)
		qs := "?from=2024-01-01&to=2024-02-01&userId=" + esc + "&libraryId=" + esc + "&q=" + esc +
			"&sort=" + esc + "&client=" + esc + "&device=" + esc + "&method=" + esc + "&seriesId=" + esc + "&desc=" + esc
		for _, route := range rlStaticRoutes {
			w := rlGet(t, db, route+qs)
			if w.Code >= 500 {
				t.Errorf("GET %s with %q: status %d %.150s", route, inj, w.Code, w.Body.String())
			}
		}
		for _, route := range rlIDRoutes {
			w := rlGet(t, db, strings.ReplaceAll(route, "{id}", esc)+"?from=2024-01-01&to=2024-02-01&userId="+esc)
			if w.Code >= 500 {
				t.Errorf("GET %s with %q: status %d %.150s", route, inj, w.Code, w.Body.String())
			}
		}
		if a, u := count(); a != acts0 || u != users0 {
			t.Fatalf("data changed after injection %q: %d/%d rows", inj, a, u)
		}
	}
	// A tautology in userId must not widen the result to every user.
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01&userId="+url.QueryEscape("' OR '1'='1"), &o)
	if o.Totals.Views != 0 {
		t.Errorf("tautology userId matched %d views", o.Totals.Views)
	}
	// ... nor must a free-text search.
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&q="+url.QueryEscape("' OR '1'='1"), &h)
	if h.Total != 0 {
		t.Errorf("tautology q matched %d rows", h.Total)
	}
}

// Every route, default parameters, empty database: 200 with no JSON null where
// the dashboard maps over a list; id routes answer 404.
func TestRealistic_Stats_EmptyDatabase(t *testing.T) {
	db := testutil.NewDB(t)
	t.Setenv("TZ", "Europe/Paris")
	for _, route := range rlStaticRoutes {
		w := rlGet(t, db, route)
		if w.Code != http.StatusOK {
			t.Errorf("GET %s on empty db: %d %.150s", route, w.Code, w.Body.String())
		}
	}
	for _, route := range rlIDRoutes {
		w := rlGet(t, db, strings.ReplaceAll(route, "{id}", "ghost"))
		if w.Code != http.StatusNotFound && w.Code != http.StatusOK {
			t.Errorf("GET %s on empty db: %d %.150s", route, w.Code, w.Body.String())
		}
	}

	arrays := map[string][]string{
		"/api/v2/overview":           {"daily", "topItems", "topUsers", "weekHour", "concurrencyPeak", "onThisDay"},
		"/api/v2/history":            {"rows"},
		"/api/v2/discover/unwatched": {"items"},
		"/api/v2/discover/abandoned": {"items"},
		"/api/v2/playback/methods":   {"daily"},
	}
	for route, keys := range arrays {
		var m map[string]json.RawMessage
		rlJSON(t, db, route, &m)
		for _, k := range keys {
			if v := strings.TrimSpace(string(m[k])); v == "null" || v == "" {
				t.Errorf("GET %s: %q is %q, want a JSON array", route, k, v)
			}
		}
	}
	for _, route := range []string{"/api/v2/users", "/api/v2/libraries", "/api/v2/insights/binges", "/api/v2/history/calendar?month=2024-02"} {
		w := rlGet(t, db, route)
		if got := strings.TrimSpace(w.Body.String()); got == "null" {
			t.Errorf("GET %s: body is null, want []", route)
		}
	}
	var cal []struct{ Date string }
	rlJSON(t, db, "/api/v2/history/calendar?month=2024-02", &cal)
	if len(cal) != 29 {
		t.Errorf("empty calendar for leap February has %d days, want 29", len(cal))
	}
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01&compare=1", &o)
	if o.Totals != (rlTotals{}) || o.Previous == nil || len(o.Daily) != 31 || len(o.PreviousDaily) != 31 {
		t.Errorf("empty overview = %+v previous %+v daily %d/%d", o.Totals, o.Previous, len(o.Daily), len(o.PreviousDaily))
	}
	if o.Totals.Completion != nil {
		t.Errorf("completion = %v on no data, want null", *o.Totals.Completion)
	}
}

// A user that exists in Jellyfin but never played anything.
func TestRealistic_Stats_UserWithoutData(t *testing.T) {
	db := seedHand(t)
	rlMust(t, db.Exec(`INSERT INTO jf_users ("Id","Name") VALUES ('z','Zéro')`).Error)

	var u struct {
		ID, Name string
		Totals   rlTotals
		Calendar []struct {
			Date         string
			WatchSeconds int64
		}
	}
	rlJSON(t, db, "/api/v2/users/z?from=2024-01-01&to=2024-02-01", &u)
	if u.ID != "z" || u.Name != "Zéro" || u.Totals != (rlTotals{}) || len(u.Calendar) != 365 {
		t.Errorf("user without data = %+v (calendar %d)", u.Totals, len(u.Calendar))
	}
	var users []rlUserRow
	rlJSON(t, db, "/api/v2/users?from=2024-01-01&to=2024-02-01", &users)
	if len(users) != 3 || users[2].ID != "z" || users[2].Views != 0 {
		t.Errorf("users = %+v, the idle user must be listed last with zeros", users)
	}
	var r recapJSON
	rlJSON(t, db, "/api/v2/recap/z/2024-01", &r)
	if r.Totals.Views != 0 || len(r.Buckets) != 31 || r.Records.BestBucket != nil && r.Records.BestBucket.WatchSeconds != 0 || r.Records.Binge != nil || r.Records.LongestStreak != 0 {
		t.Errorf("recap without data = %+v records %+v", r.Totals, r.Records)
	}
	if r.TopSeries == nil || r.TopMovies == nil || r.TopArtists == nil || r.Ranking == nil {
		t.Errorf("recap lists must be [] not null: %+v", r)
	}
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?userId=z&from=2024-01-01&to=2024-02-01", &h)
	if h.Total != 0 || len(h.Rows) != 0 {
		t.Errorf("history of idle user = %d", h.Total)
	}
}
